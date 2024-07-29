package model

import (
	"gopkg.in/mgo.v2/bson"
)


var	OVO_CURRENCY_TEXT = "IDR"

type OvoLinkage struct {
	Data struct {
		Attributes OvoLinkageAttributes `json:"attributes"`
	} `json:"data"`
}

type OvoLinkageAttributes struct {
	Phone string `json:"phone"`
}

type OvoSuccessResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			OvoId   string `json:"ovo_id"`
			Message string `json:"message"`
		} `json:"attributes"`
		Relationships struct {
			WaitingParams struct {
				Data []ItemData `json:"data,omitempty"`
			} `json:"waiting_params,omitempty"`
		} `json:"relationships, omitempty"`
	} `json:"data"`
	Included []OvoDataIncluded `json:"included,omitempty"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type OvoStatusSuccessResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			OvoId   string `json:"ovo_id"`
			Message string `json:"message"`
		} `json:"attributes"`
	} `json:"data"`
	Links struct {
		Self string `json:"self"`
	} `json:"links"`
}

type OvoAccountActivationRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			PhoneNumber string `json:"phone_number"`
		} `json:"attributes"`
	} `json:"data"`
	Host string
	TLS  string
}

type OvoAccountActivationResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			ResponseMessage   string `json:"response_message"`
			LinkageToken      string `json:"linkage_token"`
			ActivationWebview string `json:"activation_webview"`
			ActivationStatus  string `json:"activation_status"`
		} `json:"attributes"`
	} `json:"data"`
}

type OvoDataIncluded struct {
	Type       string               `json:"type"`
	ID         string               `json:"id"`
	Attributes OvoDataIncludedAttrs `json:"attributes"`
}

type OvoDataIncludedAttrs struct {
	Interval string `json:"interval,omitempty"`
	Url      string `json:"url,omitempty"`
}

type OvoPaymentDetails struct {
	IdPrimary    bson.ObjectId `bson:"_id,omitempty"`
	SoNumber     string        `bson:"so_number"`
	OvoID        string        `bson:"ovo_id"`
	CashUsed     string        `bson:"cash_used"`
	PointsUsed   string        `bson:"point_used"`
	ApprovalCode string        `bson:"approval_code"`
	Time 		 string        `bson:"time"`
}

type OvoDebitRequest struct {
	PartnerReferenceNo string              `json:"partnerReferenceNo"`
	MerchantId         string              `json:"merchantId"`
	ChargeToken        string              `json:"chargeToken"`
	Amount             OvoDebitAmount      `json:"amount"`
	PayOptionDetails   []OvoDebitPayOption `json:"payOptionDetails"`
}

type OvoDebitAmount struct {
	Value    string `json:"value"`
	Currency string `json:"currency"`
}

type OvoDebitPayOption struct {
	PayMethod   string         `json:"payMethod"` // [“CASH”,”POINTS”] Please use capital letter
	TransAmount OvoDebitAmount `json:"transAmount"`
	ChargeToken string         `json:"chargeToken,omitempty"` // Use default value “OVO”
	FeeAmount   OvoDebitAmount `json:"feeAmount,omitempty"`
}

type OvoDebitResponse struct {
	ResponseCode       string                 `json:"responseCode"`
	ResponseMessage    string                 `json:"responseMessage"`
	ReferenceNo        string                 `json:"referenceNo"`
	PartnerReferenceNo string                 `json:"partnerReferenceNo"`
	WebRedirectUrl     string                 `json:"webRedirectUrl"`
	AdditionalInfo     OvoDebitAdditionalIndo `json:"additionalInfo"`
	PaymentWebview     string                 `json:"payment_webview"`
}

type OvoDebitAdditionalIndo struct {
	ClientTxnId string `json:"clientTxnId"`
	Action      string `json:"action"`
	ClientId    string `json:"client-id"`
}

type OvoSingleUseTokenResponse struct {
	Tokens []OvoSingleUseToken `json:"tokens"`
}

type OvoSingleUseToken struct {
	Name        string `json:"name"`
	AccessToken string `json:"accessToken"`
}

type OvoBalanceInquiryRequest struct {
	AccountNo string `json:"accountNo"`
	// optional
	PartnerReferenceNo string   `json:"partnerReferenceNo"`
	BankCardToken      string   `json:"bankCardToken"`
	BalanceType        []string `json:"balanceType"`
}

type OvoBalanceInquiryResponse struct {
	ResponseCode       string           `json:"responseCode"`
	ResponseMessage    string           `json:"responseMessage"`
	ReferenceNo        string           `json:"referenceNo"`
	PartnerReferenceNo string           `json:"partnerReferenceNo"`
	Name               string           `json:"name"`
	AccountInfo        []OvoAccountInfo `json:"accountInfo"`
}

type OvoGetBalanceResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			ResponseCode       string        `json:"response_code"`
			ResponseMessage    string        `json:"response_message"`
			ReferenceNo        string        `json:"reference_no"`
			PartnerReferenceNo string        `json:"partner_reference_no"`
			Name               string        `json:"name"`
			OvoWalletBindStatus       string `json:"ovo_wallet_bind_status,omitempty"`
			AccountInfo        []AccountInfo `json:"account_info"`
		} `json:"attributes"`
	} `json:"data"`
}

type OvoAccountInfo struct {
	BalanceType              string         `json:"balanceType"`
	Amount                   OvoDebitAmount `json:"amount"`
	FloatAmount              OvoDebitAmount `json:"floatAmount"`
	HoldAmount               OvoDebitAmount `json:"holdAmount"`
	AvailableBalance         OvoDebitAmount `json:"availableBalance"`
	LedgerBalance            OvoDebitAmount `json:"ledgerBalance"`
	CurrentMultilateralLimit OvoDebitAmount `json:"currentMultilateralLimit"`
}

type AccountInfo struct {
	BalanceType              string         `json:"balance_type"`
	Amount                   OvoDebitAmount `json:"amount"`
	FloatAmount              OvoDebitAmount `json:"float_amount"`
	HoldAmount               OvoDebitAmount `json:"hold_amount"`
	AvailableBalance         OvoDebitAmount `json:"available_balance"`
	LedgerBalance            OvoDebitAmount `json:"ledger_balance"`
	CurrentMultilateralLimit OvoDebitAmount `json:"current_multilateral_limit"`
}

type OvoWalletAccessTokenRequest struct {
	AuthCode     string `json:"auth_code,omitempty"`
	RefreshToken string `json:"refresh_token,omitempty"`
	LinkageToken string `json:"linkage_token,omitempty"`
}

type OvoWalletTokenRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			AuthCode     string `json:"auth_code,omitempty"`
			RefreshToken string `json:"refresh_token,omitempty"`
			LinkageToken string `json:"linkage_token,omitempty"`
		} `json:"attributes"`
	} `json:"data"`
	Host string
	TLS  string
}

type OvoWalletTokenResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			ResponseCode          string `json:"response_code"`
			ResponseMessage       string `json:"response_message"`
			OvoId           	  string `json:"ovo_id"`
			OvoWalletBindStatus             string `json:"ovo_wallet_bind_status"`
		} `json:"attributes"`
	} `json:"data"`
}

type OvoAccessTokenRequest struct {
	AuthCode     string `json:"authCode,omitempty"`     // AuthCode received after PIN challenge(Conditional)
	RefreshToken string `json:"refreshToken,omitempty"` // mandatory if grantType = refresh_token.
	GrantType    string `json:"grantType,omitempty"`    // authorization_code or refresh_token
}

type OvoAccessTokenResponse struct {
	ResponseCode           string                       `json:"responseCode"`
	ResponseMessage        string                       `json:"responseMessage"`
	AccessToken            string                       `json:"accessToken"`
	TokenType              string                       `json:"tokenType"`
	AccessTokenExpiryTime  string                       `json:"accessTokenExpiryTime"`
	RefreshToken           string                       `json:"refreshToken"`
	RefreshTokenExpiryTime string                       `json:"refreshTokenExpiryTime"`
	AdditionalInfo         OvoAccessTokenAdditionalInfo `json:"additionalInfo"`
}

type OvoAccessTokenAdditionalInfo struct {
	Ilp string `json:"ilp"`
}

type OvoLookUpPhoneNoResponse struct {
	Account OvoLookupAccountStatus `json:"account"`
}

type OvoCheckPhoneResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			AccountStatus      string        `json:"account_status"`
			PartnerReferenceNo string        `json:"partner_reference_no"`
			Name               string        `json:"name"`
			AccountInfo        []AccountInfo `json:"account_info"`
		} `json:"attributes"`
	} `json:"data"`
}

type OvoAccountStatus struct {
	AccountStatus string `json:"accountStatus"`
}

type OvoLookupAccountStatus struct {
	AccountStatus string `json:"account_status"`
}

type OvoAccountBindingRequest struct {
	PhoneNo string `json:"phoneNo"`
	Email   string `json:"email,omitempty"`
}

type OvoAccountBindingResponse struct {
	ResponseCode      string                          `json:"responseCode"`
	ResponseMessage   string                          `json:"responseMessage"`
	LinkageToken      string                          `json:"linkageToken"`
	RedirectUrl       string                          `json:"redirectUrl"`
	AdditionalInfo    OvoAccountBindingAdditionalInfo `json:"additionalInfo"`
	ActivationWebview string                          `json:"activation_webview"`
}

type OvoAccountBindingAdditionalInfo struct {
	Account     OvoAccountStatus `json:"account"`
	QueryParams OvoQueryParam    `json:"qParams"`
}

type OvoQueryParam struct {
	Action      string `json:"action"`
	AuthType    string `json:"authType"`
	ClientId    string `json:"client-id"`
	Account     string `json:"account"`
	PhoneNumber string `json:"phoneNumber"`
	RefId       string `json:"refId"`
}

type OvoAccountUnBindingRequest struct {
	PartnerReferenceNo string `json:"partnerReferenceNo"`
	AuthCode           string `json:"authCode,omitempty"`
}

type OvoAccountUnBindingResponse struct {
	ResponseCode    string                            `json:"responseCode"`
	ResponseMessage string                            `json:"responseMessage"`
	UnlinkResult    string                            `json:"unlinkResult"`
	AdditionalInfo  OvoAccountUnBindingAdditionalInfo `json:"additionalInfo"`
	WebviewURL      string                            `json:"webview_url"`
}

type OvoAccountUnBindingAdditionalInfo struct {
	LinkageToken string           `json:"linkageToken"`
	RedirectUrl  string           `json:"redirectUrl"`
	Account      OvoAccountStatus `json:"account"`
	QueryParams  OvoQueryParam    `json:"qParams"`
}

type OvoSystemTokenRequest struct {
	GrantType    string `json:"grantType"`    // "refresh_token"
	RefreshToken string `json:"refreshToken"` // client credentials
}

type OvoSystemTokenResponse struct {
	ResponseCode    string `json:"responseCode"`
	ResponseMessage string `json:"responseMessage"`
	AccessToken     string `json:"accessToken"`
	TokenType       string `json:"tokenType"`
	ExpiresIn       string `json:"expiresIn"`
}

type OvoDebitStatusRequest struct {
	OriginalPartnerReferenceNo string `json:"originalPartnerReferenceNo"`
	ServiceCode                string `json:"serviceCode"`
}

type OvoDebitStatusResponse struct {
	ResponseCode               string                        `json:"responseCode"`
	ResponseMessage            string                        `json:"responseMessage"`
	OriginalPartnerReferenceNo string                        `json:"originalPartnerReferenceNo"`
	ServiceCode                string                        `json:"serviceCode"`
	LatestTransactionStatus    string                        `json:"latestTransactionStatus"`
	RefundHistory              []OvoDebitStatusRefundHistory `json:"refundHistory"`
	TransAmount                OvoDebitAmount                `json:"transAmount"`
}

type OvoPaymentStatusResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			ResponseCode               string                        `json:"responseCode"`
			ResponseMessage            string                        `json:"responseMessage"`
			OriginalPartnerReferenceNo string                        `json:"originalPartnerReferenceNo"`
			ServiceCode                string                        `json:"serviceCode"`
			LatestTransactionStatus    string                        `json:"latestTransactionStatus"`
			RefundHistory              []OvoDebitStatusRefundHistory `json:"refundHistory"`
			TransAmount                OvoDebitAmount                `json:"transAmount"`
		} `json:"attributes"`
	} `json:"data"`
}

type OvoDebitStatusRefundHistory struct {
	RefundNo     string         `json:"refundNo"`
	RefundAmount OvoDebitAmount `json:"refundAmount"`
	RefundStatus string         `json:"refundStatus"`
	RefundDate   string         `json:"refundDate"`
}

type OvoDebitRefundRequest struct {
	OriginalPartnerReferenceNo string                         `json:"originalPartnerReferenceNo"`
	RefundAmount               OvoDebitAmount                 `json:"refundAmount"`
	PartnerRefundNo            string                         `json:"partnerRefundNo"`
	AdditionalInfo             []OvoDebitRefundAdditionalInfo `json:"additionalInfo"`
}

type OvoDebitRefundAdditionalInfo struct {
	AccountType string         `json:"accType"`
	Amount      OvoDebitAmount `json:"amt"`
}

type OvoDebitRefundResponse struct {
	ResponseCode        string         `json:"responseCode"`
	ResponseMessage     string         `json:"responseMessage"`
	OriginalReferenceNo string         `json:"originalReferenceNo"`
	PartnerRefundNo     string         `json:"partnerRefundNo"`
	RefundAmount        OvoDebitAmount `json:"refundAmount"`
	RefundTime          string         `json:"refundTime"`
}

type OvoAccountDeactivateRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			PhoneNumber string `json:"phone_number"`
			AuthCode    string `json:"auth_code,omitempty"`
		} `json:"attributes"`
	} `json:"data"`
	Host string
	TLS  string
}

type OvoAccountDeactivateResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			ResponseMessage  string `json:"response_message"`
			LinkageToken     string `json:"linkage_token"`
			WebviewURL       string `json:"deactivate_webview"`
			DeactivateStatus string `json:"deactivate_status"`
			OvoWalletBindStatus             string `json:"ovo_wallet_bind_status"`
		} `json:"attributes"`
	} `json:"data"`
}

type OvoWalletSummaryRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryServiceId string `json:"delivery_service_id"`
			DailySlotId       string `json:"daily_slot_id"`
			PaymentMethodID   string `json:"payment_method_id"`
			AccountNumber     string `json:"account_number"`
		} `json:"attributes"`
	} `json:"data"`
}

type OvoWalletSummaryResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title              string                  `json:"title"`
			StoreId            string                  `json:"store_id"`
			FaqURL             string                  `json:"faq_url"`
			Cart               *ActiveStoreCartSummary `json:"cart"`
			FreeShipping       *FreeShipping           `json:"free_shipping"`
			Discount           *DiscountResponse       `json:"discount"`
			NewDiscount        []DiscountDetail        `json:"discounts"`
			Message            string                  `json:"message"`
			PartnerReferenceNo string                  `json:"partner_reference_no"`
			Name               string                  `json:"name"`
			AccountInfo        []AccountInfo           `json:"account_info"`
		} `json:"attributes"`
	} `json:"data,omitempty"`
}

type OvoTransactionsResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title				string					`json:"title"`
			Image				string					`json:"image"`
		} `json:"attributes"`
		Relationships struct {
			OvoTransactions struct {
				Data []ItemData `json:"data"`
			} `json:"ovo_transactions"`
		} `json:"relationships"`
	} `json:"data"`
	Included []OvoTranactionsInc `json:"included"`
	Links HistoryLinks `json:"links"`
}

type OvoTranactionsInc struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		OrderId			string					`json:"order_id"`
		Store			string                  `json:"store"`
		Amount			string					`json:"amount"`
		SoNumber		string					`json:"so_number"`
		PointsUsed		string					`json:"points_used"`
		CashUsed		string					`json:"cash_used"`
		CreatedTime		string					`json:"created_time"`

	} `json:"attributes"`
}