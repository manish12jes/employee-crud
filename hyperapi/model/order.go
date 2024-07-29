package model

const (
	SO_ITEM_CANCELED                    = 1
	SO_ITEM_REPLACED                    = 2
	SO_ITEM_REPLACEMENT                 = 3
	SOH_MASTER_ORDER_STATUS_SHIPPED     = 4
	EVENT_CUSTOMER_PAYMENT_REMINDER     = `customer.payment.reminder`
	EVENT_CUSTOMER_PAYMENT_REMINDER_SMS = `customer.payment.reminder.sms`
)

type OrderHistoryAttributes struct {
	Title     string   `json:"title"`
	Status    string   `json:"status"`
	Code      string   `json:"status_code"`
	StoreName string   `json:"store_name"`
	StoreType string   `json:"store_type"`
	Date      string   `json:"order_date"`
	Delivery  Delivery `json:"delivery"`
	SO        string   `json:"so_number"`
}

type OrderExpressDeliveryInfo struct {
	DriverName        string `json:"driver_name"`
	LiveTrackingUrl   string `json:"live_tracking_url"`
	MotorLicensePlate string `json:"motor_license_plate"`
	PhoneNumber       string `json:"phone_number_driver"`
	ShippingProvider  string `json:"shipping_provider_other"`
	TrackingNumber    string `json:"tracking_number"`
}

type OrderHistoryIncluded struct {
	Type       string                 `json:"type"`
	ID         string                 `json:"id"`
	Attributes OrderHistoryAttributes `json:"attributes"`
	Links      Links                  `json:"links"`
}

type OrderHistoryResponse struct {
	Links HistoryLinks `json:"links"`
	Data  struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title string `json:"title"`
		} `json:"attributes"`
		Relationships struct {
			Orders struct {
				Data []ItemData `json:"data"`
			} `json:"orders"`
		} `json:"relationships"`
	} `json:"data"`
	Inculded []OrderHistoryIncluded `json:"included"`
}

type OrderPricingAdjustment struct {
	OutOfStockProduct *string `json:"out_of_stock_products,omitempty"`
	Replacement       *string `json:"replacement_products,omitempty"`
	HyperDiscount     *string `json:"hyper_discount,omitempty"`
}

type OrderDiscount struct {
	CouponCode     string `json:"coupon_code,omitempty"`
	CouponDiscount string `json:"coupon_discount,omitempty"`
	TotalDiscount  string `json:"total_discount,omitempty"`
}

type OrderPricing struct {
	Adjustment   OrderPricingAdjustment `json:"adjustment_cost,omitempty"`
	Discount     OrderDiscount          `json:"discount,omitempty"`
	Currency     string                 `json:"currency"`
	SubTotal     string                 `json:"sub_total"`
	ConvenienceFee  string              `json:"convenience_fee,omitempty"`
	ShippingCost string                 `json:"shipping_cost"`
	Total        string                 `json:"total"`
	ServiceFee   string              	`json:"service_fee,omitempty"`
}

type Shipping struct {
	AddressID    string `json:"id"`
	AddressLabel string `json:"address_label"`
	AddressType  string `json:"address_type"`
	Fullname     string `json:"fullname"`
	Address      string `json:"address"`
}

type Pickup struct {
	StoreID   string `json:"store_id"`
	StoreName string `json:"store_name"`
	Address   string `json:"address"`
	DeliveryService   string `json:"delivery_service,omitempty"`
	DeliveryServiceMsg   string `json:"delivery_service_message,omitempty"`
}

type Delivery struct {
	Date              string `json:"date"`
	Start             string `json:"start_time"`
	End               string `json:"end_time"`
	Currency          string `json:"currency,omitempty"`
	Price             string `json:"price,omitempty"`
	ID                string `json:"id,omitempty"`
	ShippingProvider  string `json:"shipping_provider,omitempty"`
	TrackingNumber    string `json:"tracking_number,omitempty"`
	DriverName        string `json:"driver_name,omitempty"`
	PhoneNumber       string `json:"phone_number_driver,omitempty"`
	MotorLicensePlate string `json:"motor_license_plate,omitempty"`
	LiveTrackingUrl   string `json:"live_tracking_url,omitempty"`
	DeliveryService   string `json:"delivery_service,omitempty"`
	DeliveryServiceMsg   string `json:"delivery_service_message,omitempty"`
}

type OrderDigitalDetail struct {
	Type         string `json:"type"`
	Number       string `json:"number"` // phone number, customer id, other id
	Value        string `json:"value"`
	Title        string `json:"title"`
	ThumbnailURL string `json:"thumbnail_url"`
}

type VAAttr struct {
	PaymentCode string `json:"va_payment_code"`
	CompanyCode string `json:"va_company_code"`
}

type Payment struct {
	ID           string  `json:"id"`
	Title        string  `json:"title"`
	Method       string  `json:"payment_method"`
	VAAttributes *VAAttr `json:"va_attributes,omitempty"`
	Instruction  *string `json:"payment_instruction_url,omitempty"`
	Image 		 string  `json:"image"`
}

type OrderDetailAttributesIncluded struct {
	Title          string  `json:"title"`
	VariantName    string  `json:"variant_name"`
	Thumbnail      string  `json:"thumbnail_url"`
	Pricing        Pricing `json:"pricing"`
	Qty            string  `json:"quantity"`
	StockAvailable string  `json:"stock_available"`
}

type OrderDetailIncluded struct {
	Type       string                        `json:"type"`
	ID         string                        `json:"id"`
	Attributes OrderDetailAttributesIncluded `json:"attributes"`
	Links      Links                         `json:"links"`
}

type OrderDetailResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title string `json:"title"`
			Qty   string `json:"quantity"`
			Store struct {
				ID   string `json:"id"`
				Name string `json:"store_name"`
				Type string `json:"store_type"`
			} `json:"store"`
			Pricing        OrderPricing        `json:"pricing"`
			Shipping       *Shipping           `json:"shipping"`
			Pickup         *Pickup             `json:"pickup"`
			Delivery       *Delivery           `json:"delivery"`
			Digital        *OrderDigitalDetail `json:"digital"`
			PaymentMethod  Payment             `json:"payment_method"`
			StatusSteps    []StatusSteps       `json:"status_steps"`
			OrderDate      string              `json:"order_date"`
			ExpirationDate string              `json:"expiration_date,omitempty"`
			Status         string              `json:"status"`
			StatusCode     string              `json:"status_code"`
		} `json:"attributes"`
		Relationships struct {
			Products struct {
				Data []ItemData `json:"data"`
			} `json:"products"`
			Replacement struct {
				Data []ItemData `json:"data"`
			} `json:"replacement"`
			Replaced struct {
				Data []ItemData `json:"data"`
			} `json:"replaced"`
			Canceled struct {
				Data []ItemData `json:"data"`
			} `json:"canceled"`
		} `json:"relationships"`
	} `json:"data"`
	Inculded []OrderDetailIncluded `json:"included"`
	Links    Links                 `json:"links"`
}

type StatusSteps struct {
	Id 				string 	`json:"id"`
	Status 			string 	`json:"status"`
	Info 			string 	`json:"info"`
	UpdatedAt 		string 	`json:"updated_at"`
	Stepstatus      string  `json:"step_status"`
}