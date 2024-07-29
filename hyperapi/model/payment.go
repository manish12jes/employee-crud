package model

import "github.com/mataharimall/hyperapi/component/doku"

const (
	OvoWalletStatusLinked = "LINKED"
	OvoWalletStatusActive = "ACTIVE"
	OvoWalletStatusCanRegister = "CAN_REGISTER"
	OvoWalletStatusBlock = "BLOCKED_MSISDN"
	OvoWalletDefaultChargeToken = "OVO"
)

type VtNotification struct {
	StatusCode        string `json:"status_code"`
	SignatureKey      string `json:"signature_key"`
	SoNumber          string `json:"order_id"`
	TransactionStatus string `json:"transaction_status"`
	TransactionTime   string `json:"transaction_time"`
	StatusMessage     string `json:"status_message"`
	FraudStatus       string `json:"fraud_status"`
	GrossAmount       string `json:"gross_amount"`
}

type VeritransChargeRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryServiceId string `json:"delivery_service_id"`
			DailySlotId       string `json:"daily_slot_id"`
			Payment           struct {
				PaymentMethodID string `json:"payment_method_id"`
				TokenID         string `json:"token_id"`
				Bank            string `json:"bank"`
				InstallmentTerm string `json:"installment_term"`
			} `json:"payment"`
			SoNumber string `json:"so_number"`
		} `json:"attributes"`
	} `json:"data"`
	Host string
	TLS  string
}

type DokuChargeRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryServiceId string             `json:"delivery_service_id"`
			DailySlotId       string             `json:"daily_slot_id"`
			Payment           doku.DokuTokenData `json:"payment"`
			AddressId         string             `json:"address_id"`
		} `json:"attributes"`
	} `json:"data"`
	Host string
	TLS  string
}

type ApplyBinRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryServiceId string `json:"delivery_service_id"`
			DailySlotId       string `json:"daily_slot_id"`
			CardNumber        string `json:"card_number"`
			PaymentMethodID   string `json:"payment_method_id"`
		} `json:"attributes"`
	} `json:"data"`
}

type OvoChargeRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryServiceId string `json:"delivery_service_id"`
			DailySlotId       string `json:"daily_slot_id"`
			Payment           struct {
				PaymentMethodID string `json:"payment_method_id"`
				OvoID           string `json:"ovo_id"`
				IsLinkage       string `json:"is_linkage"`
			} `json:"payment"`
			SoNumber string `json:"so_number"`
		} `json:"attributes"`
	} `json:"data"`
	Host string
	TLS  string
}

type OvoWalletInitRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryServiceId string                    `json:"delivery_service_id"`
			DailySlotId       string                    `json:"daily_slot_id"`
			Payment           struct {
				PaymentMethodID string `json:"payment_method_id"`
				OvoPointUsed 	string `json:"ovo_point_used"`
			} `json:"payment"`
			SoNumber          string                    `json:"so_number"`
		} `json:"attributes"`
	} `json:"data"`
	Host string
	TLS  string
}

type OvoWalletInitResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Status            string `json:"status"`
			Title             string `json:"title"`
			Message           string `json:"message"`
			SoNumber          string `json:"so_number,omitempty"`
			PaymentWebviewUrl string `json:"payment_webview_url"`
			OvoWalletBindStatus       string `json:"ovo_wallet_bind_status,omitempty"`
		} `json:"attributes"`
		Relationships *CreateRequestOrderRelationshipsResponse `json:"relationships,omitempty"`
	} `json:"data"`
}

type OvoWalletChargeRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryServiceId string                    `json:"delivery_service_id"`
			DailySlotId       string                    `json:"daily_slot_id"`
			Payment           struct {
				PaymentMethodID string `json:"payment_method_id"`
				OvoPointUsed 	string `json:"ovo_point_used"`
				AuthCode        string `json:"auth_code"`
			} `json:"payment"`
			SoNumber          string                    `json:"so_number"`
		} `json:"attributes"`
	} `json:"data"`
	Host string
	TLS  string
}

type OvoWalletPaymentAttribute struct {
	PaymentMethodID string `json:"payment_method_id"`
	OvoID           string `json:"ovo_id"`
	AuthCode        string `json:"auth_code"`
	Amount          struct {
		Value    float64 `json:"value"`
		Currency string  `json:"currency"`
	} `json:"amount"`
	PaymentOption []struct {
		PayMethod      string `json:"pay_method"` // [“CASH”,”POINTS”] Please use capital letter
		TransferAmount struct {
			Value    float64 `json:"value"`
			Currency string  `json:"currency"`
		} `json:"transfer_amount"`
	} `json:"payment_option"`
}

type ApplyOvoRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryServiceId string `json:"delivery_service_id"`
			DailySlotId       string `json:"daily_slot_id"`
			PaymentMethodID   string `json:"payment_method_id"`
		} `json:"attributes"`
	} `json:"data"`
}

type AddOvoPaymentResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title        string                  `json:"title"`
			StoreId      string                  `json:"store_id"`
			FaqURL       string                  `json:"faq_url"`
			Cart         *ActiveStoreCartSummary `json:"cart"`
			FreeShipping *FreeShipping           `json:"free_shipping"`
			Discount     *DiscountResponse       `json:"discount"`
			NewDiscount  []DiscountDetail        `json:"discounts"`
			Message      string                  `json:"message"`
		} `json:"attributes"`
	} `json:"data,omitempty"`
}

type PaymentCallbackRequest struct {
	OrderID         string `json:"order_id"`
	PaymentStatus   string `json:"payment_status"`
	PaymentStatusID int    `json:"payment_status_id"`
	Host            string
	TLS             string
}

type PaymentCancellationRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			OrderID string `json:"so_number"`
			VirtualAccountNo string `json:"virtual_account_number,omitempty"`
		} `json:"attributes"`
	} `json:"data"`
	Host string
	TLS  string
}

type QRCancellationRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			OrderID         string `json:"so_number"`
			PaymentMethodID string `json:"payment_method_id"`
		} `json:"attributes"`
	} `json:"data"`
	Host string
	TLS  string
}

type QRCancellationResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			SoNumber string `json:"so_number"`
			Status   string `json:"status"`
			Message  string `json:"message"`
		} `json:"attributes"`
	} `json:"data,omitempty"`
}

type PaymentStatusResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Status          string `json:"status"`
			PaymentStatusID string `json:"payment_status_id"`
			PaymentStatus   string `json:"payment_status_info"`
		} `json:"attributes"`
	} `json:"data,omitempty"`
}

type PaymentCancellationResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			SoNumber string `json:"so_number"`
			Status   string `json:"status"`
			Message  string `json:"message"`
		} `json:"attributes"`
	} `json:"data,omitempty"`
}

type OvoChargeResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Status          string `json:"status"`
			Title           string `json:"title"`
			Message         string `json:"message"`
			SoNumber        string `json:"so_number,omitempty"`
			Url             string `json:"url,omitempty"`
			Pricing         `json:"pricing"`
			WaitingInterval string `json:"waiting_interval"`
			CountdownTimer  string `json:"countdown_timer"`
			PaymentCheckURL string `json:"payment_check_url"`
		} `json:"attributes"`
		Relationships *CreateRequestOrderRelationshipsResponse `json:"relationships,omitempty"`
	} `json:"data"`
}

type OvoWalletChargeResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Status            string `json:"status"`
			Title             string `json:"title"`
			Message           string `json:"message"`
			SoNumber          string `json:"so_number,omitempty"`
			Url               string `json:"url,omitempty"`
			PaymentWebviewUrl string `json:"payment_webview_url"`
			Pricing           `json:"pricing"`
			WaitingInterval   string `json:"waiting_interval"`
			CountdownTimer    string `json:"countdown_timer"`
			PaymentCheckURL   string `json:"payment_check_url"`
		} `json:"attributes"`
		Relationships *CreateRequestOrderRelationshipsResponse `json:"relationships,omitempty"`
	} `json:"data"`
}

type NobuQRChargeResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Status          string `json:"status"`
			Title           string `json:"title"`
			Message         string `json:"message"`
			SoNumber        string `json:"so_number,omitempty"`
			Url             string `json:"url,omitempty"`
			Pricing         `json:"pricing"`
			WaitingInterval string `json:"waiting_interval"`
			CountdownTimer  string `json:"countdown_timer"`
			PaymentCheckURL string `json:"payment_check_url"`
		} `json:"attributes"`
		Relationships *CreateRequestOrderRelationshipsResponse `json:"relationships,omitempty"`
	} `json:"data"`
}

type NobuQRChargeRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryServiceId string `json:"delivery_service_id"`
			DailySlotId       string `json:"daily_slot_id"`
			Payment           struct {
				PaymentMethodID string `json:"payment_method_id"`
			} `json:"payment"`
			SoNumber string `json:"so_number"`
		} `json:"attributes"`
	} `json:"data"`
	Host string
	TLS  string
}
type MidtransInitRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryServiceId string `json:"delivery_service_id"`
			DailySlotId       string `json:"daily_slot_id"`
			DeliveryMethod    string `json:"delivery_method"`
			Payment           struct {
				PaymentMethodId string `json:"payment_method_id"`
			} `json:"payment"`
		} `json:"attributes"`
	} `json:"data"`
	Host       string
	Tls        string
	GlossaryId string
}

type MidtransInitResponse struct {
	Data struct {
		Type       string `json:"type"`
		Id         string `json:"id"`
		Attributes struct {
			Amount   string `json:"gross_amount"`
			Token    string `json:"token"`
			SoNumber string `json:"so_number"`
		} `json:"attributes"`
	} `json:"data"`
}

type MidtransChargeRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryServiceId string `json:"delivery_service_id"`
			DailySlotId       string `json:"daily_slot_id"`
			Payment           struct {
				PaymentMethodID string `json:"payment_method_id"`
			} `json:"payment"`
			SoNumber string `json:"so_number"`
		} `json:"attributes"`
	} `json:"data"`
	Host string
	TLS  string
}

type MidtransChargeResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Status          string `json:"status"`
			SoNumber        string `json:"so_number,omitempty"`
			WaitingInterval string `json:"waiting_interval"`
			CountdownTimer  string `json:"countdown_timer"`
			PaymentCheckURL string `json:"payment_check_url"`
			Url             string `json:"url,omitempty"`
		} `json:"attributes"`
	} `json:"data"`
}

type ShopeepayInitRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryMethod    string `json:"delivery_method"`
			DeliveryServiceId string `json:"delivery_service_id"`
			DailySlotId       string `json:"daily_slot_id"`
			Payment           struct {
				PaymentMethodId string `json:"payment_method_id"`
				DailySlotId       string `json:"daily_slot_id"`
				DeliveryServiceId string `json:"delivery_service_id"`
			} `json:"payment"`
		} `json:"attributes"`
	} `json:"data"`
	Host       string
	Tls        string
	GlossaryId string
}

type ShopeepayInitResponse struct {
	Data struct {
		Type       string `json:"type"`
		Id         string `json:"id"`
		Attributes struct {
			Amount   string `json:"gross_amount"`
			SoNumber string `json:"so_number"`
		} `json:"attributes"`
	} `json:"data"`
}

type ShopeepayChargeRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryServiceId string `json:"delivery_service_id"`
			DailySlotId       string `json:"daily_slot_id"`
			Payment           struct {
				PaymentMethodID string `json:"payment_method_id"`
			} `json:"payment"`
			SoNumber string `json:"so_number"`
		} `json:"attributes"`
	} `json:"data"`
	Host string
	TLS  string
}
type ShopeepayChargeResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Status          string `json:"status"`
			SoNumber        string `json:"so_number,omitempty"`
			WaitingInterval string `json:"waiting_interval"`
			CountdownTimer  string `json:"countdown_timer"`
			PaymentCheckURL string `json:"payment_check_url"`
			Url             string `json:"url,omitempty"`
			ShopeepayUrl    string `json:"shopeepay_url,omitempty"`
		} `json:"attributes"`
	} `json:"data"`
}

type ShopeePayNotification struct {
	Service struct {
		Id string `json:"id"`
	} `json:"service"`
	Acquirer struct {
		Id string `json:"id"`
	} `json:"acquirer"`
	Channel struct {
		Id string `json:"id"`
	} `json:"channel"`
	Order struct {
		InvoiceNumber string `json:"invoice_number"`
		Amount        int64  `json:"amount"`
	} `json:"order"`
	Transaction struct {
		Status            string `json:"status"`
		Date              string `json:"date"`
		OriginalRequestId string `json:"original_request_id"`
	} `json:"transaction"`
	ShopeepayConfiguration struct {
		MerchantExtId string `json:"merchant_ext_id"`
		StoreExtId    string `json:"store_ext_id"`
	} `json:"shopeepay_configuration"`
	ShopeepayPayment struct {
		TransactionStatus  string `json:"transaction_status"`
		TransactionMessage string `json:"transaction_message"`
		Identifier         []struct {
			Name  string `json:"name"`
			Value string `json:"value"`
		} `json:"identifier"`
	} `json:"shopeepay_payment"`
}
