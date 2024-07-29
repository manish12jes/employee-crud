package model

type Shoppinglist struct {
	ID         string `json:"id,omitempty"`
	Title      string `json:"title"`
	StoreID    string `json:"store_id"`
	CustomerID string `json:"customer_id"`
}

type ShoppinglistProduct struct {
	ShoppinglistID string `json:"shoppinglist_id"`
	ProductID      string `json:"product_id"`
	CustomerID     string
}

type ShoppinglistRows struct {
	ID         string `json:"id,omitempty"`
	Title      string `json:"title"`
	TotalItems string `json:"items"`
	Url        string `json:"url"`
	Default    string `json:"default"`
}

type ShoppinglistByStore struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title     string `json:"title"`
			StoreID   string `json:"store_id"`
			StoreName string `json:"store_name"`
		} `json:"attributes"`
		Relationships struct {
			ListShopping struct {
				Data []ItemData `json:"data,omitempty"`
			} `json:"list_shopping,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []DataIncludedShoppinglistByStore `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type DataIncludedShoppinglistByStore struct {
	Type       string           `json:"type"`
	ID         string           `json:"id"`
	Attributes ShoppinglistRows `json:"attributes"`
}

type ShoppinglistDetailByID struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title     string `json:"title"`
			ID        string `json:"id"`
			Items     string `json:"items"`
			StoreID   string `json:"store_id"`
			StoreName string `json:"store_name"`
			Default   string `json:"default"`
		} `json:"attributes"`
		Relationships struct {
			Product struct {
				Data []ItemData `json:"data"`
			} `json:"products,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []DataIncludedShoppinglistDetailByID `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type DataIncludedShoppinglistDetailByID struct {
	Type       string                                      `json:"type"`
	ID         string                                      `json:"id"`
	Attributes DataIncludedShoppinglistDetailByIDAttribute `json:"attributes"`
	Links      struct {
		Self string `json:"self"`
	} `json:"links"`
}

type DataIncludedShoppinglistDetailByIDAttribute struct {
	ID           	string      	`json:"id,omitempty"`
	Title        	interface{} 	`json:"title"`
	ThumbnailUrl 	string      	`json:"thumbnail_url,omitempty"`
	StockAvailable 	string    		`json:"stock_available,omitempty"`
	Pricing      struct {
		Currency       string 		`json:"currency"`
		BasePrice      string 		`json:"base_price"`
		Discount       string 		`json:"discount"`
		EffectivePrice string 		`json:"effective_price"`
	} `json:"pricing"`
	Flash          	*FlashProduct	`json:"flash,omitempty"`
}
