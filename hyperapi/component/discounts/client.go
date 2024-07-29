package discounts

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
)

func New(baseURL, apiKey, bearer string) *Client {
	c := &Client{
		BaseURL: baseURL,
		APIKey:  apiKey,
		Bearer:  "Bearer",
	}
	return c
}

func (client *Client) newRequest(method string, url string, body *bytes.Buffer) (*http.Request, error) {
	var req *http.Request
	var err error

	req, err = http.NewRequest(method, url, body)
	if err != nil {
		return nil, err
	}

	if client.httpHandler != nil {
		req = httptest.NewRequest(method, url, body)
	}

	req.Header.Add("Content-Type", "application/vnd.api+json")
	req.Header.Add("Authorization", client.Bearer+" "+client.APIKey)

	if client.httpHandler != nil {
		client.wRes = httptest.NewRecorder()
		client.httpHandler(client.wRes, req)
	}
	return req, nil
}

func (client *Client) createParams(params Params) *bytes.Buffer {
	form := url.Values{}
	for k, v := range params {
		form.Add(k, v)
	}
	buf := &bytes.Buffer{}
	buf.WriteString(form.Encode())
	return buf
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
	
	if response.StatusCode == http.StatusUnauthorized {
		errS := errors.New("401")
		return nil, nil, errS
	}

	if response.StatusCode >= http.StatusInternalServerError {
		errS := errors.New("500")
		return nil, nil, errS
	}

	buf := &bytes.Buffer{}
	_, err = io.Copy(buf, response.Body)
	
	if err != nil {
		return nil, nil, err
	}
	data = buf.Bytes()
	return
}

func (client *Client) execRequest(method string, url string, body *bytes.Buffer) (data []byte, err error) {
	req, errReq := client.newRequest(method, url, body)
	if errReq != nil {
		return nil, errReq
	}
	fmt.Println("URL: ", req.URL.String())
	_, data, errResp := client.sendRequest(req)
	if errResp != nil {
		return nil, errResp
	}
	return data, nil
}

func (client *Client) getURL(name string, params ...string) (string, error) {
	var err error
	re := regexp.MustCompile(":[a-zA-Z0-9_]+")
	vars := re.FindAllString(domainMap[name], -1)
	if len(params) != len(vars) {
		return "", err
	}
	path, ok := domainMap[name]
	if !ok {
		return "", err
	}
	counter := 0
	for _, v := range vars {
		path = strings.Replace(path, v, params[counter], 2)
		counter = counter + 1
	}

	url := client.BaseURL + path
	return url, nil
}
