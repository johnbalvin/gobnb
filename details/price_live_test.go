//go:build live

package details

import (
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/johnbalvin/gobnb/search"
)

func TestLivePriceHashRefresh(t *testing.T) {
	if os.Getenv("GOBNB_LIVE") != "1" {
		t.Skip("set GOBNB_LIVE=1 to run the live Airbnb integration test")
	}

	var proxyURL *url.URL
	if rawProxy := os.Getenv("GOBNB_PROXY"); rawProxy != "" {
		var err error
		proxyURL, err = url.Parse(rawProxy)
		if err != nil {
			t.Fatalf("parse GOBNB_PROXY: %v", err)
		}
	}

	oldHashes := priceHashes
	defer func() { priceHashes = oldHashes }()
	priceHashes = newPriceHashState(strings.Repeat("0", 64))

	input, cookies, err := InputsFromRoomURL(
		"https://www.airbnb.com/rooms/1316896675409654026",
		proxyURL,
	)
	if err != nil {
		t.Fatal(err)
	}
	checkIn := time.Now().AddDate(0, 0, 30)
	price, err := input.GetPrice(
		search.Check{In: checkIn, Out: checkIn.AddDate(0, 0, 2)},
		"USD",
		cookies,
		proxyURL,
	)
	if err != nil {
		t.Fatal(err)
	}
	if price.Amount <= 0 {
		t.Fatalf("unexpected price: %+v", price)
	}
	hash, _ := priceHashes.snapshot()
	t.Logf("hash=%s price=%v %s", hash, price.Amount, price.CurrencySymbol)
}
