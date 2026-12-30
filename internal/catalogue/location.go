package catalogue

// Location is a current place in a single source snapshot.
type Location struct {
	ID             string            `json:"id"`
	Type           string            `json:"type"`
	Name           string            `json:"name"`
	Aliases        []string          `json:"aliases,omitempty"`
	WikidataID     string            `json:"wikidata_id,omitempty"`
	Native         string            `json:"native,omitempty"`
	Translations   map[string]string `json:"translations,omitempty"`
	CountryID      string            `json:"country_id,omitempty"`
	StateID        string            `json:"state_id,omitempty"`
	ParentID       string            `json:"parent_id,omitempty"`
	TypeLocal      string            `json:"type_local,omitempty"`
	Latitude       *float64          `json:"latitude,omitempty"`
	Longitude      *float64          `json:"longitude,omitempty"`
	Population     *int              `json:"population,omitempty"`
	PopulationYear *int              `json:"population_year,omitempty"`
	Timezone       string            `json:"timezone,omitempty"`
	ISO            string            `json:"iso,omitempty"`
	ISO3           string            `json:"iso3,omitempty"`
	Flag           string            `json:"flag,omitempty"`
	Capital        string            `json:"capital,omitempty"`
	Currency       string            `json:"currency,omitempty"`
	PhoneCode      string            `json:"phone_code,omitempty"`
}

type Filter struct {
	ID, Q, CountryID, StateID, ParentID, Type, Lang string
	Offset, Limit                                   int
}

type Page struct {
	Items []Location
	More  bool
}
