package search

import (
	"fmt"
	"net/url"

	"github.com/johnbalvin/gobnb/api"
	"github.com/johnbalvin/gobnb/trace"
)

const (
	DefaultCompleteMaxRequests = 500
	DefaultCompleteMaxDepth    = 8
)

type SearchCoverageError struct {
	Message string
	Results []Data
}

func (e *SearchCoverageError) Error() string {
	return e.Message
}

type searchTile struct {
	coordinates CoordinatesInput
	depth       int
}

// SearchAllComplete recursively subdivides dense search rectangles until each
// request fits on one page. It is slower than SearchAll but avoids the API's
// silent seven-page cap.
func (input InputData) SearchAllComplete(
	currency string,
	proxyURL *url.URL,
	maxRequests int,
	maxDepth int,
) ([]Data, error) {
	if maxRequests <= 0 {
		maxRequests = DefaultCompleteMaxRequests
	}
	if maxDepth < 0 {
		return nil, fmt.Errorf("maxDepth must be zero or greater")
	}
	apiKey, err := api.Get(proxyURL)
	if err != nil {
		return nil, trace.NewOrAdd(1, "search", "SearchAllComplete", err, "")
	}

	pending := []searchTile{{coordinates: input.Coordinates}}
	allResults := []Data{}
	seenRoomIDs := map[int64]struct{}{}
	requestCount := 0
	for len(pending) > 0 {
		if requestCount >= maxRequests {
			return allResults, &SearchCoverageError{
				Message: fmt.Sprintf("complete search exceeded the %d-request budget", maxRequests),
				Results: allResults,
			}
		}
		tile := pending[0]
		pending = pending[1:]
		tileInput := input
		tileInput.Coordinates = tile.coordinates
		raw, err := tileInput.search("", currency, apiKey, proxyURL)
		if err != nil {
			return nil, trace.NewOrAdd(2, "search", "SearchAllComplete", err, "")
		}
		requestCount++
		results := raw.standardize()
		appendUnique(&allResults, seenRoomIDs, results)
		pageCount := paginationPageCount(raw.PaginationInfo)
		if pageCount <= 1 {
			continue
		}
		if tile.depth >= maxDepth {
			return allResults, &SearchCoverageError{
				Message: fmt.Sprintf("complete search reached maximum depth %d with %d pages remaining", maxDepth, pageCount),
				Results: allResults,
			}
		}
		swLat := tile.coordinates.Sw.Latitude
		swLong := tile.coordinates.Sw.Longitud
		neLat := tile.coordinates.Ne.Latitude
		neLong := tile.coordinates.Ne.Longitud
		midLat := (swLat + neLat) / 2
		midLong := (swLong + neLong) / 2
		nextDepth := tile.depth + 1
		pending = append(pending,
			searchTile{coordinates: CoordinatesInput{
				Sw: CoordinatesValues{Latitude: swLat, Longitud: swLong},
				Ne: CoordinatesValues{Latitude: midLat, Longitud: midLong},
			}, depth: nextDepth},
			searchTile{coordinates: CoordinatesInput{
				Sw: CoordinatesValues{Latitude: swLat, Longitud: midLong},
				Ne: CoordinatesValues{Latitude: midLat, Longitud: neLong},
			}, depth: nextDepth},
			searchTile{coordinates: CoordinatesInput{
				Sw: CoordinatesValues{Latitude: midLat, Longitud: swLong},
				Ne: CoordinatesValues{Latitude: neLat, Longitud: midLong},
			}, depth: nextDepth},
			searchTile{coordinates: CoordinatesInput{
				Sw: CoordinatesValues{Latitude: midLat, Longitud: midLong},
				Ne: CoordinatesValues{Latitude: neLat, Longitud: neLong},
			}, depth: nextDepth},
		)
	}
	return allResults, nil
}

func paginationPageCount(info paginationInfo) int {
	if len(info.PageCursors) > 0 {
		return len(info.PageCursors)
	}
	if info.NextPageCursor != "" {
		return 2
	}
	return 1
}
