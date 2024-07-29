package nobu

import (
	"bytes"
	"crypto/md5"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"time"
)

func New(login, password, merchantId, storeId, posId, secretKey string, qrValidTime int, initURL, chargeURL, cancelURL, refundUrl string) *Client {
	c := &Client{
		Login: login,
		Password: password,
		MerchantId: merchantId,
		StoreId: storeId,
		PosId: posId,
		SecretKey: secretKey,
		QRValidTime: qrValidTime,
		InitURL: initURL,
		ChargeURL: chargeURL,
		CancelURL: cancelURL,
		RefundURL: refundUrl,
	}
	return c
}

func (client *Client) generateRequestSignature(params ...string) string {
	h := md5.New()
	for _, param := range params {
		io.WriteString(h, param)
	}
	return fmt.Sprintf("%x",h.Sum(nil))
}

func (client *Client) CreateParams(params interface{}) (*NobuRequest, *bytes.Buffer, error) {
	p, err := json.Marshal(params)
	if err != nil {
		return nil, nil, err
	}
	body := new(NobuRequest)
	body.Data = base64.StdEncoding.EncodeToString(p)
	b, err := json.Marshal(body)
	if err != nil {
		return nil, nil, err
	}
	buf := &bytes.Buffer{}
	buf.Write(b)
	return body, buf, nil
}

func (client *Client) newRequest(method string, url string, body *bytes.Buffer) (*http.Request, error) {

	var req *http.Request
	var err error
	if body == nil {
		req, err = http.NewRequest(method, url, nil)
	} else {
		req, err = http.NewRequest(method, url, body)
	}
	if err != nil {
		return nil, err
	}

	//Override request
	if client.httpHandler != nil {
	if body == nil {
		req = httptest.NewRequest(method, url, nil)
	} else {
		req = httptest.NewRequest(method, url, body)
	}
	}

	if method == "POST" {
		req.Header.Add("Content-Type", "application/json")
	}

	//Setup ResponseWriter recorder
	if client.httpHandler != nil {
		fmt.Println("Handler not nil again")
		client.wRes = httptest.NewRecorder()
		client.httpHandler(client.wRes, req)
	}

	return req, nil
}

func (client *Client) sendRequest(request *http.Request) (response *http.Response, data []byte, err error) {

	if client.httpHandler != nil {
		response = client.wRes.Result()
	} else {
		response, err = http.DefaultClient.Do(request)
	}

	if err != nil {
		return nil, nil, err
	}
	defer response.Body.Close()
	if response.StatusCode >= http.StatusInternalServerError {
		return nil, nil, errors.New("Bank services unavailable at the moment")
	}

	buf := &bytes.Buffer{}
	_, err = io.Copy(buf, response.Body)
	
	if err != nil {
		return nil, nil, errors.New("Received unknown response from Bank")
	}

	data = buf.Bytes()
	return
}

func (client *Client) execRequest(method string, url string, body *bytes.Buffer) (data []byte, err error) {
	req, errReq := client.newRequest(method, url, body)
	if errReq != nil {
		return nil, errReq
	}

	fmt.Println("Nobu DEBUG  ==== " + fmt.Sprintf("%v", req))
	_, data, errResp := client.sendRequest(req)

	if errResp != nil {
		return nil, errResp
	}
	return data, nil
}

func (client *Client) parseResponse(body []byte) (string, map[string]interface{}, error) {
	var res map[string]interface{}
	errU := json.Unmarshal(body, &res)
	if errU != nil {
		fmt.Println("Nobu error Unmarshal: ", errU, " - ",  string(body))
		return REQUEST_PARSE_FAILURE, nil, errU
	}

	dataBytes, err := base64.StdEncoding.DecodeString(res["data"].(string))
	if err != nil {
		fmt.Println("Nobu error DecodeString : ", err, " - ", res["data"].(string))
		return REQUEST_PARSE_FAILURE, nil, err
	}

	var response map[string]interface{}
	errU = json.Unmarshal(dataBytes, &response)
	if errU != nil {
		fmt.Println("Nobu error Unmarshal2 : ", errU, " - ", response)
		return REQUEST_PARSE_FAILURE, nil, errU
	}
	fmt.Println("Nobu Response : ", response)
	//Todo:XXX: Use decodeMessage Method here 
	code, ok := response["responseCode"].(string)
	if !ok {
		return REQUEST_PARSE_FAILURE, nil, errors.New("Unable to get response from Bank")
	}
	fmt.Println("NOBU RESPONSE | ", time.Now(), " | ", fmt.Sprintf("%v", response))
	if code != "211000" && code != "921000" {
		errMsg, ok := errorMap[code]
		if !ok {
			return code, response, errors.New("Received unknown response from Bank")
		}
		return code, response, errors.New("Bank responded with: '" + errMsg + "'")
	}
	return code, response, nil
}

func (client *Client) decodeMessage(bodyData string) (map[string]interface{}, error) {
	dataBytes, err := base64.StdEncoding.DecodeString(bodyData)
	if err != nil {
		fmt.Println("Nobu error 2:", err)
		return nil, err
	}

	var response map[string]interface{}
	err = json.Unmarshal(dataBytes, &response)
	if err != nil {
		fmt.Println("Nobu error 3:", err)
		return nil, err
	}

	return response, nil
}

/*Counterpart of HyperizeDokuResult
Parses Payment response acc To HPM DB Requirement
*/
func (client *Client) hyperizePaymentResult(nobuResult map[string]interface{}) map[string]interface{} {
    result := make(map[string]interface{})
	result[`vendor_payment_source`] = "NobuQR"
	if val, ok := nobuResult[`responseStatus`]; ok {
			result[`status_message`], _ = val.(string)
	}
	if val, ok := nobuResult[`responseCode`]; ok {
			result[`status_code`], _ = val.(string)
		if val != "211000" && val != `921000` {
			return result
		}
	}
	p, errM := json.Marshal(nobuResult[`data`])
	if errM != nil {
			return result
	}
	var detail PaymentDetails
	var details []PaymentDetails
	errM = json.Unmarshal(p, &detail)
	if errM != nil {
			errn := json.Unmarshal(p, &details)
			if errn != nil {
					return result
			}
			detail = details[0]
	}

	result[`vendor_payment_code`] = detail.RetRefNo
	result[`transaction_id`] = detail.PaymentRefNo
	result[`transaction_status`] = detail.PaymentStatus
	result[`transaction_time`] = detail.PaymentDate
	result[`bank`] = detail.IssuerID
	/*if detail.IssuerID != "" {
		if bank, okb := issuerBankMap[`issuerID`]; okb {
			result[`bank`] = bank
		}
	}*/
	return result
}

func (client *Client) HyperizeNotificationResult(req *NobuNotificationRequest) map[string]string {
	result := make(map[string]string)
	result[`vendor_payment_source`] = "NobuQR"
	result[`status_message`]        = req.PaymentStatus
	result[`status_code`]           = "211000"
	result[`vendor_payment_code`]   = req.RetRefNo
	result[`transaction_id`]        = req.PaymentRefNo
	result[`transaction_status`]    = req.PaymentStatus
	result[`transaction_time`]      = req.PaymentDate
	result[`bank`]                  = req.IssuerID
	return result
}
