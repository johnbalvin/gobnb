package details

import (
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/johnbalvin/gobnb/search"
)

const testPriceResponse = `{
  "data": {
    "presentation": {
      "stayProductDetailPage": {
        "sections": {
          "sections": [{
            "sectionId": "BOOK_IT_SIDEBAR",
            "section": {
              "structuredDisplayPrice": {
                "primaryLine": {
                  "originalPrice": "$100",
                  "qualifier": "for 2 nights"
                }
              }
            }
          }]
        }
      }
    }
  }
}`

func testPriceInput() PriceDependencyInput {
	return PriceDependencyInput{
		ProducID:    base64.StdEncoding.EncodeToString([]byte("StayListing:123")),
		ImpresionID: "p3-test",
		ApiKey:      "key",
	}
}

func testPriceCheck() search.Check {
	return search.Check{
		In:  time.Date(2027, 1, 10, 0, 0, 0, 0, time.UTC),
		Out: time.Date(2027, 1, 12, 0, 0, 0, 0, time.UTC),
	}
}

func usePriceHooks(
	t *testing.T,
	hash string,
	fetch func(*url.URL) (string, error),
	send func(string, []byte, PriceDependencyInput, []*http.Cookie, *url.URL) (int, []byte, error),
) {
	t.Helper()
	oldHashes := priceHashes
	oldFetch := fetchPDPHash
	oldSend := sendPDPPriceRequest
	priceHashes = newPriceHashState(hash)
	fetchPDPHash = fetch
	sendPDPPriceRequest = send
	t.Cleanup(func() {
		priceHashes = oldHashes
		fetchPDPHash = oldFetch
		sendPDPPriceRequest = oldSend
	})
}

func TestBuildPriceRequestBodyIncludesMetadataFragment(t *testing.T) {
	body := buildPriceRequestBody(
		testPriceInput(),
		"2027-01-10",
		"2027-01-12",
		"p3-test",
		defaultPriceHash,
	)
	variables := body["variables"].(map[string]any)
	if value, ok := variables["includeGpMetadataFragment"].(bool); !ok || !value {
		t.Fatalf("includeGpMetadataFragment = %#v", variables["includeGpMetadataFragment"])
	}
	extensions := body["extensions"].(map[string]any)
	persisted := extensions["persistedQuery"].(map[string]any)
	if persisted["sha256Hash"] != defaultPriceHash {
		t.Fatalf("hash = %#v", persisted["sha256Hash"])
	}
}

func TestGetPriceCoalescesConcurrentRefresh(t *testing.T) {
	oldHash := strings.Repeat("0", 64)
	newHash := strings.Repeat("c", 64)
	const workers = 4

	var arrived atomic.Int32
	releaseOld := make(chan struct{})
	var fetchCalls atomic.Int32
	usePriceHooks(
		t,
		oldHash,
		func(*url.URL) (string, error) {
			fetchCalls.Add(1)
			time.Sleep(20 * time.Millisecond)
			return newHash, nil
		},
		func(endpoint string, _ []byte, _ PriceDependencyInput, _ []*http.Cookie, _ *url.URL) (int, []byte, error) {
			if strings.Contains(endpoint, oldHash) {
				if arrived.Add(1) == workers {
					close(releaseOld)
				}
				<-releaseOld
				return http.StatusOK, []byte(`{"errors":[{"message":"bad hash"}]}`), nil
			}
			return http.StatusOK, []byte(testPriceResponse), nil
		},
	)

	var wg sync.WaitGroup
	results := make(chan Price, workers)
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			price, err := testPriceInput().GetPrice(testPriceCheck(), "USD", nil, nil)
			if err != nil {
				errs <- err
				return
			}
			results <- price
		}()
	}
	wg.Wait()
	close(results)
	close(errs)

	for err := range errs {
		t.Fatalf("unexpected error: %v", err)
	}
	count := 0
	for price := range results {
		count++
		if price.Amount != 100 {
			t.Fatalf("amount = %v", price.Amount)
		}
	}
	if count != workers {
		t.Fatalf("successful results = %d, want %d", count, workers)
	}
	if calls := fetchCalls.Load(); calls != 1 {
		t.Fatalf("hash fetch calls = %d, want 1", calls)
	}
}

func TestGetPriceCoalescesConcurrentRefreshFailure(t *testing.T) {
	oldHash := strings.Repeat("0", 64)
	const workers = 4

	var arrived atomic.Int32
	releaseOld := make(chan struct{})
	var fetchCalls atomic.Int32
	usePriceHooks(
		t,
		oldHash,
		func(*url.URL) (string, error) {
			fetchCalls.Add(1)
			time.Sleep(20 * time.Millisecond)
			return "", errors.New("bundle unavailable")
		},
		func(string, []byte, PriceDependencyInput, []*http.Cookie, *url.URL) (int, []byte, error) {
			if arrived.Add(1) == workers {
				close(releaseOld)
			}
			<-releaseOld
			return http.StatusOK, []byte(`{"errors":[{"message":"bad hash"}]}`), nil
		},
	)

	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := testPriceInput().GetPrice(testPriceCheck(), "USD", nil, nil)
			errs <- err
		}()
	}
	wg.Wait()
	close(errs)

	count := 0
	for err := range errs {
		count++
		if err == nil || !strings.Contains(err.Error(), "hash refresh failed") {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if count != workers {
		t.Fatalf("errors = %d, want %d", count, workers)
	}
	if calls := fetchCalls.Load(); calls != 1 {
		t.Fatalf("hash fetch calls = %d, want 1", calls)
	}
}

func TestGetPriceAllowsLaterRefreshAfterFailure(t *testing.T) {
	oldHash := strings.Repeat("0", 64)
	newHash := strings.Repeat("c", 64)

	var fetchCalls atomic.Int32
	usePriceHooks(
		t,
		oldHash,
		func(*url.URL) (string, error) {
			if fetchCalls.Add(1) == 1 {
				return "", errors.New("temporary outage")
			}
			return newHash, nil
		},
		func(endpoint string, _ []byte, _ PriceDependencyInput, _ []*http.Cookie, _ *url.URL) (int, []byte, error) {
			if strings.Contains(endpoint, oldHash) {
				return http.StatusOK, []byte(`{"errors":[{"message":"bad hash"}]}`), nil
			}
			return http.StatusOK, []byte(testPriceResponse), nil
		},
	)

	if _, err := testPriceInput().GetPrice(testPriceCheck(), "USD", nil, nil); err == nil {
		t.Fatal("first request should fail while refresh is unavailable")
	}
	price, err := testPriceInput().GetPrice(testPriceCheck(), "USD", nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if price.Amount != 100 {
		t.Fatalf("amount = %v", price.Amount)
	}
	if calls := fetchCalls.Load(); calls != 2 {
		t.Fatalf("hash fetch calls = %d, want 2", calls)
	}
}
