package doku

import (
	"net/http"
	"net/http/httptest"
)

type Client struct {
	BaseURL string
	MallId string
	MercChain string
	SharedKey string
	PubKey string

	httpHandler func(http.ResponseWriter, *http.Request)
	wRes        *httptest.ResponseRecorder
}

type DokuTokenData struct {
	StatusCode   string `json:"res_response_code"`
	TokenCode    string `json:"res_token_code"`
	Message      string `json:"res_response_msg"`
	Amount       string `json:"res_amount"`
	SoNumber     string `json:"res_transaction_id"`
	DeviceId     string `json:"res_device_id"`
	TokenId      string `json:"res_token_id"`
	PairingCode  string `json:"res_pairing_code"`
	Name         string `json:"res_name"`
	Email        string `json:"res_data_email"`
	Phone        string `json:"res_data_mobile_phone"`
	Channel      string `json:"res_payment_channel"`
	DokuHash     string `json:"doku_hash"`
	Basket       string `json:"basket"`
}

type DokuChargeParams struct {
	MallId       string `json:"req_mall_id"`
	MercChain    string `json:"req_chain_merchant"`
	DokuHash     string `json:"req_words"`
	Amount       string `json:"req_amount"`
	PAmount      string `json:"req_purchase_amount"`
	SoNumber     string `json:"req_trans_id_merchant"`
	DateTime     string `json:"req_request_date_time"`
	Currency     string `json:"req_currency"`
	PCurrency    string `json:"req_purchase_currency"`
	SessionId    string `json:"req_session_id"`
	Name         string `json:"req_name"`
	Channel      string `json:"req_payment_channel"`
	Basket       string `json:"req_basket,omitempty"`
	Email        string `json:"req_email"`
	Phone        string `json:"req_mobile_phone"`
	Address      string `json:"req_address"`
	Token        string `json:"req_token_id"`
}
