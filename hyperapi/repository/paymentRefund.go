package repository

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
	"github.com/midtrans/midtrans-go/coreapi"
	config "github.com/spf13/viper"
)

func RefundPayments() {
	dbHandle := service.NewDBHandler()
	refundPayments, err := dbHandle.GetRefundTransactions()
	if err != nil {
		return
	}
	if len(refundPayments) <= 0 {
		return
	}
	for _, refundPayment := range refundPayments {
		paymentMethod := refundPayment.PaymentMethod
		paymentMethodInt, _ := strconv.Atoi(paymentMethod)

		// Check for complete refund 
		// if complete refind fetch final amount value(actual paid by customet) 
		if refundPayment.RefundType == model.Complete {
			finalAmount := dbHandle.OrderPaidAmount(refundPayment.SoNumber)
			if finalAmount != 0 {
				refundPayment.TotalAmount = finalAmount
			}else {
				helper.Log(helper.InfoLevelLog, `Complete refund : amount is 0`, `CompleteRefund`, "ResponseId-"+refundPayment.Id)
				continue
			}
		}

		switch paymentMethodInt {
		case model.PAYMENT_BY_MIDTRANS:
			midtransRefund(refundPayment)
		case model.PAYMENT_BY_SHOPEEPAY:
			shopeePayRefund(refundPayment)
		case model.PAYMENT_BY_OVO:
			ovoRefund(refundPayment)
		case model.PAYMENT_BY_OVO_WALLET:
			ovoWalletRefund(refundPayment)
		case model.PAYMENT_BY_NOBU_QR:
			nobuQrRefund(refundPayment)
		default:
			return
		}
	}
}

func midtransRefund(paymentRefund *model.PaymentRefund) {
	coreApiClient := service.InitMidtransCore()
	reason := helper.FromNullString(paymentRefund.Reason)
	if reason == `` {
		reason = "Item out of stock"
	}

	refundRequest := &coreapi.RefundReq{
		RefundKey: paymentRefund.Id,
		Amount:    int64(paymentRefund.TotalAmount),
		Reason:    reason,
	}
	dbHandle := service.NewDBHandler()
	response, err := coreApiClient.DirectRefundTransaction(paymentRefund.SoNumber, refundRequest)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Message, `midtransRefund`, "ResponseId-"+paymentRefund.Id)
		return
	}
	responseJson, errJson := json.Marshal(response)
	if errJson != nil {
		helper.Log(helper.ErrorLevelLog, errJson.Error(), `midtransRefund`, "ResponseId-"+paymentRefund.Id)
		return
	}
	helper.Log(helper.InfoLevelLog, string(responseJson), `midtransRefund`, "ResponseId-"+paymentRefund.Id)
	
	if response != nil {
		if response.StatusCode == `200` {
			dbHandle.UpdateRefundStatus(paymentRefund.Id, `refund`)
			msg := `Payment refund initiated for transaction %s`
			service.InsertNotification(`payment_refund`, fmt.Sprintf(msg, paymentRefund.SoNumber), paymentRefund.CustomerId)
		} else {
			dbHandle.UpdateRefundStatus(paymentRefund.Id, `decline`)
		}
	}
	return
}

func ovoRefund(paymentRefund *model.PaymentRefund) {
	fmt.Println("Ovo refund")
	return
}

func nobuQrRefund(paymentRefund *model.PaymentRefund) {
	sdk := service.GetNobuSDK()
	refundRestriction := config.GetStringSlice(`payment.nobu.refund_restriction_issuer`)
	isserId := helper.FromNullString(paymentRefund.BankName)
	dbHandle := service.NewDBHandler()
	if helper.StringInSlice(isserId, refundRestriction) {
		dbHandle.UpdateRefundStatus(paymentRefund.Id, `invalid_issuer`)
		return
	}
	code, response, _ := sdk.Refund(paymentRefund)
	responseJson, errJson := json.Marshal(response)
	helper.Log(helper.InfoLevelLog, string(responseJson), `nobuQrRefund`, "ResponseId-"+paymentRefund.Id)
	if errJson != nil {
		helper.Log(helper.ErrorLevelLog, errJson.Error(), `nobuQrRefund`, "ResponseId-"+paymentRefund.Id)
		return
	}
	
	if code == `211000` {
		dbHandle.UpdateRefundStatus(paymentRefund.Id, `refund`)
		msg := `Payment refund initiated for transaction %s`
		service.InsertNotification(`payment_refund`, fmt.Sprintf(msg, paymentRefund.SoNumber), paymentRefund.CustomerId)
	} else if code == `211096` || code == `211123` || code == `211074` {
		dbHandle.UpdateRefundStatus(paymentRefund.Id, `decline`)
	}
	return
}

func shopeePayRefund(paymentRefund *model.PaymentRefund) {
	//Partial refund not implemented by doku yet
	//fmt.Println("Shopeepay refund")
	return
}

func ovoWalletRefund(paymentRefund *model.PaymentRefund) {
	customerId, _ := strconv.Atoi(paymentRefund.CustomerId)
	dbHandler := service.NewDBHandler()
	_, err := dbHandler.GetCustomerWithOvoDetailsById(customerId)
	if err != nil {
		helper.Log(helper.InfoLevelLog, `invalid customer id`, `ovoWalletRefund4`, "SoNumber-"+paymentRefund.SoNumber)
		return
	}
	
	sdk := service.GetOvoWalletSDK(paymentRefund.CustomerId, "")
	
	req := model.OvoDebitRefundRequest{
		OriginalPartnerReferenceNo: paymentRefund.SoNumber,
		RefundAmount: model.OvoDebitAmount{
			Value:    fmt.Sprintf("%.2f", paymentRefund.TotalAmount),
			Currency: model.OVO_CURRENCY_TEXT,
		},
		PartnerRefundNo: paymentRefund.Id,
	}

	pointUsed, _ := strconv.ParseFloat(helper.FromNullString(paymentRefund.OvoPointUsed), 64)
	payOptions := []model.OvoDebitRefundAdditionalInfo{}

	if paymentRefund.TotalAmount - pointUsed <= 0 {
		payOptions = append(payOptions, model.OvoDebitRefundAdditionalInfo {
			AccountType: `POINTS`,
			Amount: model.OvoDebitAmount{
				Value: fmt.Sprintf("%.2f", paymentRefund.TotalAmount),
				Currency: model.OVO_CURRENCY_TEXT,
			},
		})
	} else{
		cash := paymentRefund.TotalAmount - pointUsed 
		if pointUsed > 0 {
			payOptions = append(payOptions, model.OvoDebitRefundAdditionalInfo {
				AccountType: `POINTS`,
				Amount: model.OvoDebitAmount{
					Value: fmt.Sprintf("%.2f", pointUsed),
					Currency: model.OVO_CURRENCY_TEXT,
				},
			})
		}
		if cash > 0 {
			payOptions = append(payOptions, model.OvoDebitRefundAdditionalInfo {
				AccountType: `CASH`,
				Amount: model.OvoDebitAmount{
					Value: fmt.Sprintf("%.2f", cash),
					Currency: model.OVO_CURRENCY_TEXT,
				},
			})
		}
	}
	req.AdditionalInfo = payOptions
	response, err := sdk.DebitRefund(req)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), `ovoWalletRefund`, "ResponseId-"+paymentRefund.Id)
		return
	}
	responseJson, errJson := json.Marshal(response)
	if errJson != nil {
		helper.Log(helper.ErrorLevelLog, errJson.Error(), `ovoWalletRefund`, "ResponseId-"+paymentRefund.Id)
		return
	}
	helper.Log(helper.InfoLevelLog, string(responseJson), `ovoWalletRefund`, "ResponseId-"+paymentRefund.Id)
	
	code := response.ResponseCode
	errCode := []string{"4005800", "4045801", "4005800", "4005800", "4005800", "4005800", "4045811", "4005802", "4005815"}
	dbHandle := service.NewDBHandler()
	if code == `2005800` {
		dbHandle.UpdateRefundStatus(paymentRefund.Id, `refund`)
		msg := `Payment refund initiated for transaction %s`
		service.InsertNotification(`payment_refund`, fmt.Sprintf(msg, paymentRefund.SoNumber), paymentRefund.CustomerId)
	} else if code == "4035815" {
		dbHandle.UpdateRefundStatus(paymentRefund.Id, `decline`)
	} else if helper.StringInSlice(code, errCode) {
		dbHandle.UpdateRefundStatus(paymentRefund.Id, `bad_request`)
	}
	return
}
