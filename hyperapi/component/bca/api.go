package bca

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"

	"github.com/mataharimall/hyperapi/model"
)

func (client *Client) GetAccessToken(request model.BCAAccessTokenRequest) (response *model.BCAAccessTokenResponse, err error) {
	url := client.BaseURL + client.AccessTokenUri
	method := http.MethodPost

	payload := new(bytes.Buffer)
	err = json.NewEncoder(payload).Encode(request)
	if err != nil {
		fmt.Println("[GetAccessToken] error encoding request: ", err)
		return nil, err
	}

	var req *http.Request
	req, err = http.NewRequest(method, url, payload)
	if err != nil {
		return nil, err
	}

	err = client.GenerateAndSetOauthSignature()
	if err != nil {
		return nil, errors.New("error in fetching token")
	}

	req.Header.Add("Content-type", "application/json")
	req.Header.Add("X-TIMESTAMP", client.TimeStamp)

	req.Header.Add("X-CLIENT-KEY", client.ClientId)
	req.Header.Add("X-SIGNATURE", client.SignatureOauth) // Asymmetric for Token request
	req.Header.Add("X-EXTERNAL-ID", client.ExternalId)

	b, _ := json.Marshal(request)
	fmt.Println("[GetAccessToken] reqBody: ", string(b))

	_client := http.DefaultClient
	resp, err := _client.Do(req)
	if err != nil {
		fmt.Println("[GetAccessToken] error making request: ", err)
		return response, err
	}
	defer resp.Body.Close()
	resBody, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("[GetAccessToken] error reading response body: ", err)
		return response, err
	}
	

	err = json.Unmarshal(resBody, &response)
	if err != nil {
		fmt.Println("[GetAccessToken] error decoding response: ", err)
		return response, err
	}
	return response, err
}

func (client *Client) PaymentStatus(request model.BCAPaymentStatusRequest) (response *model.BCAPaymentStatusResponse, err error) {
	url := client.BaseURL + client.PaymetStatusUri
	method := http.MethodPost

	payload := new(bytes.Buffer)
	err = json.NewEncoder(payload).Encode(request)
	if err != nil {
		return nil, err
	}

	var req *http.Request
	req, err = http.NewRequest(method, url, payload)
	if err != nil {
		return nil, err
	}

	q := req.URL.Query()
	req.URL.RawQuery = q.Encode()

	if client.AccessToken == "" {
		reqAccessToken := model.BCAAccessTokenRequest{GrantType: "client_credentials"}
		accessTokenResp, err := client.GetAccessToken(reqAccessToken)
		if err != nil {
			fmt.Println("[GetPaymentStatus] Error getting access token: ", err)
			return nil, err
		}
		client.AccessToken = accessTokenResp.AccessToken
	}
	reqBytes, err := json.Marshal(request)
	if err != nil {
		return nil, err
	}
	
	signatureService, err := client.GenerateServiceSignature(method, client.PaymetStatusUri, client.AccessToken, "", client.ClientSecret, reqBytes)
	if err != nil {
		fmt.Println("[GetPaymentStatus] Error getting service signature: ", err)
		return nil, err
	}
	client.SignatureService = signatureService
	req.Header.Add("Content-type", "application/json")
	req.Header.Add("X-TIMESTAMP", client.TimeStamp)
	req.Header.Add("Authorization", getAuthorizationHeaderByAccessToken(client.AccessToken))

	req.Header.Add("X-CLIENT-KEY", client.ClientId)
	req.Header.Add("CHANNEL-ID", client.ChannelId)
	req.Header.Add("X-PARTNER-ID", client.PartnerServiceId)
	req.Header.Add("X-SIGNATURE", client.SignatureService)
	req.Header.Add("X-EXTERNAL-ID", client.ExternalId)

	_client := http.DefaultClient
	resp, err := _client.Do(req)
	if err != nil {
		fmt.Println("[GetPaymentStatus] error making request: ", err)
		return response, err
	}
	defer resp.Body.Close()
	resBody, err := ioutil.ReadAll(resp.Body)
	fmt.Println("[GetPaymentStatus] Response from client: ", string(resBody))
	if err != nil {
		fmt.Println("[GetPaymentStatus] error reading response body: ", err)
		return response, err
	}

	err = json.Unmarshal(resBody, &response)
	if err != nil {
		fmt.Println("[GetPaymentStatus] error decoding response: ", err)
		return response, err
	}
	return response, err
}
