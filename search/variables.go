package search

import "regexp"

const (
	ep                 = "https://www.airbnb.com/api/v3/StaysSearch"
	persistedQueryHash = "9f945886dcc032b9ef4ba770d9132eb0aa78053296b5405483944c229617b00b"
)

var regexNumber = regexp.MustCompile(`\d+`)
var treament = []string{
	"feed_map_decouple_m11_treatment",
	"stays_search_rehydration_treatment_desktop",
	"stays_search_rehydration_treatment_moweb",
	"selective_query_feed_map_homepage_desktop_treatment",
	"selective_query_feed_map_homepage_moweb_treatment",
}
