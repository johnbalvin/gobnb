package details

import (
	"bytes"
	"crypto/tls"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/johnbalvin/gobnb/search"
	"github.com/johnbalvin/gobnb/trace"
	"github.com/johnbalvin/gobnb/utils"
)

const defaultPriceHash = "14623240152ebb78334527fc8c97b63c0c37729df8d1e7abeec6a0aa57dbf4f9"

var persistedPriceHash = defaultPriceHash

func (pdi PriceDependencyInput) GetPrice(checkInOut search.Check, currency string, cookies []*http.Cookie, proxyURL *url.URL) (Price, error) {
	checkin := search.GetStringDate(checkInOut.In)
	checkout := search.GetStringDate(checkInOut.Out)
	impressionID := pdi.ImpresionID
	if impressionID == "" {
		impressionID = fmt.Sprintf("p3_%d_gobnb", time.Now().UnixMilli())
	}
	demandListingID := toDemandListingID(pdi.ProducID)
	body := map[string]any{
		"operationName": "StaysPdpSections",
		"variables": map[string]any{
			"id":                  pdi.ProducID,
			"demandStayListingId": demandListingID,
			"pdpSectionsRequest": map[string]any{
				"adults": "1", "amenityFilters": nil, "bypassTargetings": false,
				"categoryTag": nil, "causeId": nil, "children": nil, "directBookingParams": nil,
				"disasterId": nil, "discountedGuestFeeVersion": nil, "federatedSearchId": nil,
				"forceBoostPriorityMessageType": nil, "guestAges": nil, "hostPreview": false,
				"infants": nil, "interactionType": nil, "layouts": []string{"SIDEBAR", "SINGLE_COLUMN"},
				"logPricingViewEvent": true, "p3ImpressionId": impressionID, "partner": nil,
				"partnerProgram": nil, "pdpTypeOverride": nil, "pets": 0, "photoId": nil,
				"preview": false, "previousStateCheckIn": nil, "previousStateCheckOut": nil,
				"priceDropSource": nil, "privateBooking": false, "promotionUuid": nil,
				"relaxedAmenityIds": nil, "searchId": nil,
				"sectionIds": []string{
					"BOOK_IT_FLOATING_FOOTER", "POLICIES_DEFAULT", "BOOK_IT_SIDEBAR",
					"BOOK_IT_NAV", "BOOK_IT_CALENDAR_SHEET", "CANCELLATION_POLICY_PICKER_MODAL",
				},
				"selectedCancellationPolicyId": nil, "selectedRatePlanId": nil, "splitStays": nil,
				"staysBookingMigrationEnabled": false, "targetPromotion": nil, "translateUgc": nil,
				"useNewSectionWrapperApi": false, "checkIn": checkin, "checkOut": checkout,
			},
			"categoryTag": nil, "federatedSearchId": nil, "federatedSearchSessionId": nil,
			"p3ImpressionId": impressionID, "photoId": nil, "includePdpLayoutPipelineInputs": false,
			"amenityIds": nil, "causeId": nil,
			"dateRange":       map[string]any{"startDate": checkin, "endDate": checkout},
			"guestCounts":     map[string]any{"numberOfAdults": 1},
			"targetPromotion": nil, "numberOfChildren": nil, "numberOfInfants": nil,
			"numberOfPets":                                      nil,
			"includePdpMigrationBookItNavFragment":              true,
			"includeGpBookItFragment":                           true,
			"includePdpMigrationBookItFloatingFooterFragment":   true,
			"includePdpMigrationBookItSidebarFragment":          true,
			"includePdpMigrationBookItCalendarSheetFragment":    true,
			"includePdpMigrationPropertyAvailableRoomsFragment": false,
			"includeGpPropertyAvailableRoomsFragment":           false,
			"includePdpOffers":                                  false,
		},
		"extensions": map[string]any{
			"persistedQuery": map[string]any{"version": 1, "sha256Hash": persistedPriceHash},
		},
	}
	rawBody, err := json.Marshal(body)
	if err != nil {
		return Price{}, trace.NewOrAdd(1, "details", "GetPrice", err, "")
	}
	endpoint := fmt.Sprintf(
		"https://www.airbnb.com/api/v3/StaysPdpSections/%s?operationName=StaysPdpSections&locale=en&currency=%s",
		persistedPriceHash,
		currency,
	)
	req, err := http.NewRequest("POST", endpoint, bytes.NewReader(rawBody))
	if err != nil {
		return Price{}, trace.NewOrAdd(2, "details", "GetPrice", err, "")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Airbnb-Api-Key", pdi.ApiKey)
	req.Header.Set("X-Airbnb-Operation-Id", "StaysPdpSections")
	req.Header.Set("X-Airbnb-GraphQL-Platform", "web")
	req.Header.Set("X-Airbnb-GraphQL-Platform-Client", "minimalist-niobe")
	req.Header.Set("X-Client-Version", "1c7fabdcdf93caaf2354e7e22f2e367207f81450")
	req.Header.Set("X-Airbnb-Supports-Airlock-V2", "true")
	req.Header.Set("X-CSRF-Without-Token", "1")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	transport := &http.Transport{
		MaxIdleConnsPerHost: 30,
		DisableKeepAlives:   true,
		TLSClientConfig:     &tls.Config{Renegotiation: tls.RenegotiateOnceAsClient},
	}
	if proxyURL != nil {
		transport.Proxy = http.ProxyURL(proxyURL)
	}
	client := &http.Client{Timeout: time.Minute, Transport: transport}
	resp, err := client.Do(req)
	if err != nil {
		return Price{}, trace.NewOrAdd(3, "details", "GetPrice", err, "")
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return Price{}, trace.NewOrAdd(4, "details", "GetPrice", err, "")
	}
	if resp.StatusCode != http.StatusOK {
		errData := fmt.Sprintf("status: %d body: %s", resp.StatusCode, string(responseBody))
		return Price{}, trace.NewOrAdd(5, "details", "GetPrice", trace.ErrStatusCode, errData)
	}
	var root map[string]any
	if err := json.Unmarshal(responseBody, &root); err != nil {
		return Price{}, trace.NewOrAdd(6, "details", "GetPrice", err, "")
	}
	presentation := mapAt(root, "data", "presentation")
	if presentation == nil {
		return Price{}, trace.NewOrAdd(7, "details", "GetPrice", trace.ErrEmpty, string(responseBody))
	}
	for _, rawSection := range sliceAt(presentation, "stayProductDetailPage", "sections", "sections") {
		if stringAt(rawSection, "sectionId") != "BOOK_IT_SIDEBAR" {
			continue
		}
		primaryLine := mapAt(rawSection, "section", "structuredDisplayPrice", "primaryLine")
		priceRaw := stringAt(primaryLine, "discountedPrice")
		if priceRaw == "" {
			priceRaw = stringAt(primaryLine, "originalPrice")
		}
		if priceRaw == "" {
			priceRaw = stringAt(primaryLine, "price")
		}
		amount, currencySymbol, err := utils.ParsePriceSymbol(priceRaw)
		if err != nil {
			return Price{}, trace.NewOrAdd(8, "details", "GetPrice", err, priceRaw)
		}
		return Price{
			Amount:         amount,
			CurrencySymbol: currencySymbol,
			Qualifier:      stringAt(primaryLine, "qualifier"),
		}, nil
	}
	return Price{}, trace.NewOrAdd(9, "details", "GetPrice", trace.ErrEmpty, "BOOK_IT_SIDEBAR price missing")
}

func toDemandListingID(value string) string {
	decoded, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return ""
	}
	text := string(decoded)
	index := strings.LastIndex(text, ":")
	if index < 0 {
		return ""
	}
	return base64.StdEncoding.EncodeToString([]byte("DemandStayListing:" + text[index+1:]))
}
