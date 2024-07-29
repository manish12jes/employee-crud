package model

const (
	API_GEOCODE      = "https://maps.googleapis.com/maps/api/geocode/json?key=%s&latlng=%s"
	API_NEARBY       = "https://maps.googleapis.com/maps/api/place/nearbysearch/json?key=%s&radius=500&location=%s"
	API_DETAILS      = "https://maps.googleapis.com/maps/api/place/details/json?key=%s&placeid=%s&language=id&fields=place_id,name,formatted_address,geometry,address_component"
	API_AUTOCOMPLETE = "https://maps.googleapis.com/maps/api/place/autocomplete/json?key=%s&input=%s&language=id&components=country:ID"
)

const (
	DISTRICT = "administrative_area_level_3"
	CITY     = "administrative_area_level_2"
	PROVINCE = "administrative_area_level_1"
	ZIPCODE  = "postal_code"
	COUNTRY  = "country"
)

type MapsApiAutocompleteRespons struct {
	Predictions []MapsApiAutocompleteResponsPredictions `json:"predictions"`
	Status      string                                  `json:"status"`
}

type MapsApiAutocompleteResponsPredictions struct {
	Description string `json:"description"`
	Id          string `json:"id"`
	PlaceId     string `json:"place_id"`
	Reference   string `json:"reference"`
}

type MapsApiDetailsRespons struct {
	Result MapsApiDetailsResponsResult `json:"result"`
	Status string                      `json:"status"`
}

type MapsApiDetailsResponsResult struct {
	AddressComponents []MapsApiDetailAddressComponents `json:"address_components"`
	FormatedAddress   string                           `json:"formatted_address"`
	Geometry          struct {
		Location struct {
			Lat float64 `json:"lat"`
			Lng float64 `json:"lng"`
		} `json:"location"`
	} `json:"geometry"`
	Name    string `json:"name"`
	PlaceId string `json:"place_id"`
}

type MapsApiDetailAddressComponents struct {
	LongName  string   `json:"long_name"`
	ShortName string   `json:"short_name"`
	Types     []string `json:"types"`
}

type LocationDetailAttributes struct {
	LocationName string  `json:"location_name"`
	Address      string  `json:"address"`
	Latitude     float64 `json:"latitude"`
	Longitude    float64 `json:"longitude"`
	Zip          string  `json:"zip",omitempty`
	PlaceId      string  `json:"place_id",omitempty`
	Country      string  `json:"country",omitempty`
	Province     string  `json:"province",omitempty`
	City         string  `json:"city",omitempty`
	District     string  `json:"district",omitempty`
}

type DataGoogleMapsResponsResults struct {
	Geometry struct {
		Location struct {
			Lat float64 `json:"lat"`
			Lng float64 `json:"lng"`
		} `json:"location"`
	} `json:"geometry"`
	Name string `json:"formatted_address"`
	Id   string `json:"place_id"`
}

type DataGoogleMapsRespons struct {
	Results []DataGoogleMapsResponsResults `json:"results"`
	Status  string                         `json:"status"`
}

type MapsApiNearbyRespons struct {
	Results []MapsApiNearbysResponsResults `json:"results"`
	Status  string                         `json:"status"`
}

type MapsApiNearbysResponsResults struct {
	PlaceID string `json:"place_id"`
}
