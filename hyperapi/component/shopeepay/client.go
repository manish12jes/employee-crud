package shopeepay

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"time"

	config "github.com/spf13/viper"

	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
)

type Client struct {
	ClientId string
	Url string
	StatusApiUrl string
	SecretKey string
	handler http.Client
}

type ShopeePayCOResponse struct {
	Order struct {
		InvoiceNumber string `json:"invoice_number"`
		Currency string `json:"currency"`
		Amount int64 `json:"amount"`
	}`json:"order"`
	ShopeepayConfiguration struct {
		MerchantExtId string `json:"merchant_ext_id"`
		StoreExtId string `json:"store_ext_id"`
	} `json:"shopeepay_configuration"`
	ShopeepayPayment struct {
		RedirectUrlHttp string `json:"redirect_url_http"`
		Status string `json:"status"`
	} `json:"shopeepay_payment"`
}

func New() *Client {
	return &Client{
		ClientId: config.GetString("payment.shopeepay.client_id"),
		Url: config.GetString("payment.shopeepay.order_api_url"),
		StatusApiUrl: config.GetString("payment.shopeepay.status_api_url"),
		SecretKey: config.GetString("payment.shopeepay.secret_key"),
		handler: http.Client{},
	}
}

func (client *Client) CreateOrder(soNumber, clientId string, total float64) (string, error){
	var callbackUrl = config.GetString("payment.shopeepay.andriod_callback_url")
	if clientId == `hyper_ios_phone` {
		callbackUrl = config.GetString("payment.shopeepay.ios_callback_url")
	}
	
	var reqParams = map[string]interface{}{
		`order` : map[string]interface{}{
			`invoice_number` : soNumber,
			`amount` : int64(total),
			`expired_time` : config.GetInt("payment.shopeepay.payment_expire_time"),
			`callback_url` : callbackUrl,
		},
	}
	fmt.Println("ShopeePay order request: "," | ",time.Now(), " | ", reqParams)
	response, err := client.execOrderRequest(reqParams)
	if err != nil {
		fmt.Println("Error ShopeePay : ", time.Now(), " | ", err, " | ", soNumber)
		return "", errors.New("Error while creating order. Please try again.")
	}
	err = client.validateCOResponse(soNumber, response)
	if err != nil {
		return "", err
	}
	return response.ShopeepayPayment.RedirectUrlHttp, nil
}


func (client *Client) execOrderRequest(reqParams map[string]interface{}) (*ShopeePayCOResponse, error){
	if reqParams == nil {
		return nil, errors.New(`Request parameters can not be empty`)
	}
	reqBytes, err := json.Marshal(reqParams)
	if err != nil {
		return nil, err
	}

	hashStr := sha256.Sum256(reqBytes)
	var hashByte []byte  = hashStr[:] 
	digest :=  base64.StdEncoding.EncodeToString(hashByte)

	reqTarget := config.GetString("payment.shopeepay.request_path")
	reqTime := time.Now().Add(time.Duration(-7) * time.Hour).Format(`2006-01-02T15:04:05Z`)
	reqId := helper.RandomString(15)

	reqSignature := getSignature(client.ClientId, reqId, reqTime, reqTarget, digest, client.SecretKey)

	request, err := http.NewRequest(`POST`, client.Url, bytes.NewBuffer(reqBytes))
	if err != nil {
		return nil, err
	}
	request.Header.Set(`Content-Type`,`application/json`)
	request.Header.Set(`Client-Id`, client.ClientId)
	request.Header.Set(`Request-Id`, reqId)
	request.Header.Set(`Request-Timestamp`, reqTime)
	request.Header.Set(`Signature`, reqSignature)

	resp, err := client.handler.Do(request)
	if err != nil {
		return nil, err
	}
	
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	var response = ShopeePayCOResponse{}
	err = json.Unmarshal(body, &response)
	fmt.Println("ShopeePay order response : ", time.Now(), " | ",  string(body))
	if err != nil {
		return nil, err
	}
	return &response, nil
}

func getSignature(clientId, reqId, reqTime, reqTarget, digest, secretKey string) string{
	signString := "Client-Id:"+clientId + "\n"
	signString = signString + "Request-Id:" + reqId + "\n"
	signString = signString + "Request-Timestamp:" + reqTime + "\n"
	signString = signString + "Request-Target:" + reqTarget + "\n"
	signString = signString + "Digest:" + digest
	h := hmac.New(sha256.New, []byte(secretKey))
    h.Write([]byte(signString))
	return "HMACSHA256=" + base64.StdEncoding.EncodeToString(h.Sum(nil))
}

func (client *Client) validateCOResponse(soNumber string, response *ShopeePayCOResponse) error{
	if response.ShopeepayPayment.Status != `SUCCESS` {
		return errors.New("Payment failed please try again!")
	}else if response.Order.InvoiceNumber != soNumber {
		return errors.New("Invalid order in response")
	}
	return nil
}

func (client *Client) ValidateNotification(signature, clientId, requestId, responseTime string, byteReq []byte) error {
	if client.ClientId != clientId {
		return errors.New("Invalid client id")
	}
	hashStr := sha256.Sum256(byteReq)
	var hashByte []byte  = hashStr[:] 
	digest :=  base64.StdEncoding.EncodeToString(hashByte)
	reqTarget := config.GetString(`payment.shopeepay.notification_path`)
	signatureComputed := getSignature(clientId, requestId, responseTime, reqTarget, digest, client.SecretKey)
	if signature != signatureComputed {
		return errors.New("Invalid signature")
	}
	return nil
}

func (client *Client) GetOrderStatus(soNumber string) (model.ShopeePayNotification, error) {
	response := model.ShopeePayNotification{}
	reqTarget := config.GetString("payment.shopeepay.status_api_req_path")
	reqTarget = reqTarget + "/" + soNumber
	reqTime := time.Now().Add(time.Duration(-7) * time.Hour).Format(`2006-01-02T15:04:05Z`)
	reqId := helper.RandomString(15)

	signString := "Client-Id:"+ client.ClientId + "\n"
	signString = signString + "Request-Id:" + reqId + "\n"
	signString = signString + "Request-Timestamp:" + reqTime + "\n"
	signString = signString + "Request-Target:" + reqTarget
	h := hmac.New(sha256.New, []byte(client.SecretKey))
    h.Write([]byte(signString))
	reqSignature :=  "HMACSHA256=" + base64.StdEncoding.EncodeToString(h.Sum(nil))
	url := client.StatusApiUrl + "/" + soNumber
	request, err := http.NewRequest(`GET`, url, nil)
	if err != nil {
		return response, err
	}
	request.Header.Set(`Content-Type`,`application/json`)
	request.Header.Set(`Client-Id`, client.ClientId)
	request.Header.Set(`Request-Id`, reqId)
	request.Header.Set(`Request-Timestamp`, reqTime)
	request.Header.Set(`Signature`, reqSignature)

	resp, err := client.handler.Do(request)
	if err != nil {
		return response, err
	}
	
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)
	err = json.Unmarshal(body, &response)
	fmt.Println("ShopeePay Response status API: ", time.Now(), " | ",  string(body))
	if err != nil {
		return response, err
	}
	return response, nil
}