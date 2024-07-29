package model

type AddCouponRequest struct {
	Data struct {
		Attributes struct {
			CouponCode string `json:"coupon_code"`
			PaymentMethodID string `json:"payment_method_id"`
			DeliveryServiceId string `json:"delivery_service_id"`
			DailySlotId string `json:"daily_slot_id"`
			PackageId string `json:"package_id"`
		} `json:"attributes"`
	} `json:"data"`
}

type AddCouponResponse struct {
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
			Banks struct {
				Data []ItemData `json:"data"`
			} `json:"banks,omitempty"`
			Cart struct {
				Data []ItemData `json:"data"`
			} `json:"cart,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []interface{} `json:"included,omitempty"`
}

type DiscountResponse struct {
	CouponCode       string `json:"coupon_code"`
	CouponDiscount   string `json:"coupon_discount"`
	BinPromo         string `json:"bin_promo,omitempty"`
	BinPromoDiscount string `json:"bin_promo_discount,omitempty"`
	TotalDiscount    string `json:"total_discount"`
}

type DiscountDetail struct {
	DiscountID      string `json:"discount_id"`
	DiscountName    string `json:"discount_name"`
	DiscountNominal string `json:"discount_nominal"`
	Image string `json:"image"`
}

type VouchersResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title        string                  `json:"title"`
			StoreId      string                  `json:"store_id"`
			Cart         *ActiveStoreCartSummary `json:"cart"`
			Message        string                `json:"message"`
		} `json:"attributes"`
		Relationships struct {
			Coupons struct {
				Data []ItemData `json:"data"`
			} `json:"coupons,omitempty"`
			FreeShippings struct {
				Data []ItemData `json:"data"`
			} `json:"free_shippings,omitempty"`
			CashBacks struct {
				Data []ItemData `json:"data"`
			} `json:"cashbacks,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []VouchersIncluded `json:"included,omitempty"`
} 
type VouchersIncluded struct {
	Type       string 				`json:"type"`
	ID         string 				`json:"id"`
	Attributes VoucherAttributes 	`json:"attributes"`
}

type VoucherAttributes struct {
	Title       string          `json:"title"`
	Description string          `json:"description"`
	Name        string          `json:"name"`
	Provider    string          `json:"provider,omitempty"`
	Term        string          `json:"term,omitempty"`
	Amount      string          `json:"amount,omitempty"`
	Image       string          `json:"image,omitempty"`
	Code        string          `json:"code,omitempty"`
	Tag         string          `json:"tag,omitempty"`
}