package mmpayment

import (
	"net/http"
	"net/http/httptest"
)

//Client : Contstructor for Payment Client/App
type Client struct {
	BaseURL  string
	APIKey   string
	Bearer   string
	LocaleID string

	//For testing purpose
	httpHandler func(http.ResponseWriter, *http.Request)
	wRes        *httptest.ResponseRecorder
}

//Params : Type for api parameters
type Params map[string]string

//Request : Type request OVO
type Request struct {
	CustomerID    int64
	OvoID         string
	Phone         string
	AuthID        string
	AuthStatus    int
	TransactionID string
	TerminalID    string
	FgVerified    int
	Source        string
}

//Response : Type for Ovo api response
type Response struct {
	Status string `json:"status"`
	Error  string `json:"error"`
}

type PaymentMethodsResponse struct {
	PaymentMethods []PaymentMethodItem `json:"payment_methods"`
	Response
}

type PaymentMethodItem struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type PaymentCreateResponse struct {
	Info            map[string]interface{} `json:"info"`
	Message         string                 `json:"message"`
	PaymentStatus   string                 `json:"payment_status"`
	PaymentStatusID int                    `json:"payment_status_id"`
	PaymentURL      string                 `json:"payment_url"`
	RedirectURL     string                 `json:"redirect_url"`
	Response
}

type PaymentStatusResponse struct {
	GrossAmount     float64                `json:"gross_amount"`
	Info            map[string]PaymentInfo `json:"info"`
	Items           []PaymentItem          `json:"item_list"`
	OrderNumber     string                 `json:"order_number"`
	PaymentMethod   int                    `json:"payment_method"`
	PaymentStatus   string                 `json:"payment_status"`
	PaymentStatusID int                    `json:"payment_status_id"`
	PaymentURL      string                 `json:"payment_url"`
	Response
}

type PaymentInfo struct {
	Key   string `json:"Key"`
	Value string `json:"Value"`
}

type PaymentItem struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Quantity int64   `json:"quantity"`
}

//CustomError : Ovo Error handler
type CustomError struct {
	code int
	msg  string
}

type PaymentCreateRequest struct {
	GrossAmount   float64             `json:"gross_amount"`
	OrderID       string              `json:"order_id"`
	Customer      PaymentCustomerData `json:"customer"`
	Items         []PaymentItem       `json:"items"`
	PaymentMethod int                 `json:"payment_method"`
	PaymentInfo   map[string]interface{}
}

type PaymentCustomerData struct {
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Phone     string `json:"Phone"`
}
