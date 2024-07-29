package doku

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"time"
)

func New(baseURL string, mallId string, mercChain string, sharedKey string, pubKey string) *Client {
	c := &Client{
		BaseURL: baseURL,
		MallId: mallId,
		MercChain: mercChain,
		SharedKey: sharedKey,
		PubKey: pubKey,
	}
	return c
}

func (client *Client) createParams(params interface{}) (*bytes.Buffer, error) {
	b, err := json.Marshal(params)
	if err != nil {
		return nil, err
	}
	json := string(b)
	fmt.Println("DOKU REQUEST  | ", time.Now(), " | ", json)
	form := url.Values{}
	form.Add("data", json)
	buf := &bytes.Buffer{}
	buf.WriteString(form.Encode())
	return buf, nil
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

    if method == "POST" || method == "PUT" {
        req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
    }

    //Setup ResponseWriter recorder
    if client.httpHandler != nil {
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

    fmt.Println("DOKU DEBUG  ==== " + fmt.Sprintf("%v", req))
    _, data, errResp := client.sendRequest(req)

    if errResp != nil {
        return nil, errResp
    }
    return data, nil
}

func (client *Client) getURL(name string, params ...string) (string, error) {

    re := regexp.MustCompile(":[a-zA-Z0-9_]+")
    vars := re.FindAllString(domainMap[name], -1)
    if len(params) != len(vars) {
        return "", errors.New("Unidentified Request")
    }

    path, ok := domainMap[name]
    if !ok {
        return "", errors.New("Unidentified Request")
    }
    counter := 0
    for _, v := range vars {
        path = strings.Replace(path, v, params[counter], 2)
        counter = counter + 1
    }

    url := client.BaseURL + path
    return url, nil
}

func (client *Client) parseResponse(body []byte) (map[string]interface{}, error) {
	var response map[string]interface{}
	json.Unmarshal(body, &response)
    code, ok := response["res_response_code"].(string)
	if !ok {
		return nil, errors.New("Unable to get response from Bank")
	}
	fmt.Println("DOKU RESPONSE | ", time.Now(), " | ", fmt.Sprintf("%v", response))
	if code != "0000" {
		errMsg, ok := errorMap[code]
		if !ok {
			return nil, errors.New("Received unknown response from Bank")
		}
		return nil, errors.New("Bank responded with: '" + errMsg + "'")
	}
	return response, nil
}
