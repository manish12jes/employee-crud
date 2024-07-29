package model

const (
	PAYMENT_BY_VERITRANS_CC         = 2
	PAYMENT_BY_COD                  = 5
	PAYMENT_BY_BANKTRANSFER_BCA     = 8
	PAYMENT_BY_MANDIRI_BILLPAYMENT  = 9
	PAYMENT_BY_BANKTRANSFER_PERMATA = 10
	PAYMENT_BY_GRATIS               = 15
	PAYMENT_BY_VT_INSTALLMENT       = 6
	PAYMENT_BY_OVO                  = 18
	PAYMENT_BY_DOKU_CC              = 21
	PAYMENT_BY_NOBU_QR              = 22
	PAYMENT_BY_MIDTRANS             = 23
	PAYMENT_BY_SHOPEEPAY            = 24
	PAYMENT_BY_OVO_WALLET           = 25
	PAYMENT_BY_BCA                  = 26

	PAYMENT_STATUS_WAITING_PAYMENT      = 1
	PAYMENT_STATUS_WAITING_VERIFICATION = 2
	PAYMENT_STATUS_PENDING              = 3
	PAYMENT_STATUS_FAILURE              = 4
	PAYMENT_STATUS_SUCCESS              = 5
	PAYMENT_STATUS_CANCELED             = 6
	PAYMENT_STATUS_PARTIAL_PAYMENT      = 8

	PAYMENT_BY_VERITRANS_PROVIDER = 2

	ORDER_STATUS_CHECKOUT_COMPLETE          = 1
	ORDER_STATUS_PENDING_SHIPMENT           = 2
	ORDER_STATUS_PENDING_PAYMENT_COMPLETION = 3
	ORDER_STATUS_SHIPPED                    = 4
	ORDER_STATUS_READY_TO_PICKUP            = 5
	ORDER_STATUS_DELIVERED                  = 6
	ORDER_STATUS_COMPLETED                  = 7
	ORDER_STATUS_RETURN_REFUND              = 9
	ORDER_STATUS_CANCELED                   = 10
	ORDER_STATUS_CANCELED_BY_SELLER         = 11
	ORDER_STATUS_COLLECTION                 = 12
	ORDER_STATUS_REJECTED_BY_CUSTOMER       = 13
	ORDER_STATUS_FAILED_TO_DELIVER          = 14

	//this part only used in get order history to define color: pending is yellow, success is blue, the rest is gray
	STATUS_CODE_PENDING_PAYMENT  = "pending"
	STATUS_CODE_PENDING_SHIPMENT = "success"
	STATUS_CODE_READY_TO_PICKUP  = "pickup"
	STATUS_CODE_SHIPPED          = "shipped"
	STATUS_CODE_DELIVERED        = "delivered"
	STATUS_CODE_CANCELED         = "canceled"

	GLOSSARY_PENDING_PAYMENT   = "label_order_stat_pending"           // pending
	GLOSSARY_PENDING_SHIPMENT  = "label_order_stat_success"           // success
	GLOSSARY_SHIPPED           = "label_order_stat_shipped"           // shipped
	GLOSSARY_DELIVERED         = "label_order_stat_delivered"         // delivered
	GLOSSARY_CANCELED          = "label_order_stat_canceled"          // canceled
	GLOSSARY_PICKUP            = "label_order_stat_pickup"            // ready to pickup
	GLOSSARY_TRANSFER_DECLINED = "label_order_stat_transfer_declined" //transfer declined
	GLOSSARY_CC_DECLINED       = "label_order_stat_cc_declined"       //cc declined

	VA_COMPANY_CODE = "70012" //va company code
)

var BniInstallmentRules map[string]int = map[string]int{
	"minimal": 990000,
	"3":       990000,
	"6":       1500000,
	"12":      2000000,
}

var AllowedPaymentMethods []int = []int{PAYMENT_BY_DOKU_CC} /*,
PAYMENT_BY_BANKTRANSFER_BCA,
PAYMENT_BY_COD,
PAYMENT_BY_MANDIRI_BILLPAYMENT,
PAYMENT_BY_BANKTRANSFER_PERMATA,
PAYMENT_BY_GRATIS,
PAYMENT_BY_VT_INSTALLMENT}*/

var AllowedPaymentMethodsNonInstallment []int = []int{PAYMENT_BY_DOKU_CC,
	/*PAYMENT_BY_BANKTRANSFER_BCA,
	PAYMENT_BY_COD,
	PAYMENT_BY_MANDIRI_BILLPAYMENT,
	PAYMENT_BY_BANKTRANSFER_PERMATA,
	PAYMENT_BY_GRATIS,*/
	PAYMENT_BY_OVO}

var AllowedPaymentMethodsMap map[int]int = map[int]int{
	PAYMENT_BY_DOKU_CC:              PAYMENT_BY_DOKU_CC,
	PAYMENT_BY_COD:                  PAYMENT_BY_COD,
	PAYMENT_BY_BANKTRANSFER_BCA:     PAYMENT_BY_BANKTRANSFER_BCA,
	PAYMENT_BY_MANDIRI_BILLPAYMENT:  PAYMENT_BY_MANDIRI_BILLPAYMENT,
	PAYMENT_BY_BANKTRANSFER_PERMATA: PAYMENT_BY_BANKTRANSFER_PERMATA,
	PAYMENT_BY_GRATIS:               PAYMENT_BY_GRATIS,
	PAYMENT_BY_VT_INSTALLMENT:       PAYMENT_BY_VT_INSTALLMENT,
	PAYMENT_BY_OVO:                  PAYMENT_BY_OVO,
	PAYMENT_BY_NOBU_QR:              PAYMENT_BY_NOBU_QR,
	PAYMENT_BY_MIDTRANS:             PAYMENT_BY_MIDTRANS,
	PAYMENT_BY_SHOPEEPAY:            PAYMENT_BY_SHOPEEPAY,
	PAYMENT_BY_OVO_WALLET:           PAYMENT_BY_OVO_WALLET,
	PAYMENT_BY_BCA:           		 PAYMENT_BY_BCA,
}

var AllowedDigitalPaymentMethods []int = []int{
	PAYMENT_BY_DOKU_CC,
	/*PAYMENT_BY_BANKTRANSFER_BCA,
	PAYMENT_BY_MANDIRI_BILLPAYMENT,
	PAYMENT_BY_BANKTRANSFER_PERMATA,*/
}

var InstallmentVeritrans []string = []string{
	"Mandiri",
	"BNI",
}

type PaymentSetting struct {
	ClientKey string `json:"client_key,omitempty"`
	ApiURL    string `json:"api_url,omitempty"`
	Enabled   string `json:"enabled,omitempty"`
}

type ListPaymentIncluded struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		Title       string          `json:"title,omitempty"`
		Description string          `json:"description,omitempty"`
		Method 		string 			`json:"method,omitempty"`
		Name        string          `json:"name,omitempty"`
		Provider    string          `json:"provider,omitempty"`
		Term        string          `json:"term,omitempty"`
		Amount      string          `json:"amount,omitempty"`
		AccountInfo        []AccountInfo           `json:"account_info,omitempty"`
		Image       string          `json:"image,omitempty"`
		SiteID      string          `json:"siteid,omitempty"`
		Settings    *PaymentSetting `json:"settings,omitempty"`
	} `json:"attributes"`
	Relationships struct {
		Banks struct {
			Data []ItemData `json:"data,omitempty"`
		} `json:"banks,omitempty"`
		Installment struct {
			Data []ItemData `json:"data,omitempty"`
		} `json:"installment,omitempty"`
		PaymentMethods struct {
			Data []ItemData `json:"data,omitempty"`
		} `json:"payment_methods,omitempty"`
	} `json:"relationships,omitempty"`
}

type ListPaymentResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"` // store_id
		Attributes struct {
			Title string `json:"title"`
			Message     string `json:"message"`
		} `json:"attributes"`
		Relationships struct {
			Payment struct {
				Data []ItemData `json:"data"`
			} `json:"payment_methods"`
		} `json:"relationships"`
	} `json:"data"`
	Included []ListPaymentIncluded `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type GetReviewResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"` // store_id
		Attributes struct {
			Title       string `json:"title"`
			OvoID       string `json:"ovo_id"`
			OvoVerified string `json:"ovo_verified"`
			StoreName   string `json:"store_name"`
			StoreType   string `json:"store_type"`
			Latitude    string `json:"latitude"`
			Longitude   string `json:"longitude"`
			Message     string `json:"message"`
		} `json:"attributes"`
		Relationships struct {
			PickUpAddress struct {
				Data ItemData `json:"data"`
			} `json:"pickup_address"`
			DeliveryAddress struct {
				Data ItemData `json:"data"`
			} `json:"delivery_address"`
			DeliveryTimes struct {
				Data []ItemData `json:"data"`
			} `json:"delivery_times"`
			PickUpTimes struct {
				Data []ItemData `json:"data"`
			} `json:"pickup_times"`
			DeliveryServices struct {
				Data []ItemData `json:"data"`
			} `json:"delivery_services"`
			Packages struct {
				Data []ItemData `json:"data"`
			} `json:"packages"`
			Cart struct {
				Data []ItemData `json:"data"`
			} `json:"cart"`
			Replacement struct {
				Data []ItemData `json:"data"`
			} `json:"replacement"`
			PaymentMethod struct {
				Data ItemData `json:"data"`
			} `json:"payment_methods"`
			RecommendedProducts struct {
				Data []ItemData `json:"data"`
			} `json:"recommended_products"`
		} `json:"relationships"`
	} `json:"data"`
	Included []interface{} `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type GetDigitalCheckoutResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"` // store_id
		Attributes struct {
			Title       string `json:"title"`
			OvoID       string `json:"ovo_id"`
			OvoVerified string `json:"ovo_verified"`
			Message     string `json:"message"`
		} `json:"attributes"`
		Relationships struct {
			Cart struct {
				Data []ItemData `json:"data"`
			} `json:"cart"`
		} `json:"relationships"`
	} `json:"data"`
	Included []interface{} `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type GetReviewResponseIncludedDeliveryTime struct {
	Type       string                                          `json:"type"`
	ID         string                                          `json:"id"`
	Attributes GetReviewResponseIncludedDeliveryTimeAttributes `json:"attributes"`
}
type GetReviewResponseIncludedDeliveryTimeAttributes struct {
	DeliveryId string `json:"delivery_id,omitempty"`
	SlotId 	   string `json:"slot_id,omitempty"`
	Date       string `json:"date,omitempty"`
	StartTime  string `json:"start_time,omitempty"`
	EndTime    string `json:"end_time,omitempty"`
	Currency   string `json:"currency,omitempty"`
	Price      string `json:"price,omitempty"`
	Enable     string `json:"enable,omitempty"`
	HasSlots   string `json:"has_slots,omitempty"`
	DispayMsg  string `json:"dispay_text"`
	Title 	   string `json:"title,omitempty"`
	Image 	   string `json:"image"`
	IsDefault  string `json:"default,omitempty"`
	Label  	   string `json:"label,omitempty"`
}

//GetReviewResponseIncludedCollectTime: Get Review Reponses Included CollectTime
type GetReviewResponseIncludedCollectTime struct {
	Type       string                                         `json:"type"`
	ID         string                                         `json:"id"`
	Attributes GetReviewResponseIncludedCollectTimeAttributes `json:"attributes"`
}

//GetReviewResponseIncludedCollectTimeAttributes:
// 			Get Responses IncludeCollectTimeAttribute
//
type GetReviewResponseIncludedCollectTimeAttributes struct {
	CollectID  string `json:"collect_id,omitempty"`
	DeliveryID string `json:"delivery_id,omitempty"`
	Date       string `json:"date"`
	StartTime  string `json:"start_time"`
	EndTime    string `json:"end_time"`
	Currency   string `json:"currency"`
	Price      string `json:"price"`
	Enable     string `json:"enable"`
}

type GetReviewResponseIncludedParentCategory struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		Title string `json:"title"`
		Code  string `json:"code"`
	} `json:"attributes"`
	Relationships struct {
		Products struct {
			Data []ItemData `json:"data"`
		} `json:"cart_products,omitempty",bson:"products"`
	} `json:"relationships"`
}

type GetReviewResponseIncludedProduct struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		Title         string `json:"title"`
		VariantName   string `json:"variant_name"`
		ThumbnailUrl  string `json:"thumbnail_url"`
		Pricing       `json:"pricing"`
		Quantity      string `json:"quantity"`
		Flash		  *FlashProduct   `json:"flash"`
		BrandName     string `json:"brand"`
		CategoryName  string `json:"category_name"`
		StoreName     string `json:"store_name,omitempty"`
		DigitalType   string `json:"digital_type,omitempty"`
		DigitalNumber string `json:"digital_number,omitempty"`
		DigitalValue  string `json:"digital_value,omitempty"`
		MaxQuantity   string `json:"max_quantity,omitempty"`
		DiscountApplied	  []DiscountDetail `json:"discounts,omitempty"`
	} `json:"attributes"`
	Relationships struct {
		ReviewList ReviewListData `json:"review_list, omitempty"`
	} `json:"relationships, omitempty"`
	Links `json:"links"`
}

type ReviewListData struct {
	Data []ItemData `json:"data,omitempty"`
}

type GetReviewListIncludedResponse struct {
	Type       string              `json:"type"`
	ID         string              `json:"id"`
	Attributes ReviewListAttribute `json:"attributes"`
}

type ReviewListAttribute struct {
	Title string `json:"title"`
	Value string `json:"value"`
	Type  string `json:"value_type"`
}

type GetReviewResponseIncludedReplacementType struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		Title       string `json:"title"`
		Description string `json:"description"`
	} `json:"attributes"`
}

type GetDeliveryTime struct {
	Id, StartTime, EndTime string
}

type GetDeliveryTimeSlot struct {
	Id, At_day uint64
}

//GetCollectTime struct
type GetCollectTime struct {
	ID, StartTime, EndTime string
}

//GetCollectTimeSlot struct
type GetCollectTimeSlot struct {
	ID, AtDay uint64
}

type NobuSDKRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryMethod string `json:"delivery_method"`
			DeliveryServiceId 	string `json:"delivery_service_id"`
			DailySlotId 		string `json:"daily_slot_id"`
			Payment        struct {
				PaymentMethodId string `json:"payment_method_id"`
				DeliveryServiceId 	string `json:"delivery_service_id"`
				DailySlotId 		string `json:"daily_slot_id"`
			} `json:"payment"`
		} `json:"attributes"`
	} `json:"data"`
	Host       string
	Tls        string
	GlossaryId string
}

type NobuSDKResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			QRISData       string `json:"qris_data"`
			MercName       string `json:"merc_name"`
			StoreId        string `json:"nobu_store_id"`
			PosId          string `json:"pos_id"`
			SoNumber       string `json:"so_number"`
			ExpirationTime string `json:"expiry_time"`
			Amount         string `json:"gross_amount"`
			Message        string `json:"message"`
		} `json:"attributes"`
	} `json:"data"`
}

type DokuSDKRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryMethod 		string `json:"delivery_method"`
			DeliveryServiceId 	string `json:"delivery_service_id"`
			DailySlotId 		string `json:"daily_slot_id"`
			Payment        struct {
				PaymentMethodId string `json:"payment_method_id"`
				DeliveryServiceId 	string `json:"delivery_service_id"`
				DailySlotId 		string `json:"daily_slot_id"`
			} `json:"payment"`
		} `json:"attributes"`
	} `json:"data"`
	Host       string
	Tls        string
	GlossaryId string
}

type DokuSDKResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Amount      string `json:"gross_amount"`
			Basket      string `json:"basket"`
			DokuHash    string `json:"doku_hash"`
			SoNumber    string `json:"so_number"`
			MercChain   string `json:"merc_chain"`
			MercCode    string `json:"merc_code"`
			SessionId   string `json:"session_id"`
			PubKey      string `json:"public_key"`
			TokenPayment     string `json:"res_token_payment,omitempty"`
			Message     string `json:"message"`
		} `json:"attributes"`
		Relationships struct{
			CreditCarts struct {
				Data []ItemData `json:"data"`
			} `json:"credit_cards,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data"`
	Included []DataIncludedDoku `json:"included,omitempty"`
}

type CreateFinalOrderRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			AddressId      string `json:"address_id"`
			OrderNotes     string `json:"order_notes"`
			DeliveryId     string `json:"delivery_id"`
			ReturningType  string `json:"returning_type"`
			DeliveryMethod string `json:"delivery_method"`
			Phone          string `json:"phone"`
			OvoID          string `json:"ovo_id"`    //Ovo ID to be linked in background process
			SoNumber       string `json:"so_number"` //Expected only in case of a order created with Doku and NobuQR
			DeliveryServiceId 	string `json:"delivery_service_id"`
			DailySlotId 		string `json:"daily_slot_id"`
			DeliveryDate 		string `json:"delivery_date"`
			Payment        struct {
				PaymentMethodId string `json:"payment_method_id"`
			} `json:"payment"`
		} `json:"attributes"`
	} `json:"data"`
	Host       string
	Tls        string
	GlossaryId string
}

type CreateRequestOrderResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Status   string `json:"status"`
			Title    string `json:"title"`
			Message  string `json:"message"`
			Url      string `json:"url,omitempty"`
			SoNumber string `json:"so_number,omitempty"`
			Pricing  `json:"pricing"`
		} `json:"attributes"`
		Relationships *CreateRequestOrderRelationshipsResponse `json:"relationships,omitempty"`
	} `json:"data"`
	Included []DataProductIncluded `json:"included,omitempty"`
}

type CreateRequestOrderRelationshipsResponse struct {
	Products struct {
		Data []ItemData `json:"data,omitempty"`
	} `json:"products,omitempty"`
}

type BlockContent struct {
	Id    string                       `json:"id"`
	Title string                       `json:"title"`
	Block map[string]map[string]string `json:"block"`
}

type BankInstallment struct {
	Bank     string            `json:"bank"`
	Provider string            `json:"provider"`
	Tenor    map[string]string `json:"tenor"`
}

type CheckResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"` // store_id
		Attributes struct {
			Title   string `json:"title"`
			Message string `json:"message"`
		} `json:"attributes"`
	} `json:"data"`
	Links struct {
		Self string `json:"self"`
	} `json:"links"`
}

type DeliveryServiceInclude struct {
	Id     string            `json:"id"`
	Type     string            `json:"type"`
	Attributes  GetReviewResponseIncludedDeliveryTimeAttributes `json:"attributes"`
	Relationships *DeliverySlotData `json:"relationships,omitempty"`
}

type DeliverySlotData struct {
	DailySlots struct {
		Data []ItemData `json:"data,omitempty"`
	} `json:"daily_slots,omitempty"`
}

type Packages struct {
	Type 		string 		`json:"type"`
	Id 			string 		`json:"id"`
	Attributes struct {
		Image 		string 		`json:"image"`
		Title 		string 		`json:"title"`
		FgActive 	string 		`json:"fg_active"`
		Price 		string 		`json:"price"`
	} `json:"attributes"`
}

type DeliveryService struct {
	Type 		string 		`json:"type"`
	Id 			string 		`json:"id"`
	Attributes struct {
		Image 			string 		`json:"image"`
		Title 			string 		`json:"title"`
		FgActive 		string 		`json:"fg_active"`
		Price 			string 		`json:"price"`
		Type 			string 		`json:"type"`
		DisplayMsg 		string 		`json:"display_message"`
		SlotSize 		string 		`json:"slot_size_hourly"`
		IsDefault 		string 		`json:"is_default"`
		ServiceType     string 		`json:"service_type"`
		Tag 			string 		`json:"tag"`
		HasSlot 		string 		`json:"has_slots"`
	} `json:"attributes"`
}

type PaymentMethod struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		ID        			string `json:"id"`
		PaymentMethod       string `json:"title"`
		Image  				string `json:"image"`
		FgStatus  			string `json:"fg_status"`
		MinAmount  			string `json:"min_amount"`
		MaxAmount  			string `json:"max_amount"`
	} `json:"attributes"`
}

type DailySlot struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		Id        			string `json:"id"`
		SlotStart       	string `json:"slot_start"`
		SlotEnd  			string `json:"slot_end"`
		FgActive  			string `json:"fg_active"`
		DeliveyServiceId  	string `json:"hyper_delivery_service_id"`
		OrderCapacity  		string `json:"order_capacity"`
		Price  				string `json:"price"`
	} `json:"attributes"`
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

type DataIncludedDoku struct {
	Type 		string 		`json:"type"`
	Id 			string 		`json:"id"`
	Attributes 	CreditCard 	`json:"attributes"`
}

type CreditCard struct {
	Id 				string 	`json:"id"`
	CardNumber 		string 	`json:"card_number"`
	Bank 			string 	`json:"bank"`
	Image 			string 	`json:"image"`
	Token 			string 	`json:"token"`
	CardType 		string 	`json:"card_type"`
	IsDefault		string 	`json:"is_default"`
}