package model

// SuggestionPayload type
type SuggestionPayload struct {
	Phrase     string `json:"phrase,omitempty"`
	Channel    string `json:"channel,omitempty"`
	CategoryID int    `json:"category,omitempty"`
	StoreID    int    `json:"store,omitempty"`
	Popularity int64    `json:"popularity,omitempty"`
}

// SuggestionResponse type
type SuggestionResponse struct {
	Data struct {
		Term     []*TermsSuggestion    `json:"terms"`
		Category []*CategorySuggestion `json:"categories"`
		Product  []*ProductSuggestion  `json:"products"`
	} `json:"data"`
}

// TermsSuggestion type
type TermsSuggestion struct {
	Id 			string `json:"id"`
	Phrase      string `json:"term"`
	Category    int    `json:"category"`
	Popularity  int64    `json:"popularity"`
	LastUpdated string `json:"last_updated"`
	WordCount int `json:"word_count"`
}

// CategorySuggestion type
type CategorySuggestion struct {
	ID    int    `json:"id"`
	Code  string `json:"code"`
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// ProductSuggestion type
type ProductSuggestion struct {
	ID             int     `json:"id"`
	ProductSku     string  `json:"product_sku"`
	VariantSku     string  `json:"variant_sku"`
	Title          string  `json:"title"`
	Endpoint       string  `json:"endpoint"`
	Image          string  `json:"image"`
	NormalPrice    float64 `json:"normal_price"`
	AppPrice       float64 `json:"app_price"`
	SalePrice      float64 `json:"sale_price"`
	StockAvailable int     `json:"stock_available"`
}

// CategoryTransform type
type CategoryTransform struct {
	ID           string `jsonapi:"primary,category" json:"id"`
	Title        string `jsonapi:"attr,title" json:"title"`
	URL          string `jsonapi:"attr,url" json:"url"`
	Code         string `jsonapi:"attr,code" json:"code"`
	Fullcode     string `jsonapi:"attr,fullcode" json:"fullcode"`
	Count        string `jsonapi:"attr,product_count" json:"product_count"`
	FanBgColor   string `jsonapi:"attr,fan_background_color" json:"fan_background_color"`
	FanTextColor string `jsonapi:"attr,fan_text_color" json:"fan_text_color"`
}

// TermTransform type
type TermTransform struct {
	ID          string `jsonapi:"primary,terms" json:"id"`
	Phrase      string `jsonapi:"attr,phrase" json:"phrase"`
	Category    string `jsonapi:"attr,category" json:"category"`
	Popularity  int64    `jsonapi:"attr,popularity" json:"popularity"`
	Channel     string `jsonapi:"attr,channel" json:"channel"`
	Store       string `jsonapi:"attr,store" json:"store"`
	LastUpdated string `jsonapi:"attr,last_updated" json:"last_updated"`
	WordCount  int    `jsonapi:"attr,word_count" json:"word_count"`
}

// ProductTransform type
type ProductTransform struct {
	ID      string `jsonapi:"primary,product" json:"id"`
	Title   string `jsonapi:"attr,title" json:"title"`
	Image   string `jsonapi:"attr,thumbnail_url" json:"image"`
	Pricing struct {
		Currency       string `jsonapi:"attr,currency" json:"currency"`
		BasePrice      string `jsonapi:"attr,base_price" json:"base_price"`
		Discount       string `jsonapi:"attr,discount" json:"discount"`
		EffectivePrice string `jsonapi:"attr,effective_price" json:"effective_price"`
	} `jsonapi:"attr,pricing" json:"pricing"`
}

// SuggestionTransform type
type SuggestionTransform struct {
	ID         string               `jsonapi:"primary,suggestions" json:"id"`
	Limit      string 				`jsonapi:"attr,limit" json:"limit"`	
	Terms      []*TermTransform     `jsonapi:"relation,terms" json:"terms"`
	Categories []*CategoryTransform `jsonapi:"relation,categories" json:"categories"`
	Products   []*ProductTransform  `jsonapi:"relation,products" json:"products"`
}

type STEsJson struct {
	Term struct {
		Input []string `json:"input"`
	}`json:"term"`
	Id   string   `json:"id"`
	Popularity int64 `json:"popularity"`
	WordCount int  `json:"word_count"`
}