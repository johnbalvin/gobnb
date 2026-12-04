package details

import (
	"encoding/base64"
	"testing"
)

func TestFillFromCurrentNodeLayout(t *testing.T) {
	demandID := base64.StdEncoding.EncodeToString([]byte("DemandUser:123"))
	contextualID := base64.StdEncoding.EncodeToString([]byte("ContextualUser:456"))
	node := map[string]any{
		"spaceType":      "ENTIRE_HOME",
		"personCapacity": float64(4),
		"description": map[string]any{
			"name": map[string]any{"localizedStringWithTranslationPreference": "Fallback title"},
		},
		"location": map[string]any{
			"coordinate": map[string]any{"latitude": -0.7, "longitude": -90.3},
		},
		"listingRatingStats": map[string]any{
			"overallRatingStats": map[string]any{"ratingAverage": 4.9, "ratingCount": "25"},
			"categoryRatingStats": []any{
				map[string]any{"categoryTypeA": "CHECKIN", "value": map[string]any{"ratingAverage": 4.8}},
			},
		},
		"cohosts": []any{
			map[string]any{"id": contextualID, "displayFirstName": "Alex"},
		},
		"contextualizedGuestFavorites": map[string]any{"isGuestFavorite": true},
		"pdpPresentation": map[string]any{
			"title": map[string]any{"content": map[string]any{"localizedStringWithTranslationPreference": "Current title"}},
			"hostInfo": map[string]any{
				"passportData": map[string]any{
					"userId": demandID, "name": "Host", "isSuperhost": true,
					"timeAsHost": map[string]any{"years": float64(1), "months": float64(2)},
				},
				"about": map[string]any{"localizedStringWithTranslationPreference": "Host bio"},
			},
			"rules": map[string]any{"groupItems": []any{
				map[string]any{"title": "Rules", "items": []any{
					map[string]any{"type": "HOUSE_RULES_PETS", "title": "No pets", "icon": "SYSTEM_NO_PETS"},
				}},
			}},
			"highlights": []any{
				map[string]any{
					"headline": map[string]any{"localizedContent": "Near beach"},
					"body":     map[string]any{"localizedContent": "One minute away"},
					"icon":     map[string]any{"imageContent": "https://example.com/icon.png"},
				},
			},
			"location": map[string]any{"previewLocationDetails": []any{
				map[string]any{"title": "Neighborhood", "content": map[string]any{"htmlText": "Central"}},
			}},
			"overview": map[string]any{"title": "Entire apartment", "items": []any{"2 guests", "1 bedroom"}},
			"amenities": map[string]any{"previewAmenitiesGroups": []any{
				map[string]any{"title": "Offers", "amenities": []any{
					map[string]any{"title": "Wifi", "icon": "wifi"},
				}},
			}},
			"mediaTour": map[string]any{"stops": []any{
				map[string]any{"name": "Living room", "items": []any{
					map[string]any{"image": map[string]any{"uri": "https://example.com/photo.jpg"}},
				}},
			}},
		},
	}

	data := Data{}
	fillFromNode(node, &data)
	if data.Title != "Current title" || data.RoomType != "Entire home/apt" || data.Host.ID != "123" {
		t.Fatalf("unexpected basics: %+v", data)
	}
	if data.Host.JoinedOn != "1 year and 2 months hosting" || len(data.CoHosts) != 1 {
		t.Fatalf("unexpected host details: %+v", data)
	}
	if data.Rating.ReviewCount != 25 || data.Rating.Checking != 4.8 {
		t.Fatalf("unexpected ratings: %+v", data.Rating)
	}
	if len(data.HouseRules.General) != 1 || len(data.Highlights) != 1 {
		t.Fatalf("unexpected rules/highlights: %+v", data)
	}
	if data.SubDescription.Title != "Entire apartment" || len(data.Images) != 1 {
		t.Fatalf("unexpected overview/images: %+v", data)
	}
	if !data.IsGuestFavorite || len(data.Amenities) != 1 {
		t.Fatalf("unexpected flags/amenities: %+v", data)
	}
}

func TestToDemandListingID(t *testing.T) {
	stayListingID := base64.StdEncoding.EncodeToString([]byte("StayListing:123"))
	demandListingID := toDemandListingID(stayListingID)
	decoded, err := base64.StdEncoding.DecodeString(demandListingID)
	if err != nil {
		t.Fatal(err)
	}
	if string(decoded) != "DemandStayListing:123" {
		t.Fatalf("unexpected demand listing ID: %s", decoded)
	}
}
