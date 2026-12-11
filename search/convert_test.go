package search

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"testing"
)

func paginationTestCursor(itemsOffset, sgValue int) string {
	payload := fmt.Sprintf(
		`{"section_offset":0,"items_offset":%d,"version":1,"sg":[%d]}`,
		itemsOffset,
		sgValue,
	)
	return base64.StdEncoding.EncodeToString([]byte(payload))
}

func TestStandardizeCurrentStaysSearchSchema(t *testing.T) {
	roomID := "1782075031300026914"
	encodedID := base64.StdEncoding.EncodeToString([]byte("DemandStayListing:" + roomID))
	raw := root{}
	err := json.Unmarshal([]byte(`{
		"data":{"presentation":{"staysSearch":{"results":{
			"paginationInfo":{"pageCursors":["a","b"],"nextPageCursor":"b"},
			"searchResults":[{
				"__typename":"StaySearchResult",
				"demandStayListing":{
					"id":"`+encodedID+`",
					"description":{"name":{"localizedStringWithTranslationPreference":"Listing name"}},
					"location":{"coordinate":{"latitude":-0.7,"longitude":-90.3}}
				},
				"title":"Home in Puerto Ayora",
				"avgRatingLocalized":"4.9 (25)",
				"contextualPictures":[{"picture":"https://example.com/image.jpg"}],
				"structuredDisplayPrice":{
					"primaryLine":{"price":"$865","originalPrice":"$865","discountedPrice":"$733","qualifier":"for 5 nights"},
					"secondaryLine":{"price":"$733 total"},
					"explanationData":{"priceDetails":[]}
				}
			}]
		}}}}
	}`), &raw)
	if err != nil {
		t.Fatal(err)
	}
	results := raw.Data.Presentation.StaysSearch.Results.standardize()
	if len(results) != 1 {
		t.Fatalf("expected one result, got %d", len(results))
	}
	result := results[0]
	if result.RoomID != 1782075031300026914 {
		t.Fatalf("unexpected room ID: %d", result.RoomID)
	}
	if result.Name != "Listing name" || result.Title != "Home in Puerto Ayora" {
		t.Fatalf("unexpected names: %+v", result)
	}
	if result.Rating.Value != 4.9 || result.Rating.ReviewCount != 25 {
		t.Fatalf("unexpected rating: %+v", result.Rating)
	}
	if result.Price.Unit.Amount != 865 || result.Price.Unit.Discount != 733 {
		t.Fatalf("unexpected price: %+v", result.Price)
	}
	if len(result.Images) != 1 {
		t.Fatalf("unexpected images: %+v", result.Images)
	}
}

func TestNextCursorAndDeduplication(t *testing.T) {
	requested := map[string]struct{}{}
	info := paginationInfo{PageCursors: []string{"a", "b", "c"}}
	if got := nextCursor(info, "", requested); got != "b" {
		t.Fatalf("expected b, got %q", got)
	}
	if got := nextCursor(info, "b", requested); got != "c" {
		t.Fatalf("expected c, got %q", got)
	}
	if got := nextCursor(info, "c", requested); got != "" {
		t.Fatalf("expected exhaustion, got %q", got)
	}

	all := []Data{}
	seen := map[int64]struct{}{}
	appendUnique(&all, seen, []Data{{RoomID: 1}, {RoomID: 2}})
	appendUnique(&all, seen, []Data{{RoomID: 2}, {RoomID: 3}})
	if len(all) != 3 {
		t.Fatalf("expected 3 unique results, got %d", len(all))
	}
}

func TestNextCursorUsesPageOffsets(t *testing.T) {
	requested := map[string]struct{}{}
	firstPages := []string{
		paginationTestCursor(0, 1),
		paginationTestCursor(40, 1),
		paginationTestCursor(80, 1),
	}
	secondPages := []string{
		paginationTestCursor(0, 2),
		paginationTestCursor(40, 2),
		paginationTestCursor(80, 2),
	}
	thirdPages := []string{
		paginationTestCursor(0, 3),
		paginationTestCursor(40, 3),
		paginationTestCursor(80, 3),
	}

	first := nextCursor(paginationInfo{PageCursors: firstPages}, "", requested)
	second := nextCursor(paginationInfo{PageCursors: secondPages}, first, requested)
	third := nextCursor(paginationInfo{PageCursors: thirdPages}, second, requested)

	if first != firstPages[1] {
		t.Fatalf("first cursor = %q", first)
	}
	if second != secondPages[2] {
		t.Fatalf("second cursor = %q", second)
	}
	if third != "" {
		t.Fatalf("expected exhausted pagination, got %q", third)
	}
}

func TestNextCursorStopsAtPageLimit(t *testing.T) {
	requested := map[string]struct{}{}
	var cursor string
	for page := 1; page <= searchPageLimit; page++ {
		cursor = nextCursor(
			paginationInfo{NextPageCursor: fmt.Sprintf("next-%d", page)},
			cursor,
			requested,
		)
		if page < searchPageLimit && cursor == "" {
			t.Fatalf("pagination stopped early on page %d", page)
		}
	}
	if cursor != "" {
		t.Fatalf("expected page limit, got %q", cursor)
	}
	if len(requested) != searchPageLimit {
		t.Fatalf("requested pages = %d, want %d", len(requested), searchPageLimit)
	}
}
