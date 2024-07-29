package ovo

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

//New : Constructor for OVO Client / App
func New(baseURL, apiKey, appID, mid, tid, merchantID, storeCode string) *Client {
    random := strconv.FormatInt(time.Now().Unix(), 10)

    c := &Client{
        BaseURL:    baseURL,
        APIKey:     apiKey,
        AppID:      appID,
        MID:        mid,
        TID:        tid,
        MerchantID: merchantID,
        StoreCode:  storeCode,
        Random:     random,
        LocaleID:   "en",
    }

    c.setAuthorizationKey()

    return c

}

func (client *Client) SetLocale(localeID string) {
    client.LocaleID = localeID
}

func (client *Client) setErrMessage(data map[string]map[string]string) {
    ErrMessage = data
}

func (client *Client) setAuthorizationKey() {
    stringToSign := []byte(client.AppID + client.Random)
    h := hmac.New(sha256.New, []byte(client.APIKey))
    h.Write(stringToSign)
    client.Hmac = fmt.Sprintf("%x", h.Sum(nil))
}

func (client *Client) newRequest(method, url string, body *bytes.Buffer) (*http.Request, error) {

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

    req.Header.Add("app-id", client.AppID)
    req.Header.Add("random", client.Random)
    req.Header.Add("hmac", client.Hmac)

    return req, nil
}

func (client *Client) sendRequest(timeout int, request *http.Request) (response *http.Response, data []byte, err error) {
    _client := http.DefaultClient
    if timeout > 0 {
        _client = &http.Client{Timeout: time.Duration(timeout) * time.Second}
    }
    response, err = _client.Do(request)
    if err != nil {
        err = TErr("ovo_unavailable_service", client.LocaleID)
        return
    }
    defer response.Body.Close()
    
    if response.StatusCode >= http.StatusInternalServerError {
        err = TErr("ovo_unavailable_service", client.LocaleID)
        return
    }
    buf := &bytes.Buffer{}
    _, err = io.Copy(buf, response.Body)
    
    if err != nil {
        err = TErr("ovo_invalid_response", client.LocaleID)
    }

    data = buf.Bytes()
    return
}

func (client *Client) execPOSRequest(timeout int, body *bytes.Buffer) (data []byte, err error) {
    url, _ := client.getURL("pos")
    return client.execRequest("POST", url, body, "application/json", timeout)
}

func (client *Client) execRequest(method, url string, body *bytes.Buffer, contentType string, timeout int) (data []byte, err error) {

    req, errReq := client.newRequest(method, url, body)

    if errReq != nil {
        return nil, errReq
    }

    req.Header.Add("Content-Type", contentType)
    fmt.Println("OVO DEBUG  ==== " + fmt.Sprintf("%v", req))
    _, data, errResp := client.sendRequest(timeout, req)

    if errResp != nil {
        return nil, errResp
    }
    return data, nil
}

func (client *Client) createPOSParams(params Request) (*bytes.Buffer, error) {
    params.Date = time.Now().Format("2006-01-02 15:04:05.999")
    params.MID = client.MID
    params.TID = client.TID
    params.MerchantID = client.MerchantID
    params.StoreCode = client.StoreCode
    params.Source = "POS"
    soNumber := params.TReq.InvoiceNo
    if soNumber != "" {
        // extract UNIX time from soNumber
        re := regexp.MustCompile(`\D`)
        sx := string(re.ReplaceAllString(soNumber, "")[0:10])
        x, _ := strconv.ParseInt(sx, 10, 64)
        tt := time.Unix(x, 0)
        // convert the date part to Batch number
        tmp, _ := strconv.Atoi(tt.Format("060102"))
        params.TReq.BatchNo = strconv.Itoa(tmp)
        // reduce the timestamp part to Ref number
        s := strconv.FormatInt(tt.Unix(), 10)
        params.RefNum = string(s[len(s)-6:])
    }
    b, err := json.Marshal(params)
    if err != nil {
        return nil, err
    }
    json := string(b)
    fmt.Println("OVO REQUEST <<<< " + json)
    buf := &bytes.Buffer{}
    buf.WriteString(json)
    return buf, nil
}

func (client *Client) createFormParams(params map[string]string) *bytes.Buffer {
    form := url.Values{}
    for k, v := range params {
        form.Add(k, v)
    }
    fmt.Println("OVO REQUEST <<<< " + fmt.Sprintf("%v", form))
    buf := &bytes.Buffer{}
    buf.WriteString(form.Encode())
    return buf
}

func (client *Client) getResponse(data []byte) (Response, error) {
    s := string(data[:])
    fmt.Println("OVO RESPONSE <<< " + s)
    var r Response
    err := json.Unmarshal(data, &r)
    fmt.Println("OVO PARSED   <<< " + fmt.Sprintf("%v", r))
    if err != nil {
        fmt.Println("OVO ERROR    <<< ", err)
        return r, errors.New("RTO - Please Check Your Connection")
    }
    r.ResponseMsg = "SUCCESS"
    if r.ResponseCode != "00" {
        err = TErr(r.ResponseCode, client.LocaleID)
        r.ResponseMsg = err.Error()
    }
    return r, err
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
    fmt.Println("OVO REQUEST <<<< " + url)
    return url, nil
}
