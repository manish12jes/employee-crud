package model

type SearchAttributes struct {
	ID                 string `json:"id,omitempty"`
	TermId             string `json:"term_id,omitempty"`
	StoreId            string `json:"store_id,omitempty"`
	ParentCategoryID   string `json:"parent_category_id,omitempty"`
	ParentCategoryName string `json:"parent_category_name,omitempty"`
	Terms              string `json:"terms,omitempty"`
	CategoryId         string `json:"category_id,omitempty"`
	CategoryName       string `json:"category_name,omitempty"`
	Color              string `json:"color,omitempty"`
	PriceRange         string `json:"pricerange,omitempty"`
	PRangeSlice        []int  `json:"-"`
	Brand              string `json:"brand,omitempty"`
	BrandId            []int  `json:"brand_id,omitempty"`
	Page               string `json:"page,omitempty"`
	PerPage            string `json:"per_page,omitempty"`
	Sort               string `json:"sort,omitempty"` //relevancy, cheap, expensive,new,
}

type SearchPayload struct {
	Data struct {
		Attributes SearchAttributes `json:"attributes"`
	} `json:"data"`
}

type SearchResult struct {
	Count       int
	Items       []Product
	SubCategory []DataIncludedStores
	Facets      ProdFacets
}
