package reviews

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/johnbalvin/gobnb/trace"
)

const (
	baseURL  = "https://www.airbnb.com/api/v3/StaysPdpReviewsQuery"
	pageSize = 50
)

var PersistedQueryHash = "cfdc3ffbe997a618795fc5a8f9a9b484054ce9be68c8788cd2ffda999934c5ae"

func Get(apiKey, productID, currency, language string, proxyURL *url.URL, cookies ...*http.Cookie) ([]map[string]any, error) {
	if currency == "" {
		currency = "USD"
	}
	if language == "" {
		language = "en"
	}
	allReviews := []map[string]any{}
	for offset := 0; ; offset += pageSize {
		page, err := GetFromOffset(apiKey, offset, productID, currency, language, proxyURL, cookies...)
		if err != nil {
			return nil, trace.NewOrAdd(1, "reviews", "Get", err, "")
		}
		allReviews = append(allReviews, page...)
		if len(page) < pageSize {
			break
		}
	}
	return allReviews, nil
}

func GetFromOffset(apiKey string, offset int, productID, currency, language string, proxyURL *url.URL, cookies ...*http.Cookie) ([]map[string]any, error) {
	variables := map[string]any{
		"id": productID,
		"pdpReviewsRequest": map[string]any{
			"fieldSelector":            "for_p3_translation_only",
			"forPreview":               false,
			"limit":                    pageSize,
			"offset":                   strconv.Itoa(offset),
			"showingTranslationButton": false,
			"first":                    pageSize,
			"sortingPreference":        "MOST_RECENT",
			"numberOfAdults":           "1",
			"numberOfChildren":         "0",
			"numberOfInfants":          "0",
			"numberOfPets":             "0",
			"after":                    nil,
		},
	}
	rawVariables, err := json.Marshal(variables)
	if err != nil {
		return nil, trace.NewOrAdd(1, "reviews", "GetFromOffset", err, "")
	}
	rawExtensions, err := json.Marshal(map[string]any{
		"persistedQuery": map[string]any{"version": 1, "sha256Hash": PersistedQueryHash},
	})
	if err != nil {
		return nil, trace.NewOrAdd(2, "reviews", "GetFromOffset", err, "")
	}
	query := url.Values{}
	query.Set("operationName", "StaysPdpReviewsQuery")
	query.Set("locale", language)
	query.Set("currency", currency)
	query.Set("variables", string(rawVariables))
	query.Set("extensions", string(rawExtensions))
	endpoint := fmt.Sprintf("%s/%s/?%s", baseURL, PersistedQueryHash, query.Encode())
	req, err := http.NewRequest("GET", endpoint, nil)
	if err != nil {
		return nil, trace.NewOrAdd(3, "reviews", "GetFromOffset", err, "")
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Airbnb-Api-Key", apiKey)
	req.Header.Set("X-Airbnb-Operation-Id", "StaysPdpReviewsQuery")
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36")
	for _, cookie := range cookies {
		req.AddCookie(cookie)
	}
	transport := &http.Transport{MaxIdleConnsPerHost: 30, DisableKeepAlives: true}
	if proxyURL != nil {
		transport.Proxy = http.ProxyURL(proxyURL)
	}
	client := &http.Client{Timeout: time.Minute, Transport: transport}
	resp, err := client.Do(req)
	if err != nil {
		return nil, trace.NewOrAdd(4, "reviews", "GetFromOffset", err, "")
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, trace.NewOrAdd(5, "reviews", "GetFromOffset", err, "")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, trace.NewOrAdd(6, "reviews", "GetFromOffset", trace.ErrStatusCode,
			fmt.Sprintf("status: %d body: %s", resp.StatusCode, string(body)))
	}
	var payload map[string]any
	if err := json.Unmarshal(body, &payload); err != nil {
		return nil, trace.NewOrAdd(7, "reviews", "GetFromOffset", err, "")
	}
	data, _ := payload["data"].(map[string]any)
	presentation, _ := data["presentation"].(map[string]any)
	page, _ := presentation["stayProductDetailPage"].(map[string]any)
	reviewsRoot, _ := page["reviews"].(map[string]any)
	rawReviews, ok := reviewsRoot["reviews"].([]any)
	if !ok {
		return nil, trace.NewOrAdd(8, "reviews", "GetFromOffset", trace.ErrEmpty, string(body))
	}
	result := make([]map[string]any, 0, len(rawReviews))
	for _, rawReview := range rawReviews {
		if review, ok := rawReview.(map[string]any); ok {
			result = append(result, review)
		}
	}
	return result, nil
}
