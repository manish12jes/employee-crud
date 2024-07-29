package mmpayment

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
)

//New : Constructor for Payment Client / App
func New(baseURL, apiKey, bearer string) *Client {

    c := &Client{
        BaseURL:  baseURL,
        APIKey:   apiKey,
        Bearer:   bearer,
        LocaleID: "en",
    }

    return c

}

//SetLocale : Setting locale for translation
func (client *Client) SetLocale(localeID string) {
    client.LocaleID = localeID
}

func (client *Client) setErrMessage(data map[string]map[string]string) {
    ErrMessage = data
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

    /*if method == "POST" || method == "PUT" {
        req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
    }*/

    req.Header.Add("Content-Type", "application/json")
    req.Header.Add("Authorization", client.Bearer+" "+client.APIKey)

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
        err = TErr("unavailable_service", client.LocaleID)
        return
    }
    defer response.Body.Close()
    
    if response.StatusCode >= http.StatusInternalServerError {
        err = TErr("unavailable_service", client.LocaleID)
        return
    }

    buf := &bytes.Buffer{}
    _, err = io.Copy(buf, response.Body)
    
    if err != nil {
        err = TErr("invalid_response", client.LocaleID)
    }

    data = buf.Bytes()
    return
}

func (client *Client) execRequest(method string, url string, body *bytes.Buffer) (data []byte, err error) {

    req, errReq := client.newRequest(method, url, body)

    if errReq != nil {
        return nil, errReq
    }

    _, data, errResp := client.sendRequest(req)

    if errResp != nil {
        return nil, errResp
    }
    return data, nil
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

func (client *Client) getURL(name string, params ...string) (string, error) {

    re := regexp.MustCompile(":[a-zA-Z0-9_]+")
    vars := re.FindAllString(domainMap[name], -1)
    if len(params) != len(vars) {
        return "", TErr("unidentified_request", client.LocaleID)
    }

    path, ok := domainMap[name]
    if !ok {
        return "", TErr("unidentified_request", client.LocaleID)
    }
    counter := 0
    for _, v := range vars {
        path = strings.Replace(path, v, params[counter], 2)
        counter = counter + 1
    }

    url := client.BaseURL + path
    return url, nil
}
