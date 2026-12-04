package search

type root struct {
	Data rootData `json:"data"`
}
type rootData struct {
	Presentation rootdataPresentation `json:"presentation"`
}

type rootdataPresentation struct {
	StaysSearch rootdatapresentationStaysSearch `json:"staysSearch"`
}

type rootdatapresentationStaysSearch struct {
	Results rootdatapresentationstayssearchResults `json:"results"`
}

type rootdatapresentationstayssearchResults struct {
	PaginationInfo paginationInfo `json:"paginationInfo"`
	Results        []resultData   `json:"searchResults"`
}

type paginationInfo struct {
	PageCursors        []string `json:"pageCursors"`
	PreviousPageCursor string   `json:"previousPageCursor"`
	NextPageCursor     string   `json:"nextPageCursor"`
}
type resultData struct {
	Typename               string                  `json:"__typename"`
	DemandStayListing      demandStayListing       `json:"demandStayListing"`
	Title                  string                  `json:"title"`
	StructuredDisplayPrice pricingWrapper2         `json:"structuredDisplayPrice"`
	AvgRatingLocalized     string                  `json:"avgRatingLocalized"`
	ContextualPictures     []pricture              `json:"contextualPictures"`
	Badges                 []formatedbadgeWrapper1 `json:"badges"`
}

type pricingWrapper2 struct {
	PrimaryLine     priceData    `json:"primaryLine"`
	SecondaryLine   priceData    `json:"secondaryLine"`
	ExplanationData priceDetails `json:"explanationData"`
}

type demandStayListing struct {
	ID          string                       `json:"id"`
	Description demandStayListingDescription `json:"description"`
	Location    demandStayListingLocation    `json:"location"`
}

type demandStayListingDescription struct {
	Name localizedString `json:"name"`
}

type localizedString struct {
	Value string `json:"localizedStringWithTranslationPreference"`
}

type demandStayListingLocation struct {
	Coordinate coordinate `json:"coordinate"`
}
type pricture struct {
	Picture string `json:"picture"`
}

type coordinate struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}
type formatedbadgeWrapper1 struct {
	LoggingContext formatedbadgeWrapper2 `json:"loggingContext"`
}

type formatedbadgeWrapper2 struct {
	BadgeType string `json:"badgeType"`
}

type priceData struct {
	DisplayComponentType string `json:"displayComponentType"`
	AccessibilityLabel   string `json:"accessibilityLabel"`
	Price                string `json:"price"`
	OriginalPrice        string `json:"originalPrice"`
	DiscountedPrice      string `json:"discountedPrice"`
	Qualifier            string `json:"qualifier"`
	ShortQualifier       string `json:"shortQualifier"`
	ConcatQualifierLeft  bool   `json:"concatQualifierLeft"`
}

type priceDetails struct {
	PriceDetails []items `json:"priceDetails"`
}

type items struct {
	Items []itemData `json:"items"`
}

type itemData struct {
	Typename             string `json:"__typename"`
	DisplayComponentType string `json:"displayComponentType"`
	Description          string `json:"description"`
	PriceString          string `json:"priceString"`
}
