//go:build live

package search

import (
	"net/url"
	"os"
	"testing"
	"time"
)

func TestLiveSearchAllPagination(t *testing.T) {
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

	input := InputData{
		ZoomValue: 13,
		Coordinates: CoordinatesInput{
			Ne: CoordinatesValues{Latitude: 30.30, Longitud: -97.70},
			Sw: CoordinatesValues{Latitude: 30.22, Longitud: -97.80},
		},
		Check: Check{
			In:  time.Now().AddDate(0, 0, 30),
			Out: time.Now().AddDate(0, 0, 32),
		},
	}
	results, err := input.SearchAll("USD", proxyURL)
	if err != nil {
		t.Fatal(err)
	}
	if len(results) == 0 {
		t.Fatal("live search returned no results")
	}
	uniqueRoomIDs := make(map[int64]struct{})
	for _, result := range results {
		uniqueRoomIDs[result.RoomID] = struct{}{}
	}
	if _, exists := uniqueRoomIDs[0]; exists {
		t.Fatal("live search returned listings without room IDs")
	}
	if len(uniqueRoomIDs) != len(results) {
		t.Fatalf("results=%d unique_room_ids=%d", len(results), len(uniqueRoomIDs))
	}
	t.Logf("results=%d unique_room_ids=%d", len(results), len(uniqueRoomIDs))
}
