package model

import "github.com/dgrijalva/jwt-go"

var BCA_CURRENCY_TEXT = "IDR"

type BCAPaymentFlagRequest struct {
	// Mandatory
	PartnerServiceId   string        `json:"partnerServiceId"`
	CustomerNo         string        `json:"customerNo"`
	VirtualAccountNo   string        `json:"virtualAccountNo"`
	PaidAmount         BCAPaidAmount `json:"paidAmount,omitempty"`
	PaymentRequestId   string        `json:"paymentRequestId"`
	FlagAdvise         string        `json:"flagAdvise,omitempty"`
	VirtualAccountName string        `json:"virtualAccountName,omitempty"`
	ChannelCode        int32         `json:"channelCode,omitempty"`

	// Conditional
	TrxId string `json:"trxId,omitempty"`

	// Optional
	ReferenceNo         string           `json:"referenceNo,omitempty"`
	SubCompany          string           `json:"subCompany,omitempty"`
	BillDetails         []BCABillDetails `json:"billDetails,omitempty"`
	TrxDateTime         string           `json:"trxDateTime,omitempty"`
	VirtualAccountEmail string           `json:"virtualAccountEmail,omitempty"`
	VirtualAccountPhone string           `json:"virtualAccountPhone,omitempty"`
	ExternalId          string 			 `json:"externalId,omitempty"`
}

type BCAPaidAmount struct {
	Value    string `json:"value"`
	Currency string `json:"currency"`
}

type BCABillDetails struct {
	BillNo          string             `json:"billNo,omitempty"`
	BillDescription BCABillDescription `json:"billDescription,omitempty"`
	BillSubCompany  string             `json:"billSubCompany,omitempty"`
	BillAmount      BCAPaidAmount      `json:"billAmount,omitempty"`
	BillReferenceNo string             `json:"billReferenceNo,omitempty"`
}

type BCABillDescription struct {
	English   string `json:"english,omitempty"`
	Indonesia string `json:"indonesia,omitempty"`
}

type BCAPaymentFlagResponse struct {
	ResponseCode       string             `json:"responseCode,omitempty"`
	ResponseMessage    string             `json:"responseMessage,omitempty"`
	VirtualAccountData VirtualAccountDataNotification `json:"virtualAccountData,omitempty"`
	AdditionalInfo     BCAAdditionalInfo  `json:"additionalInfo,omitempty"`
}

type VirtualAccountDataNotification struct {
	InquiryStatus      string             `json:"inquiryStatus,omitempty"`
	InquiryRequestId   string             `json:"inquiryRequestId,omitempty"`
	PaymentFlagReason  BCABillDescription `json:"paymentFlagReason,omitempty"`
	PartnerServiceId   string             `json:"partnerServiceId,omitempty"`
	CustomerNo         string             `json:"customerNo"`
	VirtualAccountName string             `json:"virtualAccountName"`
	VirtualAccountEmail string            `json:"virtualAccountEmail"`
	VirtualAccountPhone string            `json:"virtualAccountPhone"`
	VirtualAccountNo   string             `json:"virtualAccountNo,omitempty"`
	PaymentRequestId   string             `json:"paymentRequestId,omitempty"`
	PaidAmount         BCAPaidAmount      `json:"paidAmount,omitempty"`
	TotalAmount        BCAPaidAmount      `json:"totalAmount"`
	TrxDateTime        string             `json:"trxDateTime,omitempty"`
	PaymentFlagStatus  string             `json:"paymentFlagStatus,omitempty"`
	SubCompany         string             `json:"subCompany,omitempty"`
	TransactionDate    string             `json:"transactionDate,omitempty"`
	VirtualAccountTrxType    string       `json:"virtualAccountTrxType,omitempty"`
	BillDetails         []BCABillDetails `json:"billDetails,omitempty"`
	
	ReferenceNo       string             `json:"referenceNo,omitempty"`
	BillerReferenceId string             `json:"billerReferenceId,omitempty"`
	BillNo            string             `json:"billNo,omitempty"`
	BillDescription   BCABillDescription `json:"billDescription,omitempty"`
	BillSubCompany    string             `json:"billSubCompany,omitempty"`
	BillAmount        BCAPaidAmount      `json:"billAmount,omitempty"`
}

type VirtualAccountData struct {
	PaymentFlagReason  BCABillDescription `json:"paymentFlagReason,omitempty"`
	PartnerServiceId   string             `json:"partnerServiceId,omitempty"`
	CustomerNo         string             `json:"customerNo,omitempty"`
	VirtualAccountNo   string             `json:"virtualAccountNo,omitempty"`
	VirtualAccountName string             `json:"virtualAccountName,omitempty"`
	PaymentRequestId   string             `json:"paymentRequestId,omitempty"`
	PaidAmount         BCAPaidAmount      `json:"paidAmount,omitempty"`
	TotalAmount        BCAPaidAmount      `json:"totalAmount,omitempty"`
	TrxDateTime        string             `json:"trxDateTime,omitempty"`
	PaymentFlagStatus  string             `json:"paymentFlagStatus,omitempty"`

	ReferenceNo       string             `json:"referenceNo,omitempty"`
	BillerReferenceId string             `json:"billerReferenceId,omitempty"`
	BillNo            string             `json:"billNo,omitempty"`
	BillDescription   BCABillDescription `json:"billDescription,omitempty"`
	BillSubCompany    string             `json:"billSubCompany,omitempty"`
	BillAmount        BCAPaidAmount      `json:"billAmount,omitempty"`
	Reason            BCABillDescription `json:"reason,omitempty"`
	Status            string             `json:"status,omitempty"`
}

type BCAAccessTokenRequest struct {
	GrantType string `json:"grantType,omitempty"`
}

type BCAAccessTokenResponse struct {
	ResponseCode    string `json:"responseCode,omitempty"`
	ResponseMessage string `json:"responseMessage,omitempty"`
	AccessToken     string `json:"accessToken,omitempty"`
	TokenType       string `json:"tokenType,omitempty"`
	ExpiresIn       string `json:"expiresIn,omitempty"`
}

type BCABillInquiryRequest struct {
	// Mandatory
	PartnerServiceId   string `json:"partnerServiceId,omitempty"`
	CustomerNo         string `json:"customerNo,omitempty"`
	VirtualAccountNo   string `json:"virtualAccountNo,omitempty"`
	InquiryRequestId   string `json:"inquiryRequestId,omitempty"`
	VirtualAccountName string `json:"virtualAccountName,omitempty"`
	ChannelCode        int32 `json:"channelCode,omitempty"`
	TrxDateInit        string `json:"trxDateInit,omitempty"`

	// Optional
	ExternalId        string `json:"externalId,omitempty"`
	PaidAmount BCAPaidAmount `json:"paidAmount,omitempty"`
}

type BCABillInquiryResponse struct {
	ResponseCode       string                    `json:"responseCode,omitempty"`
	ResponseMessage    string                    `json:"responseMessage,omitempty"`
	VirtualAccountData InquiryVirtualAccountData `json:"virtualAccountData,omitempty"`
}

type InquiryVirtualAccountData struct {
	InquiryStatus      string             `json:"inquiryStatus,omitempty"`
	InquiryReason      BCABillDescription  `json:"inquiryReason,omitempty"`
	InquiryRequestId   string             `json:"inquiryRequestId,omitempty"`
	// PaymentFlagReason  BCABillDescription `json:"paymentFlagReason,omitempty"`
	PartnerServiceId   string             `json:"partnerServiceId,omitempty"`
	CustomerNo         string             `json:"customerNo"`
	VirtualAccountName string             `json:"virtualAccountName"`
	VirtualAccountEmail string            `json:"virtualAccountEmail"`
	VirtualAccountPhone string            `json:"virtualAccountPhone"`
	VirtualAccountNo   string             `json:"virtualAccountNo,omitempty"`
	PaymentRequestId   string             `json:"paymentRequestId,omitempty"`
	// PaidAmount         BCAPaidAmount      `json:"paidAmount,omitempty"`
	TotalAmount        BCAPaidAmount      `json:"totalAmount"`
	TrxDateTime        string             `json:"trxDateTime,omitempty"`
	PaymentFlagStatus  string             `json:"paymentFlagStatus,omitempty"`
	SubCompany         string             `json:"subCompany"`
	TransactionDate    string             `json:"transactionDate,omitempty"`
	VirtualAccountTrxType    string       `json:"virtualAccountTrxType"`
	BillDetails         []BCABillDetails `json:"billDetails"`
	
	ReferenceNo       string             `json:"referenceNo,omitempty"`
	BillerReferenceId string             `json:"billerReferenceId,omitempty"`
	BillNo            string             `json:"billNo,omitempty"`
	BillSubCompany    string             `json:"billSubCompany,omitempty"`
	AdditionalInfo    BCAAdditionalInfo  `json:"additionalInfo,omitempty"`
}

type BCAAdditionalInfo struct {
	SoNumber            string             `json:"billNo,omitempty"`
}
type BCAPaymentStatusRequest struct {
	// Mandatory
	PartnerServiceId string `json:"partnerServiceId,omitempty"`
	CustomerNo       string `json:"customerNo,omitempty"`
	VirtualAccountNo string `json:"virtualAccountNo,omitempty"`

	// Optional
	PaymentRequestId string `json:"paymentRequestId,omitempty"`
	InquiryRequestId string `json:"inquiryRequestId,omitempty"`
}

type BCAPaymentStatusResponse struct {
	ResponseCode       string                    `json:"responseCode,omitempty"`
	ResponseMessage    string                    `json:"responseMessage,omitempty"`
	VirtualAccountData InquiryVirtualAccountData `json:"virtualAccountData,omitempty"`
}

type BCAAccessTokenClaims struct {
	ClientID      string `json:"client_id"`
	//ClientSecret  string `json:"client_secret"`
	jwt.StandardClaims
}

type BCAChargeRequest struct {
	Data struct {
		Type       string `json:"type"`
		Attributes struct {
			DeliveryServiceId string `json:"delivery_service_id"`
			DailySlotId       string `json:"daily_slot_id"`
			Payment           struct {
				PaymentMethodID string `json:"payment_method_id"`
			} `json:"payment"`
			SoNumber string `json:"so_number"`
			VirtualAccount    string `json:"virtual_account_number"`
		} `json:"attributes"`
	} `json:"data"`
	Host string
	TLS  string
}

type BCAChargeResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Status          string `json:"status"`
			SoNumber        string `json:"so_number,omitempty"`
			WaitingInterval string `json:"waiting_interval"`
			CountdownTimer  string `json:"countdown_timer"`
			PaymentCheckURL string `json:"payment_check_url"`
		} `json:"attributes"`
	} `json:"data"`
}

type BCAVaInitRequest struct {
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

type BCAVaInitResponse struct {
	Data struct {
		Type       string `json:"type"`
		Id         string `json:"id"`
		Attributes struct {
			Amount   string `json:"gross_amount"`
			VirtualAccount    string `json:"virtual_account_number"`
			SoNumber string `json:"so_number"`
			PaymentInstruction string `json:"payment_instruction"`
			Message string `json:"message"`
		} `json:"attributes"`
	} `json:"data"`
}

type BCAFailedHeaderValidationResponse struct {
	ResponseCode       string                    `json:"responseCode,omitempty"`
	ResponseMessage    string                    `json:"responseMessage,omitempty"`
}