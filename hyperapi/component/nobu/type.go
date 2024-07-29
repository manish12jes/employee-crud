package nobu

import (
	"net/http"
	"net/http/httptest"
	"time"
)
const (
	REQUEST_PARSE_FAILURE       = "0000"
	METHOD_CHECK_PAYMENT_STATUS = "checkpaymentstatus"
	METHOD_PAYMENT_NOTIFICATION = "callback"
)
type Client struct {
	Login       string
	Password    string
	MerchantId  string
	StoreId     string
	PosId       string
	SecretKey   string
	QRValidTime int
	InitURL     string
	ChargeURL   string
	CancelURL   string
	RefundURL   string

	httpHandler func(http.ResponseWriter, *http.Request)
	wRes        *httptest.ResponseRecorder
}

type NobuRequest struct {
	Data string `json:"data"`
}

type NobuCancelQRParams struct {
	Login       string `json:"login"`
	Password    string `json:"password"`
	MerchantId  string `json:"merchantID"`
	StoreId     string `json:"storeID"`
	TransNo     string `json:"transactionNo"`
	RefNo       string `json:"referenceNo"`
	Amount      int    `json:"amount"`
	QrisData    string `json:"qrisData"`
	Signature   string `json:"signature"`
}

type NobuCancelQRResponse struct {
	ResponseStatus        string `json:"responseStatus"`
	ResponseCode          string `json:"responseCode"`
	ResponseDescription   string `json:"responseDescription"`
	MessageDetail         string `json:"messageDetail"`
	CancellationTime      time.Time
	Data struct {
		TransNo	   string `json:"transactionNo"`
		RefNo	   string `json:"referenceNo"`
		MercName   string `json:"merchantName"`
		StoreId    string `json:"storeID"`
		QrisStatus string `json:"qrisStatus"`
		QrisData   string `json:"qrisData"`
	} `json:"data"`
}

type NobuGenQRParams struct {
	Login       string `json:"login"`
	Password    string `json:"password"`
	MerchantId  string `json:"merchantID"`
	StoreId     string `json:"storeID"`
	PosId       string `json:"posID"`
	TransNo     string `json:"transactionNo"`
	RefNo       string `json:"referenceNo"`
	Amount      int    `json:"amount"`
	QRValidTime int    `json:"validTime"`
	Signature   string `json:"signature"`
}

type NobuGenQRResponse struct {
	ResponseStatus        string `json:"responseStatus"`
	ResponseCode          string `json:"responseCode"`
	ResponseDescription   string `json:"responseDescription"`
	MessageDetail         string `json:"messageDetail"`
	CreatedTime           time.Time
	ExpirationTime        time.Time
	Data struct {
		TransNo	 string `json:"transactionNo"`
		RefNo	 string `json:"referenceNo"`
		MercName string `json:"merchantName"`
		StoreId  string `json:"storeID"`
		PosId    string `json:"posID"`
		QrisData string `json:"qrisData"`
	} `json:"data"`
}

type NobuQRChargeParams struct {
	Login       string `json:"login"`
	Password    string `json:"password"`
	MerchantId  string `json:"merchantID"`
	StoreId     string `json:"storeID"`
	PosId       string `json:"posID"`
	TransNo     string `json:"transactionNo"`
	Signature   string `json:"signature"`
}

type NobuQRChargeResponse struct {
	ResponseStatus        string      `json:"responseStatus"`
	ResponseCode          string      `json:"responseCode"`
	ResponseDescription   string      `json:"responseDescription"`
	MessageDetail         string      `json:"messageDetail"`
	Data                  interface{} `json:"data"`
}

type PaymentDetails struct {
	TransNo          string `json:"transactionNo"`
	RefNo            string `json:"referenceNo"`
	RefTrNo          string `json:"referenceTransactionNo"`
	Amount           int    `json:"amount"`
	TransStatus      string `json:"transactionStatus"`
	PaymentStatus    string `json:"paymentStatus"`
	PaymentRefNo     string `json:"paymentReferenceNo"`
	PaymentDate      string `json:"paymentDate"`
	IssuerID         string `json:"issuerID"`
	RetRefNo         string `json:"retrievalReferenceNo"`
	PayerName        string `json:"payerName"`
	PayerPhoneNumber string `json:"payerPhoneNumber"`
}

type NobuNotificationRequest struct {
	Login            string `json:"login"`
	Password         string `json:"password"`
	TransNo          string `json:"transactionNo"`
	RefNo            string `json:"referenceNo,omitempty"`
	Amount           int    `json:"amount"`
	PaymentStatus    string `json:"paymentStatus"`
	PaymentRefNo     string `json:"paymentReferenceNo"`
	PaymentDate      string `json:"paymentDate"`
	IssuerID         string `json:"issuerID"`
	RetRefNo         string `json:"retrievalReferenceNo"`
	PayerName        string `json:"payerName"`
	PayerPhoneNumber string `json:"payerPhoneNumber"`
	Signature        string `json:"signature"`
}

type NobuNotificationResponse struct {
	ResponseStatus        string         `json:"responseStatus"`
	ResponseCode          string         `json:"responseCode"`
	ResponseDescription   string         `json:"responseDescription"`
	MessageDetail         string         `json:"messageDetail"`
	Data                  PaymentDetails `json:"data"`
}

type NobuRefundRequest struct {
	Login            string `json:"login"`
	Password         string `json:"password"`
	MerchantId 		 string `json:"merchantID"`
	StoreId     	 string `json:"storeID"`
	PosId        	 string `json:"posID"`
	TransNo          string `json:"transactionNo"`
	RefNo            string `json:"referenceNo,omitempty"`
	Amount           int    `json:"amount"`
	PaymentRefNo     string `json:"paymentReferenceNo"`
	IssuerID         string `json:"issuerID"`
	RetRefNo         string `json:"retrievalReferenceNo"`
	Signature        string `json:"signature"`
}