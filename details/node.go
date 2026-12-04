package details

import (
	"encoding/base64"
	"fmt"
	"path/filepath"
	"strings"
)

var spaceTypeRoomType = map[string]string{
	"ENTIRE_HOME":  "Entire home/apt",
	"PRIVATE_ROOM": "Private room",
	"SHARED_ROOM":  "Shared room",
	"HOTEL_ROOM":   "Hotel room",
}

func mapAt(value any, path ...string) map[string]any {
	current, _ := value.(map[string]any)
	for _, key := range path {
		if current == nil {
			return nil
		}
		current, _ = current[key].(map[string]any)
	}
	return current
}

func sliceAt(value any, path ...string) []any {
	current := value
	for index, key := range path {
		mapping, ok := current.(map[string]any)
		if !ok {
			return nil
		}
		current = mapping[key]
		if index == len(path)-1 {
			values, _ := current.([]any)
			return values
		}
	}
	return nil
}

func stringAt(value any, path ...string) string {
	current := value
	for _, key := range path {
		mapping, ok := current.(map[string]any)
		if !ok {
			return ""
		}
		current = mapping[key]
	}
	text, _ := current.(string)
	return text
}

func floatAt(value any, path ...string) float64 {
	current := value
	for _, key := range path {
		mapping, ok := current.(map[string]any)
		if !ok {
			return 0
		}
		current = mapping[key]
	}
	number, _ := current.(float64)
	return number
}

func boolAt(value any, path ...string) bool {
	current := value
	for _, key := range path {
		mapping, ok := current.(map[string]any)
		if !ok {
			return false
		}
		current = mapping[key]
	}
	result, _ := current.(bool)
	return result
}

func localized(value any) string {
	mapping, ok := value.(map[string]any)
	if !ok {
		text, _ := value.(string)
		return text
	}
	for _, key := range []string{
		"localizedStringWithTranslationPreference",
		"localizedString",
		"localizedContent",
		"text",
		"htmlText",
	} {
		if text, ok := mapping[key].(string); ok && text != "" {
			return text
		}
	}
	for _, key := range []string{"content", "ugcContent", "description"} {
		if candidate, exists := mapping[key]; exists {
			if text := localized(candidate); text != "" {
				return text
			}
		}
	}
	return ""
}

func decodePrefixedUserID(value string) string {
	if value == "" {
		return ""
	}
	raw, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return value
	}
	decoded := string(raw)
	if index := strings.LastIndex(decoded, ":"); index >= 0 {
		return decoded[index+1:]
	}
	return value
}

func fillFromNode(node map[string]any, data *Data) {
	if node == nil {
		return
	}
	pdp := mapAt(node, "pdpPresentation")

	if data.Title == "" {
		data.Title = localized(mapAt(pdp, "title", "content"))
		if data.Title == "" {
			data.Title = localized(mapAt(node, "description", "name"))
		}
	}
	if data.Coordinates.Latitude == 0 && data.Coordinates.Longitud == 0 {
		data.Coordinates.Latitude = floatAt(node, "location", "coordinate", "latitude")
		data.Coordinates.Longitud = floatAt(node, "location", "coordinate", "longitude")
	}
	if data.RoomType == "" {
		spaceType := stringAt(node, "spaceType")
		if mapped, exists := spaceTypeRoomType[spaceType]; exists {
			data.RoomType = mapped
		} else {
			data.RoomType = spaceType
		}
	}
	if data.PersonCapacity == 0 {
		data.PersonCapacity = int(floatAt(node, "personCapacity"))
	}
	if !data.IsSuperHost {
		data.IsSuperHost = boolAt(pdp, "hostInfo", "passportData", "isSuperhost")
	}

	stats := mapAt(node, "listingRatingStats")
	if stats != nil {
		for _, rawCategory := range sliceAt(stats, "categoryRatingStats") {
			category, ok := rawCategory.(map[string]any)
			if !ok {
				continue
			}
			key := strings.ToLower(stringAt(category, "categoryTypeA"))
			if key == "checkin" {
				key = "checking"
			}
			value := float32(floatAt(category, "value", "ratingAverage"))
			switch key {
			case "accuracy":
				data.Rating.Accuracy = value
			case "checking":
				data.Rating.Checking = value
			case "cleanliness":
				data.Rating.CleaningLiness = value
			case "communication":
				data.Rating.Comunication = value
			case "location":
				data.Rating.Location = value
			case "value":
				data.Rating.Value = value
			}
		}
		overall := mapAt(stats, "overallRatingStats")
		if overall != nil {
			data.Rating.GuestSatisfaction = float32(floatAt(overall, "ratingAverage"))
			switch count := overall["ratingCount"].(type) {
			case float64:
				data.Rating.ReviewCount = int(count)
			case string:
				fmt.Sscanf(count, "%d", &data.Rating.ReviewCount)
			}
		}
	}

	passport := mapAt(pdp, "hostInfo", "passportData")
	if passport != nil {
		if data.Host.ID == "" {
			data.Host.ID = decodePrefixedUserID(stringAt(passport, "userId"))
		}
		if data.Host.Name == "" {
			data.Host.Name = stringAt(passport, "name")
		}
		if data.Host.Description == "" {
			data.Host.Description = localized(mapAt(pdp, "hostInfo", "about"))
		}
		if data.Host.JoinedOn == "" {
			years := int(floatAt(passport, "timeAsHost", "years"))
			months := int(floatAt(passport, "timeAsHost", "months"))
			parts := []string{}
			if years > 0 {
				parts = append(parts, fmt.Sprintf("%d year%s", years, plural(years)))
			}
			if months > 0 {
				parts = append(parts, fmt.Sprintf("%d month%s", months, plural(months)))
			}
			if len(parts) > 0 {
				data.Host.JoinedOn = strings.Join(parts, " and ") + " hosting"
			}
		}
	}

	if len(data.CoHosts) == 0 {
		for _, rawCohost := range sliceAt(node, "cohosts") {
			cohost, ok := rawCohost.(map[string]any)
			if !ok {
				continue
			}
			data.CoHosts = append(data.CoHosts, Cohost{
				ID:   decodePrefixedUserID(stringAt(cohost, "id")),
				Name: stringAt(cohost, "displayFirstName"),
			})
		}
	}

	if len(data.HouseRules.General) == 0 {
		for _, rawGroup := range sliceAt(pdp, "rules", "groupItems") {
			group, ok := rawGroup.(map[string]any)
			if !ok {
				continue
			}
			rule := HouseRule{Title: stringAt(group, "title")}
			for _, rawItem := range sliceAt(group, "items") {
				item, ok := rawItem.(map[string]any)
				if !ok {
					continue
				}
				rule.Values = append(rule.Values, HouseRuleValue{
					Title: stringAt(item, "title"),
					Icon:  stringAt(item, "icon"),
				})
				itemType := stringAt(item, "type")
				if strings.Contains(itemType, "ADDITIONAL") || strings.Contains(itemType, "REQUESTS") {
					text := localized(item["description"])
					if text != "" {
						if data.HouseRules.Aditional != "" {
							data.HouseRules.Aditional += "\n\n"
						}
						title := stringAt(item, "title")
						if title == "" {
							title = "Additional rules"
						}
						data.HouseRules.Aditional += title + ": " + text
					}
				}
			}
			data.HouseRules.General = append(data.HouseRules.General, rule)
		}
	}

	if len(data.Highlights) == 0 {
		for _, rawHighlight := range sliceAt(pdp, "highlights") {
			highlight, ok := rawHighlight.(map[string]any)
			if !ok {
				continue
			}
			title := localized(highlight["headline"])
			subtitle := localized(highlight["body"])
			if title == "" && subtitle == "" {
				continue
			}
			data.Highlights = append(data.Highlights, Highlight{
				Title:    title,
				Subtitle: subtitle,
				Icon:     stringAt(highlight, "icon", "imageContent"),
			})
		}
	}

	if len(data.LocationDescriptions) == 0 {
		details := sliceAt(pdp, "location", "seeAllLocationDetails")
		if len(details) == 0 {
			details = sliceAt(pdp, "location", "previewLocationDetails")
		}
		for _, rawDetail := range details {
			detail, ok := rawDetail.(map[string]any)
			if !ok {
				continue
			}
			data.LocationDescriptions = append(data.LocationDescriptions, LocationDetail{
				Title:   stringAt(detail, "title"),
				Content: localized(detail["content"]),
			})
		}
	}

	overview := mapAt(pdp, "overview")
	if overview != nil {
		if data.SubDescription.Title == "" {
			data.SubDescription.Title = localized(overview["title"])
		}
		if len(data.SubDescription.Items) == 0 {
			for _, rawItem := range sliceAt(overview, "items") {
				if text := localized(rawItem); text != "" {
					data.SubDescription.Items = append(data.SubDescription.Items, text)
				}
			}
		}
	}

	if !data.IsGuestFavorite {
		data.IsGuestFavorite = boolAt(node, "contextualizedGuestFavorites", "isGuestFavorite")
	}

	if len(data.Amenities) == 0 {
		amenities := mapAt(pdp, "amenities")
		groups := sliceAt(amenities, "seeAllAmenitiesGroups")
		if len(groups) == 0 {
			groups = sliceAt(amenities, "previewAmenitiesGroups")
		}
		for _, rawGroup := range groups {
			group, ok := rawGroup.(map[string]any)
			if !ok {
				continue
			}
			title := strings.ToLower(stringAt(group, "title"))
			notIncluded := strings.Contains(title, "not included") ||
				strings.Contains(title, "doesn't include") ||
				strings.Contains(title, "don't include")
			groupData := AmenityGroup{Title: stringAt(group, "title")}
			for _, rawAmenity := range sliceAt(group, "amenities") {
				amenity, ok := rawAmenity.(map[string]any)
				if !ok {
					continue
				}
				available := true
				if rawAvailable, exists := amenity["available"].(bool); exists {
					available = rawAvailable
				}
				if notIncluded {
					available = false
				}
				groupData.Values = append(groupData.Values, Amenity{
					Title:     stringAt(amenity, "title"),
					Subtitle:  localized(amenity["subtitle"]),
					Icon:      stringAt(amenity, "icon"),
					Available: available,
				})
			}
			data.Amenities = append(data.Amenities, groupData)
		}
	}

	if len(data.Images) == 0 {
		for _, rawStop := range sliceAt(pdp, "mediaTour", "stops") {
			stop, ok := rawStop.(map[string]any)
			if !ok {
				continue
			}
			roomName := strings.TrimSpace(stringAt(stop, "name"))
			number := 0
			for _, rawItem := range sliceAt(stop, "items") {
				url := stringAt(rawItem, "image", "uri")
				if url == "" {
					continue
				}
				number++
				title := fmt.Sprintf("Image %d", number)
				if roomName != "" {
					title = fmt.Sprintf("%s image %d", roomName, number)
				}
				data.Images = append(data.Images, Img{
					Title:     title,
					URL:       url,
					Extension: filepath.Ext(url),
				})
			}
		}
	}
}

func plural(value int) string {
	if value == 1 {
		return ""
	}
	return "s"
}
