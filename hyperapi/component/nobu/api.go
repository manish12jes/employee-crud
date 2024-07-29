package nobu

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	config "github.com/spf13/viper"
)

func (client *Client) DecodeNotificationRequest (params NobuRequest) (*NobuNotificationRequest, error) {

	msg, err := client.decodeMessage(params.Data)
        if err != nil {
                return nil, err
        }

	p, errM := json.Marshal(msg)
        if errM != nil {
                return nil, errM
        }
	var NotificationMsg NobuNotificationRequest
	err = json.Unmarshal(p, &NotificationMsg)
        if err != nil {
                fmt.Println("Nobu error:", err)
                return nil, err
        }

	fmt.Println("Nobu Notifi Callback REQUEST | ", time.Now(), " | TransactionNo : ", NotificationMsg.TransNo, " | Amount: ", NotificationMsg.Amount, " | req: ", fmt.Sprintf("%v", params))
//	fmt.Println("Nobu DEBUG==== " + fmt.Sprintf("%v", NotificationMsg))
	return &NotificationMsg, nil
}

func (client *Client) ValidateCredentials(req *NobuNotificationRequest) error {

	expectedSignature := client.generateRequestSignature(req.Login, req.Password, req.TransNo, req.RefNo, strconv.Itoa(req.Amount), req.PaymentStatus, req.PaymentRefNo, req.PaymentDate, req.IssuerID, req.RetRefNo, client.SecretKey)
	if req.Login != client.Login || req.Password != client.Password || req.Signature != expectedSignature {
		return errors.New("Invalid Credentials")
	}
	return nil
}

func (client *Client) CancelQR(params *NobuCancelQRParams) (*NobuCancelQRResponse, error) {

	params.Login = client.Login
	params.Password = client.Password
	params.MerchantId = client.MerchantId
	params.StoreId = client.StoreId
	params.RefNo = ""
	params.Signature = client.generateRequestSignature(client.Login, client.Password, client.MerchantId, client.StoreId, params.TransNo, params.RefNo, strconv.Itoa(params.Amount), params.QrisData, client.SecretKey)

	fmt.Println("Nobu REQUEST | ", time.Now(), " | ", "transactionNo : ", params.TransNo, " | ", "Cancellation")
	_, buf, errP := client.CreateParams(params)
	if errP != nil {
		return nil, errP
	}

	data, errReq := client.execRequest("POST", client.CancelURL, buf)
	if errReq != nil {
		return nil, errReq
	}

	_, out, errParse := client.parseResponse(data)
	if errParse != nil {
		return nil, errParse
	}

	p, errM := json.Marshal(out)
        if errM != nil {
                return nil, errM
        }
	var QRCancelResponse NobuCancelQRResponse
	errU := json.Unmarshal(p, &QRCancelResponse)
        if errU != nil {
                fmt.Println("Nobu error:", errU)
                return nil, errU
        }
	QRCancelResponse.CancellationTime = time.Now()
	return &QRCancelResponse, nil
}

func (client *Client) GenerateQRData(soNumber string, amount float64) (*NobuGenQRResponse, error) {

	params := new(NobuGenQRParams)
	params.Login = client.Login
	params.Password = client.Password
	params.MerchantId = client.MerchantId
	params.StoreId = client.StoreId
	params.PosId = client.PosId
	params.TransNo = soNumber
	params.RefNo = ""
	params.Amount = int(amount)
	params.QRValidTime = client.QRValidTime
	params.Signature = client.generateRequestSignature(client.Login, client.Password, client.MerchantId, client.StoreId, client.PosId, soNumber, params.RefNo, fmt.Sprintf("%.00f", amount), strconv.Itoa(client.QRValidTime), client.SecretKey)

	fmt.Println("Nobu REQUEST | ", time.Now(), " | ", "transactionNo : ", params.TransNo, " | ", "amount : ", fmt.Sprintf("%.00f", amount), " | ", "signature : ", params.Signature)
	_, buf, errP := client.CreateParams(params)
	if errP != nil {
		return nil, errP
	}

	data, errReq := client.execRequest("POST", client.InitURL, buf)
	if errReq != nil {
		return nil, errReq
	}

	_, out, errParse := client.parseResponse(data)
	if errParse != nil {
		return nil, errParse
	}
	//@FIXME:Create a function to Hyperize response
	p, errM := json.Marshal(out)
	if errM != nil {
			return nil, errM
	}
	var QRresponse NobuGenQRResponse
	errU := json.Unmarshal(p, &QRresponse)
	if errU != nil {
		fmt.Println("Nobu error:", errU)
		return nil, errU
	}
	QRresponse.CreatedTime    = time.Now()
	QRresponse.ExpirationTime = QRresponse.CreatedTime.Add(time.Second * time.Duration(client.QRValidTime))
	return &QRresponse, nil
}

func (client *Client) Payment(paymentParams map[string]string) (map[string]interface{}, error) {

	soNumber := paymentParams[`soNumber`]
	params := new(NobuQRChargeParams)
	params.Login = client.Login
	params.Password = client.Password
	params.MerchantId = client.MerchantId
	params.StoreId = client.StoreId
	params.PosId = client.PosId
	params.TransNo = soNumber
	params.Signature = client.generateRequestSignature(client.Login, client.Password, client.MerchantId, client.StoreId, client.PosId, soNumber, client.SecretKey)
	//out, err := client.checkPayment(params)
	_, out, err := client.executePaymentRequest(params)
	out = client.hyperizePaymentResult(out)
	return out, err
}

func (client *Client) checkPayment(params *NobuQRChargeParams) (map[string]interface{}, error) {
	
	delay   := config.GetInt(`payment.nobu.check_status_interval`)
	timeout := config.GetInt(`payment.nobu.qr_valid_time`)
	var (
		resCode string
		out map[string]interface{}
		err error
	)
	for timeout > 0 {
		time.Sleep(time.Duration(delay) * time.Second)
		timeout = timeout - delay
		resCode, out, err = client.executePaymentRequest(params)
		if resCode == "921000" {
			return out, nil
		} 
	}
	return out, err
}

func (client *Client) executePaymentRequest(params *NobuQRChargeParams) (string, map[string]interface{}, error) {

	fmt.Println("Nobu REQUEST | ", time.Now(), " | ", "transactionNo : ", params.TransNo, " | ", "signature : ", params.Signature)
	_, buf, errP := client.CreateParams(params)
	if errP != nil {
		return REQUEST_PARSE_FAILURE, nil, errP
	}

	data, errReq := client.execRequest("POST", client.ChargeURL, buf)
	if errReq != nil {
		return REQUEST_PARSE_FAILURE, nil, errReq
	}

	resCode, out, err := client.parseResponse(data)
	return resCode, out, err
}

func (client *Client) Refund(refundPayment *model.PaymentRefund) (string, map[string]interface{}, error) {
	amount := strconv.FormatFloat(refundPayment.TotalAmount, 'f', 0, 64)
	PaymentRefNo := helper.FromNullString(refundPayment.TransactionId)
	IssuerID := helper.FromNullString(refundPayment.BankName)
	RetRefNo := helper.FromNullString(refundPayment.VendorPaymentCode)
	refundParams := NobuRefundRequest{
		Login: 			client.Login,
		Password:		client.Password,
		MerchantId:		client.MerchantId,
		StoreId:		client.StoreId,
		PosId:			client.PosId,
		TransNo:		refundPayment.SoNumber,
		RefNo:			"",
		Amount:			int(refundPayment.TotalAmount),
		PaymentRefNo:	PaymentRefNo,
		IssuerID:		IssuerID,
		RetRefNo:		RetRefNo,
		Signature:    	client.generateRequestSignature(client.Login, client.Password, client.MerchantId, client.StoreId, client.PosId, refundPayment.SoNumber, "" , amount, PaymentRefNo, IssuerID, RetRefNo, client.SecretKey),
	}
	_, buf, err :=client.CreateParams(refundParams)
	if err != nil {
		return REQUEST_PARSE_FAILURE, nil, err
	}
	data, err := client.execRequest("POST", client.RefundURL, buf)
	if err != nil {
		return REQUEST_PARSE_FAILURE, nil, err
	}
	return client.parseResponse(data)
}
