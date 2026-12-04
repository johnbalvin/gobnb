package api

import "regexp"

const ep = "https://www.airbnb.com"

var (
	regxApiKey         = regexp.MustCompile(`"api_config":{"key":".+?"`)
	regxHandoffAction  = regexp.MustCompile(`<form[^>]+action="([^"]+)"`)
	regxHandoffPayload = regexp.MustCompile(`<input[^>]+name="payload"[^>]+value="([^"]+)"`)
)

const FallbackAPIKey = "d306zoyjsyarp7ifhu67rjxn52tv0t20"
