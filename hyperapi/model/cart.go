package model

import (
	"time"

	"gopkg.in/mgo.v2/bson"
)

type AddProductToCartRequest struct {
	Data struct {
		Attributes struct {
			Quantity  string `json:"quantity"`
			ProductId string `json:"product_id"`
			Cellphone string `json:"cellphone"`
			DeliveryServiceId string `json:"delivery_service_id"`
			DailySlotId string `json:"daily_slot_id"`
		} `json:"attributes"`
	} `json:"data"`
}

type AddShoppingListToCartRequest struct {
	Data struct {
		Attributes struct {
			Quantity       string `json:"quantity"`
			ShoppingListId string `json:"shoppinglist_id"`
		} `json:"attributes"`
	} `json:"data"`
}

type Cart struct {
	Id                  bson.ObjectId                     `bson:"_id,omitempty"`
	CustomerId          string                            `bson:"customer_id"`
	Uniqueid            string                            `bson:"uniqueid"`
	StoreId             int                               `bson:"store_id"`
	StoreType           string                            `bson:"store_type",omitempty`
	Distance            int                               `bson:"distance",omitempty`
	Products            map[string]map[string]interface{} `json:"cart_products" bson:"items"`
	Source              string                            `bson:"source",omitempty`
	PaymentMethodId     string                            `bson:"payment_method_id",omitempty`
	CardNumber          string                            `bson:"card_number",omitempty`
	RuleIdBin           string                            `bson:"rule_id_bin",omitempty`
	CustomerEmail       string                            `bson:"customer_email"`
	Discounts           []interface{}                     `bson:"discounts,omitempty"`
	DiscountRuleApplied string                            `bson:"discount_rule_applied,omitempty"`
	//FreeItems           map[string]interface{}            `bson:"free_items"`
	Coupon             string    `bson:"coupon"`
	ModifiedTime       time.Time `bson:"modified_time"`
	CreatedTime        time.Time `bson:"created_time"`
	TotalSpendCategory float64   `bson:"total_spend,omitempty"`

	TypeDigital        string `bson:"type_digital,omitempty"`
	Nohp               string `bson:"nohp,omitempty"`
	CreateRequestOrder bool   `bson:"create_request_order,omitempty"`
	DeliveryType 	   string `bson:"delivery_type,omitempty"`
	DeliveryServiceId string `bson:"delivery_service_id,omitempty"`
	DailySlotId 	   string `bson:"daily_slot_id,omitempty"`
	PackageId 	   	   string `bson:"package_id,omitempty"`
	PromotionQualifier    []string `bson:"promotion_qualifier,omitempty"`
}

type Order struct {
	Cart          `bson:",inline"`
	SoNumber      string    `bson:"so_number"`
	Time          time.Time `bson:"time"`
	PaymentResult bool      `bson:"-"`
	PickUp        bool      `bson:"pickup"`
}

type ProductOnCartResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"` // store_id
		Attributes struct {
			Title        string                  `json:"title"`
			StoreId      string                  `json:"store_id"`
			Cart         *ActiveStoreCartSummary `json:"cart"`
			FreeShipping *FreeShipping           `json:"free_shipping"`
			Discount     *DiscountResponse       `json:"discount"`
			NewDiscount  []DiscountDetail        `json:"discounts"`
		} `json:"attributes"`
		Relationships struct {
			Products struct {
				Data []ItemData `json:"data"`
			} `json:"products,omitempty"`
			Cart struct {
				Data []ItemData `json:"data"`
			} `json:"cart,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []interface{} `json:"included"`
}

type CartIncluded struct {
	Type       string `json:"type"`
	Id         string `json:"id"`
	Attributes struct {
		Title    string `json:"title"`
		Status   string `json:"status"`
		Message  string `json:"message"`
		Quantity string `json:"quantity"`
		MaxQuantity string `json:"max_quantity"`
		DiscountApplied	  []string `json:"discount_applied,omitempty"`
	} `json:"attributes"`
}

type GetActiveStoreResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title string `json:"title"`
		} `json:"attributes"`
		Relationships struct {
			Stores struct {
				Data []ItemData `json:"data"`
			} `json:"stores,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []DataIncludedGetActiveStoreResponse `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type DataIncludedGetActiveStoreResponse struct {
	Type       string                                      `json:"type"`
	ID         string                                      `json:"id"`
	Attributes DataIncludedGetActiveStoreResponseAttribute `json:"attributes"`
}

type DataIncludedGetActiveStoreResponseAttribute struct {
	Image     string `json:"image,omitempty"`
	StoreName string `json:"store_name,omitempty"`
	StoreType string `json:"store_type,omitempty"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
	Items     string `json:"items"`
}

type ActiveStoreCartRows struct {
	ID        string `json:"id"`
	StoreName string `json:"store_name"`
	StoreType string `json:"store_type,omitempty"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
	Image     string `json:"image"`
	Items     string `json:"items`
}

type CartAttributes struct {
	Quantity string `json:"quantity"`
	Title    string `json:"title"`
	StoreID  string `json:"store_id"`
	Pricing  struct {
		Currency string `json:"currency"`
		SubTotal string `json:"sub_total"`
	} `json:"total_pricing"`
	FreeShipping *FreeShipping     `json:"free_shipping"`
	Discount     *DiscountResponse `json:"discount"`
	NewDiscount  []DiscountDetail  `json:"discounts"`
    ConvenienceFee int64           `json:"convenience_fee,omitempty"`
    DeliveryFee    string          `json:"delivery_fee,omitempty"`
	ServiceFee     string          `json:"service_fee,omitempty"`
    Message        string          `json:"message"`    
	PromotionQualifier    []string `json:"promotion_qualifier,omitempty"`
}

type CartProductData struct {
	Data []ItemData `json:"data"`
}

type CartProduct struct {
	Products *CartProductData `json:"cart_products,omitempty" bson:"items"`
}

type IncludedAttributeCart struct {
	Title        string   `json:"title"`
	Code         string   `json:"code,omitempty"`
	Variant      string   `json:"variant_name,omitempty"`
	Thumbnail    string   `json:"thumbnail_url,omitempty"`
	Pricing      *Pricing `json:"pricing,omitempty"`
	Flash		 *FlashProduct   `json:"flash"`
	Quantity     string   `json:"quantity,omitempty"`
	BrandName    string   `json:"brand,omitempty"`
	CategoryName string   `json:"category_name,omitempty"`
	MaxQuantity  string   `json:"max_quantity"`
	DiscountApplied	  []DiscountDetail `json:"discounts,omitempty"`
}

type DataIncludedCart struct {
	Type          string                `json:"type"`
	ID            string                `json:"id"`
	Attributes    IncludedAttributeCart `json:"attributes"`
	Links         *Links                `json:"links,omitempty"`
	Relationships *CartProduct          `json:"relationships,omitempty"`
}

type DetailCartResponse struct {
	Data     DetailCartResponseData `json:"data"`
	Included []DataIncludedCart     `json:"included"`
}

type DetailCartResponseData struct {
	Type          string         `json:"type"`
	ID            string         `json:"id"`
	Attributes    CartAttributes `json:"attributes"`
	Relationships struct {
		ParentCategory struct {
			Data []ItemData `json:"data"`
		} `json:"parent_categories"`
	} `json:"relationships"`
}

type ActiveStoreCartSummary struct {
	Currency           string `json:"currency"`
	ProductInCart      string `json:"product_in_cart,omitempty"`
	TotalProductInCart string `json:"total_product_in_cart"`
	TotalPriceInCart   string `json:"total_price_in_cart"`
	ConvenienceFee     string `json:"convenience_fee,omitempty"`
	DeliveryFee 	   string  `json:"delivery_fee,omitempty"`
	ServiceFee 	   	   string  `json:"service_fee,omitempty"`
	PackageFee 	   	   string  `json:"package_fee,omitempty"`
}

type AddOrderDetailToCartRequest struct {
	Data struct {
		Attributes struct {
			Quantity string `json:"quantity"`
			SoNumber string `json:"so_number"`
		} `json:"attributes"`
	} `json:"data"`
}

type CartCheckoutUpdateRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			PackageId      		string `json:"package_id"`
			DailySlotId 		string `json:"daily_slot_id"`
			DeliveryServiceId 	string `json:"delivery_service_id"`
		} `json:"attributes"`
	} `json:"data"`
}

type CartCheckoutUpdateResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title        string                  `json:"title"`
			StoreId      string                  `json:"store_id"`
			Cart         *ActiveStoreCartSummary `json:"cart"`
			FreeShipping *FreeShipping           `json:"free_shipping"`
			Discount     *DiscountResponse       `json:"discount"`
			NewDiscount  []DiscountDetail        `json:"discounts"`
			Message        string                `json:"message"`
		} `json:"attributes"`
		Relationships struct {
			Products struct {
				Data []ItemData `json:"data"`
			} `json:"products,omitempty"`
			Cart struct {
				Data []ItemData `json:"data"`
			} `json:"cart,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []interface{} `json:"included"`
}