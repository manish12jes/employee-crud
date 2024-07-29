package mmpayment

import (
    "bytes"
    "encoding/json"
)

//GetListPayments : Get List Payment
func (client *Client) GetListPayments() ([]byte, error) {
    url, err := client.getURL("list_payment")

    if err != nil {
        return nil, err
    }

    data, errReq := client.execRequest("GET", url, nil)
    if errReq != nil {
        return nil, errReq
    }

    return data, nil
}

//GetStatusPayment : Get Status Payment
func (client *Client) GetStatusPayment(orderID string) ([]byte, error) {
    url, err := client.getURL("check_status", orderID)

    if err != nil {
        return nil, err
    }

    data, errReq := client.execRequest("GET", url, nil)
    if errReq != nil {
        return nil, errReq
    }

    return data, nil
}

//CreatePayment : Create Payment
func (client *Client) CreatePayment(request interface{}) ([]byte, error) {

    url, err := client.getURL("create_payment")
    if err != nil {
        return nil, err
    }

    jsonByte, errJSON := json.Marshal(request)
    if errJSON != nil {
        return nil, err
    }

    buf := &bytes.Buffer{}
    buf.Write(jsonByte)

    data, errReq := client.execRequest("POST", url, buf)

    if errReq != nil {
        return nil, errReq
    }

    return data, nil
}
