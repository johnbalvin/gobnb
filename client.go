package gobnb

import (
	"net/http"
	"net/url"

	"github.com/johnbalvin/gobnb/details"
	"github.com/johnbalvin/gobnb/reviews"
	"github.com/johnbalvin/gobnb/search"
)

// Version mirrors the corresponding pyairbnb release.
const Version = "2.2.10"

type Client struct {
	Currency string //ISO currency, example: USD, EUR
	ProxyURL *url.URL
	Cookies  []*http.Cookie
}

func DefaultClient() Client {
	client := Client{
		Currency: "USD",
		ProxyURL: nil,
	}
	return client
}
func NewClient(currency string, proxyURL *url.URL) Client {
	client := Client{
		Currency: currency,
		ProxyURL: proxyURL,
	}
	return client
}

func (cl Client) DetailsFromRoomURL(roomURL string, check_in_out search.Check) (details.Data, error) {
	return details.GetFromRoomURL(roomURL, check_in_out, cl.Currency, cl.ProxyURL, cl.Cookies...)
}
func (cl Client) DetailsFromRoomID(roomID int64, check_in_out search.Check) (details.Data, error) {
	return details.GetFromRoomID(roomID, check_in_out, cl.Currency, cl.ProxyURL, cl.Cookies...)
}

func (cl Client) DetailsFromRoomIDAndDomain(roomID int64, domain string, check_in_out search.Check) (details.Data, error) {
	return details.GetFromRoomIDAndDomain(roomID, domain, check_in_out, cl.Currency, cl.ProxyURL, cl.Cookies...)
}

func (cl Client) DetailsMainRoomIds(mailURL string) ([]int64, error) {
	return details.GetMainRoomIds(mailURL, cl.ProxyURL)
}

func (cl Client) ReviewsFromRoomURL(roomURL, language string) ([]map[string]any, error) {
	input, harvestedCookies, err := details.InputsFromRoomURL(roomURL, cl.ProxyURL, cl.Cookies...)
	if err != nil {
		return nil, err
	}
	requestCookies := harvestedCookies
	if len(cl.Cookies) > 0 {
		requestCookies = cl.Cookies
	}
	return reviews.Get(input.ApiKey, input.ProducID, cl.Currency, language, cl.ProxyURL, requestCookies...)
}

// coordinates should 2 points one from south and one from north(if you think it like a square, this points represent the two points of the diagonal from this square)
// zoom value from 1 - 20, so from the "square" like I said on the coorinates, this represents how much zoom on this squere there is
func (cl Client) SearchAll(zoomValue int, coordinates search.CoordinatesInput, check search.Check) ([]search.Data, error) {
	input := search.InputData{
		ZoomValue:   zoomValue,
		Coordinates: coordinates,
		Check:       check,
	}
	return input.SearchAll(cl.Currency, cl.ProxyURL)
}

// SearchAllComplete subdivides dense areas until each request fits on one page.
// This avoids Airbnb's silent seven-page result cap.
func (cl Client) SearchAllComplete(
	zoomValue int,
	coordinates search.CoordinatesInput,
	check search.Check,
	maxRequests int,
	maxDepth int,
) ([]search.Data, error) {
	input := search.InputData{
		ZoomValue:   zoomValue,
		Coordinates: coordinates,
		Check:       check,
	}
	return input.SearchAllComplete(cl.Currency, cl.ProxyURL, maxRequests, maxDepth)
}

// coordinates should 2 points one from south and one from north(if you think it like a square, this points represent the two points of the diagonal from this square)
// zoom value from 1 - 20, so from the "square" like I said on the coorinates, this represents how much zoom on this squere there is
func (cl Client) SearchFirstPage(zoomValue int, coordinates search.CoordinatesInput, check search.Check) ([]search.Data, error) {
	input := search.InputData{
		ZoomValue:   zoomValue,
		Coordinates: coordinates,
		Check:       check,
	}
	return input.SearchFirstPage(cl.Currency, cl.ProxyURL)
}
