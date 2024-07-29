package model

type ItemDataCat struct {
	Data *[]ItemData `json:"data,omitempty"`
}
type SubCategory struct {
	SubCategories *ItemDataCat `json:"sub_categories,omitempty"`
}

type CategoryIncluded struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		Title        string `json:"title"`
		URL          string `json:"url"`
		Code         string `json:"code"`
		Fullcode     string `json:"fullcode"`
		Count        string `json:"product_count"`
		FanBgColor   string `json:"fan_background_color"`
		FanTextColor string `json:"fan_text_color"`
	} `json:"attributes"`
	Relationship *SubCategory `json:"relationships,omitempty"`
}

type CategoryResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"` // store_id
		Attributes struct {
			Title string `json:"title"`
		} `json:"attributes"`
		Relationships struct {
			ParentCategories struct {
				Data []ItemData `json:"data"`
			} `json:"parent_categories,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []DataIncludedStores `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type Category struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		ID        string `json:"id"`
		Code      string `json:"code"`
		Category  string `json:"category"`
	} `json:"attributes"`
}
