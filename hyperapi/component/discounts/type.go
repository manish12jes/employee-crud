package discounts

import (
	"net/http"
	"net/http/httptest"
)

type Client struct {
	BaseURL string
	APIKey  string
	Bearer  string

	httpHandler func(http.ResponseWriter, *http.Request)
	wRes        *httptest.ResponseRecorder
}

type Params map[string]string

type Request struct {
	CustomerID int64
	Phone      string
}

type Response struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

type AuthRequest struct {
	Data struct {
		Attributes struct {
			Username string `json:"username"`
			Password string `json:"password"`
		} `json:"attributes"`
	} `json:"data"`
}

type AuthResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Token     string `json:"token"`
			ExpiredAt string `json:"expired_at"`
		} `json:"attributes"`
	} `json:"data"`
	Links struct {
		Self string `json:"self,omitempty"`
	} `json:"link,omitempty"`
}

type CartRequest struct {
	Data struct {
		Attributes struct {
			Source                  string     `json:"source"`
			IsOrderCreated          string     `json:"is_order_created,omitempty"`
			PaymentMethodID         string     `json:"payment_method_id,omitempty"`
			ShippingmethodID        string     `json:"shipping_method_id,omitempty"`
			CardNumber              string     `json:"card_number,omitempty"`
			Store                   []Store    `json:"store"`
			Customer                Customer   `json:"customer"`
			Addresses               Address    `json:"addresses"`
			Coupon                  string     `json:"coupon"`
			CheckNonVoucherDiscount string     `json:"check_non_voucher_discount,omitempty"`
			Discount                []Discount `json:"discount,omitempty"`
			DeliveryType     		string       `json:"delivery_type,omitempty"`
			DeliveryService     	string       `json:"delivery_service,omitempty"`
		} `json:"attributes"`
	} `json:"data"`
}

type Store struct {
	ID                     string       `json:"id"`
	Name                   string       `json:"name"`
	Location               string       `json:"location"`
	Products               []Product    `json:"products"`
	CalculatedShippingCost ShippingCost `json:"calculated_shipping_cost"`
}

type Product struct {
	ID               string     `json:"id"`
	Qty              string     `json:"qty"`
	Title     		string      `json:"title"`
	ProductSKU       string     `json:"product_sku"`
	VariantSKU       string     `json:"variant_sku"`
	StoreSKU         string     `json:"store_sku"`
	Price            string     `json:"price"`
	NormalPrice      string     `json:"normal_price"`
	EffectivePrice   string     `json:"effective_price"`
	PackageWeight    string     `json:"package_weight"`
	PackageDimension string     `json:"package_dimension"`
	UPC              string     `json:"upc"`
	Categories       []string   `json:"categories"`
	DealIDs          []string   `json:"deal_ids"`
	BrandID          string     `json:"brand_id"`
	BrandName        string     `json:"brand_name"`
	StoreID          string     `json:"store_id"`
	FlashApplied     bool       `json:"flash_applied"`
	Discount         []Discount `json:"discount,omitempty"`
}

type Discount struct {
	DiscountID             string `json:"discount_id"`
	DiscountName           string `json:"discount_name"`
	Qty                    string `json:"qty,omitempty"`
	PriceDiscount          string `json:"price_discount,omitempty"`
	TotalDiscount          string `json:"total_discount,omitempty"`
	ShippingDiscountAmount string `json:"shipping_discount_amount,omitempty"`
	Image                  string `json:"image,omitempty"`
}

type Address struct {
	ID         string `json:"id"`
	CountryID  string `json:"country_id"`
	ProvinceID string `json:"province_id"`
	CityID     string `json:"city_id"`
	DistrictID string `json:"district_id"`
	ZipCode    string `json:"zip_code"`
}

type Customer struct {
	ID    string `json:"id"`
	Email string `json:"email"`
}

type ShippingCost struct {
	ShippingCost string `json:"shipping_cost"`
	DiscSC       string `json:"discount_shipping_cost,omitempty"`
}

type ErrorMessage struct {
	Type    string `json:"type"`
	ID      string `json:"id"`
	Message string `json:"message"`
}

type ItemData struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

type DataIncluded struct {
	Type          string             `json:"type"` // type: customer, stores, shipping_address, billing_address, o2o_address, product
	ID            string             `json:"id"`
	Attributes    AttributesIncluded `json:"attributes"`
	Relationships *[]ItemData        `json:"relationships,omitempty"`
}

type AttributesIncluded struct {
	Email                  string        `json:"email,omitempty"`                    // for customer
	Name                   string        `json:"name,omitempty"`                     // for stores
	Location               string        `json:"location,omitempty"`                 // for stores
	ShippingCost           string        `json:"shipping_cost,omitempty"`            // for stores
	DiscShippCost          string        `json:"discount_shipping_cost,omitempty"`   // for stores
	StoreLevelDiscounts    *[]Discount   `json:"store_level_discounts,omitempty"`    // for stores
	CalculatedShippingCost *ShippingCost `json:"calculated_shipping_cost,omitempty"` // for stores
	CountryID              string        `json:"country_id,omitempty"`               // for address
	ProvinceID             string        `json:"province_id,omitempty"`              // for address
	CityID                 string        `json:"city_id,omitempty"`                  // for address
	DistrictID             string        `json:"district_id,omitempty"`              // for address
	ZipCode                string        `json:"zip_code,omitempty"`                 // for address
	O2OStoreID             string        `json:"o2o_store_id,omitempty"`             // for address
	O2OStoreTypeID         string        `json:"o2o_store_type_id,omitempty"`        // for address
	Qty                    string        `json:"qty,omitempty"`                      // for product
	ProductSKU             string        `json:"product_sku,omitempty"`              // for product
	VariantSKU             string        `json:"variant_sku,omitempty"`              // for product
	StoreSKU               string        `json:"store_sku,omitempty"`                // for product
	NormalPrice            string        `json:"normal_price,omitempty"`             // for product
	SalePrice              string        `json:"sale_price,omitempty"`               // for product
	PackageWeight          string        `json:"package_weight,omitempty"`           // for product
	PackageDimension       string        `json:"package_dimension,omitempty"`        // for product
	UPC                    string        `json:"upc,omitempty"`                      // for product
	Categories             []string      `json:"categories,omitempty"`               // for product
	BrandID                string        `json:"brand_id,omitempty"`                 // for product
	BrandName              string        `json:"brand_name,omitempty"`               // for product
	ProRateDiscounts       []Discount    `json:"pro_rate_discounts,omitempty"`       // for product
	DiscountName           string        `json:"discount_name,omitempty"`            // for discount
	TotalDiscount          string        `json:"total_discount,omitempty"`           // for discount
	PriceDiscount          string        `json:"price_discount,omitempty"`           // for discount
	ShippingCostDiscount   string        `json:"shipping_cost_discount,omitempty"`   // for discount
	Image          		   string        `json:"image,omitempty"`           // for discount              // for product
}

type CartResponse struct {
	Errors struct {
		ID     string `json:"id"`
		Detail string `json:"detail"`
		Title  string `json:"title"`
		Status string `json:"status"`
	} `json:"errors,omitempty"`
	Data struct {
		Type       string        `json:"type"`
		ID         string        `json:"id"`
		Errors     *ErrorMessage `json:"errors,omitempty"`
		Attributes struct {
			Title                 string `json:"title,omitempty"`
			Source                string `json:"source,omitempty"`
			Coupon                string `json:"coupon,omitempty"`
			PaymentMethod         string `json:"payment_method,omitempty"`
			Total                 string `json:"total"`
			TotalOrder            string `json:"total_order"`
			TotalDiscountOrder    string `json:"discount_order,omitempty"`
			TotalDiscountShipping string `json:"discount_shipping,omitempty"`
			DiscountApplied       string `json:"discount_applied,omitempty"`
			Error                 string `json:"error"`
			ErrorMessage          string `json:"error_message,omitempty"`
			IsOrderCreated        string `json:"is_order_created,omitempty"`
			PromotionQualifier    []PromotionQualifier `json:"promotion_qualifier,omitempty"`
		} `json:"attributes"`
		Relationships struct {
			Customer struct {
				Data []ItemData `json:"data"`
			} `json:"customer,omitempty"`
			Addresses struct {
				Data []ItemData `json:"data"`
			} `json:"addresses,omitempty"`
			Stores struct {
				Data []ItemData `json:"data"`
			} `json:"stores,omitempty"`
			Products struct {
				Data []ItemData `json:"data"`
			} `json:"products,omitempty"`
			Discounts struct {
				Data []ItemData `json:"data"`
			} `json:"discounts"`
		} `json:"relationships,omitempty"`
	} `json:"data"`
	Included []DataIncluded `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

// Cancel data structure
type Cancel struct {
	Source         string   `json:"source"`
	Customer       Customer `json:"customer"`
	Coupon         string   `json:"coupon,omitempty"`
	DiscountRuleID []string `json:"discount_rule_ids"`
}

// CancelRequest data structure for canceling discount rule
type CancelRequest struct {
	Data struct {
		Attributes struct {
			Cancel
		} `json:"attributes"`
	} `json:"data"`
}

// CancelResponse data structure for canceling discount rule
type CancelResponse struct {
	Data struct {
		Type       string        `json:"type"`
		ID         string        `json:"id"`
		Errors     *ErrorMessage `json:"errors,omitempty"`
		Attributes struct {
			Title  string `json:"title"`
			Status string `json:"status"`
		} `json:"attributes"`
	} `json:"data"`
}

type PromotionQualifier struct {
	Items   string `json:"items"`
	Message string `json:"message"`
}