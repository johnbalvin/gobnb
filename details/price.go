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
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/johnbalvin/gobnb/search"
	"github.com/johnbalvin/gobnb/trace"
	"github.com/johnbalvin/gobnb/utils"
)

const (
	defaultPriceHash = "39ee22737659e513d00b04fb1d139459b95f08a8e5731e753884049bdc380123"
	priceBaseURL     = "https://www.airbnb.com/api/v3/StaysPdpSections"
)

var (
	regexAsyncRequire   = regexp.MustCompile(`https://a0\.muscache\.com/airbnb/static/packages/web/[^/]+/frontend/airmetro/browser/asyncRequire\.[^"']+\.js`)
	regexPDPModule      = regexp.MustCompile(`(?:common|[a-z]{2}(?:-[A-Za-z]{2,4})?)/frontend/gp-stays-pdp-route/routes/PdpPlatformRoute[^"'\\\s<>]*\.js`)
	regexPDPHash        = regexp.MustCompile(`name:['"]StaysPdpSections['"],type:['"](?:query|mutation)['"],operationId:['"]([0-9a-f]{64})['"]`)
	priceHashes         = newPriceHashState(defaultPriceHash)
	fetchPDPHash        = fetchPDPPriceHash
	sendPDPPriceRequest = sendPDPPriceRequestLive
)

type priceHashState struct {
	stateMu    sync.Mutex
	refreshMu  sync.Mutex
	hash       string
	generation uint64
	refreshErr error
}

func newPriceHashState(hash string) *priceHashState {
	return &priceHashState{hash: hash}
}

func (state *priceHashState) snapshot() (string, uint64) {
	state.stateMu.Lock()
	defer state.stateMu.Unlock()
	return state.hash, state.generation
}

func (state *priceHashState) refreshIfNeeded(
	currentHash string,
	generation uint64,
	fetch func() (string, error),
) (string, error) {
	state.refreshMu.Lock()
	defer state.refreshMu.Unlock()

	state.stateMu.Lock()
	if state.generation != generation {
		hash, err := state.hash, state.refreshErr
		state.stateMu.Unlock()
		return hash, err
	}
	state.stateMu.Unlock()

	refreshedHash, err := fetch()

	state.stateMu.Lock()
	defer state.stateMu.Unlock()
	state.generation++
	if err != nil {
		state.refreshErr = err
		return "", err
	}
	state.hash = refreshedHash
	state.refreshErr = nil
	return refreshedHash, nil
}

func (pdi PriceDependencyInput) GetPrice(
	checkInOut search.Check,
	currency string,
	cookies []*http.Cookie,
	proxyURL *url.URL,
) (Price, error) {
	checkin := search.GetStringDate(checkInOut.In)
	checkout := search.GetStringDate(checkInOut.Out)
	impressionID := pdi.ImpresionID
	if impressionID == "" {
		impressionID = fmt.Sprintf("p3_%d_gobnb", time.Now().UnixMilli())
	}

	currentHash, generation := priceHashes.snapshot()
	var lastErr error
	for attempt := 0; attempt < 2; attempt++ {
		if attempt == 1 {
			refreshedHash, refreshErr := priceHashes.refreshIfNeeded(
				currentHash,
				generation,
				func() (string, error) {
					return fetchPDPHash(proxyURL)
				},
			)
			if refreshErr != nil {
				return Price{}, trace.NewOrAdd(
					2,
					"details",
					"GetPrice",
					fmt.Errorf("%w: hash refresh failed: %v", lastErr, refreshErr),
					"",
				)
			}
			if refreshedHash == currentHash {
				return Price{}, trace.NewOrAdd(3, "details", "GetPrice", lastErr, "")
			}
			currentHash = refreshedHash
		}

		price, retryable, err := pdi.requestPrice(
			checkin,
			checkout,
			impressionID,
			currency,
			currentHash,
			cookies,
			proxyURL,
		)
		if err == nil {
			return price, nil
		}
		lastErr = err
		if !retryable {
			return Price{}, trace.NewOrAdd(4, "details", "GetPrice", err, "")
		}
	}
	return Price{}, trace.NewOrAdd(5, "details", "GetPrice", lastErr, "")
}

func (pdi PriceDependencyInput) requestPrice(
	checkin string,
	checkout string,
	impressionID string,
	currency string,
	hash string,
	cookies []*http.Cookie,
	proxyURL *url.URL,
) (Price, bool, error) {
	body := buildPriceRequestBody(pdi, checkin, checkout, impressionID, hash)
	rawBody, err := json.Marshal(body)
	if err != nil {
		return Price{}, false, err
	}
	endpoint := priceEndpoint(hash, currency)
	statusCode, responseBody, err := sendPDPPriceRequest(
		endpoint,
		rawBody,
		pdi,
		cookies,
		proxyURL,
	)
	if err != nil {
		return Price{}, false, err
	}
	if statusCode == http.StatusBadRequest || statusCode == http.StatusNotFound {
		return Price{}, true, fmt.Errorf(
			"%w: status %d body: %s",
			trace.ErrStatusCode,
			statusCode,
			string(responseBody),
		)
	}
	if statusCode != http.StatusOK {
		return Price{}, false, trace.NewOrAdd(
			5,
			"details",
			"GetPrice",
			trace.ErrStatusCode,
			fmt.Sprintf("status: %d body: %s", statusCode, string(responseBody)),
		)
	}

	var root map[string]any
	if err := json.Unmarshal(responseBody, &root); err != nil {
		return Price{}, false, err
	}
	presentation := mapAt(root, "data", "presentation")
	if presentation == nil {
		return Price{}, true, fmt.Errorf("response presentation missing: %s", string(responseBody))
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
			return Price{}, false, err
		}
		return Price{
			Amount:         amount,
			CurrencySymbol: currencySymbol,
			Qualifier:      stringAt(primaryLine, "qualifier"),
		}, false, nil
	}
	return Price{}, true, fmt.Errorf("BOOK_IT_SIDEBAR price missing")
}

func buildPriceRequestBody(
	pdi PriceDependencyInput,
	checkin string,
	checkout string,
	impressionID string,
	hash string,
) map[string]any {
	return map[string]any{
		"operationName": "StaysPdpSections",
		"variables": map[string]any{
			"id":                  pdi.ProducID,
			"demandStayListingId": toDemandListingID(pdi.ProducID),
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
			"includeGpMetadataFragment":                         true,
			"includePdpMigrationBookItFloatingFooterFragment":   true,
			"includePdpMigrationBookItSidebarFragment":          true,
			"includePdpMigrationBookItCalendarSheetFragment":    true,
			"includePdpMigrationPropertyAvailableRoomsFragment": false,
			"includeGpPropertyAvailableRoomsFragment":           false,
			"includePdpOffers":                                  false,
		},
		"extensions": map[string]any{
			"persistedQuery": map[string]any{"version": 1, "sha256Hash": hash},
		},
	}
}

func priceEndpoint(hash, currency string) string {
	return fmt.Sprintf(
		"%s/%s?operationName=StaysPdpSections&locale=en&currency=%s",
		priceBaseURL,
		hash,
		currency,
	)
}

func sendPDPPriceRequestLive(
	endpoint string,
	rawBody []byte,
	pdi PriceDependencyInput,
	cookies []*http.Cookie,
	proxyURL *url.URL,
) (int, []byte, error) {
	req, err := http.NewRequest(http.MethodPost, endpoint, bytes.NewReader(rawBody))
	if err != nil {
		return 0, nil, err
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

	client := newPriceHTTPClient(proxyURL)
	resp, err := client.Do(req)
	if err != nil {
		return 0, nil, err
	}
	defer resp.Body.Close()
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return resp.StatusCode, nil, err
	}
	return resp.StatusCode, responseBody, nil
}

func fetchPDPPriceHash(proxyURL *url.URL) (string, error) {
	client := newPriceHTTPClient(proxyURL)
	homepage, err := fetchPage(client, "https://www.airbnb.ca/")
	if err != nil {
		return "", fmt.Errorf("fetch Airbnb homepage: %w", err)
	}
	bundleURL := regexAsyncRequire.FindString(string(homepage))
	if bundleURL == "" {
		return "", fmt.Errorf("unable to locate StaysPdpSections asyncRequire bundle")
	}
	bundle, err := fetchPage(client, bundleURL)
	if err != nil {
		return "", fmt.Errorf("fetch Airbnb bundle: %w", err)
	}
	modulePath := regexPDPModule.FindString(string(bundle))
	if modulePath == "" {
		return "", fmt.Errorf("unable to locate StaysPdpSections module chunk")
	}
	chunk, err := fetchPage(
		client,
		"https://a0.muscache.com/airbnb/static/packages/web/"+modulePath,
	)
	if err != nil {
		return "", fmt.Errorf("fetch StaysPdpSections module: %w", err)
	}
	match := regexPDPHash.FindSubmatch(chunk)
	if len(match) != 2 {
		return "", fmt.Errorf("unable to extract StaysPdpSections operationId")
	}
	return string(match[1]), nil
}

func fetchPage(client *http.Client, endpoint string) ([]byte, error) {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status: %d", resp.StatusCode)
	}
	return io.ReadAll(resp.Body)
}

func newPriceHTTPClient(proxyURL *url.URL) *http.Client {
	transport := &http.Transport{
		MaxIdleConnsPerHost: 30,
		DisableKeepAlives:   true,
		TLSClientConfig:     &tls.Config{Renegotiation: tls.RenegotiateOnceAsClient},
	}
	if proxyURL != nil {
		transport.Proxy = http.ProxyURL(proxyURL)
	}
	return &http.Client{Timeout: time.Minute, Transport: transport}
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
