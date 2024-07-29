package doku

import (
	"bytes"
	"crypto/sha1"
	"fmt"
    "time"
	"strings"
	"regexp"
	//"errors"
)

func (client *Client) Payment(token DokuTokenData, address, deviceId string) (map[string]interface{}, error) {
	url, err := client.getURL("charge")
	if err != nil {
		return nil, err
	}

	// verify previous hash
	/*expectedHash := client.WordHashForParams(token.Amount, token.SoNumber, "360", deviceId)
	if expectedHash != token.DokuHash {
		return nil, errors.New("Amount doesn't match the cart value")
	}*/

	ts := time.Now().Format("20060102150405")
	params := new(DokuChargeParams)
	params.MallId = client.MallId
	params.MercChain = client.MercChain
	params.Currency = "360"
	params.PCurrency = "360"
	params.DateTime = ts
	params.SessionId = client.wordHashForString(ts)
	params.Amount = token.Amount
	params.PAmount = token.Amount
	params.SoNumber = token.SoNumber
	params.Name = token.Name
	params.Channel = token.Channel
	params.Email = token.Email
	params.Phone = token.Phone
	params.Address = client.userAddressForRequest(address)
	params.Token = token.TokenId
	params.DokuHash = client.WordHashForParams(token.Amount, token.SoNumber, "360", token.TokenId, token.PairingCode, token.DeviceId)

	buf, errP := client.createParams(params)
    if errP != nil {
        return nil, errP
    }

	data, errReq := client.execRequest("POST", url, buf)
    if errReq != nil {
        return nil, errReq
    }

	out, errParse := client.parseResponse(data)
    if errParse != nil {
        return nil, errParse
    }

    return out, nil
}

func (client *Client) wordHashForBytes(data []byte) (string) {
	h := sha1.New()
	h.Write(data)
	bs := h.Sum(nil)
	return fmt.Sprintf("%x", bs)
}

func (client *Client) wordHashForString(data string) (string) {
	return client.wordHashForBytes([]byte(data))
}

func (client *Client) WordHashForParams(amountStr, soNumber string, parts ...string) (string) {
	var buffer bytes.Buffer
	buffer.WriteString(amountStr)
	buffer.WriteString(client.MallId)
	buffer.WriteString(client.SharedKey)
	buffer.WriteString(soNumber)
	fmt.Println("DOKU WORD | Amount |", amountStr)
	fmt.Println("DOKU WORD | MallId |", client.MallId)
	fmt.Println("DOKU WORD | Txn-Id |", soNumber)
	for i, part := range parts {
		buffer.WriteString(part)
		fmt.Printf("DOKU WORD | Part%2d | %s\n", (i+1), part)
	}
	out := client.wordHashForBytes(buffer.Bytes())
	fmt.Println("DOKU WORD | Final  |", out)
	return out;
}

func (client *Client) userAddressForRequest(address string) (string) {
	reg, err := regexp.Compile("[^a-zA-Z0-9.,\\s]+")
        if err != nil {
                return "address"
	}
	if len(address) > 100 {
		address = strings.Trim(address[0:99], " ")
	}
        return reg.ReplaceAllString(address, "")
}
