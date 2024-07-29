package repository

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	//"github.com/jinzhu/gorm"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/component/bca"
	"github.com/mataharimall/hyperapi/component/doku"
	"github.com/mataharimall/hyperapi/component/nobu"
	"github.com/mataharimall/hyperapi/component/shopeepay"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"

	"crypto/sha512"

	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
	"github.com/spf13/cast"
	config "github.com/spf13/viper"
	mgo "gopkg.in/mgo.v2"
	"gopkg.in/mgo.v2/bson"
)

func NobuQRPaymentNotification(params nobu.NobuRequest, sdk *nobu.Client) (*nobu.NobuNotificationResponse, error) {

	response := new(nobu.NobuNotificationResponse)
	req, err := sdk.DecodeNotificationRequest(params)
	if err != nil {
		return nil, err
	}

	response.Data.TransNo = req.TransNo
	err = sdk.ValidateCredentials(req)
	if err != nil {
		fmt.Println("Nobu Notification error:", err)
		return response, err
	}

	if req.PaymentStatus != `PAID` {
		return response, errors.New("Invalid Payment Status")
	}

	newDBHandler := service.NewDBHandler()
	paymentMethod, _, err := newDBHandler.GetOrderData(req.TransNo)
	if err != nil {
		return response, errors.New("Order Not Found " + fmt.Sprintf("%v", err))
	}
	if paymentMethod != model.PAYMENT_BY_NOBU_QR {
		return response, errors.New("Invalid Transaction No or Amount")
	}

	res := sdk.HyperizeNotificationResult(req)
	err = newDBHandler.NobuQRPaymentNotification(req.TransNo, res)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, req.TransNo+":"+err.Error(), "repository.NobuQRPaymentNotification", "Nobu")
	}

	response.ResponseStatus = "Success"
	response.ResponseCode = "211000"
	response.ResponseDescription = "Transaction Success"
	response.MessageDetail = "Payment confirmation has been accepted and verified successfully"
	response.Data.RefNo = req.RefNo
	response.Data.RefTrNo = req.TransNo
	response.Data.Amount = req.Amount
	response.Data.TransStatus = "VALID"
	response.Data.PaymentStatus = req.PaymentStatus
	response.Data.PaymentRefNo = req.PaymentRefNo
	response.Data.PaymentDate = req.PaymentDate
	response.Data.IssuerID = req.IssuerID
	response.Data.RetRefNo = req.RetRefNo
	response.Data.PayerName = req.PayerName
	response.Data.PayerPhoneNumber = req.PayerPhoneNumber

	return response, nil
}

func NobuQRNotification(params nobu.NobuRequest) (*nobu.NobuRequest, error) {

	sdk := service.GetNobuSDK()
	response, err := NobuQRPaymentNotification(params, sdk)
	if response == nil {
		response = new(nobu.NobuNotificationResponse)
		response.Data.TransNo = ""
	}
	if err != nil {
		fmt.Println("Nobu Callback Response:", " | transaction No.", response.Data.TransNo, " | error: ", err)
		response.ResponseStatus = "Failed"
		response.ResponseCode = "211001"
		response.ResponseDescription = "Invalid Transaction"
		response.MessageDetail = "Payment confirmation is failed and cannot be verified"
		response.Data.RefNo = ""
		response.Data.RefTrNo = ""
		response.Data.Amount = 0
		response.Data.TransStatus = "INVALID"
		response.Data.PaymentStatus = "UNPAID"
		response.Data.PaymentRefNo = ""
		response.Data.PaymentDate = ""
		response.Data.IssuerID = ""
		response.Data.RetRefNo = ""
		response.Data.PayerName = ""
		response.Data.PayerPhoneNumber = ""
	}

	b, res, errP := sdk.CreateParams(response)
	if errP != nil {
		fmt.Println("Nobu Callback Response:", " | transaction No.", response.Data.TransNo, " | error: ", errP)
		return nil, errP
	}
	if err != nil {
		fmt.Println("Nobu Callback Response:", " | transaction No.", response.Data.TransNo, " | response: ", fmt.Sprintf("%v", res))
	} else {
		fmt.Println("Nobu Callback Response:", " | transaction No.", response.Data.TransNo, " | success | response: ", fmt.Sprintf("%v", res))
	}
	return b, nil
}

func NobuQRCancellation(soNumber string, cancelOrder bool) (*model.QRCancellationResponse, error) {

	newDBHandler := service.NewDBHandler()
	var masterPaymentStatusId int
	err := newDBHandler.DB(false).Raw(`SELECT master_payment_status_id FROM orders WHERE so_number = ? and payment_method_id = ?`, soNumber, model.PAYMENT_BY_NOBU_QR).Row().Scan(&masterPaymentStatusId)
	if err != nil {
		return nil, errors.New(`Invalid order id`)
	}
	response := new(model.QRCancellationResponse)
	response.Data.Type = "nobu_qr_cancellation"
	response.Data.ID = soNumber
	response.Data.Attributes.SoNumber = soNumber

	if masterPaymentStatusId == model.PAYMENT_STATUS_SUCCESS {
		response.Data.Attributes.Status = "5"
		response.Data.Attributes.Message = "Your payment was successful"
		return response, nil
	}

	cancelParams, err := newDBHandler.GetQRDataforCancellation(soNumber)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, soNumber+":"+err.Error(), "repository.QRCancellation", "NOBU")
		return nil, err
	}
	cancelRes, errN := service.GetNobuSDK().CancelQR(cancelParams)
	if errN != nil {
		helper.Log(helper.ErrorLevelLog, soNumber+":"+errN.Error(), "repository.QRCancellation", "NOBU")
		return nil, errN
	}
	err = newDBHandler.UpdateQRStatus(cancelRes, cancelOrder)
	if err != nil {
		return nil, err
	}
	response.Data.Attributes.Status = "4"
	response.Data.Attributes.Message = "QR Cancelled successfully"

	return response, nil
}

func CreateNobuSDKRequest(storeId, userId, uniqueId, source string, params model.NobuSDKRequest) (*model.NobuSDKResponse, error) {

	cart, total, _, cartUpdateMessage, err := service.GetCartTotalAndBasket(storeId, userId, uniqueId,
		params.Data.Attributes.Payment.PaymentMethodId,
		params.Data.Attributes.DeliveryServiceId, params.Data.Attributes.DailySlotId, false)
	if err != nil && err != mgo.ErrNotFound {
		return nil, err
	} else if err == mgo.ErrNotFound {
		return nil, errors.New("cart was not found")
	}

	newDBHandler := service.NewDBHandler()
	sdk := service.GetNobuSDK()
	waitingTime := sdk.QRValidTime + config.GetInt(`payment.nobu.additional_time_correction`)
	savedQR, err := newDBHandler.GetSavedQR(userId, storeId, sdk.QRValidTime+waitingTime)
	if err != nil {
		return nil, err
	}
	for _, qrSoNumber := range savedQR {
		_, _ = NobuQRCancellation(qrSoNumber, false)
	}
	soNumber := helper.GenerateSoNumber()
	sessionId := helper.RandomString(9)

	nobuQRData, err := sdk.GenerateQRData(soNumber, total)
	if err != nil {
		return nil, err
	}
	err = newDBHandler.ValidateandSaveQRData(nobuQRData, source, soNumber, total, cart)
	if err != nil {
		return nil, err
	}
	response := new(model.NobuSDKResponse)
	response.Data.Type = "nobu_sdk_request"
	response.Data.ID = sessionId
	response.Data.Attributes.QRISData = nobuQRData.Data.QrisData
	response.Data.Attributes.MercName = nobuQRData.Data.MercName
	response.Data.Attributes.StoreId = nobuQRData.Data.StoreId
	response.Data.Attributes.PosId = nobuQRData.Data.PosId
	response.Data.Attributes.ExpirationTime = nobuQRData.ExpirationTime.Format(time.RFC3339)
	response.Data.Attributes.SoNumber = soNumber
	response.Data.Attributes.Amount = fmt.Sprintf("%.02f", total)
	response.Data.Attributes.Message = cartUpdateMessage

	return response, nil
}

func CreateDokuSDKRequest(storeId, userId, uniqueId string, params model.DokuSDKRequest) (*model.DokuSDKResponse, error) {
	// get cart data
	_, total, basket, cartUpdateMessage, err := service.GetCartTotalAndBasket(storeId, userId, uniqueId,
		params.Data.Attributes.Payment.PaymentMethodId,
		params.Data.Attributes.DeliveryServiceId, params.Data.Attributes.DailySlotId, false)
	if err != nil && err != mgo.ErrNotFound {
		return nil, err
	} else if err == mgo.ErrNotFound {
		return nil, errors.New("cart was not found")
	}

	sdk := service.GetDokuSDK()
	sessionId := helper.RandomString(9)
	soNumber := helper.GenerateSoNumber()
	amountStr := fmt.Sprintf("%.02f", total)
	dokuHash := sdk.WordHashForParams(amountStr, soNumber, "360", uniqueId)
	cardData := []model.ItemData{}

	creditCard, _ := dokuCreditCards(userId)
	included := []model.DataIncludedDoku{}
	for _, card := range creditCard {
		cardData = append(cardData, model.ItemData{
			ID: card.Id,
			Type: `credit_card`,
		})
		included = append(included, model.DataIncludedDoku{
			Id: card.Id,
			Type: `credit_card`,
			Attributes: model.CreditCard {
				Id: card.Id,
				Image: card.Image,
				CardType: card.CardType,
				CardNumber: card.CardNumber,
				Token: card.Token,
				Bank: card.Bank,
			},
		})
	}

	response := new(model.DokuSDKResponse)
	response.Data.Type = "doku_sdk_request"
	response.Data.ID = sessionId
	response.Data.Attributes.Amount = amountStr
	response.Data.Attributes.Basket = basket
	response.Data.Attributes.DokuHash = dokuHash
	response.Data.Attributes.SoNumber = soNumber
	response.Data.Attributes.MercChain = sdk.MercChain
	response.Data.Attributes.MercCode = sdk.MallId
	response.Data.Attributes.SessionId = sessionId
	response.Data.Attributes.PubKey = sdk.PubKey
	response.Data.Attributes.Message = cartUpdateMessage
	response.Data.Relationships.CreditCarts.Data = cardData
	response.Included = included

	return response, nil
}

func DokuCharge(storeId, userId, uniqueId, addressId, paymentMethodId, deliveryMethod string, params doku.DokuTokenData) (interface{}, error) {
	_, _, err := service.GetCartData(storeId, userId, uniqueId, false, true)
	if err != nil && err != mgo.ErrNotFound {
		return nil, err
	} else if err == mgo.ErrNotFound {
		return nil, errors.New("cart was not found")
	}

	address, err := service.NewDBHandler().GetAddressByID(addressId, false)
	if err != nil {
		return nil, err
	}

	sdk := service.GetDokuSDK()
	return sdk.Payment(params, address.Address, uniqueId)
}

func DokuChargeSO(storeId, userId, uniqueId string, params model.DokuChargeRequest) (interface{}, error) {
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, err
	}
	defer mongoSession.Close()

	filter := bson.M{"so_number": params.Data.Attributes.Payment.SoNumber, "customer_id": userId}
	order := new(model.Order)
	mongoCollection := component.OrdersCollection(mongoSession)
	err = mongoCollection.Find(filter).One(order)
	if err != nil {
		return nil, errors.New("Order not found")
	}

	newDBHandler := service.NewDBHandler()
	response, err := newDBHandler.DokuCharge(storeId, userId, uniqueId, params, order)
	if err != nil {
		return response, err
	}
	return response, nil
}

func VeritransCharge(storeID, userID, uniqueID string, params model.VeritransChargeRequest) (*model.CreateRequestOrderResponse, error) {
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, err
	}
	defer mongoSession.Close()

	filter := bson.M{"so_number": params.Data.Attributes.SoNumber, "customer_id": userID}
	order := new(model.Order)
	mongoCollection := component.OrdersCollection(mongoSession)
	err = mongoCollection.Find(filter).One(order)
	if err != nil {
		return nil, errors.New("Order not found")
	}

	newDBHandler := service.NewDBHandler()

	response, err := newDBHandler.VeritransCharge(storeID, userID, uniqueID, params, order)
	if err != nil {
		return response, err
	}

	return response, nil

}

func VeritransNotification(notification model.VtNotification) (bool, error) {
	dbw := component.GetWriteDB()

	dbw.Exec(`UPDATE order_payments SET response_code=?, transaction_status=?, transaction_time=?, transaction_message=? WHERE so_number = ?`, notification.StatusCode, notification.TransactionStatus, notification.TransactionTime, notification.StatusMessage, notification.SoNumber)

	var (
		orderId                                string
		paymentMethodId, masterPaymentStatusId int
	)
	err := dbw.Raw(`SELECT id, payment_method_id, master_payment_status_id FROM orders WHERE so_number = ?`, notification.SoNumber).Row().Scan(&orderId, &paymentMethodId, &masterPaymentStatusId)
	if err != nil {
		return false, errors.New(`Order ID tidak ditemukan`)
	}

	if !(paymentMethodId == model.PAYMENT_BY_BANKTRANSFER_BCA || paymentMethodId == model.PAYMENT_BY_MANDIRI_BILLPAYMENT ||
		paymentMethodId == model.PAYMENT_BY_BANKTRANSFER_PERMATA || paymentMethodId == model.PAYMENT_BY_VERITRANS_CC ||
		paymentMethodId == model.PAYMENT_BY_DOKU_CC || paymentMethodId == model.PAYMENT_BY_VT_INSTALLMENT) {
		return false, errors.New(`payment method tidak sesuai atau Order ID salah`)
	}

	var newPaymentStatus int
	if notification.TransactionStatus == `cancel` {
		newPaymentStatus = model.PAYMENT_STATUS_CANCELED
	} else if notification.TransactionStatus == `expire` {
		if masterPaymentStatusId == model.PAYMENT_STATUS_SUCCESS {
			return false, errors.New(`order ID ` + notification.SoNumber + ` already successfully paid.`)
		}
		newPaymentStatus = model.PAYMENT_STATUS_CANCELED
	} else if notification.TransactionStatus == `capture` {
		if notification.FraudStatus == `accept` {
			newPaymentStatus = model.PAYMENT_STATUS_SUCCESS
		}
	} else if notification.TransactionStatus == `settlement` {
		newPaymentStatus = model.PAYMENT_STATUS_SUCCESS
	} else if notification.TransactionStatus == `pending` {
		newPaymentStatus = model.PAYMENT_STATUS_WAITING_PAYMENT
	}

	if newPaymentStatus != 0 {
		if masterPaymentStatusId == newPaymentStatus {
			return true, errors.New(`new payment status is same as the current one`)
		}

		newDBHandler := service.NewDBHandler()
		if newPaymentStatus == model.PAYMENT_STATUS_CANCELED {
			err = newDBHandler.UpdatePaymentStatus(dbw, orderId, newPaymentStatus, `hyper VT Notification`, true, model.ORDER_STATUS_CANCELED)
		} else {
			err = newDBHandler.UpdatePaymentStatus(dbw, orderId, newPaymentStatus, `hyper VT Notification`, true, 0)
		}
		if err != nil {
			return false, errors.New(`Gagal update payment status`)
		}

		return true, nil
	} else {
		return false, errors.New(`There is no follow up process with this order ID`)
	}

	return true, nil
}

func AddOvoPayment(source, userId, uniqueId, storeId, glossary, deliveryServiceId, dailySlotId string) (*model.AddOvoPaymentResponse, error) {
	var cart *model.Cart
	var err error
	var updateMsg, updateMsg1 string

	cart, updateMsg, err = service.GetCartData(storeId, userId, uniqueId, false, false)
	if err != nil {
		return nil, err
	}

	if deliveryServiceId == `` {
		deliveryServiceId = helper.GetDefaultDeliveryServiceIdConfig()
	}
	dbHandler := service.NewDBHandler()
	deliveryService, err := dbHandler.GetDeliveryServiceById(deliveryServiceId)
	if err != nil {
		return nil, err
	}

	deliveryMode := deliveryService.Attributes.ServiceType
	paymentMethodID := strconv.Itoa(model.PAYMENT_BY_OVO)
	cart, err = service.ApplyDiscountRuleToCart(userId, uniqueId, storeId, cart.Coupon, paymentMethodID, deliveryMode, false)
	if err != nil || cart == nil {
		cart, updateMsg1, err = service.GetCartData(storeId, userId, uniqueId, false, false)
	}

	if updateMsg1 != "" {
		updateMsg = updateMsg1
	}
	cartSum, total, _ := service.GetCartByProductidStoreid(userId, uniqueId, storeId, "")

	response := &model.AddOvoPaymentResponse{}
	response.Data.Type = "ovo_payment"
	response.Data.ID = storeId
	response.Data.Attributes.Title = "OVO Payment"
	response.Data.Attributes.Message = updateMsg
	response.Data.Attributes.StoreId = storeId
	response.Data.Attributes.Cart = cartSum
	response.Data.Attributes.FreeShipping = service.GetFreeShippingConfig(
		cart.Distance, total, dbHandler.GetStoreType(storeId), glossary)
	response.Data.Attributes.Discount = getDiscountSummary(cart)
	response.Data.Attributes.NewDiscount = getNewDiscountSummary(cart)
	return response, nil
}

func OvoWalletOrderSummary(source, userId, uniqueId, storeId, glossary, deliveryServiceId, dailySlotId, accountNo string) (*model.OvoWalletSummaryResponse, error) {
	var cart *model.Cart
	var err error
	var updateMsg, updateMsg1 string
	if deliveryServiceId == `` {
		deliveryServiceId = helper.GetDefaultDeliveryServiceIdConfig()
	}
	dbHandler := service.NewDBHandler()
	deliveryService, err := dbHandler.GetDeliveryServiceById(deliveryServiceId)
	if err != nil {
		return nil, errors.New(`something_wrong`)
	}
	cart, _, err = service.GetCartData(storeId, userId, uniqueId, false, false)
	if err != nil {
		return nil, errors.New(`something_wrong`)
	}
	deliveryMode := deliveryService.Attributes.ServiceType
	paymentMethodID := strconv.Itoa(model.PAYMENT_BY_OVO_WALLET)
	cart, err = service.ApplyDiscountRuleToCart(userId, uniqueId, storeId, cart.Coupon, paymentMethodID, deliveryMode, false)
	if err != nil || cart == nil {
		cart, updateMsg1, _ = service.GetCartData(storeId, userId, uniqueId, false, false)
	}
	if updateMsg1 != "" {
		updateMsg = updateMsg1
	}
	cartSum, total, _ := service.GetCartByProductidStoreid(userId, uniqueId, storeId, "")
	deliveryFee, err := dbHandler.GetDeliveryFeeV2(deliveryServiceId, dailySlotId)
	if err != nil {
		return nil, errors.New(`something_wrong`)
	}
	if deliveryFee > 0 && deliveryMode == model.DELIVERY_MODE_SHIPPING {
		handlingFee, _ := service.GetHandlingFeeFromCart(cart)
		deliveryFee = deliveryFee + handlingFee
		cartSum.DeliveryFee = strconv.FormatFloat(deliveryFee, 'f', 0, 64)
	}
	serviceFee := helper.GetServiceFeeConfig() 
	cartSum.ServiceFee = strconv.FormatFloat(serviceFee, 'f', 0, 64)
	
	resp, _ := dbHandler.OvoWalletBalance(userId, uniqueId)
	response := &model.OvoWalletSummaryResponse{}
	response.Data.Type = "ovo_payment_summary"
	response.Data.ID = storeId
	response.Data.Attributes.Title = "OVO Payment Summary"
	response.Data.Attributes.Message = updateMsg
	response.Data.Attributes.StoreId = storeId
	response.Data.Attributes.Cart = cartSum
	response.Data.Attributes.FreeShipping = service.GetFreeShippingConfig(
		cart.Distance, total, dbHandler.GetStoreType(storeId), glossary)
	response.Data.Attributes.Discount = getDiscountSummary(cart)
	response.Data.Attributes.NewDiscount = getNewDiscountSummary(cart)

	response.Data.Attributes.Name = resp.Data.Attributes.Name
	response.Data.Attributes.PartnerReferenceNo = resp.Data.Attributes.PartnerReferenceNo
	response.Data.Attributes.AccountInfo = resp.Data.Attributes.AccountInfo

	return response, nil
}

func OvoCharge(storeID, userID, uniqueID string, params model.OvoChargeRequest, glossary string) (*model.OvoChargeResponse, error) {
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, err
	}
	defer mongoSession.Close()

	filter := bson.M{"so_number": params.Data.Attributes.SoNumber, "customer_id": userID}
	order := new(model.Order)
	mongoCollection := component.OrdersCollection(mongoSession)
	err = mongoCollection.Find(filter).One(order)
	if err != nil {
		return nil, errors.New("Order not found")
	}

	newDBHandler := service.NewDBHandler()

	response, err := newDBHandler.OvoCharge(storeID, userID, uniqueID, params, order)
	if err != nil {
		redisHandler := service.NewRedisHandler(component.RedisClient("master"))
		err = errors.New(redisHandler.Translate(`ovo_pay_error`, false, glossary))
		return response, err
	}

	return response, nil

}

func OvoWalletCharge(storeID, userID, uniqueID string, params model.OvoWalletChargeRequest, glossary string) (*model.OvoWalletChargeResponse, error) {
	mongoSession, err := component.MongoSession("")
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), `OvoWalletCharge`, "MongoSession")
		return nil, errors.New(`something_wrong`)
	}
	defer mongoSession.Close()

	filter := bson.M{"so_number": params.Data.Attributes.SoNumber, "customer_id": userID}
	order := new(model.Order)
	mongoCollection := component.OrdersCollection(mongoSession)
	err = mongoCollection.Find(filter).One(order)
	if err != nil {
		return nil, errors.New("order_not_found")
	}

	newDBHandler := service.NewDBHandler()
	response, err := newDBHandler.OvoWalletCharge(storeID, userID, uniqueID, params, order)
	if err != nil {
		return response, err
	}
	return response, nil
}

func OvoWalletInitDebit(storeID, userID, uniqueID string, params model.OvoWalletInitRequest, glossary string) (*model.OvoWalletInitResponse, error) {
	newDBHandler := service.NewDBHandler()
	response, err := newDBHandler.OvoWalletInitiateDebit(userID, uniqueID, storeID, params)
	if err != nil {
		return response, err
	}
	return response, nil
}

func OvoWalletActivation(userId, uniqueID, phoneNumber, glossary string) (*model.OvoAccountActivationResponse, error) {
	newDBHandler := service.NewDBHandler()
	response, err := newDBHandler.OvoWalletActivation(userId, uniqueID, phoneNumber)
	if err != nil {
		return nil, err
	}
	return response, nil
}

func OvoWalletActivationStatus(userId, uniqueID, glossary string, params model.OvoWalletTokenRequest) (*model.OvoWalletTokenResponse, error) {
	newDBHandler := service.NewDBHandler()
	response, err := newDBHandler.OvoWalletToken(userId, uniqueID, params)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[Repo.OvoWalletToken]", "OVO")
		return nil, err
	}
	return response, nil
}

func OvoWalletLookupNumber(ovoPhone, userId, uniqueID, glossary string) (*model.OvoCheckPhoneResponse, error) {
	newDBHandler := service.NewDBHandler()
	response, err := newDBHandler.OvoWalletLookup(ovoPhone, userId, uniqueID)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[Repo.OvoWalletLookupNumber]", "OVO")
		return nil, err
	}

	return response, nil
}

func OvoWalletGetBalance(userId, uniqueID, glossary string) (*model.OvoGetBalanceResponse, error) {
	newDBHandler := service.NewDBHandler()
	response, err := newDBHandler.OvoWalletBalance(userId, uniqueID)
	if err != nil {
		return nil, err
	}

	return response, nil
}

func OvoWalletGetDebitStatus(userId, uniqueID string, glossary, referenceNumber string) (*model.OvoPaymentStatusResponse, error) {

	newDBHandler := service.NewDBHandler()

	response, err := newDBHandler.OvoWalletDebitStatus(userId, uniqueID, referenceNumber)
	if err != nil {
		redisHandler := service.NewRedisHandler(component.RedisClient("master"))
		err = errors.New(redisHandler.Translate(`ovo_wallet_get_balance_error`, false, glossary))
		return nil, err
	}

	return response, nil
}

func OvoWalletDeactivate(userId, uniqueID, phoneNumber, authCode, glossary string) (*model.OvoAccountDeactivateResponse, error) {
	newDBHandler := service.NewDBHandler()
	response, err := newDBHandler.OvoWalletDeactivate(userId, uniqueID, authCode)
	if err != nil {
		return nil, err
	}
	response.Data.Type = `ovo_deactivate_response`
	response.Data.ID = helper.RandomNumber(8)
	return response, nil
}

/* Commented out because loyalty-back has been replaced with POS payment
func PaymentCallback(param model.PaymentCallbackRequest) error {
	soNumber := param.OrderID

	newDBHandler := service.NewDBHandler()
	paymentMethod, order, err := newDBHandler.GetOrderData(soNumber)
	if err != nil {
		return err
	}

	mmpayment, err := service.GetOvoPayStatus(soNumber)
	fmt.Printf("MMPAYMENT STATUS CHECK: %#v\n", mmpayment)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, soNumber+":"+err.Error(), "repository.PaymentCallback.GetOvoPayStatus", "OVO")
		return err
	}

	paymentStatusID := mmpayment.PaymentStatusID
	order["so_number"] = soNumber
	err = newDBHandler.PaymentCallback(paymentMethod, paymentStatusID, order)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, soNumber+":"+err.Error(), "repository.PaymentCallback", "OVO")
	}

	return nil
}*/

func NobuQRCharge(storeID, userID, uniqueID string, params model.NobuQRChargeRequest, glossary string) (*model.NobuQRChargeResponse, error) {
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, err
	}
	defer mongoSession.Close()

	filter := bson.M{"so_number": params.Data.Attributes.SoNumber, "customer_id": userID}
	order := new(model.Order)
	mongoCollection := component.OrdersCollection(mongoSession)
	err = mongoCollection.Find(filter).One(order)
	if err != nil {
		return nil, errors.New("Order not found")
	}

	newDBHandler := service.NewDBHandler()

	response, err := newDBHandler.NobuQRCharge(storeID, userID, uniqueID, params, order)
	if err != nil {
		return response, err
	}

	return response, nil

}

func GetPaymentStatus(paymentMethod int, soNumber string, glossary string) (*model.PaymentStatusResponse, error) {
	newDBHandler := service.NewDBHandler()
	orderID, paymentStatusID, status, err := newDBHandler.GetPaymentStatus(paymentMethod, soNumber)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, soNumber+":"+err.Error(), "repository.GetPaymentStatus", "OVO")
		return nil, err
	}

	response := &model.PaymentStatusResponse{}
	response.Data.Type = "payment_status"
	response.Data.ID = orderID
	response.Data.Attributes.Status = "waiting"

	if paymentStatusID == model.PAYMENT_STATUS_WAITING_PAYMENT || paymentStatusID == model.PAYMENT_STATUS_WAITING_VERIFICATION {
		response.Data.Attributes.Status = "waiting"
		if paymentMethod == model.PAYMENT_BY_NOBU_QR {
			waitingTime := config.GetInt(`payment.nobu.qr_valid_time`) + config.GetInt(`payment.nobu.buffer_time`)
			errCheck := newDBHandler.NobuQRPaymentCheck(soNumber, waitingTime)
			if errCheck == nil {
				response.Data.Attributes.Status = "success"
			} else {
				fmt.Println("Nobu Payment Check:", " | transaction No.", soNumber, " | error: ", errCheck)
			}
		} else if paymentMethod == model.PAYMENT_BY_MIDTRANS {
			paymentStatusID, _ = service.MidtransPaymentStatusCheck(soNumber, orderID)
		} else if paymentMethod == model.PAYMENT_BY_SHOPEEPAY {
			paymentStatusID, _ = service.GetPaymentStatusShopeepay(soNumber, orderID)
		}
	}
	if paymentStatusID == model.PAYMENT_STATUS_SUCCESS {
		response.Data.Attributes.Status = "success"
	}

	if paymentStatusID == model.PAYMENT_STATUS_FAILURE || paymentStatusID == model.PAYMENT_STATUS_CANCELED {
		response.Data.Attributes.Status = "failed"
	}

	response.Data.Attributes.PaymentStatusID = strconv.Itoa(paymentStatusID)

	if response.Data.Attributes.Status == "failed" {
		response.Data.Attributes.PaymentStatus = "Payment Failed From Bank"
	} else {
		response.Data.Attributes.PaymentStatus = status
	}

	return response, nil

}

func PaymentCancellation(param model.PaymentCancellationRequest, glossary string) (*model.PaymentCancellationResponse, error) {
	soNumber := param.Data.Attributes.OrderID

	newDBHandler := service.NewDBHandler()
	/*FIXME see next comment paymentMethod*/
	payment_method_id, order, err := newDBHandler.GetOrderData(soNumber)
	var cxt string = "OVO"
	if payment_method_id == model.PAYMENT_BY_MIDTRANS {
		cxt = "MIDTRANS"
	}else if payment_method_id == model.PAYMENT_BY_BCA {
		cxt = "BCA Virtual Account"
	}
	if err != nil {
		helper.Log(helper.ErrorLevelLog, soNumber+":"+err.Error(), "repository.PaymentCancellation.GetOrderData", cxt)
		return nil, err
	}
	exPaymentStatusID := cast.ToInt(order["payment_status_id"])
	if exPaymentStatusID == model.PAYMENT_STATUS_PENDING ||
		exPaymentStatusID == model.PAYMENT_STATUS_WAITING_PAYMENT ||
		exPaymentStatusID == model.PAYMENT_STATUS_WAITING_VERIFICATION {

		order["so_number"] = soNumber

		// FIXME G10 can be removed ??? ovopos handles cancellation auto-magically
		/*err := newDBHandler.PaymentCallback(
			paymentMethod,
			model.PAYMENT_STATUS_CANCELED,
			order,
			func(dbw *gorm.DB, dbHandler *service.DBHandler, updatedBy *string) {
				*updatedBy = "OVO Charge Cancellation"
			})

		if err != nil {
			helper.Log(helper.ErrorLevelLog, soNumber+":"+err.Error(), "repository.PaymentCancellation.PaymentCallback", cxt)
			return nil, err
		}*/
		response := new(model.PaymentCancellationResponse)
		if payment_method_id == model.PAYMENT_BY_NOBU_QR {
			_, err = NobuQRCancellation(soNumber, false)
			if err != nil {
				return nil, errors.New("Payment Failed")
			}
		}else if payment_method_id == model.PAYMENT_BY_BCA {
			err = BCACancellation(soNumber, param.Data.Attributes.VirtualAccountNo)
			if err != nil {
				return nil, err
			}
			response := new(model.PaymentCancellationResponse)
			response.Data.Type = "payment_cancellation"
			response.Data.ID = order["id"]
			response.Data.Attributes.SoNumber = soNumber
			response.Data.Attributes.Status = "4"
			response.Data.Attributes.Message = "Payment failed"
			return response, nil
		}

		
		response.Data.Type = "payment_cancellation"
		response.Data.ID = order["id"]
		response.Data.Attributes.SoNumber = soNumber
		response.Data.Attributes.Status = "1"

		response.Data.Attributes.Message = "Payment not received"

		return response, nil
	}
	if exPaymentStatusID == model.PAYMENT_STATUS_FAILURE {
		return nil, errors.New("Payment Failed")
	}

	helper.Log(helper.ErrorLevelLog, "Invalid payment cancellation status: "+soNumber, "repository.PaymentCancellation", cxt)
	return nil, errors.New("Invalid payment cancellation status")

}

func MidtransInit(storeId, userId, uniqueId string, params model.MidtransInitRequest) (*model.MidtransInitResponse, error) {
	// get cart data
	cart, _, err := service.GetCartData(storeId, userId, uniqueId, false, false)
	if err != nil && err != mgo.ErrNotFound {
		return nil, err
	} else if err == mgo.ErrNotFound {
		return nil, errors.New("cart was not found")
	}

	couponOld := cart.Coupon
	deliveryServiceId := params.Data.Attributes.DeliveryServiceId
	deliveryService, err := service.NewDBHandler().GetDeliveryServiceById(deliveryServiceId)
	if err != nil {
		return nil, err
	}
	deliveryMode := deliveryService.Attributes.ServiceType
	cart, err = service.ApplyDiscountRuleToCart(userId, uniqueId, storeId, couponOld, params.Data.Attributes.Payment.PaymentMethodId, deliveryMode, false)

	if err != nil {
		return nil, err
	}
	soNumber := helper.GenerateSoNumber()
	s := service.InitSnap()
	total, reqTokenParams, err := getMidtransRequestParams(storeId, userId, soNumber, deliveryServiceId, params.Data.Attributes.DailySlotId, deliveryMode, cart)
	if err != nil {
		return nil, err
	}

	token, e := s.CreateTransactionToken(reqTokenParams)
	if e != nil {
		return nil, errors.New(e.GetMessage())
	}
	response := new(model.MidtransInitResponse)
	response.Data.Type = "midtrans_init_response"
	response.Data.Id = helper.RandomString(9)
	response.Data.Attributes.Amount = fmt.Sprintf("%.02f", total)
	response.Data.Attributes.SoNumber = soNumber
	response.Data.Attributes.Token = token
	return response, nil
}

func getMidtransRequestParams(storeId, userId, soNumber, deliverySerId, dailySlotId, deliveryMethod string, cart *model.Cart) (float64, *snap.Request, error) {
	dbHandler := service.NewDBHandler()
	store, err := dbHandler.GetStoreById(storeId)
	if err != nil {
		return 0.0, nil, errors.New("Can't find the store")
	}

	var itemDiscount float64 = 0
	totalWithoutDiscount := int64(service.GetCartOriginalTotal(cart))
	discountTotal := int64(service.GetCartDiscount(cart))
	deliveryCost, err := dbHandler.GetDeliveryFeeV2(deliverySerId, dailySlotId)
	if err != nil {
		return 0.0, nil, err
	}
	if deliveryCost > 0 {
		handlingFee, _ := service.GetHandlingFeeFromCart(cart)
		deliveryCost = deliveryCost + handlingFee
	}
	serviceFee := helper.GetServiceFeeConfig()
	convenienceFee := helper.CalculateConvenienceFee(int64(totalWithoutDiscount), storeId)
	deliveryCost = deliveryCost + float64(convenienceFee)
	reqItems := []midtrans.ItemDetails{}
	for id, product := range cart.Products {
		price, _ := product["price"].(float64)
		qty, _ := product["qty"].(string)
		intQty, _ := strconv.Atoi(qty)
		pName := product["variant_title"].(string)
		if len(pName) > 50 {
			pName = pName[0:49]
		}
		reqItems = append(reqItems, midtrans.ItemDetails{
			ID:    id,
			Price: int64(price),
			Qty:   int32(intQty),
			Name:  pName,
		})
		promotionDiscounts, _ := product["discounts"].(map[string]interface{})
		for _, proDis := range promotionDiscounts {
			disc := proDis.(map[string]interface{})
			itemDiscount += disc[`total_discount`].(float64)
		}
	}
	if deliveryCost > 0 {
		reqItems = append(reqItems, midtrans.ItemDetails{
			ID:    helper.RandomString(9),
			Price: int64(deliveryCost),
			Qty:   int32(1),
			Name:  `Delivery charge`,
		})
	}
	if serviceFee > 0 {
		reqItems = append(reqItems, midtrans.ItemDetails{
			ID:    helper.RandomString(9),
			Price: int64(serviceFee),
			Qty:   int32(1),
			Name:  `Service fee`,
		})
	}
	discountTotal = discountTotal + int64(itemDiscount)
	if discountTotal > 0 {
		reqItems = append(reqItems, midtrans.ItemDetails{
			ID:    helper.RandomString(9),
			Price: -discountTotal,
			Qty:   int32(1),
			Name:  `Discount`,
		})
	}
	total := totalWithoutDiscount + int64(deliveryCost) + int64(serviceFee) - discountTotal
	snapReq := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  soNumber,
			GrossAmt: total,
		},
		CreditCard: &snap.CreditCardDetails{
			Secure: true,
		},
		Items: &reqItems,
	}
	if config.GetInt(`payment.midtrans.add_customer_info_in_request`) == 1 {
		customerAddress, customer := getCustomerAddressForMidtrans(soNumber, userId, deliveryMethod, store)
		snapReq.CustomerDetail = &midtrans.CustomerDetails{
			FName:    customer.Name,
			LName:    customer.Name,
			Email:    customer.Email,
			Phone:    customer.Phone,
			BillAddr: customerAddress,
			ShipAddr: customerAddress,
		}
	}
	return float64(total), snapReq, nil
}

func getCustomerAddressForMidtrans(soNumber, userId, deliveryMethod string, store *model.Store) (*midtrans.CustomerAddress, *model.User) {
	address := &model.AddressAttributes{}
	custAddress := &midtrans.CustomerAddress{}
	dbHandler := service.NewDBHandler()
	userIdInt, _ := strconv.Atoi(userId)
	customer, err := dbHandler.GetCustomerById(userIdInt)
	if err != nil {
		return custAddress, customer
	}
	address = &model.AddressAttributes{}
	var addressID string
	if deliveryMethod == `shipping` {
		err := dbHandler.DB(true).Raw(`SELECT sos.customer_address_id FROM orders as o
				INNER JOIN sales_orders so ON so.order_id = o.id
				INNER JOIN sales_order_shippings sos ON sos.sales_order_id = so.id
				WHERE o.so_number = ?`, soNumber).Row().Scan(&addressID)
		if err != nil {
			return custAddress, customer
		}
		address, err = dbHandler.GetAddressByID(addressID, false)
	} else {
		address.Address = store.Attributes.Address
		address.City = store.Attributes.City
		address.Zip = ""
	}
	custAddress = &midtrans.CustomerAddress{
		FName:       customer.Name,
		LName:       customer.Name,
		Phone:       customer.Phone,
		Address:     address.Address,
		City:        address.City,
		Postcode:    address.Zip,
		CountryCode: "IDN",
	}
	return custAddress, customer
}

func MidtransCharge(storeID, userID, deviceID, glossaryId string, params model.MidtransChargeRequest) (*model.MidtransChargeResponse, error) {
	soNumber := params.Data.Attributes.SoNumber
	response := &model.MidtransChargeResponse{}
	tls := true
	if params.TLS == `0` {
		tls = false
	}

	currentTimeStr := strconv.Itoa(int(time.Now().Unix()))
	redisHanlder := service.NewRedisHandler(component.RedisClient("master"))
	redisVal, _ := redisHanlder.GetPaymentStatus(soNumber, model.PAYMENT_BY_MIDTRANS)
	if redisVal == "" {
		go func(soNumber, currentTimeStr string, paymentMethod int, redisHanlder *service.RedisHandler) {
			dbHandler := service.NewDBHandler()
			var orderId string
			err := dbHandler.DB(true).Raw(`SELECT id from orders where so_number = ?`, soNumber).Row().Scan(&orderId)
			if err != nil {
				return
			}
			paymentStatus := strconv.Itoa(model.PAYMENT_STATUS_WAITING_PAYMENT)
			msg := "waiting|" + currentTimeStr
			service.NewRedisHandler(component.RedisClient("master")).SetPaymentStatus(orderId, soNumber, paymentStatus, msg, paymentMethod)
		}(soNumber, currentTimeStr, model.PAYMENT_BY_MIDTRANS, redisHanlder)
	}
	response.Data.Type = `midtrans_charge_response`
	response.Data.ID = helper.RandomString(9)
	response.Data.Attributes.SoNumber = soNumber
	response.Data.Attributes.WaitingInterval = config.GetString(`payment.midtrans.check_status_interval`)
	response.Data.Attributes.CountdownTimer = config.GetString(`payment.midtrans.countdown_timer`)
	response.Data.Attributes.PaymentCheckURL = helper.GetPaymentCheckURL(model.PAYMENT_BY_MIDTRANS, soNumber, params.Host, tls)
	response.Data.Attributes.Url = helper.GetThankYouPageURL(soNumber, params.Host, tls)
	return response, nil
}

func MidtransNotification(payload map[string]interface{}) error {
	soNumber, _ := payload["order_id"].(string)
	err := validateMidtransNotification(payload, model.PAYMENT_BY_MIDTRANS)
	if err != nil {
		return err
	}
	_, err = service.GetMidtransOrderStatus(soNumber)
	if err != nil {
		return err
	}
	return nil
}

func validateMidtransNotification(payload map[string]interface{}, paymentMethod int) error {
	soNumber, ok := payload["order_id"].(string)
	if !ok {
		return errors.New("Order id not found")
	}
	statusCode := payload["status_code"].(string)
	grossAmount := payload["gross_amount"].(string)
	serverKey := config.GetString("payment.midtrans.server_id")
	signString := soNumber + statusCode + grossAmount + serverKey
	hashSignature := sha512.Sum512([]byte(signString))
	signature := fmt.Sprintf("%x", hashSignature)

	// Validate signature of request
	if signature != payload["signature_key"].(string) {
		return errors.New("Invalid signature")
	}
	// payment method
	if paymentMethod != model.PAYMENT_BY_MIDTRANS {
		return errors.New("Invalid transaction")
	}
	return nil
}

func ShopeepayInit(storeId, userId, uniqueId string, params model.ShopeepayInitRequest) (*model.ShopeepayInitResponse, error) {
	_, total, _, _, err := service.GetCartTotalAndBasket(storeId, userId, uniqueId,
		params.Data.Attributes.Payment.PaymentMethodId,
		params.Data.Attributes.DeliveryServiceId, params.Data.Attributes.DailySlotId, false)
	if err != nil && err != mgo.ErrNotFound {
		return nil, err
	} else if err == mgo.ErrNotFound {
		return nil, errors.New("cart was not found")
	}
	// Commenting this code as ApplyDiscountRuleToCart func already used in GetCartTotalAndBasket
	/*couponOld := cart.Coupon
	var deliveryMode string
	if params.Data.Attributes.DeliveryMethod == `shipping` {
		deliveryMode = model.DELIVERY_MODE_SHIPPING
	} else {
		deliveryMode = model.DELIVERY_MODE_PICKUP
	}
	cart, err = service.ApplyDiscountRuleToCart(userId, uniqueId, storeId, couponOld, params.Data.Attributes.Payment.PaymentMethodId, deliveryMode, false)

	if err != nil {
		return nil, err
	}*/
	soNumber := helper.GenerateSoNumber()

	response := new(model.ShopeepayInitResponse)
	response.Data.Type = "shopeepay_init_response"
	response.Data.Id = helper.RandomString(9)
	response.Data.Attributes.Amount = fmt.Sprintf("%.02f", total)
	response.Data.Attributes.SoNumber = soNumber
	return response, nil
}

func ShopeepayCharge(storeID, userID, deviceID, glossaryId, clientId string, params model.ShopeepayChargeRequest) (*model.ShopeepayChargeResponse, error) {
	soNumber := params.Data.Attributes.SoNumber
	response := &model.ShopeepayChargeResponse{}
	tls := true
	if params.TLS == `0` {
		tls = false
	}
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, err
	}
	defer mongoSession.Close()
	filter := bson.M{"so_number": soNumber, "customer_id": userID}
	order := new(model.Order)
	mongoCollection := component.OrdersCollection(mongoSession)
	err = mongoCollection.Find(filter).One(order)
	if err != nil {
		return nil, errors.New("Order not found")
	}
	_, total, err := service.GetCartFinalTotal(storeID, userID, deviceID, params.Data.Attributes.Payment.PaymentMethodID, params.Data.Attributes.DeliveryServiceId, params.Data.Attributes.DailySlotId)
	if err != nil {
		return nil, err
	}
	shopClient := shopeepay.New()
	redirectUrl, err := shopClient.CreateOrder(soNumber, clientId, total)
	if err != nil {
		return nil, err
	}
	currentTimeStr := strconv.Itoa(int(time.Now().Unix()))
	redisHanlder := service.NewRedisHandler(component.RedisClient("master"))

	go func(soNumber, currentTimeStr string, paymentMethod int, redisHanlder *service.RedisHandler) {
		dbHandler := service.NewDBHandler()
		var orderId string
		err := dbHandler.DB(true).Raw(`SELECT id from orders where so_number = ?`, soNumber).Row().Scan(&orderId)
		if err != nil {
			return
		}
		paymentStatus := strconv.Itoa(model.PAYMENT_STATUS_WAITING_PAYMENT)
		msg := "waiting|" + currentTimeStr
		service.NewRedisHandler(component.RedisClient("master")).SetPaymentStatus(orderId, soNumber, paymentStatus, msg, paymentMethod)
	}(soNumber, currentTimeStr, model.PAYMENT_BY_SHOPEEPAY, redisHanlder)

	response.Data.Type = `shopeepay_charge_response`
	response.Data.ID = helper.RandomString(15)
	response.Data.Attributes.SoNumber = soNumber
	response.Data.Attributes.Status = `Success`
	response.Data.Attributes.WaitingInterval = config.GetString(`payment.shopeepay.check_status_interval`)
	response.Data.Attributes.CountdownTimer = config.GetString(`payment.shopeepay.countdown_timer`)
	response.Data.Attributes.PaymentCheckURL = helper.GetPaymentCheckURL(model.PAYMENT_BY_SHOPEEPAY, soNumber, params.Host, tls)
	response.Data.Attributes.Url = helper.GetThankYouPageURL(soNumber, params.Host, tls)
	response.Data.Attributes.ShopeepayUrl = redirectUrl
	return response, nil
}

func ShopeepayNotification(notificationPayload model.ShopeePayNotification) error {
	_, err := service.UpdateShopeepayOrderStatus(notificationPayload)
	if err != nil {
		return err
	}
	return nil
}

func GenerateBCAAccessToken(tokenRequest model.BCAAccessTokenRequest) (*model.BCAAccessTokenResponse, error) {
	client := bca.NewClient()
	token, err := client.GenerateAccessToken()
	
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), `GenerateBCAAccessToken`, `token`)
		return nil, err
	}
	response := model.BCAAccessTokenResponse{}
	response.AccessToken = token
	response.ExpiresIn =  `900`
	response.ResponseCode = "2007300"
	response.ResponseMessage = "Successful"
	response.TokenType = "bearer"
	return &response, nil
}

func BCANotification(notificationPayload model.BCAPaymentFlagRequest) model.BCAPaymentFlagResponse {
	response := model.BCAPaymentFlagResponse{}
	
	vaNumber := notificationPayload.VirtualAccountNo
	vaNumber = strings.ReplaceAll(vaNumber, " ", "")
	if vaNumber != `` && !regexp.MustCompile(`^[0-9]+$`).MatchString(vaNumber){
		response.ResponseCode = `4002501`
		response.ResponseMessage = `Invalid Field Format virtualAccountNo`
		response.VirtualAccountData.PaymentFlagStatus = `01`
		return response
	}

	redisHandler := service.NewRedisHandler(component.RedisClient("master"))
	redisData, err := redisHandler.GetBCAVirtualAccountData(vaNumber)
	if err != nil {
		response.ResponseCode = `4042512`
		response.ResponseMessage = "Bill not found"
		response.VirtualAccountData.PaymentFlagStatus = `01`
		return response
	}
	dbHandler := service.NewDBHandler()
	storeID := redisData[`store_id`]
	userID := redisData[`customer_id`]
	userIDInt, _ :=  strconv.Atoi(userID)
	customer, err := dbHandler.GetCustomerById(userIDInt)
	if err != nil {
		response.ResponseCode = `4042512`
		response.ResponseMessage = "Bill not found"
		response.VirtualAccountData.PaymentFlagStatus = `01`
		return response
	}

	//Validate mandatory fields
	valid, code, msg := bca.NewClient().ValidatePaymentMandatoryFields(notificationPayload, storeID, userID)
	if !valid {
		response.ResponseCode = code
		response.ResponseMessage = msg
		response.VirtualAccountData.PaymentFlagStatus = `01`
		return response
	}

	count, _ := dbHandler.GetAndSaveBcaExternalId(notificationPayload.ExternalId)
	if count > 0 {
		response.ResponseCode = `4092501`
		response.ResponseMessage = "Conflict"
		response.VirtualAccountData.PaymentFlagStatus = `01`
		return response
	}
	soNumber := redisData[`so_number`]
	
	//check if order alrady paid or cancelled
	var paymentStatusId int
	err = dbHandler.DB(true).Raw(`Select master_payment_status_id from orders where so_number = ?`, soNumber).Row().Scan(&paymentStatusId)
	if err != nil {
		response.ResponseCode = `4042512`
		response.ResponseMessage = "Bill not found"
		response.VirtualAccountData.PaymentFlagStatus = `01`
		return response
	}
	if paymentStatusId == model.PAYMENT_STATUS_FAILURE {
		response.ResponseCode = `4042519`
		response.ResponseMessage = "Bill expired"
		response.VirtualAccountData.PaymentFlagStatus = `01`
		return response
	}
	if paymentStatusId == model.PAYMENT_STATUS_SUCCESS {
		response.ResponseCode = `4042514`
		response.ResponseMessage = "Bill has been paid"
		response.VirtualAccountData.PaymentFlagStatus = `01`
		return response
	}
	
	paymentMethod := strconv.Itoa(model.PAYMENT_BY_BCA)
	_, total, _ := service.GetCartFinalTotal(storeID, userID, "", paymentMethod, redisData[`delivery_service_id`], redisData[`daily_slot_id`])
	paidFloat, _ := strconv.ParseFloat(notificationPayload.PaidAmount.Value, 64)
	if total != paidFloat {
		response.ResponseCode = `4042513`
		response.ResponseMessage = "Invalid Amount"
		response.VirtualAccountData.PaymentFlagStatus = `01`
		return response
	}
	
	// Bca notification will be received only in case of successfull notifications
	_, err = service.UpdateBCAOrderStatus(model.PAYMENT_STATUS_SUCCESS, soNumber, vaNumber, notificationPayload.PaymentRequestId)
	if err != nil {
		response.ResponseCode = `4002500`
		response.ResponseMessage = "Parsing Error"
		response.VirtualAccountData.PaymentFlagStatus = `01`
		return response
	}
	
	responseData := model.VirtualAccountDataNotification{}
	responseData.PaymentFlagStatus = `00`
	responseData.PaymentFlagReason = model.BCABillDescription {
		English: "Success",
		Indonesia: "Sukses",
	}
	responseData.PartnerServiceId = config.GetString(`payment.bca.partner_service_id`)
	responseData.CustomerNo = fmt.Sprintf("%s%s", userID, storeID)
	responseData.PaidAmount = model.BCAPaidAmount{
		Value: notificationPayload.PaidAmount.Value,
		Currency: notificationPayload.PaidAmount.Currency,
	}
	responseData.TotalAmount = model.BCAPaidAmount{
		Value: notificationPayload.PaidAmount.Value,
		Currency: notificationPayload.PaidAmount.Currency,
	}
	responseData.TrxDateTime = notificationPayload.TrxDateTime
	responseData.VirtualAccountNo = notificationPayload.VirtualAccountNo
	responseData.VirtualAccountName = customer.Name
	responseData.VirtualAccountEmail = ``
	responseData.VirtualAccountPhone = ``
	responseData.PaymentRequestId = notificationPayload.PaymentRequestId
	response.ResponseCode = `2002500`
	response.ResponseMessage = "Successful"
	response.VirtualAccountData = responseData
	return response
}

func BCAVAInit(storeId, userId, uniqueId string, params model.BCAVaInitRequest) (*model.BCAVaInitResponse, error) {
	// get cart data
	_, total, _, updateMsg, err := service.GetCartTotalAndBasket(storeId, userId, uniqueId,
		params.Data.Attributes.Payment.PaymentMethodId,
		params.Data.Attributes.DeliveryServiceId, params.Data.Attributes.DailySlotId, false)
	if err != nil && err != mgo.ErrNotFound {
		return nil, err
	} else if err == mgo.ErrNotFound {
		return nil, errors.New("cart was not found")
	}

	soNumber := helper.GenerateSoNumber()
	userIdInt, _ := strconv.Atoi(userId)
	_, err = service.NewDBHandler().GetCustomerById(userIdInt)
	if err != nil {
		return nil, errors.New(`customer not found`)
	}
	serviceId := config.GetString(`payment.bca.partner_service_id`)
	virtualAccountNumber := helper.GetBCAVirtualAccountNo(serviceId, userId, storeId)
	virtualAccountNumber = strings.ReplaceAll(virtualAccountNumber, " ", "")
	redisData := map[string]string{
		`accountNo` : virtualAccountNumber,
		`so_number` : soNumber,
		`store_id` : storeId,
		`customer_id` : userId,
		`delivery_service_id`: params.Data.Attributes.DeliveryServiceId,
		`daily_slot_id` : params.Data.Attributes.DailySlotId,
	}
	
	redisHandler := service.NewRedisHandler(component.RedisClient("master"))
	err = redisHandler.SetBCAVirtualAccountData(redisData)
	if err != nil {
		return nil, err
	}
	tls := true
	if params.Tls == `0` {
		tls = false
	}
	response := new(model.BCAVaInitResponse)
	response.Data.Type = "bca_va_init_response"
	response.Data.Id = helper.RandomString(9)
	response.Data.Attributes.Amount = fmt.Sprintf("%.02f", total)
	response.Data.Attributes.SoNumber = soNumber
	response.Data.Attributes.VirtualAccount = virtualAccountNumber
	response.Data.Attributes.Message = updateMsg
	response.Data.Attributes.PaymentInstruction = helper.GetHelpPageURL(model.PAGE_BCAPAYMENT_GUIDE, params.Host, tls)
	return response, nil
}

func BCAVACharge(storeId, userId, deviceId string, params model.BCAChargeRequest) (*model.BCAChargeResponse, error) {
	soNumber := params.Data.Attributes.SoNumber
	response := &model.BCAChargeResponse{}
	tls := true
	if params.TLS == `0` {
		tls = false
	}
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, err
	}
	defer mongoSession.Close()
	filter := bson.M{"so_number": soNumber, "customer_id": userId}
	order := new(model.Order)
	mongoCollection := component.OrdersCollection(mongoSession)
	err = mongoCollection.Find(filter).One(order)
	if err != nil {
		return nil, errors.New("Order not found")
	}
	currentTimeStr := strconv.Itoa(int(time.Now().Unix()))
	redisHanlder := service.NewRedisHandler(component.RedisClient("master"))

	go func(soNumber, currentTimeStr string, paymentMethod int, redisHanlder *service.RedisHandler) {
		dbHandler := service.NewDBHandler()
		var orderId string
		err := dbHandler.DB(true).Raw(`SELECT id from orders where so_number = ?`, soNumber).Row().Scan(&orderId)
		if err != nil {
			return
		}
		paymentStatus := strconv.Itoa(model.PAYMENT_STATUS_WAITING_PAYMENT)
		msg := "waiting|" + currentTimeStr
		redisHanlder.SetPaymentStatus(orderId, soNumber, paymentStatus, msg, paymentMethod)
	}(soNumber, currentTimeStr, model.PAYMENT_BY_BCA, redisHanlder)

	response.Data.Type = `bca_charge_response`
	response.Data.ID = helper.RandomString(15)
	response.Data.Attributes.SoNumber = soNumber
	response.Data.Attributes.Status = `Success`
	response.Data.Attributes.WaitingInterval = config.GetString(`payment.bca.check_status_interval`)
	response.Data.Attributes.CountdownTimer = config.GetString(`payment.bca.countdown_timer`)
	response.Data.Attributes.PaymentCheckURL = helper.GetPaymentCheckURL(model.PAYMENT_BY_BCA, params.Data.Attributes.VirtualAccount, params.Host, tls)
	return response, nil
}

func BCAPaymentInquiry(inquiryRequest model.BCABillInquiryRequest) model.BCABillInquiryResponse {
	vaNumber := inquiryRequest.VirtualAccountNo
	vaNumber = strings.ReplaceAll(vaNumber, " ", "")
	if vaNumber != `` && !regexp.MustCompile(`^[0-9]+$`).MatchString(vaNumber){
		res := bcaInquiryBillNotFoundResponse(inquiryRequest)
		res.ResponseCode = `4002401`
		res.ResponseMessage = `Invalid Field Format virtualAccountNo`
		return res
	}

	redisHandler := service.NewRedisHandler(component.RedisClient("master"))
	redisData, err := redisHandler.GetBCAVirtualAccountData(vaNumber)
	if err != nil {
		return bcaInquiryBillNotFoundResponse(inquiryRequest)
	}
	//Check for duplicate external id
	dbHandler := service.NewDBHandler()
	count, _ := dbHandler.GetAndSaveBcaExternalId(inquiryRequest.ExternalId)
	if count > 0 {
		res := bcaInquiryBillNotFoundResponse(inquiryRequest)
		res.ResponseCode = `4092401`
		res.ResponseMessage = "Conflict"
		return res
	}
	deliveryServiceId := redisData[`delivery_service_id`]
	dailySlotId := redisData[`daily_slot_id`]
	storeID := redisData[`store_id`]
	userID := redisData[`customer_id`]
	soNumber := redisData[`so_number`]
	deviceID := ``
	paymentMethodId := strconv.Itoa(model.PAYMENT_BY_BCA)
	userIDInt, _ :=  strconv.Atoi(userID)
	customer, err := dbHandler.GetCustomerById(userIDInt)
	if err != nil {
		return bcaInquiryBillNotFoundResponse(inquiryRequest)
	}
	valid, code, msg := bca.NewClient().ValidateInquiryMandatoryFields(inquiryRequest, storeID, userID)
	if !valid {
		res := bcaInquiryBillNotFoundResponse(inquiryRequest)
		res.ResponseCode = code
		res.ResponseMessage = fmt.Sprintf(" %s", msg) 
		res.VirtualAccountData.InquiryStatus = `01`
		return res
	}
	_, total, err := service.GetCartFinalTotal(storeID, userID, deviceID, paymentMethodId, deliveryServiceId, dailySlotId)
	if err != nil {
		return bcaInquiryBillNotFoundResponse(inquiryRequest)
	}
	// Check if already paid or failed
	var paymentStatusId int
	err = dbHandler.DB(true).Raw(`Select master_payment_status_id from orders where so_number = ?`, soNumber).Row().Scan(&paymentStatusId)
	if err != nil {
		return bcaInquiryBillNotFoundResponse(inquiryRequest)
	}

	if paymentStatusId == model.PAYMENT_STATUS_FAILURE {
		res := bcaInquiryBillNotFoundResponse(inquiryRequest)
		res.ResponseCode = `4042419`
		res.ResponseMessage = "Bill expired"
		return res
	}

	if paymentStatusId == model.PAYMENT_STATUS_SUCCESS {
		res := bcaInquiryBillNotFoundResponse(inquiryRequest)
		res.ResponseCode = `4042414`
		res.ResponseMessage = "Bill has already been paid"
		return res
	}

	response := model.BCABillInquiryResponse{}
	responseData := model.InquiryVirtualAccountData{}

	responseData.InquiryStatus = `00`
	responseData.InquiryReason = model.BCABillDescription {
		English: `Success`,
		Indonesia: `Sukses`,
	}
	responseData.PartnerServiceId = config.GetString(`payment.bca.partner_service_id`)
	responseData.CustomerNo = fmt.Sprintf("%s%s", userID, storeID)
	responseData.VirtualAccountNo = inquiryRequest.VirtualAccountNo
	responseData.VirtualAccountName = customer.Name
	responseData.VirtualAccountEmail = ``
	responseData.VirtualAccountPhone = ``
	responseData.InquiryRequestId = inquiryRequest.InquiryRequestId
	responseData.TotalAmount = model.BCAPaidAmount {
		Value: fmt.Sprintf("%.2f", total),
		Currency: model.BCA_CURRENCY_TEXT,
	}
	responseData.SubCompany = `00000`
	billDetails := []model.BCABillDetails{}
	// Empty bill details
	responseData.BillDetails = billDetails
	responseData.VirtualAccountTrxType = `1`
	response.ResponseCode = "2002400"
	response.ResponseMessage = "Success"
	response.VirtualAccountData = responseData
	// Update redis for inquiry request id
	redisData[`inquiry_request_id`] = inquiryRequest.InquiryRequestId
	redisHandler.SetBCAVirtualAccountData(redisData)
	return response
}

func GetPaymentStatusBCA(vaNumber string, glossary string) (*model.PaymentStatusResponse, error) {
	paymentMethod := model.PAYMENT_BY_BCA
	redisHandler := service.NewRedisHandler(component.RedisClient("master"))
	redisData, err := redisHandler.GetBCAVirtualAccountData(vaNumber)
	if err != nil {
		return nil, err
	}
	soNumber := redisData[`so_number`]
	newDBHandler := service.NewDBHandler()
	orderID, paymentStatusID, status, err := newDBHandler.GetPaymentStatus(paymentMethod, soNumber)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, soNumber+":"+err.Error(), "repository.GetPaymentStatusBCA", "GetPaymentStatusBCA")
		return nil, err
	}

	response := &model.PaymentStatusResponse{}
	response.Data.Type = "payment_status"
	response.Data.ID = orderID
	response.Data.Attributes.Status = "waiting"
	if paymentStatusID == model.PAYMENT_STATUS_WAITING_PAYMENT || paymentStatusID == model.PAYMENT_STATUS_WAITING_VERIFICATION {
		paymentStatusID, _ = service.GetPaymentStatusBCA(soNumber, orderID, vaNumber)
	}
	if paymentStatusID == model.PAYMENT_STATUS_SUCCESS {
		response.Data.Attributes.Status = "success"
	}

	if paymentStatusID == model.PAYMENT_STATUS_FAILURE || paymentStatusID == model.PAYMENT_STATUS_CANCELED {
		response.Data.Attributes.Status = "failed"
	}

	response.Data.Attributes.PaymentStatusID = strconv.Itoa(paymentStatusID)

	if response.Data.Attributes.Status == "failed" {
		response.Data.Attributes.PaymentStatus = "Payment Failed From Bank"
	} else {
		response.Data.Attributes.PaymentStatus = status
	}

	return response, nil
}

func bcaInquiryBillNotFoundResponse(inquiryRequest model.BCABillInquiryRequest) model.BCABillInquiryResponse {
	response := model.BCABillInquiryResponse{}
	responseData := model.InquiryVirtualAccountData{}
	response.ResponseCode = "4042412"
	response.ResponseMessage = "Bill not found"
	responseData.InquiryStatus = `01`
	responseData.InquiryReason = model.BCABillDescription {
		English: `Bill not found`,
		Indonesia: `Tagihan Tidak Ada`,
	}
	
	va := inquiryRequest.VirtualAccountNo
	responseData.PartnerServiceId = config.GetString(`payment.bca.partner_service_id`)
	responseData.CustomerNo = strings.ReplaceAll(va, config.GetString(`payment.bca.partner_service_id`), "")// fmt.Sprintf("%s%s", userID, storeID)
	responseData.VirtualAccountNo = inquiryRequest.VirtualAccountNo
	responseData.VirtualAccountName = ``
	responseData.VirtualAccountEmail = ``
	responseData.VirtualAccountPhone = ``
	responseData.InquiryRequestId = inquiryRequest.InquiryRequestId
	responseData.TotalAmount = model.BCAPaidAmount {
		Value: ``,
		Currency: ``,
	}
	responseData.SubCompany = ``
	billDetails := []model.BCABillDetails{}
	// Empty bill details
	responseData.BillDetails = billDetails
	responseData.VirtualAccountTrxType = ``
	response.VirtualAccountData = responseData
	return response
}

func BCACancellation(soNumber, vaNumber string) error {
	redisHandler := service.NewRedisHandler(component.RedisClient("master"))
	redisData, err := redisHandler.GetBCAVirtualAccountData(vaNumber)
	if err != nil {
		return errors.New(`invalid virtual account number`)
	}
	service.UpdateBCAOrderStatus(model.PAYMENT_STATUS_FAILURE, soNumber, vaNumber, redisData[`inquiry_request_id`])
	return nil
}

func OvoWalletTransactionHistory(userId, uniqueID, glossaryId, page, perPage string) (model.OvoTransactionsResponse, int, error) {
	res := model.OvoTransactionsResponse{}
	intPage, _ := strconv.Atoi(page)
	intPerPage, _ := strconv.Atoi(perPage)
	offset := (intPage - 1) * intPerPage
	transactionHistories, itemData, total, err := service.OvoWalletTransactionHistory(userId, offset, intPerPage)
	if err != nil {
		return res, total, errors.New(`ovo_transaction_history_err`)
	}
	
	res.Data.ID = helper.RandomString(8)
	res.Data.Type = `ovo_balance_transactions`
	res.Data.Attributes.Image = config.GetString(`default_images.ovo_transaction`)
	res.Data.Attributes.Title = `Your OVO Balance`
	res.Data.Relationships.OvoTransactions.Data = itemData
	res.Included = transactionHistories
	return res, total, nil
}

func dokuCreditCards(userId string) ([]model.CreditCard, error) {
	return service.NewDBHandler().GetCreditCards(userId)
}

func DeleteCard(userId, cardId string) error {
	err := service.NewDBHandler().DeleteCard(userId, cardId)
	if err != nil {
		return err
	}
	return nil
}
