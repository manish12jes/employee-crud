package discounts

import (
	"bytes"
	"encoding/json"
	"fmt"

	"github.com/mataharimall/hyperapi/helper"
)

func (client *Client) Login(request AuthRequest) ([]byte, error) {
	url, err := client.getURL("login")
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

func (client *Client) ApplyDiscount(request interface{}) ([]byte, error) {
	url, err := client.getURL("apply")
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

	helper.Log(helper.InfoLevelLog, fmt.Sprintf("Request: %s  Response: %s Err: %v", string(jsonByte), string(data), errReq), "DiscountService", "ApplyDiscount")

	if errReq != nil {
		return nil, errReq
	}

	return data, nil
}

func (client *Client) CancelDiscount(request interface{}) ([]byte, error) {
	url, err := client.getURL("cancel")
	if err != nil {
		return nil, err
	}

	jsonByte, errJSON := json.Marshal(request)
	if errJSON != nil {
		return nil, err
	}

	buf := bytes.NewBuffer(jsonByte)
	data, errReq := client.execRequest("DELETE", url, buf)
	if errReq != nil {
		helper.Log(helper.ErrorLevelLog, errReq.Error(), "discounts.CancelDiscount", "errReq")
		return nil, errReq
	}

	return data, nil
}
