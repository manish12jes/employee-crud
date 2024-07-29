package ovo

import (
    "fmt"
    "errors"
    "strconv"
)

func (client *Client) posRequest(typeCode, processingCode, customerID, invoiceNo string, amount int64) (*Response, error) {
    return client.posRequestWithTimeout(typeCode, processingCode, customerID, invoiceNo, amount,  0)
}

func (client *Client) posRequestWithTimeout(typeCode, processingCode, customerID, invoiceNo string, amount int64, timeout int) (*Response, error) {
    tReq := TxnReq{
        Phone: customerID,
        InvoiceNo: invoiceNo,
    }
    request := Request{
        Type: typeCode,
        ProcessingCode: processingCode,
        Amount: amount,
        TReq: tReq,
    }

    buf, encodeErr := client.createPOSParams(request)
    if encodeErr != nil {
        fmt.Println("OVO ERROR -1 <<< ", encodeErr)
        return nil, encodeErr
    }

    data, errReq := client.execPOSRequest(timeout, buf)
    if errReq != nil {
        fmt.Println("OVO ERROR  0 <<< ", errReq)
        return nil, errReq
    }

    r, parseErr := client.getResponse(data)

    return &r, parseErr
}

//CreateTransaction : Create Push to Pay / Scan to Pay Transaction
func (client *Client) CreateTransaction(customerID, invoiceNo string, amount int64) (*Response, error) {
    return client.posRequest("0200", "040000", customerID, invoiceNo, amount)
}

//CheckTransactionStatus : Check Push to Pay / Scan To Pay Transaction Status
func (client *Client) CheckTransactionStatus(customerID, invoiceNo string, amount int64) (*Response, error) {
    return client.posRequest("0100", "040000", customerID, invoiceNo, amount)
}

//VoidTransaction : Void Push To Pay / Scan To Pay Transaction
func (client *Client) VoidTransaction(customerID, invoiceNo string, amount int64) (*Response, error) {
    return client.posRequest("0200", "020040", customerID, invoiceNo, amount)
}

//ReverseTransaction : Reverse Push To Pay / Scan To Pay Transaction
func (client *Client) ReverseTransaction(customerID, invoiceNo string, timeout int) (*Response, error) {
    return client.posRequestWithTimeout("0400", "040000", customerID, invoiceNo, 0, timeout)
}

//CalculatePoints : Call loyalty-back's point calculation API (aka api#2)
func (client *Client) CalculatePoints(p2p *Response) (error) {
    if p2p == nil || p2p.Type != "0210" || p2p.ProcessingCode != "040000" || p2p.ResponseCode != "00" || p2p.TReq == nil {
        fmt.Println("OVO ERROR CA <<< " + fmt.Sprintf("%v", p2p))
        return errors.New("Unable to accrue OVO loyalty points")
    }

    url, err := client.getURL("calc_points", p2p.TReq.Phone)
    if err != nil {
        return err
    }

    amtStr := strconv.FormatInt(p2p.Amount, 10)
    buf := client.createFormParams(map[string]string{
        "merchant_id": client.MerchantID,
        "store_id": client.StoreCode,
        "transaction_amount": amtStr,
        "transaction_amount_eligible": amtStr,
        "transaction_date": p2p.Date,
        "merchant_invoice": p2p.TReq.InvoiceNo,
        "approval_code": p2p.ApprovalCode,
    })

    data, errReq := client.execRequest("PUT", url, buf, "application/x-www-form-urlencoded", 0)
    if errReq != nil {
        fmt.Println("OVO ERROR CB <<< ", errReq)
        return errReq
    }
    s := string(data[:])
    fmt.Println("OVO RESPONSE <<< " + s)

    return nil
}
