package ovo

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"

	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	config "github.com/spf13/viper"
)

// GetAccessToken : create access token required in calls like Direct Debit
// can also be used to get refresh token
func (client *Client) GetAccessToken(linkageToken string, request model.OvoAccessTokenRequest) (response *model.OvoAccessTokenResponse, err error) {
	url := client.BaseURL + fmt.Sprintf(accessTokenURI, client.Version)
	method := http.MethodPost
	
	payload := new(bytes.Buffer)
	err = json.NewEncoder(payload).Encode(request)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `GetAccessToken`, "[GetAccessToken.Api]")
		return
	}

	var req *http.Request
	req, err = http.NewRequest(method, url, payload)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `GetAccessToken`, "[GetAccessToken.Api]")
		return nil, err
	}
	q := req.URL.Query()
	req.URL.RawQuery = q.Encode()
	client.setAsymmetricSignature()

	req.Header.Add("Content-type", "application/json")
	req.Header.Add("X-TIMESTAMP", client.TimeStamp)
	if request.GrantType == string(GrantTypeAuthCode) {
		req.Header.Add("Authorization", getBearerAuthHeaderByToken(linkageToken))
	}

	req.Header.Add("X-CLIENT-KEY", client.ClientId)
	req.Header.Add("X-SIGNATURE", client.SignatureAsymmetric) // Asymmetric for Token request
	req.Header.Add("X-DEVICE-ID", client.DeviceId)
	req.Header.Add("X-EXTERNAL-ID", client.ExternalId)

	_client := http.DefaultClient
	resp, err := _client.Do(req)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `GetAccessToken`, "[GetAccessToken.Api]")
		return nil, err
	}
	defer resp.Body.Close()

	resBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `GetAccessToken`, "[GetAccessToken.Api]")
		return nil, err
	}
	err = json.Unmarshal(resBody, &response)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `GetAccessToken`, "[GetAccessToken.Api]")
		return nil, err
	}
	if response == nil {
		helper.Log(helper.ErrorLevelLog, `nil response`, "[GetAccessToken]", "GetAccessToken.Api")
		return nil, errors.New(`Something went wrong, please try later.`)
	}

	if response.ResponseCode != `2007400` {
		helper.Log(helper.ErrorLevelLog, response.ResponseMessage, "[GetAccessToken]", "GetAccessToken.Api")
		return response, errors.New(response.ResponseMessage)
	}
	return response, err
}

// GetSystemToken : create system token used by merchants for call like Refund API
func (client *Client) GetSystemToken(request model.OvoSystemTokenRequest) (response *model.OvoSystemTokenResponse, err error) {

	url := client.BaseURL + fmt.Sprintf(systemTokenURI, client.Version)
	method := http.MethodPost

	payload := new(bytes.Buffer)
	err = json.NewEncoder(payload).Encode(request)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `GetSystemToken`, "GetSystemToken.Api")
		return
	}

	var req *http.Request
	req, err = http.NewRequest(method, url, payload)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `GetSystemToken`, "GetSystemToken.Api")
		return
	}

	client.setAsymmetricSignature()

	req.Header.Add("Content-type", "application/json")
	req.Header.Add("X-TIMESTAMP", client.TimeStamp)

	req.Header.Add("X-CLIENT-KEY", client.ClientId)
	req.Header.Add("X-SIGNATURE", client.SignatureAsymmetric) // Asymmetric for Token request
	req.Header.Add("X-DEVICE-ID", client.DeviceId)
	req.Header.Add("X-EXTERNAL-ID", client.ExternalId)

	_client := http.DefaultClient
	resp, err := _client.Do(req)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `GetSystemToken`, "GetSystemToken.Api")
		return response, err
	}
	defer resp.Body.Close()
	resBody, err := ioutil.ReadAll(resp.Body)
	
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `GetSystemToken`, "GetSystemToken.Api")
		return response, err
	}
	err = json.Unmarshal(resBody, &response)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `GetSystemToken`, "GetSystemToken.Api")
		return response, err
	}
	if response == nil {
		helper.Log(helper.ErrorLevelLog, `nil response`, "[GetSystemToken]", "GetSystemToken.Api")
		return response, errors.New(`Something went wrong, please try later.`)
	}
	if response.ResponseCode != "2007300" {
		return response, errors.New(response.ResponseMessage)
	}
	return response, err
}

// SingleUseToken : Get Single Use token
func (client *Client) SingleUseToken(token, authCode string) (response *model.OvoSingleUseTokenResponse, err error) {

	url := client.BaseURL + singleUseTokenURI
	method := http.MethodPost

	var req *http.Request
	req, err = http.NewRequest(method, url, nil)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `SingleUseToken`, "SingleUseToken.Api")
		return
	}

	q := req.URL.Query()
	q.Add("grantType", string(GrantTypeAuthCode))
	q.Add("code", authCode)

	req.URL.RawQuery = q.Encode()
	timeStamp := getEpochCurrentTime()
	client.signature(method, req.URL.RequestURI(), timeStamp)
	req.Header.Add("Content-type", "application/json")
	req.Header.Add("Authorization", getBearerAuthHeaderByToken(token))
	req.Header.Add("time", timeStamp)

	req.Header.Add("client-id", client.ClientId)
	req.Header.Add("signature", client.Signature) //Use Asymmetric for Token request Use Symmetric for InitiatePayment, Balance Inquiry, Check Status, Account Binding, Account Unbinding
	req.Header.Add("X-DEVICE-ID", client.DeviceId)
	req.Header.Add("X-EXTERNAL-ID", client.ExternalId)

	_client := http.DefaultClient
	resp, err := _client.Do(req)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `SingleUseToken`, "SingleUseToken.Api")
		return response, err
	}
	defer resp.Body.Close()

	resBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `SingleUseToken`, "SingleUseToken.Api")
		return response, err
	}
	err = json.Unmarshal(resBody, &response)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `SingleUseToken`, "SingleUseToken.Api")
		return response, err
	}
	if response == nil {
		helper.Log(helper.ErrorLevelLog, `nil response`, "[SingleUseToken]", "SingleUseToken.Api")
		return response, errors.New(`Something went wrong, please try later.`)
	}
	return response, err
}

// BalanceInquiry : Check balance on OVO
func (client *Client) BalanceInquiry(request model.OvoBalanceInquiryRequest) (response *model.OvoBalanceInquiryResponse, err error) {
	url := client.BaseURL + fmt.Sprintf(balanceInquiryURI, client.Version)
	method := http.MethodPost
	payload := new(bytes.Buffer)
	err = json.NewEncoder(payload).Encode(request)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), `BalanceInquiry`, "BalanceInquiry.Api")
		return
	}

	var req *http.Request
	req, err = http.NewRequest(method, url, payload)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), `BalanceInquiry`, "BalanceInquiry.Api")
		return nil, err
	}

	client.setSymmetricSignature(method, req.URL.RequestURI(), client.AccessToken, request)

	req.Header.Add("Content-type", "application/json")
	req.Header.Add("X-TIMESTAMP", client.TimeStamp)

	req.Header.Add("Authorization", getBearerAuthHeaderByToken(client.AccessToken))
	req.Header.Add("X-PARTNER-ID", client.PartnerId)
	req.Header.Add("X-SIGNATURE", client.SignatureSymmetric) //Use Asymmetric for Token request Use Symmetric for InitiatePayment, Balance Inquiry, Check Status, Account Binding, Account Unbinding
	req.Header.Add("X-DEVICE-ID", client.DeviceId)
	req.Header.Add("X-EXTERNAL-ID", client.ExternalId)

	_client := http.DefaultClient
	resp, err := _client.Do(req)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), `BalanceInquiry`, "BalanceInquiry.Api")
		return nil, err
	}
	defer resp.Body.Close()

	out, _ := json.Marshal(request)
	fmt.Println("BalanceInquiry request: ", string(out))
	resBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), `BalanceInquiry reading response`, "BalanceInquiry.Api")
		return nil, err
	}

	err = json.Unmarshal(resBody, &response)
	fmt.Println("BalanceInquiry response: ", string(resBody))
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), `BalanceInquiry`, "BalanceInquiry.Api")
		return nil, err
	}
	if response == nil {
		helper.Log(helper.ErrorLevelLog, `nil response`, `BalanceInquiry`, "BalanceInquiry.Api")
		return nil, errors.New(`failed to get balance inquiry`) 
	}
	return response, nil
}

// Debit : Initiate a debit
func (client *Client) Debit(request model.OvoDebitRequest, callType string) (response *model.OvoDebitResponse, err error) {
	url := client.BaseURL + fmt.Sprintf(debitHostToHostURI, client.Version)
	method := http.MethodPost

	payload := new(bytes.Buffer)
	err = json.NewEncoder(payload).Encode(request)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[Debit]", "Debit.Api")
		return
	}
	
	var req *http.Request
	req, err = http.NewRequest(method, url, payload)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[Debit]", "Debit.Api")
		return
	}

	client.setSymmetricSignature(method, req.URL.RequestURI(), client.AccessToken, request)

	req.Header.Add("Content-type", "application/json")
	req.Header.Add("X-TIMESTAMP", client.TimeStamp)
	
	req.Header.Add("Authorization", getBearerAuthHeaderByToken(client.AccessToken))
	req.Header.Add("X-PARTNER-ID", client.PartnerId)
	req.Header.Add("X-SIGNATURE", client.SignatureSymmetric) //Use Asymmetric for Token request Use Symmetric for InitiatePayment, Balance Inquiry, Check Status, Account Binding, Account Unbinding
	req.Header.Add("X-DEVICE-ID", client.DeviceId)
	req.Header.Add("X-EXTERNAL-ID", client.ExternalId)
	
	_client := http.DefaultClient
	resp, err := _client.Do(req)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[Debit]", "Debit.Api")
		return response, err
	}
	defer resp.Body.Close()

	out, _ := json.Marshal(request)
	fmt.Println("Debit request for call : ", callType, " -  ", string(out))

	resBody, err := ioutil.ReadAll(resp.Body)
	fmt.Println("Debit response for call : ", callType, " -  ", string(resBody))
	
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[Debit]", "Debit.Api")
		return response, err
	}
	
	err = json.Unmarshal(resBody, &response)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[Debit]", "Debit.Api")
		return response, err
	}
	if response == nil {
		helper.Log(helper.ErrorLevelLog, `failed to debit`, `Debit`, "Debit.Api")
		return response, errors.New(`failed to Debit`) 
	}
	// success status code for 1st call and 2nd call are different
	if callType == `1` && response.ResponseCode != "2025400" {
		helper.Log(helper.ErrorLevelLog, `1st call response code:`+response.ResponseCode, "[Debit]", "Debit.Api.ResponseCode")
		return response, errors.New(`internal server error`)
	}

	if callType == `2` && response.ResponseCode != "2005400" {
		helper.Log(helper.ErrorLevelLog, `2nd call response Code:`+response.ResponseCode, "[Debit]", "Debit.Api.ResponseCode")
		return response, errors.New(`internal server error`)
	}
	response.PaymentWebview = fmt.Sprintf("%s?&action=%s&submissionType=redirect&destination=%s&client-id=%s&token=%s",
		response.WebRedirectUrl,
		response.AdditionalInfo.Action,
		config.GetString(`ovowallet.payment_rediret_url`),
		response.AdditionalInfo.ClientId,
		client.AccessToken)

	return response, err
}

// DebitStatus : inquiry about status of a debit
func (client *Client) DebitStatus(request model.OvoDebitStatusRequest) (response *model.OvoDebitStatusResponse, err error) {

	url := client.BaseURL + fmt.Sprintf(debitStatusURI, client.Version)
	method := http.MethodPost

	payload := new(bytes.Buffer)
	err = json.NewEncoder(payload).Encode(request)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[DebitStatus]", "DebitStatus.Api")
		return
	}

	var req *http.Request
	req, err = http.NewRequest(method, url, payload)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[DebitStatus]", "DebitStatus.Api")
		return
	}

	client.setSymmetricSignature(method, req.URL.RequestURI(), client.AccessToken, request)

	req.Header.Add("Content-type", "application/json")
	req.Header.Add("X-TIMESTAMP", client.TimeStamp)

	req.Header.Add("Authorization", getBearerAuthHeaderByToken(client.AccessToken))
	req.Header.Add("X-PARTNER-ID", client.PartnerId)
	req.Header.Add("X-SIGNATURE", client.SignatureSymmetric) //Use Asymmetric for Token request Use Symmetric for InitiatePayment, Balance Inquiry, Status, Account Binding/Unbinding
	req.Header.Add("X-DEVICE-ID", client.DeviceId)
	req.Header.Add("X-EXTERNAL-ID", client.ExternalId)

	_client := http.DefaultClient
	resp, err := _client.Do(req)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[DebitStatus]", "DebitStatus.Api")
		return response, err
	}
	defer resp.Body.Close()

	resBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[DebitStatus]", "DebitStatus.Api")
		return response, err
	}
	out, _ := json.Marshal(request)
	fmt.Println("Debit status request : ", string(out))
	fmt.Println("Debit status response : ", string(resBody))
	err = json.Unmarshal(resBody, &response)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[DebitStatus]", "DebitStatus.Api")
		return response, err
	}
	if response == nil {
		helper.Log(helper.ErrorLevelLog, `failed to debit status`, `DebitStatus`, "DebitStatus.Api")
		return response, errors.New(`failed to debit status`) 
	}

	return response, err
}

// DebitRefund : Refund to merchant
func (client *Client) DebitRefund(request model.OvoDebitRefundRequest) (response *model.OvoDebitRefundResponse, err error) {

	url := client.BaseURL + fmt.Sprintf(debitRefundURI, client.Version)
	method := http.MethodPost

	payload := new(bytes.Buffer)
	err = json.NewEncoder(payload).Encode(request)
	if err != nil {
		return
	}

	var req *http.Request
	req, err = http.NewRequest(method, url, payload)
	if err != nil {
		return
	}

	systemTokenResp, er := client.GetSystemToken(model.OvoSystemTokenRequest{GrantType: string(GrantTypeClientCred)})
	if er != nil {
		fmt.Println("[DebitRefund] error calling system token api", er)
		return nil, er
	}
	client.AccessToken = systemTokenResp.AccessToken

	client.setSymmetricSignature(method, req.URL.RequestURI(), client.AccessToken, request)

	req.Header.Add("Content-type", "application/json")
	req.Header.Add("X-TIMESTAMP", client.TimeStamp)

	req.Header.Add("Authorization", getBearerAuthHeaderByToken(client.AccessToken))
	req.Header.Add("X-PARTNER-ID", client.PartnerId)
	req.Header.Add("X-SIGNATURE", client.SignatureSymmetric) //Use Asymmetric for Token request Use Symmetric for InitiatePayment, Balance Inquiry, Check Status, Account Binding, Account Unbinding
	req.Header.Add("X-DEVICE-ID", client.DeviceId)
	req.Header.Add("X-EXTERNAL-ID", client.ExternalId)

	_client := http.DefaultClient
	resp, err := _client.Do(req)
	if err != nil {
		return response, err
	}
	defer resp.Body.Close()

	resBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return response, err
	}
	out, _ := json.Marshal(request)
	fmt.Println("Debit refund request: ", string(out))
	err = json.Unmarshal(resBody, &response)
	if err != nil {
		return response, err
	}
	if response == nil {
		helper.Log(helper.ErrorLevelLog, `failed to refund`, `DebitRefund`, "DebitRefund.Api")
		return response, errors.New(`failed to refund`) 
	}

	return response, err
}

func (client *Client) InitiatePayment(soNumber, ovoAccountPhone, ovoPointUsed string, amount int64) (directDebitResponse *model.OvoDebitResponse, pointsToUse int64, cashToUse int64, err error) {
	// balance inquiry
	directDebitResponse = new(model.OvoDebitResponse)
	pointsToUse, cashToUse = 0, 0
	balanceInquiryRequest := model.OvoBalanceInquiryRequest{
		AccountNo: ovoAccountPhone,
	}
	balanceInquiryResponse, err := client.BalanceInquiry(balanceInquiryRequest)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `InitiatePayment`, "InitiatePayment.Api")
		return nil, pointsToUse, cashToUse, err
	}
	if balanceInquiryResponse.ResponseCode == `4011101` || balanceInquiryResponse.ResponseCode == `4011100` {
		// if token invalid send payment init response as token invalid response
		directDebitResponse.ResponseCode = `4015401`
		directDebitResponse.ResponseMessage = `Invalid Token:Anda Tidak Memiliki Akses`
		return directDebitResponse, pointsToUse, cashToUse, errors.New(`access_token_err`) 
	}
	var availableBalance, availableBalancePoints float64

	if len(balanceInquiryResponse.AccountInfo) > 0 {
		for _, e := range balanceInquiryResponse.AccountInfo {
			if e.BalanceType == string(BalanceTypeCash) {
				availableBalance, _ = strconv.ParseFloat(e.AvailableBalance.Value, 64)
			}else if e.BalanceType == string(BalanceTypePoints) {
				availableBalancePoints, _ = strconv.ParseFloat(e.AvailableBalance.Value, 64)
			}
		}
	}

	// check access token, if empty create new
	if client.AccessToken == "" {
		accessTokenRequest := model.OvoAccessTokenRequest{
			GrantType:    string(GrantTypeRefreshToken),
			RefreshToken: client.RefreshToken,
		}
		accessTokenResponse, err := client.GetAccessToken("", accessTokenRequest)
		if err != nil {
			helper.Log(helper.ErrorLevelLog, err.Error(), `InitiatePayment`, "InitiatePayment.Api")
			return nil, pointsToUse, cashToUse, err
		}
		client.AccessToken = accessTokenResponse.AccessToken
	}

	amountStr := fmt.Sprintf("%.2f", float64(amount))
	// call direct debit with access token
	directDebitRequest := model.OvoDebitRequest{
		PartnerReferenceNo: soNumber,
		MerchantId:         client.MerchantID,
		ChargeToken:        DefaultChargeToken,
		Amount: model.OvoDebitAmount{
			Value: amountStr,
			Currency: model.OVO_CURRENCY_TEXT,
		},
	}
	paymentOption := []model.OvoDebitPayOption{}
	
	if ovoPointUsed == `1` {
		if amount <= int64(availableBalancePoints) {
			pointsToUse = amount
			cashToUse = 0
		}else{
			pointsToUse = int64(availableBalancePoints)
			cashToUse = amount - pointsToUse
		}
	}else{
		cashToUse = amount
		pointsToUse = 0
	}	

	if pointsToUse > 0 {
		paymentOption = append(paymentOption, model.OvoDebitPayOption{
			PayMethod: `POINTS`,
			TransAmount: model.OvoDebitAmount{
				Value:    fmt.Sprintf("%.2f", float64(pointsToUse)),
				Currency: model.OVO_CURRENCY_TEXT,
			},
		})
	}
	if cashToUse > 0 {
		if availableBalance < float64(cashToUse) {
			return nil, pointsToUse, cashToUse, fmt.Errorf("insufficient ovo balance")
		}
		paymentOption =append(paymentOption,  model.OvoDebitPayOption{
			PayMethod: `CASH`,
			TransAmount: model.OvoDebitAmount{
				Value:    fmt.Sprintf("%.2f", float64(cashToUse)),
				Currency: model.OVO_CURRENCY_TEXT,
			},
		})
	}
	directDebitRequest.PayOptionDetails = paymentOption
	directDebitResponse, err = client.Debit(directDebitRequest, `1`)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `InitiatePayment`, "InitiatePayment.Api")
		return nil, pointsToUse, cashToUse, err
	}
	
	return directDebitResponse, pointsToUse, cashToUse, nil
}

func (client *Client) CompleteDirectDebitPayment(authCode string, debitReq model.OvoDebitRequest) (response *model.OvoDebitResponse, err error) {
	// generate single access token
	singleUseTokenResponse, err := client.SingleUseToken(client.AccessToken, authCode)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `CompleteDirectDebitPayment`, "CompleteDirectDebitPayment.Api")
		return nil, err
	}
	if len(singleUseTokenResponse.Tokens) == 0 {
		helper.Log(helper.ErrorLevelLog, `single use token not found`, `CompleteDirectDebitPayment`, "CompleteDirectDebitPayment.Api")
		return nil, errors.New(`token not found`)
	}
	client.AccessToken = singleUseTokenResponse.Tokens[0].AccessToken
	// call direct debit with single use access token
	debitReq.MerchantId = client.MerchantID

	directDebitResponse, err := client.Debit(debitReq, `2`)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `CompleteDirectDebitPayment`, "CompleteDirectDebitPayment.Api")
		return nil, err
	}
	
	return directDebitResponse, nil
}

func (client *Client) LookUpPhoneNumber(phoneNumber string) (response *model.OvoLookUpPhoneNoResponse, err error) {
	url := client.BaseURL + lookUpPhoneNumberURI
	method := http.MethodGet

	var req *http.Request
	req, err = http.NewRequest(method, url, nil)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `LookUpPhoneNumber`, "LookUpPhoneNumber.Api")
		return
	}

	q := req.URL.Query()
	q.Add("phone", phoneNumber)
	req.URL.RawQuery = q.Encode()
	timeStamp := getEpochCurrentTime()
	client.signature(method, req.URL.RequestURI(), timeStamp)
	req.Header.Add("Content-type", "application/json")
	req.Header.Add("time", timeStamp)
	req.Header.Add("client-id", client.ClientId)
	req.Header.Add("signature", client.Signature)
	req.Header.Add("X-DEVICE-ID", client.DeviceId)
	req.Header.Add("X-EXTERNAL-ID", client.ExternalId)

	_client := http.DefaultClient
	resp, err := _client.Do(req)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `LookUpPhoneNumber`, "LookUpPhoneNumber.Api")
		return response, err
	}
	defer resp.Body.Close()
	resBody, err := ioutil.ReadAll(resp.Body)
	
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `LookUpPhoneNumber`, "LookUpPhoneNumber.Api")
		return response, err
	}
	fmt.Println("Look up response : ", string(resBody))
	err = json.Unmarshal(resBody, &response)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `LookUpPhoneNumber`, "LookUpPhoneNumber.Api")
		return response, err
	}
	if response == nil {
		helper.Log(helper.ErrorLevelLog, `lookup ovo error`, `LookUpPhoneNumber`, "LookUpPhoneNumber.Api")
		return response, errors.New(`error in lookup`) 
	}
	return response, err
}

func (client *Client) AccountBinding(request *model.OvoAccountBindingRequest) (response *model.OvoAccountBindingResponse, err error) {
	url := client.BaseURL + fmt.Sprintf(accountBindingURI, client.Version)
	method := http.MethodPost
	payload := new(bytes.Buffer)
	err = json.NewEncoder(payload).Encode(request)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `AccountBinding`, "AccountBinding.Api")
		return nil, err
	}

	var req *http.Request
	req, err = http.NewRequest(method, url, payload)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `AccountBinding`, "AccountBinding.Api")
		return nil, err
	}

	client.signatureForAccountBinding(method, req.URL.RequestURI(), request)

	req.Header.Add("Content-type", "application/json")
	req.Header.Add("X-TIMESTAMP", client.TimeStamp)

	req.Header.Add("X-PARTNER-ID", client.PartnerId)
	req.Header.Add("X-SIGNATURE", client.SignatureAsymmetric) // Use Asymmetric for Token request Use Symmetric for InitiatePayment, Balance Inquiry, Check Status, Account Binding, Account Unbinding
	req.Header.Add("X-DEVICE-ID", client.DeviceId)
	req.Header.Add("X-EXTERNAL-ID", client.ExternalId)

	_client := http.DefaultClient
	resp, err := _client.Do(req)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[AccountBinding]", "AccountBinding.Api")
		return nil, err
	}
	defer resp.Body.Close()
	out, _ := json.Marshal(request)
	fmt.Println("Account binding request: ", string(out))
	resBody, err := ioutil.ReadAll(resp.Body)
	
	fmt.Println("Account binding response : ", string(resBody))
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), string(resBody), "AccountBinding.Api")
		return nil, err
	}

	err = json.Unmarshal(resBody, &response)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[AccountBinding]", "AccountBinding.Api")
		return response, err
	}

	if response == nil {
		helper.Log(helper.ErrorLevelLog, `nil response`, "[AccountBinding]", "AccountBinding.Api")
		return response, errors.New(`Unable to bind account, please try later`)
	}

	if response.ResponseCode != `2000700` && response.ResponseMessage != `Success` {
		helper.Log(helper.ErrorLevelLog, response.ResponseMessage, "[AccountBinding]", "AccountBinding.Api")
		return response, errors.New(response.ResponseMessage)
	}
	
	response.ActivationWebview = fmt.Sprintf("%s?authType=%s&submissionType=redirect&destination=%s&action=%s&phoneNumber=%s&refId=%s&client-id=%s&token=%s",
		response.RedirectUrl,
		response.AdditionalInfo.QueryParams.AuthType,
		config.GetString(`ovowallet.binding_rediret_url`),
		response.AdditionalInfo.QueryParams.Action,
		response.AdditionalInfo.QueryParams.PhoneNumber,
		response.AdditionalInfo.QueryParams.RefId,
		client.ClientId,
		response.LinkageToken)

	return response, err
}

func (client *Client) AccountUnBinding(request *model.OvoAccountUnBindingRequest) (response *model.OvoAccountUnBindingResponse, err error) {

	url := client.BaseURL + fmt.Sprintf(accountUnBindingURI, client.Version)
	method := http.MethodPost
	payload := new(bytes.Buffer)
	err = json.NewEncoder(payload).Encode(request)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[AccountUnBinding]", "AccountUnBinding.Api")
		return
	}

	var req *http.Request
	req, err = http.NewRequest(method, url, payload)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[AccountUnBinding]", "AccountUnBinding.Api")
		return nil, err
	}

	client.setSymmetricSignature(method, req.URL.RequestURI(), client.AccessToken, request)

	req.Header.Add("Content-type", "application/json")
	req.Header.Add("X-TIMESTAMP", client.TimeStamp)
	req.Header.Add("Authorization", getBearerAuthHeaderByToken(client.AccessToken))

	req.Header.Add("X-PARTNER-ID", client.PartnerId)
	req.Header.Add("X-SIGNATURE", client.SignatureSymmetric) // Use Symmetric for Account Unbinding
	req.Header.Add("X-DEVICE-ID", client.DeviceId)
	req.Header.Add("X-EXTERNAL-ID", client.ExternalId)

	_client := http.DefaultClient
	resp, err := _client.Do(req)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[AccountUnBinding]", "AccountUnBinding.Api")
		return nil, err
	}
	defer resp.Body.Close()
	
	out, _ := json.Marshal(request)
	fmt.Println("Unbind request: ", string(out))

	resBody, err := ioutil.ReadAll(resp.Body)
	fmt.Println("Unbind response : ", string(resBody))
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[AccountUnBinding]", "AccountUnBinding.Api")
		return nil, err
	}

	err = json.Unmarshal(resBody, &response)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[AccountUnBinding]", "AccountUnBinding.Api")
		return nil, err
	}
	
	if response == nil {
		helper.Log(helper.ErrorLevelLog, `nil response`, "[AccountUnBinding]", "AccountUnBinding.Api")
		return nil, errors.New(`Unable to unlink, please try again later.`)
	}

	if response.ResponseCode !=  "2000900" {
		helper.Log(helper.ErrorLevelLog, `nil response`, "[AccountUnBinding]", "AccountUnBinding.Api")
		return response, errors.New(`Unable to unlink, please try again later`)
	}
	if response.AdditionalInfo.RedirectUrl != `` {
		response.WebviewURL = fmt.Sprintf("%s?authType=%s&submissionType=redirect&destination=%s&action=%s&phoneNumber=%s&client-id=%s&token=%s",
		response.AdditionalInfo.RedirectUrl,
		response.AdditionalInfo.QueryParams.AuthType,
		config.GetString(`ovowallet.unbinding_rediret_url`),
		response.AdditionalInfo.QueryParams.Action,
		response.AdditionalInfo.QueryParams.PhoneNumber,
		client.ClientId,
		response.AdditionalInfo.LinkageToken)
	}
	return response, err
}

func formatRequestHeader(r *http.Request) {
	fmt.Println("------------Request Headers-------------- ")
	var request []string
	// Add the request string
	url := fmt.Sprintf("%v %v %v", r.Method, r.URL, r.Proto)
	request = append(request, url)
	// Add the host
	request = append(request, fmt.Sprintf("Host: %v", r.Host))
	// Loop through headers
	for name, headers := range r.Header {
	  name = strings.ToLower(name)
	  for _, h := range headers {
		request = append(request, fmt.Sprintf("%v: %v", name, h))
	  }
	}
	// Return the request as a string
	 fmt.Println(strings.Join(request, "\n"))
}