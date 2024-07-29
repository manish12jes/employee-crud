// all struct is following jsonapi.org
package model

// Master store type list
const (
	MASTER_STORE_TYPE_HYPER = "20"
	MASTER_STORE_TYPE_API   = "2"
	STORE_TYPE_PRIMO        = "3"
	STORE_TYPE_EXPRESS      = "2"
	STORE_TYPE_NEXTDAY      = "1"
	STORE_TYPE_REGULAR      = "0"
	DELIVERY_MODE_SHIPPING 	= "shipping"
	DELIVERY_MODE_PICKUP  	= "pikup"
	PROMO_MODE 				= "promo_mode"
	DELIVERY_SERVICE_EXPRESS = "express" 		
	DELIVERY_SERVICE_PARK_PICKUP = "pickup"
	DELIVERY_SERVICE_NEXYDAY = "nextday"
)

type HomepageResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title             string     `json:"title"`
			StoreType         string     `json:"store_type,omitempty"`
			StoreImage        string     `json:"big_image,omitempty"`
			BackgroundColor   string     `json:"background_color,omitempty"`
			MaxDistance		  string	 `json:"max_distance_nearby"`
			MeasurementUnit   string 	 `json:"measurement_unit"`
			Distance          string   	 `json:"distance"`
			Message           string   	 `json:"mesage"`
			ShowCategoryCTA	  string 	 `json:"show_category_cta"`
			CartExpired	  string 	 `json:"cart_expired,omitempty"`
			Cart      ActiveStoreCartSummary `json:"cart"`
			Location  struct {
				Latitude  string `json:"latitude"`
				Longitude string `json:"longitude"`
			} `json:"location"`
		} `json:"attributes"`
		Relationships struct {
			MainBanners struct {
				Data []ItemData `json:"data"`
			} `json:"main_banners"`
			SmallBanners struct {
				Data []ItemData `json:"data"`
			} `json:"small_banners"`
			CartProducts struct {
				Data []ItemData `json:"data"`
			} `json:"cart_products"`
			Categories struct {
				Data []ItemData `json:"data"`
			} `json:"categories"`
			Flash struct {
				Data []ItemData `json:"data"`
			} `json:"flash"`
			Topsale struct {
				Data *ItemData `json:"data"`
			} `json:"top_sale"`
			Recomendation struct {
				Data *ItemData `json:"data"`
			} `json:"recomendation,omitempty"`
			Vendors struct {
				Data []ItemData `json:"data"`
			} `json:"vendors,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data"`
	Included []DataIncludedStores `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type LocationsResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title        string `json:"title"`
			LocationName string `json:"address"`
			Latitude     string `json:"latitude"`
			Longitude    string `json:"longitude"`
		} `json:"attributes"`
		Relationships struct {
			Locations struct {
				Data []ItemData `json:"data"`
			} `json:"locations,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []DataIncludedStores `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type NearByStoresResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Latitude        string `json:"latitude"`
			Longitude       string `json:"longitude"`
			MaxDistanceReg	int	`json:"max_distance_regular,omitempty"`
			MaxDistanceNxt	int	`json:"max_distance_nextday,omitempty"`
			MaxDistanceExp	int	`json:"max_distance_express,omitempty"`
			MeasurementUnit string `json:"measurement_unit"`
		} `json:"attributes"`
		Relationships struct {
			ListStores struct {
				Data []ItemData `json:"data"`
			} `json:"list_stores,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []DataIncludedStores `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type ListStoresResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title string `json:"title"`
			Hash  string `json:"hash"`
		} `json:"attributes"`
		Relationships struct {
			ListStores struct {
				Data []ItemData `json:"data"`
			} `json:"list_stores,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []DataIncludedStores `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type IncludedAttributes struct {
	Title                 string   `json:"title,omitempty"`
	Code                  string   `json:"code,omitempty"`
	StoreName             string   `json:"store_name,omitempty"`
	StoreType             string   `json:"store_type,omitempty"`
	BannerID              string   `json:"banner_id,omitempty"`
	Remaining             string   `json:"remaining_time,omitempty"`
	Image                 string   `json:"image,omitempty"`
	StoreImage            string   `json:"big_image,omitempty"`
	BackgroundColor       string   `json:"background_color,omitempty"`
	Thumbnail             string   `json:"thumbnail_url,omitempty"`
	Distance              string   `json:"distance,omitempty"`
	Latitude              string   `json:"latitude,omitempty"`
	Longitude             string   `json:"longitude,omitempty"`
	LocationName          string   `json:"location_name,omitempty"`
	CategoryID            string   `json:"category_id,omitempty"`
	BannerType            string   `json:"banner_type,omitempty"`
	BannerName            string   `json:"banner_name,omitempty"`
	AnalyticsCreativeName string   `json:"analytics_creative_name,omitempty"`
	URL                   string   `json:"url,omitempty"`
	Pricing               *Pricing `json:"pricing,omitempty"`
	Flash                 *FlashProduct `json:"flash,omitempty"`
	Variant               string   `json:"variant_name,omitempty"`
	Quantity              string   `json:"quantity,omitempty"`
	MaxQuantity           string   `json:"max_quantity,omitempty"`
	StockAvailable        string   `json:"stock_available,omitempty"`
	SaleStockTotal		  string   `json:"sale_stock_total,omitempty"`
	Fullcode              string   `json:"fullcode,omitempty"`
	Count                 string   `json:"product_count,omitempty"`
	FanBgColor            string   `json:"fan_background_color,omitempty"`
	FanTextColor          string   `json:"fan_text_color,omitempty"`
	BrandName             string   `json:"brand,omitempty"`
	CategoryName          string   `json:"category_name,omitempty"`
	LinkType              string   `json:"link_type,omitempty"`
	CategoryValue         string   `json:"category_value,omitempty"`
	Prefix                []string `json:"prefix,omitempty"`
	StoreID               string   `json:"store_id,omitempty"`
	AddCTA                *bool     `json:"add_cta,omitempty"`
	StoreAddress          string   `json:"store_address,omitempty"`
	PreviewImage          string   `json:"preview_image,omitempty"`
	TermsConditions 	  string   `json:"terms_conditions,omitempty"`
}

type DataRelationships struct {
	Data []ItemData `json:"data,omitempty"`
}

type ProductRelationships struct {
	SubCategories  *DataRelationships `json:"sub_categories,omitempty"`
	Products       *DataRelationships `json:"products,omitempty"`
	ProductsOnCart *DataRelationships `json:"cart_products,omitempty"`
}

type DataIncludedStores struct {
	Type          string                `json:"type"`
	ID            string                `json:"id"`
	Attributes    IncludedAttributes    `json:"attributes"`
	Relationships *ProductRelationships `json:"relationships,omitempty"`
	Links         *Links                `json:"links,omitempty"`
}

type ServiceAreasResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Relationships struct {
			ListAreas struct {
				Data []ItemData `json:"data"`
			} `json:"list_areas,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []DataIncludedAreas `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type DataIncludedAreas struct {
	Type          string                `json:"type"`
	ID            string                `json:"id"`
	Attributes struct {
		Title string `json:"title"`
	} `json:"attributes"`
}

type Banners struct {
	ID            string `json:"id"`
	Type          string `json:"type"`
	Title         string `json:"title"`
	Image         string `json:"image"`
	Start         string `json:"start"`
	End           string `json:"end"`
	Analytics     string `json:"analytic_creative_name"`
	Variant       []int  `json:"variant_ids"`
	LinkType      string `json:"link_type"`
	CategoryValue string `json:"category_value,omitempty"`
	TermsConditions string `json:"terms_conditions"`
}

type Store struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		Name      string `json:"store_name"`
		StoreType string `json:"store_type"`
		Address   string `json:"address"`
		Country   string `json:"-"`
		City      string `json:"-"`
		Province  string `json:"-"`
		District  string `json:"district"`
		IsO2o     bool   `json:"-"`
		Email     string `json:"-"`
		Emailcsv     string `json:"-"`
		Latitude  string `json:"-"`
		Longitude string `json:"-"`
		StoreLogo string `json:"store_logo"`
		Distance string `json:"distance"`
	} `json:"attributes"`
}

type Storepageresponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			MaxDistance	string	`json:"max_distance_nearby,omitempty"`
			MeasurementUnit string `json:"measurement_unit"`
		} `json:"attributes"`
		Relationships struct {
			Nearbystores struct {
				Data []ItemData `json:"data"`
			} `json:"nearby_stores"`
			Storebyarea struct {
				Data []ItemData `json:"data"`
			} `json:"storeby_area"`
		} `json:"relationships,omitempty"`
	} `json:"data"`
	Included []DataIncludedStorePage `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type DataIncludedStorePage struct {
	Type          string                `json:"type"`
	ID            string                `json:"id"`
	Attributes    IncludedAttributes    `json:"attributes"`
	Relationships *StoreRelationships 	`json:"relationships,omitempty"`
	Links         *Links                `json:"links,omitempty"`
}

type StoreRelationships struct {
	StoresData       *DataRelationships `json:"stores,omitempty"`
}


type Vendor struct {
	Type       string `json:"vendor"`
	ID         string `json:"id"`
	Attributes struct {
		Name      			string `json:"store_name"`
		DisplayName 		string `json:"display_name"`
		DataStatus   		string `json:"fg_data_status"`
	} `json:"attributes"`
}