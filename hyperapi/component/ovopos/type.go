package ovo

import (
    "database/sql"
)

//Client : Contstructor for OVO Client/App
type Client struct {
    BaseURL    string
    APIKey     string
    AppID      string
    MID        string
    TID        string
    MerchantID string
    StoreCode  string
    Random     string
    Hmac       string
    LocaleID   string
}

//MatahariMall : Type for MatahariMall sdk
type MatahariMall struct {
    DB      *sql.DB
    API     *Client
    OvoID   string
    OvoReq  *Request
}

//Params : Type for api parameters
type Params map[string]string

//Request : Type request OVO
type Request struct {
    Type             string `json:"type"`
    ProcessingCode   string `json:"processingCode"`
    Amount           int64  `json:"amount"`
    Date             string `json:"date"`
    RefNum           string `json:"referenceNumber"`
    MID              string `json:"mid"`
    TID              string `json:"tid"`
    MerchantID       string `json:"merchantId"`
    StoreCode        string `json:"storeCode"`
    Source           string `json:"appSource"`
    TReq             TxnReq `json:"transactionRequestData"`
}

//Response : Type for Ovo api response
type Response struct {
    Type             string `json:"type"`
    ProcessingCode   string `json:"processingCode"`
    ResponseCode     string `json:"responseCode"`
    ResponseMsg      string
    //RefNum           string `json:"referenceNumber"`
    Amount           int64  `json:"amount,omitempty"`
    Date             string `json:"date,omitempty"`
    //TraceNumber      string `json:"traceNumber,omitempty"`
    ApprovalCode     string `json:"approvalCode,omitempty"`
    TReq             *TxnReq `json:"transactionRequestData,omitempty"`
    TRes             *TxnRes `json:"transactionResponseData,omitempty"`
}

type TxnReq struct {
    BatchNo          string `json:"batchNo,omitempty"`
    InvoiceNo        string `json:"merchantInvoice,omitempty"`
    Phone            string `json:"phone,omitempty"`
}

type TxnRes struct {
	OvoID			string `json:"ovoid,omitempty"`
	CashUsed		string `json:"cashUsed,omitempty"`
	PointsUsed		string `json:"ovoPointsUsed,omitempty"`
}
