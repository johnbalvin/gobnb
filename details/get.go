package details

import (
	"fmt"
	"net/http"
	"net/url"

	"github.com/johnbalvin/gobnb/search"
	"github.com/johnbalvin/gobnb/trace"
)

// InputsFromRoomURL returns the product ID, impression ID, and API key needed
// by downstream reviews and price requests.
func InputsFromRoomURL(roomURL string, proxyURL *url.URL, userCookies ...*http.Cookie) (PriceDependencyInput, []*http.Cookie, error) {
	_, priceDependencyInput, harvestedCookies, err := getFromRoomURL(roomURL, proxyURL, userCookies...)
	if err != nil {
		return PriceDependencyInput{}, nil, trace.NewOrAdd(1, "details", "InputsFromRoomURL", err, "")
	}
	return priceDependencyInput, harvestedCookies, nil
}

// optimized to work on this format: "https://www.airbnb.com/rooms/[roomID]"
func GetFromRoomURL(roomURL string, check_in_out search.Check, currency string, proxyURL *url.URL, userCookies ...*http.Cookie) (Data, error) {
	data, priceDependencyInput, cookies, err := getFromRoomURL(roomURL, proxyURL, userCookies...)
	if err != nil {
		return Data{}, trace.NewOrAdd(1, "main", "GetFromRoomURL", err, "")
	}
	if check_in_out.In.IsZero() || check_in_out.Out.IsZero() {
		return data, nil
	}
	priceCookies := cookies
	if len(userCookies) > 0 {
		priceCookies = userCookies
	}
	price, err := priceDependencyInput.GetPrice(check_in_out, currency, priceCookies, proxyURL)
	if err != nil {
		return Data{}, trace.NewOrAdd(2, "main", "GetFromRoomURL", err, "")
	}
	data.Price = price
	return data, nil
}

func GetFromRoomID(roomID int64, check_in_out search.Check, currency string, proxyURL *url.URL, userCookies ...*http.Cookie) (Data, error) {
	roomURL := fmt.Sprintf("https://www.airbnb.com/rooms/%d", roomID)
	data, priceDependencyInput, cookies, err := getFromRoomURL(roomURL, proxyURL, userCookies...)
	if err != nil {
		return Data{}, trace.NewOrAdd(1, "main", "GetFromRoomID", err, "")
	}
	if check_in_out.In.IsZero() || check_in_out.Out.IsZero() {
		return data, nil
	}
	priceCookies := cookies
	if len(userCookies) > 0 {
		priceCookies = userCookies
	}
	price, err := priceDependencyInput.GetPrice(check_in_out, currency, priceCookies, proxyURL)
	if err != nil {
		return Data{}, trace.NewOrAdd(2, "main", "GetFromRoomID", err, "")
	}
	data.Price = price
	return data, nil
}

func GetFromRoomIDAndDomain(roomID int64, domain string, check_in_out search.Check, currency string, proxyURL *url.URL, userCookies ...*http.Cookie) (Data, error) {
	roomURL := fmt.Sprintf("https://%s/rooms/%d", domain, roomID)
	data, priceDependencyInput, cookies, err := getFromRoomURL(roomURL, proxyURL, userCookies...)
	if err != nil {
		return Data{}, trace.NewOrAdd(1, "main", "GetFromRoomIDAndDomain", err, "")
	}
	if check_in_out.In.IsZero() || check_in_out.Out.IsZero() {
		return data, nil
	}
	priceCookies := cookies
	if len(userCookies) > 0 {
		priceCookies = userCookies
	}
	price, err := priceDependencyInput.GetPrice(check_in_out, currency, priceCookies, proxyURL)
	if err != nil {
		return Data{}, trace.NewOrAdd(2, "main", "GetFromRoomIDAndDomain", err, "")
	}
	data.Price = price
	return data, nil
}
