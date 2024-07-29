package service

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	mgo "gopkg.in/mgo.v2"
	"gopkg.in/mgo.v2/bson"

	//	vt "github.com/Staylett/veritrans-golang"
	"github.com/jinzhu/gorm"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/component/doku"
	"github.com/mataharimall/hyperapi/component/nobu"
	"github.com/mataharimall/hyperapi/component/shopeepay"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cast"
	config "github.com/spf13/viper"
)

const (
	OvoWalletPayment = "OVO charge payment"
)

func buildPaymentError(result map[string]string, err error) error {
	if result != nil && result["transaction_message"] != `` && result["transaction_message"] != `NULL` {
		return errors.New(result["transaction_message"])
	}
	if err != nil {
		return err
	}
	return errors.New(`Payment failed. Please try again`)
}

func handlePaymentFailure(ctx, userID string, order *model.Order, coupon sql.NullString, paymentErr error) {
	if paymentErr == nil {
		return
	}
	var errRe error
	if coupon.Valid {
		errRe = ReactiveCoupon(userID, coupon.String, order.Cart)
	} else {
		errRe = ReactiveCoupon(userID, order.Cart.Coupon, order.Cart)
	}
	if errRe != nil {
		helper.Log(helper.InfoLevelLog, paymentErr.Error(), ctx, "failed reactive coupon")
	}
	helper.Log(helper.InfoLevelLog, paymentErr.Error(), ctx, "payment error")
}

func Pay(tx *gorm.DB, paymentMethod int, params map[string]string, cart *model.Cart, user *model.User, address *model.AddressAttributes) (map[string]string, error) {
	result := make(map[string]string)
	paymentResult := make(map[string]interface{})
	var paymentError error

	if paymentMethod == model.PAYMENT_BY_VERITRANS_CC ||
		paymentMethod == model.PAYMENT_BY_BANKTRANSFER_BCA ||
		paymentMethod == model.PAYMENT_BY_BANKTRANSFER_PERMATA ||
		paymentMethod == model.PAYMENT_BY_MANDIRI_BILLPAYMENT ||
		paymentMethod == model.PAYMENT_BY_VT_INSTALLMENT {
		paymentResult, paymentError = payVt(paymentMethod, params, user, address, cart)
	} else if paymentMethod == model.PAYMENT_BY_DOKU_CC {
		jsonbody, err := json.Marshal(params)
		if err != nil {
			return result, errors.New(`Unable to process payment data.`)
		}
		var data doku.DokuTokenData
		if err := json.Unmarshal(jsonbody, &data); err != nil {
			return result, errors.New(`Unable to process payment data..`)
		}
		paymentResult, paymentError = GetDokuSDK().Payment(data, address.Address, cart.Uniqueid)
		paymentResult = HyperizeDokuResult(paymentResult)
	} else if paymentMethod == model.PAYMENT_BY_OVO {
		paymentResult, paymentError = payOVO(params, user, address, cart)
	} else if paymentMethod == model.PAYMENT_BY_NOBU_QR {
		if params["verifiedBy"] == nobu.METHOD_CHECK_PAYMENT_STATUS {
			paymentResult, paymentError = GetNobuSDK().Payment(params)
			if paymentError != nil {
				return result, paymentError
			}
		} else if params["verifiedBy"] == nobu.METHOD_PAYMENT_NOTIFICATION {
			paymentError = nil
			paymentResult[`vendor_payment_source`] = params[`vendor_payment_source`]
			paymentResult[`status_message`] = params[`status_message`]
			paymentResult[`status_code`] = params[`status_code`]
			paymentResult[`vendor_payment_code`] = params[`vendor_payment_code`]
			paymentResult[`transaction_id`] = params[`transaction_id`]
			paymentResult[`transaction_status`] = params[`transaction_status`]
			paymentResult[`transaction_time`] = params[`transaction_time`]
			paymentResult[`bank`] = params[`bank`]
		} else {
			return result, errors.New(`incorrect QR payment verification method`)
		}
	} else {
		return result, errors.New(`payment method is not implemented yet.`)
	}

	result[`approval_code`] = `NULL`
	if val, ok := paymentResult[`approval_code`]; ok {
		result[`approval_code`], _ = val.(string)
	}
	result[`transaction_id`] = `NULL`
	if val, ok := paymentResult[`transaction_id`]; ok {
		result[`transaction_id`], _ = val.(string)
	}
	result[`response_code`] = `NULL`
	if val, ok := paymentResult[`status_code`]; ok {
		result[`response_code`], _ = val.(string)
	}
	result[`transaction_message`] = `NULL`
	if val, ok := paymentResult[`status_message`]; ok {
		result[`transaction_message`], _ = val.(string)
	}
	result[`transaction_status`] = ``
	if val, ok := paymentResult[`transaction_status`]; ok {
		result[`transaction_status`], _ = val.(string)
	}
	result[`transaction_time`] = time.Now().Format("2006-01-02 15:04:05")
	if val, ok := paymentResult[`transaction_time`]; ok {
		result[`transaction_time`], _ = val.(string)
	}
	result[`transaction_fraud`] = `NULL`
	if val, ok := paymentResult[`fraud_status`]; ok {
		result[`transaction_fraud`], _ = val.(string)
	}
	result[`biller_code`] = `NULL`
	if val, ok := paymentResult[`biller_code`]; ok {
		result[`biller_code`], _ = val.(string)
	}
	result[`bill_key`] = `NULL`
	if val, ok := paymentResult[`bill_key`]; ok {
		result[`bill_key`], _ = val.(string)
	}
	result[`permata_va_number`] = `NULL`
	if val, ok := paymentResult[`permata_va_number`]; ok {
		val2, ok := val.(string)
		if ok && val2 != `` {
			result[`permata_va_number`] = val2
		}
	}

	result[`bca_va_number`] = `NULL`
	if val, ok := paymentResult[`va_numbers`]; ok {
		val2, ok := val.([]interface{})
		if ok {
			if len(val2) > 0 {
				for _, v := range val2 {
					val3, found := v.(map[string]interface{})
					if found {
						_, found := val3[`va_number`]
						if found {
							val4, ok := val3[`va_number`].(string)
							if ok {
								result[`bca_va_number`] = val4
							}
						}
					}
					break
				}
			}
		}
	}
	result[`credit_card_number`] = `NULL`
	if val, ok := paymentResult[`masked_card`]; ok {
		result[`credit_card_number`], _ = val.(string)
	}

	result[`res_token_payment`] = `NULL`
	if val, ok := paymentResult[`res_token_payment`]; ok {
		result[`res_token_payment`], _ = val.(string)
	}

	result[`indomaret_payment_code`] = `NULL`
	if val, ok := paymentResult[`indomaret_payment_code`]; ok {
		result[`indomaret_payment_code`], _ = val.(string)
	}

	result[`vendor_payment_source`] = `NULL`
	if val, ok := paymentResult[`vendor_payment_source`]; ok {
		result[`vendor_payment_source`], _ = val.(string)
	}
	result[`vendor_payment_code`] = `NULL`
	if val, ok := paymentResult[`vendor_payment_code`]; ok {
		result[`vendor_payment_code`], _ = val.(string)
	}

	installment_term := "0"
	if params[`installment_term`] != "" {
		installment_term = params[`installment_term`]
	}

	ovo_id := `NULL`
	if params[`ovo_id`] != "" {
		ovo_id = params[`ovo_id`]
	}

	result[`bank`] = params[`bank`]
	if val, ok := paymentResult[`bank`]; ok {
		result[`bank`] = val.(string)
	}

	_sql := `INSERT INTO order_payments
	 (order_id, so_number, tenor, approval_code, transaction_id, response_code, transaction_status, transaction_time, transaction_message, transaction_fraud, mandiri_biller_code, mandiri_bill_key, permata_va_number, bca_va_number, credit_card_number, bank_name, indomaret_payment_code, vendor_payment_source, vendor_payment_code, ovo_payment_phone_number)
	 VALUES(?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`
	dbResult := tx.Exec(_sql, params[`orderId`], params[`soNumber`], installment_term, result[`approval_code`], result[`transaction_id`], result[`response_code`], result[`transaction_status`], result[`transaction_time`],
		result[`transaction_message`], result[`transaction_fraud`], result[`biller_code`], result[`bill_key`], result[`permata_va_number`], result[`bca_va_number`], result[`credit_card_number`], result[`bank`], result[`indomaret_payment_code`],
		result[`vendor_payment_source`], result[`vendor_payment_code`], ovo_id)
	if dbResult.Error != nil {
		return result, dbResult.Error
	}

	return result, paymentError
}

func payVt(paymentMethod int, params map[string]string, user *model.User, address *model.AddressAttributes, cart *model.Cart) (response map[string]interface{}, err error) {
	response = make(map[string]interface{})
	/*
		production := false
		if config.GetString(`payment.veritrans.mode`) == `production` {
			production = true
		}

		var (
			cert      = "./cacert.pem"
			serverKey = config.GetString(`payment.veritrans.server_id`)
			v         = vt.New(serverKey, production, cert)
		)

		zipCode := `11111`
		if address.Zip != `` {
			zipCode = address.Zip
		}

		phone := ``
		if address.Phone != `` {
			phone = address.Phone
		}
		var transaction_details = map[string]string{
			"order_id":     params[`soNumber`],
			"gross_amount": params[`orderTotal`],
		}
		var orderItems []map[string]string
		var shipCost float64
		var convenienceFee float64
		var subtotal float64
		if paymentMethod != model.PAYMENT_BY_BANKTRANSFER_BCA {
			for variantId, product := range cart.Products {
				productDetail, _ := product[`productdetail`].(map[string]interface{})
				price, okPrice := product[`price`].(float64)
				qty, okQty := product[`qty`].(string)

				var total float64
				if okPrice && okQty {
					kuantiti, _ := strconv.ParseFloat(qty, 64)
					total = price * kuantiti
				}

				subtotal += total

				orderItems = append(orderItems, map[string]string{
					`id`:         variantId,
					`price`:      strconv.FormatFloat(product[`price`].(float64), 'f', 0, 64),
					`quantity`:   product[`qty`].(string),
					`name`:       _vtLimitText(product[`variant_title`].(string), 50),
					`store_id`:   strconv.Itoa(cart.StoreId),
					`store_name`: _vtLimitText(productDetail[`store_name`].(string), 50),
				})
			}
			if params[`deliveryCost`] != `0` {
				shipCost, _ = strconv.ParseFloat(params["deliveryCost"], 64)
				orderItems = append(orderItems, map[string]string{
					`id`:       `shipping_cost_` + helper.RandomString(10),
					`price`:    params[`deliveryCost`],
					`quantity`: `1`,
					`name`:     `shipping cost`,
				})
			}
			if params[`convenienceFee`] != `0` {
				convenienceFee, _ = strconv.ParseFloat(params["convenienceFee"], 64)
				orderItems = append(orderItems, map[string]string{
					`id`:       `convenience_fee_` + helper.RandomString(10),
					`price`:    params[`convenienceFee`],
					`quantity`: `1`,
					`name`:     `convenience fee`,
				})
			}

			totalDiscount := GetCartDiscount(cart)
			grossAmount := (subtotal + shipCost + convenienceFee) - totalDiscount

			totGrossAmountInt, _ := strconv.ParseInt(fmt.Sprintf("%.0f", grossAmount), 10, 64)
			transaction_details["gross_amount"] = strconv.FormatInt(totGrossAmountInt, 10)

			totDiscount, _ := strconv.ParseInt(fmt.Sprintf("%.0f", totalDiscount), 10, 64)
			orderItems = append(orderItems, map[string]string{
				`id`:       `discount_` + helper.RandomString(10),
				`price`:    strconv.FormatInt(-totDiscount, 10),
				`quantity`: `1`,
				`name`:     "total Discount Hyper",
			})
			// for _, v := range cart.Discounts {
			// 	vmap, ok := v.(bson.M)
			// 	if !ok {
			// 		vmap, ok = v.(map[string]interface{})
			// 	}
			// 	discount, ok2 := vmap["discount_total"].(float64)
			// 	if ok && ok2 {
			// 		discountInt := int64(discount)
			// 		discountName, _ := vmap["discount_name"].(string)
			// 		orderItems = append(orderItems, map[string]string{
			// 			`id`:       `discount_` + helper.RandomString(10),
			// 			`price`:    strconv.FormatInt(-discountInt, 10),
			// 			`quantity`: `1`,
			// 			`name`:     discountName,
			// 		})
			// 	}
			// }
		}

		var address_details = map[string]string{
			"first_name":   address.Fullname,
			"last_name":    ``,
			"address":      address.Address,
			"city":         address.City,
			"postal_code":  zipCode,
			"phone":        phone,
			"country_code": "IDN",
		}

		var customer_details = map[string]interface{}{
			"first_name":       user.Name,
			"last_name":        ``,
			"email":            user.Email,
			"phone":            phone,
			"billing_address":  address_details,
			"shipping_address": address_details,
		}

		var transaction = make(map[string]interface{})

		if paymentMethod == model.PAYMENT_BY_VERITRANS_CC || paymentMethod == model.PAYMENT_BY_VT_INSTALLMENT {
			transaction["payment_type"] = "credit_card"
			var credit_card = map[string]string{
				"token_id": params[`token_id`],
				"bank":     params[`bank`],
			}

			if params[`installment_term`] != "" {
				credit_card["installment_term"] = params[`installment_term`]
			}

			transaction["credit_card"] = credit_card
			transaction["item_details"] = orderItems
		} else if paymentMethod == model.PAYMENT_BY_BANKTRANSFER_BCA {
			transaction["payment_type"] = "bank_transfer"
			transaction["bank_transfer"] = map[string]interface{}{
				"bank": `bca`,
				"free_text": map[string][3]map[string]string{
					"inquiry": {
						{"id": "NO.ORDER: " + params[`soNumber`], "en": "NO.ORDER: " + params[`soNumber`]},
						{"id": "EMAIL:", "en": "EMAIL:"},
						{"id": user.Email, "en": user.Email},
					},
					"payment": {
						{"id": "NO.ORDER: " + params[`soNumber`], "en": "NO.ORDER: " + params[`soNumber`]},
						{"id": "EMAIL:", "en": "EMAIL:"},
						{"id": user.Email, "en": user.Email},
					},
				},
			}
			transaction["custom_expiry"] = _getCustomExpiry("1H", params[`orderCreated`])
		} else if paymentMethod == model.PAYMENT_BY_BANKTRANSFER_PERMATA {
			transaction["payment_type"] = "bank_transfer"
			transaction["bank_transfer"] = map[string]interface{}{
				"bank": `permata`,
			}
			transaction["item_details"] = orderItems
			transaction["custom_expiry"] = _getCustomExpiry("1H", params[`orderCreated`])
		} else if paymentMethod == model.PAYMENT_BY_MANDIRI_BILLPAYMENT {
			transaction["payment_type"] = "echannel"
			transaction["echannel"] = map[string]interface{}{
				"bill_info1": `MatahariMall.com`,
				"bill_info2": params[`orderId`],
			}
			transaction["item_details"] = orderItems
			transaction["custom_expiry"] = _getCustomExpiry("1H", params[`orderCreated`])
		}

		transaction["transaction_details"] = transaction_details
		transaction["customer_details"] = customer_details

		payloadJson, err := json.Marshal(transaction)
		if err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), `payVt`, "payload json err")
		} else {
			helper.Log(helper.InfoLevelLog, string(payloadJson), `payVt`, "payload json")
		}

		resp, err := v.VtDirectCharge(transaction)
		if err != nil {
			return response, err
		}

		defer resp.Body.Close()

		if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
			return response, err
		}

		host, _ := os.Hostname()
		t := time.Now()
		logdata := map[string]interface{}{
			"so_number":  params[`soNumber`],
			"time":       t.Format("2006/01/02 15:04:05"),
			"host":       host,
			"credential": v,
			"payload":    string(payloadJson),
			"response":   response,
			"exception":  err,
		}
		SaveLog(logdata)

		// @todo: remove later
		temp := `loop response: `
		for k, v := range response {
			switch vtype := v.(type) {
			default:
				temp += fmt.Sprintf("%v:%T %v --- ", k, vtype, vtype)
			}
		}
		helper.Log(log.InfoLevel, temp, `payVt`, "vt Response")

		statusCodeStr, found := response[`status_code`].(string)
		if !found {
			return response, errors.New(`no 'status_code' field in response.`)
		}
		statusMessageStr, found := response[`status_message`].(string)
		if !found {
			return response, errors.New(`no 'status_message' field in response.`)
		}

		if paymentMethod == model.PAYMENT_BY_BANKTRANSFER_BCA || paymentMethod == model.PAYMENT_BY_BANKTRANSFER_PERMATA || paymentMethod == model.PAYMENT_BY_MANDIRI_BILLPAYMENT {
			if statusCodeStr != `201` {
				return response, errors.New(statusMessageStr)
			}
		} else if (paymentMethod == model.PAYMENT_BY_VERITRANS_CC || paymentMethod == model.PAYMENT_BY_VT_INSTALLMENT) && (statusCodeStr != `200` && statusCodeStr != `201`) {
			return response, errors.New(statusMessageStr)
		}
	*/
	return response, nil
}

func _vtLimitText(text string, length int) string {

	if len(text) <= length {
		return text
	} else {
		return text[0:length]
	}
}

func CancelVt(id string) {
	/*	production := false
		if config.GetString(`payment.veritrans.mode`) == `production` {
			production = true
		}

		var (
			cert      = "./cacert.pem"
			serverKey = config.GetString(`payment.veritrans.server_id`)
			v         = vt.New(serverKey, production, cert)
		)
		v.Cancel(id)
	*/
}

type customExpire struct {
	OrderTime      string `json:"order_time"`
	ExpiryDuration string `json:"expiry_duration"`
	Unit           string `json:"unit"`
}

func _getCustomExpiry(time string, orderTime string) *customExpire {
	switch time {
	case "1H":
		return &customExpire{
			OrderTime:      orderTime + " +0700",
			ExpiryDuration: "1",
			Unit:           "hour",
		}

	default:
		return nil
	}
}

func (dbHandler *DBHandler) DokuCharge(storeID, userID, uniqueID string, params model.DokuChargeRequest, order *model.Order) (*model.CreateRequestOrderResponse, error) {
	ctx := "DokuCharge"
	response := new(model.CreateRequestOrderResponse)

	var orderID, salesOrderID, soStoreNumber, addressID string
	var coupon sql.NullString
	err := dbHandler.DB(true).Raw(`SELECT o.id, so.id, so.so_store_number, sos.customer_address_id, oc.coupon FROM orders as o
	INNER JOIN sales_orders so ON so.order_id = o.id
	INNER JOIN sales_order_shippings sos ON sos.sales_order_id = so.id
	LEFT JOIN order_coupons oc ON oc.order_id = o.id
	WHERE o.so_number = ?`, params.Data.Attributes.Payment.SoNumber).Row().Scan(&orderID, &salesOrderID, &soStoreNumber, &addressID, &coupon)

	if err != nil {
		return response, errors.New("Can't find the order")
	}

	userIDInt, _ := strconv.Atoi(userID)
	customer, err := dbHandler.GetCustomerById(userIDInt)

	if params.Data.Attributes.Payment.Email == "" {
		params.Data.Attributes.Payment.Email = config.GetString("default_email")
	}

	if err != nil {
		e := errors.New(`Can't load the customer.`)
		helper.Log(helper.InfoLevelLog, e.Error(), ctx, "getCustomerById")
		return response, e
	}

	deliveryCostStr := `0` // FIXME G10, this needs to be calculated
	paymentParams := map[string]string{
		`res_response_code`:     params.Data.Attributes.Payment.StatusCode,
		`res_token_code`:        params.Data.Attributes.Payment.TokenCode,
		`res_response_msg`:      params.Data.Attributes.Payment.Message,
		`res_amount`:            params.Data.Attributes.Payment.Amount,
		`res_transaction_id`:    params.Data.Attributes.Payment.SoNumber,
		`res_device_id`:         params.Data.Attributes.Payment.DeviceId,
		`res_token_id`:          params.Data.Attributes.Payment.TokenId,
		`res_pairing_code`:      params.Data.Attributes.Payment.PairingCode,
		`res_name`:              params.Data.Attributes.Payment.Name,
		`res_data_email`:        params.Data.Attributes.Payment.Email,
		`res_data_mobile_phone`: params.Data.Attributes.Payment.Phone,
		`res_payment_channel`:   params.Data.Attributes.Payment.Channel,
		`doku_hash`:             params.Data.Attributes.Payment.DokuHash,
		`basket`:                params.Data.Attributes.Payment.Basket,
		`orderId`:               orderID,
		`soNumber`:              params.Data.Attributes.Payment.SoNumber,
		`orderTotal`:            params.Data.Attributes.Payment.Amount,
		`deliveryCost`:          deliveryCostStr,
		`orderCreated`:          order.Time.Format("2006-01-02 15:04:05"),
		`token_id`:              params.Data.Attributes.Payment.TokenCode,
		`bank`:                  `n/a`,
	}

	address := &model.AddressAttributes{}
	if addressID != `0` {
		address, err = dbHandler.GetAddressByID(addressID, false)
		if err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), ctx, "getAddressID")
			return response, err
		}
	} else {
		address.Fullname = "Customer"
		address.Address = "Address"
		address.City = "City"
	}
	paymentResult, paymentErr := Pay(dbHandler.DB(true), model.PAYMENT_BY_DOKU_CC, paymentParams, &order.Cart, customer, address)

	if paymentResult[`response_code`] == `0000` {
		dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderID, model.PAYMENT_STATUS_SUCCESS, `CC charge`, true, 0)
		dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_PENDING_SHIPMENT, `CC charge`, ``, true, true)
	} else {
		paymentErr = buildPaymentError(paymentResult, paymentErr)
		dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderID, model.PAYMENT_STATUS_FAILURE, `CC charge`, true, 0)
		dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_CANCELED, `CC charge`, ``, true, true)
	}

	if paymentErr != nil {
		//handlePaymentFailure(ctx, userID, order, coupon, paymentErr)
		/*t := time.Now()
		host, _ := os.Hostname()
		logdata := map[string]interface{}{
			"so_number": params.Data.Attributes.Payment.SoNumber,
			"time":      t.Format("2006/01/02 15:04:05"),
			"host":      host,
			"payload":   paymentParams,
			"response":  response,
			"exception": paymentErr.Error(),
		}
		SaveLog(logdata)*/

		return response, paymentErr
	}
	// Payment method id is required because saved token belong to a payment method
	go dbHandler.SaveCreditCardToken(paymentResult[`credit_card_number`], paymentResult[`bank`], paymentResult[`res_token_payment`], userID)

	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, err
	}
	defer mongoSession.Close()

	mongoCartCollection := component.CartsCollection(mongoSession)
	storeIDInt, _ := strconv.Atoi(storeID)
	filter := bson.M{"store_id": storeIDInt, "customer_id": userID} // @todo: should add 'uniqueid' too?!
	err = mongoCartCollection.Remove(filter)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "remove cart from mongo")
		//return response, errors.New("Creating new Order failed")
	}

	tls := false
	if params.TLS == "1" {
		tls = true
	}

	thankYouURL := helper.GetThankYouPageURL(params.Data.Attributes.Payment.SoNumber, params.Host, tls)

	response.Data.Type = "success"
	response.Data.ID = orderID
	response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
	response.Data.Attributes.Title = "Success"
	response.Data.Attributes.Message = "Success"
	response.Data.Attributes.Url = thankYouURL
	response.Data.Attributes.SoNumber = params.Data.Attributes.Payment.SoNumber
	response.Data.Attributes.Pricing = model.Pricing{
		Currency:     helper.GetCurrencyText(),
		TotalPrice:   params.Data.Attributes.Payment.Amount,
		Tax:          `0`,
		ShippingCost: deliveryCostStr,
	}

	return response, nil
}

func (dbHandler *DBHandler) VeritransCharge(storeID, userID, uniqueID string, params model.VeritransChargeRequest, order *model.Order) (*model.CreateRequestOrderResponse, error) {
	ctx := "VeritransCharge"
	response := new(model.CreateRequestOrderResponse)
	/*
		productVariantsQuantity := make(map[string]int64)
		for productId, product := range order.Cart.Products {
			qty := product[`qty`].(string)
			qtyInt64, _ := strconv.ParseInt(qty, 10, 64)
			productVariantsQuantity[productId] = qtyInt64
		}

		orderSubTotal, _, _, err := _calculateProductsTotalAndWeight(productVariantsQuantity)
		if err != nil {
			return response, err
		}
	*/

	isDigitalOrder := helper.IsDigitalStore(storeID)

	orderSubTotalWithoutDiscount := int64(GetCartTotal(&order.Cart, false))
	discountTotal := int64(GetCartDiscount(&order.Cart))
	var deliveryCost int64
	if !order.PickUp {
		if !isDigitalOrder {
			newDBHandler := NewDBHandler()
			thisStore, err := newDBHandler.GetStoreById(storeID)
			if err != nil {
				return nil, errors.New(err.Error())
			}
			deliveryCost, _ = helper.CalculateDeliveryCost(orderSubTotalWithoutDiscount, thisStore.Attributes.StoreType, order.Cart.Distance)
			handlingFee, _ := GetHandlingFeeFromCart(&order.Cart)
			deliveryCost = deliveryCost + int64(handlingFee)
		}
	}
	convenienceFee := helper.CalculateConvenienceFee(int64(orderSubTotalWithoutDiscount), storeID)
	serviceFee := helper.GetServiceFeeConfig()
	orderTotal := (orderSubTotalWithoutDiscount + deliveryCost + int64(serviceFee)) - discountTotal
	deliveryCostStr := strconv.FormatInt(deliveryCost, 10)
	convenienceFeeStr := strconv.FormatInt(convenienceFee, 10)
	serviceFeeStr := strconv.FormatFloat(serviceFee, 'f', 0, 64)

	var orderID, salesOrderID, soStoreNumber, addressID string
	var coupon sql.NullString
	err := dbHandler.DB(true).Raw(`SELECT o.id, so.id, so.so_store_number, sos.customer_address_id, oc.coupon FROM orders as o
	INNER JOIN sales_orders so ON so.order_id = o.id
	INNER JOIN sales_order_shippings sos ON sos.sales_order_id = so.id
	LEFT JOIN order_coupons oc ON oc.order_id = o.id
	WHERE o.so_number = ?`, params.Data.Attributes.SoNumber).Row().Scan(&orderID, &salesOrderID, &soStoreNumber, &addressID, &coupon)

	if err != nil {
		return response, errors.New("Can't find the order")
	}

	paymentParams := map[string]string{
		`orderId`:          orderID,
		`soNumber`:         params.Data.Attributes.SoNumber,
		`orderTotal`:       strconv.FormatInt(orderTotal, 10),
		`deliveryCost`:     deliveryCostStr,
		`convenienceFee`:   convenienceFeeStr,
		`serviceFee`:       serviceFeeStr,
		`orderCreated`:     order.Time.Format("2006-01-02 15:04:05"),
		`token_id`:         params.Data.Attributes.Payment.TokenID,
		`bank`:             params.Data.Attributes.Payment.Bank,
		`installment_term`: params.Data.Attributes.Payment.InstallmentTerm,
	}

	userIDInt, _ := strconv.Atoi(userID)
	customer, err := dbHandler.GetCustomerById(userIDInt)

	if customer.Email == "" {
		customer.Email = config.GetString("default_email")
	}

	if err != nil {
		e := errors.New(`Can't load the customer.`)
		helper.Log(helper.InfoLevelLog, e.Error(), ctx, "getCustomerById")
		return response, e
	}

	address := &model.AddressAttributes{}
	if addressID != `0` {
		address, err = dbHandler.GetAddressByID(addressID, false)
		if err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), ctx, "getAddressID")
			return response, err
		}
	} else {
		address.Fullname = "Customer"
		address.Address = "Address"
		address.City = "City"
	}
	payment_method := model.PAYMENT_BY_VERITRANS_CC
	if params.Data.Attributes.Payment.InstallmentTerm != "" {
		payment_method = model.PAYMENT_BY_VT_INSTALLMENT
	}
	paymentResult, paymentErr := Pay(dbHandler.DB(true), payment_method, paymentParams, &order.Cart, customer, address)

	if paymentResult[`transaction_status`] == `deny` {
		paymentErr = buildPaymentError(paymentResult, paymentErr)
		dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderID, model.PAYMENT_STATUS_FAILURE, `CC charge`, true, 0)
		dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_CANCELED, `CC charge`, ``, true, true)
	}

	if paymentResult[`transaction_status`] == `capture` {
		dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderID, model.PAYMENT_STATUS_SUCCESS, `CC charge`, true, 0)
		dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_PENDING_SHIPMENT, `CC charge`, ``, true, true)
	}

	if paymentResult[`transaction_status`] == `capture` && paymentResult[`transaction_fraud`] == `challenge` {
		dbHandler._createOrderEmail(paymentResult, params.Data.Attributes.SoNumber, salesOrderID, address.Phone, customer.Name, customer.Email, model.PAYMENT_BY_VERITRANS_CC, model.PAYMENT_STATUS_PENDING, orderID, soStoreNumber, storeID, true)
	}

	if paymentErr != nil {
		//handlePaymentFailure(ctx, userID, order, coupon, paymentErr)
		t := time.Now()
		host, _ := os.Hostname()
		logdata := map[string]interface{}{
			"so_number": params.Data.Attributes.SoNumber,
			"time":      t.Format("2006/01/02 15:04:05"),
			"host":      host,
			"payload":   paymentParams,
			"response":  response,
			"exception": paymentErr.Error(),
		}
		SaveLog(logdata)

		return response, paymentErr
	}

	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, err
	}
	defer mongoSession.Close()

	mongoCartCollection := component.CartsCollection(mongoSession)
	storeIDInt, _ := strconv.Atoi(storeID)
	filter := bson.M{"store_id": storeIDInt, "customer_id": userID} // @todo: should add 'uniqueid' too?!
	err = mongoCartCollection.Remove(filter)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "remove cart from mongo")
		//return response, errors.New("Creating new Order failed")
	}

	tls := false
	if params.TLS == "1" {
		tls = true
	}

	thankYouURL := helper.GetThankYouPageURL(params.Data.Attributes.SoNumber, params.Host, tls)

	response.Data.Type = "success"
	response.Data.ID = orderID
	response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
	response.Data.Attributes.Title = "Success"
	response.Data.Attributes.Message = "Success"
	response.Data.Attributes.Url = thankYouURL
	response.Data.Attributes.SoNumber = params.Data.Attributes.SoNumber
	response.Data.Attributes.Pricing = model.Pricing{
		Currency:       helper.GetCurrencyText(),
		TotalPrice:     strconv.FormatInt(orderTotal, 10),
		Tax:            `0`,
		ShippingCost:   deliveryCostStr,
		ConvenienceFee: convenienceFeeStr,
		ServiceFee:     serviceFeeStr,
	}

	return response, nil
}

func payOVO(params map[string]string, user *model.User, address *model.AddressAttributes, cart *model.Cart) (response map[string]interface{}, err error) {
	response = make(map[string]interface{})

	var transaction = make(map[string]interface{})

	transaction["order_id"] = params[`soNumber`]

	orderTotal, errOrderTotal := strconv.ParseFloat(params[`orderTotal`], 64)
	if err != nil {
		return nil, errOrderTotal
	}
	transaction["gross_amount"] = int64(orderTotal)

	phone := ``
	if address.Phone != `` {
		phone = address.Phone
	}

	transaction["customer"] = map[string]interface{}{
		"first_name": user.Name,
		"last_name":  ``,
		"email":      user.Email,
		"phone":      phone,
	}

	var orderItems []map[string]interface{}
	var promotionDiscAmount float64 = 0
	for variantId, product := range cart.Products { 
		var price float64
		if _, ok := product[`price`].(string); !ok {
			price = product[`price`].(float64)
		} else {
			price, _ = strconv.ParseFloat(product[`price`].(string), 64)
		}
		qty, _ := strconv.Atoi(product[`qty`].(string))

		orderItems = append(orderItems, map[string]interface{}{
			`id`:       variantId,
			`price`:    int64(price),
			`quantity`: qty,
			`name`:     product[`variant_title`].(string),
		})
		promotionDiscounts, _ := product["discounts"].(map[string]interface{})
		for _, proDis := range promotionDiscounts {
			disc := proDis.(map[string]interface{})
			promotionDiscAmount += disc[`total_discount`].(float64)
		}
	}
	if promotionDiscAmount > 0 {
		orderItems = append(orderItems, map[string]interface{}{
			`id`:       helper.RandomString(5),
			`price`:    int64(promotionDiscAmount),
			`quantity`: 1,
			`name`:     `Product discount`,
		})
	}
	if params[`deliveryCost`] != `0` {
		deliveryCost, _ := strconv.ParseFloat(params[`deliveryCost`], 64)
		orderItems = append(orderItems, map[string]interface{}{
			`id`:       `shipping_cost_` + helper.RandomString(10),
			`price`:    int64(deliveryCost),
			`quantity`: 1,
			`name`:     `shipping cost`,
		})
	}

	for _, v := range cart.Discounts {
		vmap, ok := v.(bson.M)
		if !ok {
			vmap, ok = v.(map[string]interface{})
		}
		discount, ok2 := vmap["discount_total"].(float64)
		if ok && ok2 {
			discountInt := int64(discount)
			discountName, _ := vmap["discount_name"].(string)
			orderItems = append(orderItems, map[string]interface{}{
				`id`:       `discount_` + helper.RandomString(10),
				`price`:    -discountInt,
				`quantity`: 1,
				`name`:     discountName,
			})
		}
	}

	transaction["payment_method"] = model.PAYMENT_BY_OVO
	transaction["items"] = orderItems
	transaction["payment_info"] = map[string]string{
		"phone": params[`ovo_id`],
	}

	payloadJson, err := json.Marshal(transaction)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), `payOVO`, "payload json err")
	} else {
		helper.Log(helper.InfoLevelLog, string(payloadJson), `payOVO`, "payload json")
	}

	response["transaction_id"] = GetOvoTxnID(params[`soNumber`])
	response["transaction_status"] = "00"
	response["transaction_message"] = "Success"
	response["vendor_payment_source"] = "ovo"
	response["vendor_payment_code"] = params["ovo_id"]

	/*host, _ := os.Hostname()
	t := time.Now()
	logdata := map[string]interface{}{
		"so_number":  params[`soNumber`],
		"time":       t.Format("2006/01/02 15:04:05"),
		"host":       host,
		"credential": "ovopay",
		"payload":    string(payloadJson),
		"response":   response,
		"exception":  err,
	}
	SaveLog(logdata)*/

	return response, nil

}

func (dbHandler *DBHandler) OvoCharge(storeID, userID, uniqueID string, params model.OvoChargeRequest, order *model.Order) (*model.OvoChargeResponse, error) {
	ctx := "OvoCharge"
	response := new(model.OvoChargeResponse)

	orderSubTotalWithoutDiscount := int64(GetCartTotal(&order.Cart, false))
	discountTotal := int64(GetCartDiscount(&order.Cart))
	var deliveryTotalCost int64
	if !order.PickUp {
		deliveryCost, err := dbHandler.GetDeliveryFeeV2(params.Data.Attributes.DeliveryServiceId, params.Data.Attributes.DailySlotId)
		if err != nil {
			return nil, err
		}
		handlingFee, _ := GetHandlingFeeFromCart(&order.Cart)
		deliveryTotalCost = int64(deliveryCost) + int64(handlingFee)
	}
	convenienceFee := helper.CalculateConvenienceFee(int64(orderSubTotalWithoutDiscount), storeID)
	serviceFee := helper.GetServiceFeeConfig()
	orderTotal := (orderSubTotalWithoutDiscount + deliveryTotalCost + convenienceFee + int64(serviceFee)) - discountTotal
	deliveryCostStr := strconv.FormatInt(deliveryTotalCost, 10)
	convenienceFeeStr := strconv.FormatInt(convenienceFee, 10)
	serviceFeeStr := strconv.FormatFloat(serviceFee, 'f', 0, 64)
	var orderID, salesOrderID, soStoreNumber, addressID string
	var coupon sql.NullString
	err := dbHandler.DB(true).Raw(`SELECT o.id, so.id, so.so_store_number, sos.customer_address_id, oc.coupon FROM orders as o
	INNER JOIN sales_orders so ON so.order_id = o.id
	INNER JOIN sales_order_shippings sos ON sos.sales_order_id = so.id
	LEFT JOIN order_coupons oc ON oc.order_id = o.id
	WHERE o.so_number = ?`, params.Data.Attributes.SoNumber).Row().Scan(&orderID, &salesOrderID, &soStoreNumber, &addressID, &coupon)

	if err != nil {
		return response, errors.New("Can't find the order")
	}

	ovoID := params.Data.Attributes.Payment.OvoID
	/* Commented out because loyalty-back has been replaced with POS payment
	isLinked, oID, _ := getOvoSDK().IsLinkageVerifiedByPhone(ovoID)
	if isLinked {
		ovoID = oID
	}*/

	paymentParams := map[string]string{
		`orderId`:        orderID,
		`soNumber`:       params.Data.Attributes.SoNumber,
		`orderTotal`:     strconv.FormatInt(orderTotal, 10),
		`deliveryCost`:   deliveryCostStr,
		`convenienceFee`: convenienceFeeStr,
		`serviceFee`:     serviceFeeStr,
		`orderCreated`:   order.Time.Format("2006-01-02 15:04:05"),
		`ovo_id`:         ovoID,
	}

	userIDInt, _ := strconv.Atoi(userID)
	customer, err := dbHandler.GetCustomerById(userIDInt)

	if customer.Email == "" {
		customer.Email = config.GetString("default_email")
	}

	if err != nil {
		e := errors.New(`Can't load the customer.`)
		helper.Log(helper.InfoLevelLog, e.Error(), ctx, "getCustomerById")
		return response, e
	}

	address := &model.AddressAttributes{}
	if addressID != `0` {
		address, err = dbHandler.GetAddressByID(addressID, false)
		if err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), ctx, "getAddressID")
			return response, err
		}
	} else {
		address.Fullname = "Customer"
		address.Address = "Address"
		address.City = "City"
	}
	payment_method := model.PAYMENT_BY_OVO

	_, paymentErr := Pay(dbHandler.DB(true), payment_method, paymentParams, &order.Cart, customer, address)

	if paymentErr != nil {
		dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderID, model.PAYMENT_STATUS_FAILURE, `OVO charge payment`, true, 0)
		dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_CANCELED, `OVO charge payment`, ``, true, true)
		//handlePaymentFailure(ctx, userID, order, coupon, paymentErr)
		/*t := time.Now()
		host, _ := os.Hostname()
		logdata := map[string]interface{}{
			"so_number": params.Data.Attributes.SoNumber,
			"time":      t.Format("2006/01/02 15:04:05"),
			"host":      host,
			"payload":   paymentParams,
			"response":  response,
			"exception": paymentErr.Error(),
		}
		SaveLog(logdata)*/

		return response, errors.New("Payment failed")
	}

	go func(db *DBHandler, oid, soid, ovoId, soNum string, amt int64) {
		res, err := OvoPayCharge(ovoId, soNum, amt)
		if res != nil && res.Type == "0210" && res.ProcessingCode == "040000" && res.ResponseCode == "00" {
			db.UpdatePaymentStatus(db.DB(true), oid, model.PAYMENT_STATUS_SUCCESS, `CC charge`, true, 0)
			db.UpdateShippingStatus(db.DB(true), soid, model.ORDER_STATUS_PENDING_SHIPMENT, `CC charge`, ``, true, true)
			mongoSession, err := component.MongoSession("")
			if err == nil && mongoSession != nil {
				defer mongoSession.Close()
				_ = UpdateOvoPoints(res)
				ovoDetailsCollection := component.OvoDetailsCollection(mongoSession)
				details := &model.OvoPaymentDetails{
					SoNumber:     soNum,
					ApprovalCode: res.ApprovalCode,
					OvoID:        res.TRes.OvoID,
					CashUsed:     res.TRes.CashUsed,
					PointsUsed:   res.TRes.PointsUsed,
				}
				ovoDetailsCollection.Insert(details)
				mongoCartCollection := component.CartsCollection(mongoSession)
				storeIDInt, _ := strconv.Atoi(storeID)
				filter := bson.M{"store_id": storeIDInt, "customer_id": userID} // @todo: should add 'uniqueid' too?!
				err = mongoCartCollection.Remove(filter)
				if err != nil {
					helper.Log(helper.InfoLevelLog, err.Error(), ctx, "remove cart from mongo")
				}
			}
		} else {
			if err == nil {
				err = errors.New("Payment failed")
			}
			NewRedisHandler(component.RedisClient("master")).SetPaymentStatus(
				oid, soNum, strconv.Itoa(model.PAYMENT_STATUS_FAILURE), err.Error(), model.PAYMENT_BY_OVO)
			db.UpdatePaymentStatus(db.DB(true), oid, model.PAYMENT_STATUS_FAILURE, `CC charge`, true, 0)
			db.UpdateShippingStatus(db.DB(true), soid, model.ORDER_STATUS_CANCELED, `CC charge`, ``, true, true)
			//handlePaymentFailure(ctx, userID, order, coupon, err)
		}
	}(dbHandler, orderID, salesOrderID, ovoID, params.Data.Attributes.SoNumber, orderTotal)

	tls := false
	if params.TLS == "1" {
		tls = true
	}

	thankYouURL := helper.GetThankYouPageURL(params.Data.Attributes.SoNumber, params.Host, tls)

	response.Data.Type = "success"
	response.Data.ID = orderID
	response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
	response.Data.Attributes.Title = "Success"
	response.Data.Attributes.Message = "Success"
	response.Data.Attributes.Url = thankYouURL
	response.Data.Attributes.WaitingInterval = config.GetString(`mmpayment.check_status_interval`)
	response.Data.Attributes.CountdownTimer = config.GetString(`mmpayment.countdown_timer`)
	response.Data.Attributes.PaymentCheckURL = helper.GetPaymentCheckURL(model.PAYMENT_BY_OVO, params.Data.Attributes.SoNumber, params.Host, params.TLS == "1")
	response.Data.Attributes.SoNumber = params.Data.Attributes.SoNumber
	response.Data.Attributes.Pricing = model.Pricing{
		Currency:       helper.GetCurrencyText(),
		TotalPrice:     strconv.FormatInt(orderTotal, 10),
		Tax:            `0`,
		ShippingCost:   deliveryCostStr,
		ConvenienceFee: convenienceFeeStr,
		ServiceFee:     serviceFeeStr,
	}

	return response, nil
}

//func (dbHandler *DBHandler) OvoCheck(storeID, userID, uniqueID, debitCall string, params model.OvoWalletChargeRequest) (*model.OvoWalletChargeResponse, error) {
//
//	ovoId := params.Data.Attributes.Payment.OvoID
//
//	resp1, err := OvoWalletGetAccessToken(ovoId, uniqueID, model.OvoWalletAccessTokenRequest{})
//	b, _ := json.Marshal(resp1)
//	fmt.Println(string(b))
//	if err != nil {
//		log.Errorf("Error calling access token api: %v", err)
//		return nil, err
//	}
//
//	resp, err := OvoWalletPayCharge(ovoId, "", "8755234926", uniqueID, debitCall, params.Data.Attributes.Payment.AuthCode, resp1.AccessToken, 3000)
//	log.Infof("Response from OvoWalletPayCharge: %v with err: %v", resp, err)
//	response := new(model.OvoWalletChargeResponse)
//
//	response.Data.Type = "success"
//	response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
//	response.Data.Attributes.Title = "Success"
//	response.Data.Attributes.Message = "Success"
//	response.Data.Attributes.WaitingInterval = config.GetString(`mmpayment.check_status_interval`)
//	response.Data.Attributes.CountdownTimer = config.GetString(`mmpayment.countdown_timer`)
//	response.Data.Attributes.PaymentCheckURL = helper.GetPaymentCheckURL(model.PAYMENT_BY_OVO, params.Data.Attributes.SoNumber, params.Host, params.TLS == "1")
//	response.Data.Attributes.SoNumber = params.Data.Attributes.SoNumber
//
//	b, _ = json.Marshal(resp)
//	response.Data.Attributes.PaymentWebviewUrl = string(b)
//
//	return response, err
//}

func (dbHandler *DBHandler) OvoWalletActivation(userID, uniqueID, phoneNumber string) (*model.OvoAccountActivationResponse, error) {
	ctx := "OvoWalletActivation"
	userIDInt, _ := strconv.Atoi(userID)
	customer, err := dbHandler.GetCustomerWithOvoDetailsById(userIDInt)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "GetCustomerWithOvoDetailsById")
		return nil, errors.New(`customer_not_found`)
	}
	//ovoUser, _ := dbHandler.CustomerOvoByOvoPhone(phoneNumber)
	// if ovoUser.ID > 1 && ovoUser.ID != userIDInt {
	//	return nil, errors.New(`another_customer_error`)
	// }
	resp, err := OvoWalletAccountActivation(phoneNumber, uniqueID)
	if err != nil && resp == nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[OvoWalletActivation]", "OVO")
		return nil, errors.New(`ovo_wallet_activation_error`)
	}
	if resp.ResponseCode == `4030707` || resp.ResponseCode == `4030715`{
		return nil, errors.New(`ovo_account_blocked`)
	}

	ovoAccountStatus := resp.AdditionalInfo.Account.AccountStatus
	if ovoAccountStatus == model.OvoWalletStatusCanRegister || ovoAccountStatus == model.OvoWalletStatusBlock {
		return nil, errors.New(`not_registed_or_block_by_ovo`)
	}
	response := new(model.OvoAccountActivationResponse)
	response.Data.ID = helper.RandomString(6)
	response.Data.Type = `ovo_wallet_activation`
	response.Data.Attributes.ResponseMessage = resp.ResponseMessage
	response.Data.Attributes.LinkageToken = resp.LinkageToken
	response.Data.Attributes.ActivationWebview = resp.ActivationWebview
	response.Data.Attributes.ActivationStatus = ovoAccountStatus
	
	if len(resp.LinkageToken) != 0 {
		customer.OvoWalletAccessToken = resp.LinkageToken
		customer.OvoWalletLinkageToken = resp.LinkageToken
		customer.OvoWalletTokenUpdatedTime = time.Now().Format("2006-01-02 15:04:05")
		customer.OvoWalletBindStatus = "0"
		if len(customer.OvoID) == 0 {
			customer.OvoID = phoneNumber
			u, err := dbHandler.InsertNewCustomerOvo(customer)
			// getting user nil if customer alrady exists
			if u == nil {	
				err = dbHandler.UpdateCustomerOvoInfo(*customer)
				if err != nil {
					return nil, errors.New(`ovo_wallet_activation_error`)
				}
			}
			if err != nil {
				helper.Log(helper.ErrorLevelLog, err.Error(), "[OvoWalletActivation]", "OVO")
				return nil, errors.New(`ovo_wallet_activation_error`)
			}
		}else{
			customer.OvoID = phoneNumber
			err = dbHandler.UpdateCustomerOvoInfo(*customer)
			if err != nil {
				return nil, errors.New(`ovo_wallet_activation_error`)
			}
		}
	}
	return response, nil
}

func (dbHandler *DBHandler) OvoWalletToken(userID, uniqueID string, params model.OvoWalletTokenRequest) (*model.OvoWalletTokenResponse, error) {
	ctx := "OvoWalletToken"
	response := new(model.OvoWalletTokenResponse)

	userIDInt, _ := strconv.Atoi(userID)
	customer, err := dbHandler.GetCustomerWithOvoDetailsById(userIDInt)
	if err != nil {
		helper.Log(helper.InfoLevelLog, `customer not found`, ctx, "GetCustomerWithOvoDetailsById")
		return response, errors.New(`customer_not_found`)
	}
	customer.OvoWalletBindStatus = "1"

	req := model.OvoWalletAccessTokenRequest{
		AuthCode:     params.Data.Attributes.AuthCode,
		RefreshToken: params.Data.Attributes.RefreshToken,
		LinkageToken: params.Data.Attributes.LinkageToken,
	}

	if len(req.AuthCode) != 0 && len(req.LinkageToken) == 0 {
		req.LinkageToken = customer.OvoWalletLinkageToken
	}

	ovoId := customer.OvoID
	resp, err := OvoWalletGetAccessToken(ovoId, uniqueID, req)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "OvoWalletToken")
		return nil, errors.New(`access_token_err`)
	}
	tokenExpireTime, err := time.Parse(time.RFC3339, resp.AccessTokenExpiryTime)
	if err != nil {
		tokenExpireTime = time.Now()
	}
	customer.OvoWalletAccessToken = resp.AccessToken
	customer.OvoWalletRefreshToken = resp.RefreshToken
	customer.OvoWalletTokenUpdatedTime = tokenExpireTime.Format("2006-01-02 15:04:05")
	if resp.AdditionalInfo.Ilp != `` {
		customer.OvoWalletIlp = resp.AdditionalInfo.Ilp
	}
	dbHandler.UpdateCustomerOvoInfo(*customer)

	response.Data.Type = "ovo_activation_status"
	response.Data.ID = helper.RandomString(6)
	response.Data.Attributes.ResponseCode = resp.ResponseCode
	response.Data.Attributes.ResponseMessage = resp.ResponseMessage
	response.Data.Attributes.OvoWalletBindStatus = customer.OvoWalletBindStatus
	response.Data.Attributes.OvoId = customer.OvoID
	return response, nil
}

func (dbHandler *DBHandler) OvoWalletLookup(ovoPhone, userID, uniqueID string) (*model.OvoCheckPhoneResponse, error) {
	ctx := "OvoWalletLookup"
	response := new(model.OvoCheckPhoneResponse)
	response.Data.Type = "ovo_wallet_lookup"
	response.Data.ID = helper.RandomString(8)
	response.Data.Attributes.AccountStatus = `UNLINKED`
	userIDInt, _ := strconv.Atoi(userID)
	customer, err := dbHandler.GetCustomerWithOvoDetailsById(userIDInt)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), ctx, "GetCustomerWithOvoDetailsById")
		return response, errors.New(`customer_not_found`)
	}

	if len(ovoPhone) < 10 {
		return response, nil
	}
	if customer.Email == "" {
		customer.Email = config.GetString("default_email")
	}

	resp, err := OvoWalletLookupNumber(ovoPhone, uniqueID, "")
	if err != nil && resp == nil{
		helper.Log(helper.ErrorLevelLog, err.Error(), ctx, "OvoWalletLookup")
		return response, nil
	}

	response.Data.Attributes.AccountStatus = resp.Account.AccountStatus
	return response, nil
}

func (dbHandler *DBHandler) OvoWalletBalance(userID, uniqueID string) (*model.OvoGetBalanceResponse, error) {
	ctx := "OvoWalletBalance"
	response := new(model.OvoGetBalanceResponse)
	response.Data.ID = helper.RandomString(8)
	response.Data.Type = "ovo_wallet_balance_enquiry"
	response.Data.Attributes.OvoWalletBindStatus = `0`
	userIDInt, _ := strconv.Atoi(userID)
	customer, err := dbHandler.GetCustomerWithOvoDetailsById(userIDInt)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "OvoWalletBalance")
		return response, nil
	}
	if customer.OvoWalletBindStatus == `0` || len(customer.OvoID) == 0 {
		return response, nil
	}

	if customer.Email == "" {
		customer.Email = config.GetString("default_email")
	}
	ovoAccountPhone := customer.OvoID
	resp, err := OvoWalletBalanceEnquiry(ovoAccountPhone, uniqueID, customer.OvoWalletAccessToken)
	if err != nil && resp == nil {
		response.Data.Attributes.OvoWalletBindStatus = `1`
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "OvoWalletBalance")
		return response, nil
	}
	if resp.ResponseCode == "4011101" || resp.ResponseCode == "4011100" {
		// Invalid token handling
		customer, res, err := dbHandler.OvoWalletAccessTokenUpdateCustomer(customer.OvoID, uniqueID, customer)
		if err != nil && res == nil {
			response.Data.Attributes.OvoWalletBindStatus = `1`
			return response, nil
		}
		if res.ResponseCode ==  "4017400" || res.ResponseCode == "4017401" {
			customer.OvoWalletAccessToken = ""
			customer.OvoWalletRefreshToken = ""
			customer.OvoWalletLinkageToken = ""
			customer.OvoWalletBindStatus = "0"
			customer.OvoID = ``
			customer.OvoWalletIlp = ``
			customer.OvoWalletTokenUpdatedTime = time.Now().Add(-time.Hour * 1).Format("2006-01-02 15:04:05")
			dbHandler.UpdateCustomerOvoInfo(*customer)
			return response, nil
		}
		resp, err = OvoWalletBalanceEnquiry(ovoAccountPhone, uniqueID, customer.OvoWalletAccessToken)
		if err != nil && resp == nil {
			response.Data.Attributes.OvoWalletBindStatus = `1`
			helper.Log(helper.InfoLevelLog, err.Error(), ctx, "OvoWalletBalance")
			return response, nil
		}
	}
	
	response.Data.Attributes.ResponseCode = resp.ResponseCode
	response.Data.Attributes.ResponseMessage = resp.ResponseMessage
	response.Data.Attributes.Name = resp.Name
	response.Data.Attributes.OvoWalletBindStatus = `1`
	response.Data.Attributes.PartnerReferenceNo = resp.PartnerReferenceNo
	response.Data.Attributes.ReferenceNo = resp.ReferenceNo
	response.Data.Attributes.AccountInfo = transformAccountInfo(resp.AccountInfo)
	return response, nil
}

func (dbHandler *DBHandler) OvoWalletInitiateDebit(userId, uniqueId, storeId string, params model.OvoWalletInitRequest) (*model.OvoWalletInitResponse, error) {
	ctx := "OvoWalletInitiateDebit"
	response := new(model.OvoWalletInitResponse)
	userIDInt, _ := strconv.Atoi(userId)
	customer, err := dbHandler.GetCustomerWithOvoDetailsById(userIDInt)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "GetCustomerWithOvoDetailsById")
		return response, errors.New(`customer_not_found`)
	}
	if customer.Email == "" {
		customer.Email = config.GetString("default_email")
	}
	if customer.OvoWalletBindStatus == "0" {
		return response, errors.New(`ovo_wallet_not_avtive`)
	}
	phoneNumber := customer.OvoID
	if len(phoneNumber) == 0 {
		return response, errors.New(`invalid_ovo_number`)
	}
	var msg = ""
	cart, msg, err := GetCartData(storeId, userId, uniqueId, false, false)
	if msg != "" {
		return nil, errors.New("cart_modified")
	}
	if err != nil && err != mgo.ErrNotFound {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "GetcartData")
		return nil, errors.New("cart_empty")
	} else if err == mgo.ErrNotFound {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "GetcartData")
		return nil, errors.New("cart_empty")
	}
	ovoID := customer.OvoID
	totalWithoutDiscount := int64(GetCartTotal(cart, false))
	discountTotal := int64(GetCartDiscount(cart))
	deliveryCost, err := dbHandler.GetDeliveryFeeV2(params.Data.Attributes.DeliveryServiceId, params.Data.Attributes.DailySlotId)
	if err != nil {
		return response, err
	}
	if deliveryCost > 0 {
		handlingFee, _ := GetHandlingFeeFromCart(cart)
		deliveryCost = deliveryCost + handlingFee
	}
	serviceFee := helper.GetServiceFeeConfig()
	convenienceFee := helper.CalculateConvenienceFee(int64(totalWithoutDiscount), storeId)
	deliveryCost = deliveryCost + float64(convenienceFee)
	total := totalWithoutDiscount + int64(deliveryCost) + int64(serviceFee) - discountTotal
	soNum := helper.GenerateSoNumber()
	
	resp, err := OvoWalletInitPayment(uniqueId, phoneNumber, params.Data.Attributes.Payment.OvoPointUsed, soNum, customer.OvoWalletAccessToken, total)
	if err != nil && resp == nil{
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "GetCustomerWithOvoDetailsById")
		return response, errors.New(`ovo_pay_error`)
	}
	if (resp.ResponseCode == "4015400" || resp.ResponseCode == "4015401") {
		// Invalid token handling
		customer, res, err := dbHandler.OvoWalletAccessTokenUpdateCustomer(ovoID, uniqueId, customer)
		if err != nil && res == nil{
			return response, err
		}
		if res.ResponseCode ==  "4017400" || res.ResponseCode == "4017401" {
			customer.OvoWalletAccessToken = ""
			customer.OvoWalletRefreshToken = ""
			customer.OvoWalletBindStatus = "0"
			customer.OvoWalletIlp = ``
			customer.OvoID = ``
			customer.OvoWalletTokenUpdatedTime = time.Now().Add(-time.Hour * 1).Format("2006-01-02 15:04:05")
			dbHandler.UpdateCustomerOvoInfo(*customer)
			return response, errors.New(`ovo_wallet_not_avtive`)
		}
		resp, err = OvoWalletInitPayment(uniqueId, phoneNumber, params.Data.Attributes.Payment.OvoPointUsed, soNum, customer.OvoWalletAccessToken, total)
		if err != nil {
			return response, errors.New(`ovo_pay_error`)
		}
	}

	response.Data.Type = "ovo_wallet_init_response"
	response.Data.ID = helper.RandomString(8)
	response.Data.Attributes.SoNumber = soNum
	response.Data.Attributes.PaymentWebviewUrl = resp.PaymentWebview
	response.Data.Attributes.Title = `Init Response`
	response.Data.Attributes.Message = resp.ResponseMessage

	return response, nil
}

func (dbHandler *DBHandler) OvoWalletCharge(storeID, userID, uniqueID string, params model.OvoWalletChargeRequest, order *model.Order) (*model.OvoWalletChargeResponse, error) {
	ctx := `OvoWalletCharge`
	response := new(model.OvoWalletChargeResponse)
	cart, _, err := GetCartData(storeID, userID, uniqueID, false, true)
	if err != nil && err != mgo.ErrNotFound {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "GetcartData")
		return nil, errors.New("cart_empty")
	} else if err == mgo.ErrNotFound {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "GetcartData")
		return nil, errors.New("cart_empty")
	}
	orderSubTotalWithoutDiscount := int64(GetCartTotal(cart, false))
	discountTotal := int64(GetCartDiscount(cart))
	var deliveryTotalCost int64
	if !order.PickUp {
		deliveryCost, err := dbHandler.GetDeliveryFeeV2(params.Data.Attributes.DeliveryServiceId, params.Data.Attributes.DailySlotId)
		if err != nil {
			return nil, errors.New(`ovo_pay_error`)
		}
		handlingFee, _ := GetHandlingFeeFromCart(cart)
		deliveryTotalCost = int64(deliveryCost) + int64(handlingFee)
	}
	convenienceFee := helper.CalculateConvenienceFee(int64(orderSubTotalWithoutDiscount), storeID)
	serviceFee := helper.GetServiceFeeConfig()
	orderTotal := (orderSubTotalWithoutDiscount + deliveryTotalCost + convenienceFee + int64(serviceFee)) - discountTotal
	deliveryCostStr := strconv.FormatInt(deliveryTotalCost, 10)
	convenienceFeeStr := strconv.FormatInt(convenienceFee, 10)
	serviceFeeStr := strconv.FormatFloat(serviceFee, 'f', 0, 64)

	var orderID, salesOrderID, soStoreNumber, addressID string
	var coupon sql.NullString
	err = dbHandler.DB(true).Raw(`SELECT o.id, so.id, so.so_store_number, sos.customer_address_id, oc.coupon FROM orders as o
	INNER JOIN sales_orders so ON so.order_id = o.id
	INNER JOIN sales_order_shippings sos ON sos.sales_order_id = so.id
	LEFT JOIN order_coupons oc ON oc.order_id = o.id
	WHERE o.so_number = ?`, params.Data.Attributes.SoNumber).Row().Scan(&orderID, &salesOrderID, &soStoreNumber, &addressID, &coupon)
	if err != nil {
		return response, errors.New("order_not_found")
	}

	userIDInt, _ := strconv.Atoi(userID)
	customer, err := dbHandler.GetCustomerWithOvoDetailsById(userIDInt)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "GetCustomerWithOvoDetailsById")
		return response, errors.New(`customer_not_found`)
	}
	if customer.OvoWalletBindStatus == "0" {
		return response, errors.New(`ovo_wallet_not_avtive`)
	}
	if customer.Email == "" {
		customer.Email = config.GetString("default_email")
	}
	
	soNum := params.Data.Attributes.SoNumber
	mongoSession, err := component.MongoSession("")
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "OVO Mongo Get")
		return response, errors.New(`ovo_pay_error`)
	}
	defer mongoSession.Close()
	
	ovoDetailsCollection := component.OvoDetailsCollection(mongoSession)
	filter := bson.M{
		"so_number": soNum,
	}
	ovoMongoData := model.OvoPaymentDetails{}
	err = ovoDetailsCollection.Find(filter).One(&ovoMongoData)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `ovo mongo fetch error`, "transformOvoWalletDebitRequest")
		return nil, errors.New(`ovo_pay_error`)
	}
	
	debitRequest, err := transformOvoWalletDebitRequest(soNum, orderTotal, ovoMongoData)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "Failed-"+soNum)
		return nil, errors.New(`ovo_pay_error`)
	}
	resp, err := OvoWalletPayCharge(uniqueID, params.Data.Attributes.Payment.AuthCode, customer.OvoWalletAccessToken, debitRequest)
	if resp.ResponseCode == "4015400" || resp.ResponseCode == "4015401" {
		// Invalid token handling
		customer, res, err := dbHandler.OvoWalletAccessTokenUpdateCustomer(customer.OvoID, uniqueID, customer)
		if err != nil && res == nil {
			return response, err
		}
		if res.ResponseCode ==  "4017400" || res.ResponseCode == "4017401" {
			customer.OvoWalletAccessToken = ""
			customer.OvoWalletRefreshToken = ""
			customer.OvoWalletBindStatus = "0"
			customer.OvoWalletIlp = ``
			customer.OvoID = ``
			customer.OvoWalletTokenUpdatedTime = time.Now().Add(-time.Hour * 1).Format("2006-01-02 15:04:05")
			dbHandler.UpdateCustomerOvoInfo(*customer)
			return response, errors.New(`ovo_wallet_not_avtive`)
		}
		resp, err = OvoWalletPayCharge(uniqueID, params.Data.Attributes.Payment.AuthCode, customer.OvoWalletAccessToken, debitRequest)
	}
	if err != nil {
		dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderID, model.PAYMENT_STATUS_FAILURE, `Ovo Wallet`, true, 0)
		dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_CANCELED, `Ovo Wallet`, ``, true, true)
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "Failed-"+soNum)
		return nil, errors.New(`ovo_pay_error`)
	}
	dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderID, model.PAYMENT_STATUS_SUCCESS, `Ovo Wallet`, true, 0)
	dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_PENDING_SHIPMENT, `Ovo Wallet`, ``, true, true)

	mongoCartCollection := component.CartsCollection(mongoSession)
	storeIDInt, _ := strconv.Atoi(storeID)
	filter = bson.M{"store_id": storeIDInt, "customer_id": userID}
	err = mongoCartCollection.Remove(filter)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, "Remove Cart Failed : "+err.Error(), "OvoWalletCharge.RemoveCart", "OvoWalletCharge")
	}

	sql := `INSERT into order_payments (order_id, so_number, approval_code, response_code, 
		transaction_status, transaction_message, ovo_payment_phone_number, ovo_cash_used, ovo_points_used) VALUES (?,?,?,?,?,?,?,?,?)`
	dbResult := dbHandler.DB(true).Exec(sql, orderID, soNum, resp.ResponseCode, resp.ResponseCode,
	`success`, resp.ResponseMessage, customer.OvoID, ovoMongoData.CashUsed, ovoMongoData.PointsUsed)
	if dbResult.Error != nil {
		helper.Log(helper.ErrorLevelLog, "Insert order_payments: "+dbResult.Error.Error(), "OvoWalletCharge", "OvoWalletCharge")
	}

	response.Data.Type = "ovo_wallet_charge"
	response.Data.ID = orderID
	response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
	response.Data.Attributes.Title = "Success"
	response.Data.Attributes.Message = "Success"
	response.Data.Attributes.SoNumber = params.Data.Attributes.SoNumber
	response.Data.Attributes.Pricing = model.Pricing{
		Currency:       helper.GetCurrencyText(),
		TotalPrice:     strconv.FormatInt(orderTotal, 10),
		Tax:            `0`,
		ShippingCost:   deliveryCostStr,
		ConvenienceFee: convenienceFeeStr,
		ServiceFee:     serviceFeeStr,
	}
	return response, nil
}

func (dbHandler *DBHandler) OvoWalletDebitStatus(userID, uniqueID, referenceNumber string) (*model.OvoPaymentStatusResponse, error) {
	ctx := "OvoWalletDebitStatus"
	response := new(model.OvoPaymentStatusResponse)

	ovoID := strconv.Itoa(model.PAYMENT_BY_OVO_WALLET)

	userIDInt, _ := strconv.Atoi(userID)
	customer, err := dbHandler.GetCustomerWithOvoDetailsById(userIDInt)

	if customer.Email == "" {
		customer.Email = config.GetString("default_email")
	}

	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "GetCustomerWithOvoDetailsById")
		return response, err
	}

	ovoWalletAccessToken := customer.OvoWalletAccessToken
	t, err := helper.MysqlDateTimeToTime(customer.OvoWalletTokenUpdatedTime)
	if err != nil {
		t = time.Now()
		helper.Log(helper.ErrorLevelLog, err.Error(), ctx, "GetCustomerWithOvoDetailsById")
	}
	now, _ := time.Parse(`2006-01-02 15:04:05`, time.Now().Format(`2006-01-02 15:04:05`))
	if now.After(t) {
		req := model.OvoWalletAccessTokenRequest{RefreshToken: customer.OvoWalletRefreshToken}
		rsp, err := OvoWalletGetAccessToken(ovoID, uniqueID, req)
		if err != nil {
			helper.Log(helper.ErrorLevelLog, err.Error(), ctx, "GetCustomerWithOvoDetailsById")
			return response, err
		}
		tokenExpireTime, err := time.Parse(time.RFC3339, rsp.AccessTokenExpiryTime)
		if err != nil {
			return response, err
		}
		if rsp.AdditionalInfo.Ilp != `` {
			customer.OvoWalletIlp = rsp.AdditionalInfo.Ilp
		}
		ovoWalletAccessToken = rsp.AccessToken
		customer.OvoWalletAccessToken = rsp.AccessToken
		customer.OvoWalletRefreshToken = rsp.RefreshToken
		customer.OvoWalletTokenUpdatedTime = tokenExpireTime.Format("2006-01-02 15:04:05")
		dbHandler.UpdateCustomerOvoInfo(*customer)
	}
	
	resp, err := OvoWalletDebitStatus(referenceNumber, uniqueID, ovoWalletAccessToken)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), ctx, "OvoWalletDebitStatus")
		return nil, err
	}

	response.Data.Type = "success"
	response.Data.Attributes.ResponseCode = resp.ResponseCode
	response.Data.Attributes.ResponseMessage = resp.ResponseMessage
	response.Data.Attributes.ServiceCode = resp.ServiceCode
	response.Data.Attributes.OriginalPartnerReferenceNo = resp.OriginalPartnerReferenceNo
	response.Data.Attributes.LatestTransactionStatus = resp.LatestTransactionStatus
	response.Data.Attributes.RefundHistory = resp.RefundHistory
	response.Data.Attributes.TransAmount = resp.TransAmount

	return response, nil
}

func (dbHandler *DBHandler) OvoWalletDeactivate(userID, uniqueID, authCode string) (*model.OvoAccountDeactivateResponse, error) {
	ctx := "OvoWalletDeActivation"
	response := new(model.OvoAccountDeactivateResponse)

	userIDInt, _ := strconv.Atoi(userID)
	customer, err := dbHandler.GetCustomerWithOvoDetailsById(userIDInt)

	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), ctx, "GetCustomerWithOvoDetailsById")
		return nil, errors.New(`customer_not_found`)
	}
	if customer.Email == "" {
		customer.Email = config.GetString("default_email")
	}

	if len(customer.OvoID) == 0 || customer.OvoWalletBindStatus == `0` {
		response.Data.Attributes.DeactivateStatus = `success`
		response.Data.Attributes.ResponseMessage = `Success`
		response.Data.Attributes.OvoWalletBindStatus = `0`
		return response, nil
	}

	ovoID := customer.OvoID
	ovoWalletAccessToken := customer.OvoWalletAccessToken
	phoneNumber := customer.OvoID
	
	if len(authCode) > 0 {
		ovoWalletAccessToken = customer.OvoWalletLinkageToken
	}
	resp, err := OvoWalletAccountDeactivate(phoneNumber, ovoWalletAccessToken, authCode, uniqueID)
	if err != nil && resp == nil{
		helper.Log(helper.ErrorLevelLog, err.Error(), ctx, "OvoWalletAccountDeactivate")
		return nil, errors.New(`ovo_wallet_deactivation_error`)
	}
	if (resp.ResponseCode == "4010900" || resp.ResponseCode == "4010901") && authCode == "" {
		// Invalid token handling
		customerN, res, err := dbHandler.OvoWalletAccessTokenUpdateCustomer(ovoID, uniqueID, customer)
		if err != nil && res == nil{
			return nil, err
		}
		customer = customerN
		if res.ResponseCode ==  "4017400" || res.ResponseCode == "4017401" {
			customer.OvoWalletAccessToken = ""
			customer.OvoWalletRefreshToken = ""
			customer.OvoWalletLinkageToken = ""
			customer.OvoWalletBindStatus = "0"
			customer.OvoID = ``
			customer.OvoWalletIlp = ``
			customer.OvoWalletTokenUpdatedTime = time.Now().Add(-time.Hour * 1).Format("2006-01-02 15:04:05")
			dbHandler.UpdateCustomerOvoInfo(*customer)
			response.Data.Attributes.OvoWalletBindStatus = `0`
			response.Data.Attributes.DeactivateStatus = `success`
			response.Data.Attributes.ResponseMessage = `Success`
			return response, nil
		}
		resp, err = OvoWalletAccountDeactivate(phoneNumber, customer.OvoWalletAccessToken, authCode, uniqueID)
		if err != nil && resp == nil{
			helper.Log(helper.ErrorLevelLog, err.Error(), ctx, "OvoWalletAccountDeactivate2")
			return nil, errors.New(`ovo_wallet_deactivation_error`)
		}
	}
	
	response.Data.Attributes.ResponseMessage = resp.ResponseMessage
	response.Data.Attributes.LinkageToken = resp.AdditionalInfo.LinkageToken
	response.Data.Attributes.WebviewURL = resp.WebviewURL
	response.Data.Attributes.DeactivateStatus = resp.UnlinkResult
	response.Data.Attributes.OvoWalletBindStatus = customer.OvoWalletBindStatus
	
	if len(resp.AdditionalInfo.LinkageToken) != 0 {
		customer.OvoWalletLinkageToken = resp.AdditionalInfo.LinkageToken
		customer.OvoWalletTokenUpdatedTime = time.Now().Format("2006-01-02 15:04:05")
		dbHandler.UpdateCustomerOvoInfo(*customer)
	}

	if strings.ToLower(response.Data.Attributes.DeactivateStatus) == "success" {
		customer.OvoID = ``
		customer.OvoWalletBindStatus = "0" // 1 => active; 0 => inactive
		customer.OvoWalletAccessToken = ""
		customer.OvoWalletRefreshToken = ""
		customer.OvoID = ``
		customer.OvoWalletIlp = ``
		response.Data.Attributes.OvoWalletBindStatus = `0`
		customer.OvoWalletLinkageToken = ""
		customer.OvoWalletTokenUpdatedTime = time.Now().Format("2006-01-02 15:04:05")
		dbHandler.UpdateCustomerOvoInfo(*customer)
	}
	return response, nil
}

func transformOvoWalletDebitRequest(soNumber string, total int64, ovoMongoData model.OvoPaymentDetails) (debitReq model.OvoDebitRequest, err error ){
	debitReq = model.OvoDebitRequest{
		PartnerReferenceNo: soNumber,
		//MerchantId:         client.MerchantID,
		ChargeToken: model.OvoWalletDefaultChargeToken,
		Amount: model.OvoDebitAmount{
			Value:    fmt.Sprintf("%.2f", float64(total)),
			Currency: model.OVO_CURRENCY_TEXT,
		},
	}

	ovoPointInt, err := strconv.ParseInt(ovoMongoData.PointsUsed, 10, 64)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `ovo point error`, "transformOvoWalletDebitRequest")
		return debitReq, errors.New(`error in fetching ovo points`)
	}
	ovoCashInt, err  := strconv.ParseInt(ovoMongoData.CashUsed, 10, 64)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `ovo cash error`, "transformOvoWalletDebitRequest")
		return debitReq, errors.New(`error in fetching ovo points`)
	}
	paymentOption := []model.OvoDebitPayOption{}
	
	if ovoPointInt > 0 {
		paymentOption = append(paymentOption, model.OvoDebitPayOption{
			PayMethod: `POINTS`,
			TransAmount: model.OvoDebitAmount{
				Value:    fmt.Sprintf("%.2f", float64(ovoPointInt)),
				Currency: model.OVO_CURRENCY_TEXT,
			},
		})
	}
	
	if ovoCashInt > 0 {
		paymentOption = append(paymentOption, model.OvoDebitPayOption{
			PayMethod: `CASH`,
			TransAmount: model.OvoDebitAmount{
				Value:    fmt.Sprintf("%.2f", float64(ovoCashInt)),
				Currency: model.OVO_CURRENCY_TEXT,
			},
		})
	}	
	debitReq.PayOptionDetails = paymentOption

	return debitReq, nil
}

func transformAccountInfo(data []model.OvoAccountInfo) []model.AccountInfo {
	result := []model.AccountInfo{}
	for _, p := range data {
		result = append(result, model.AccountInfo{
			BalanceType:              p.BalanceType,
			Amount:                   p.Amount,
			FloatAmount:              p.FloatAmount,
			HoldAmount:               p.HoldAmount,
			AvailableBalance:         p.AvailableBalance,
			LedgerBalance:            p.LedgerBalance,
			CurrentMultilateralLimit: p.CurrentMultilateralLimit,
		})
	}

	return result
}

func (dbHandler *DBHandler) OvoWalletAccessTokenUpdateCustomer(ovoID, uniqueId string, customer *model.User) (*model.User, *model.OvoAccessTokenResponse, error) {
	ctx := `OvoWalletAccessTokenUpdate`
	req := model.OvoWalletAccessTokenRequest{RefreshToken: customer.OvoWalletRefreshToken}
	rsp, err := OvoWalletGetAccessToken(ovoID, uniqueId, req)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "OvoWalletGetAccessToken")
		return customer, rsp, errors.New(`access_token_err`)
	}
	tokenExpireTime, err := time.Parse(time.RFC3339, rsp.AccessTokenExpiryTime)
	if err != nil {
		return customer, rsp, errors.New(`access_token_err`)
	}
	if rsp.AdditionalInfo.Ilp != `` {
		customer.OvoWalletIlp = rsp.AdditionalInfo.Ilp
	}
	customer.OvoWalletAccessToken = rsp.AccessToken
	customer.OvoWalletRefreshToken = rsp.RefreshToken
	customer.OvoWalletTokenUpdatedTime = tokenExpireTime.Format("2006-01-02 15:04:05")
	dbHandler.UpdateCustomerOvoInfo(*customer)
	return customer, rsp, nil
}

func (dbHandler *DBHandler) NobuQRCharge(storeID, userID, uniqueID string, params model.NobuQRChargeRequest, order *model.Order) (*model.NobuQRChargeResponse, error) {
	response := new(model.NobuQRChargeResponse)

	orderSubTotalWithoutDiscount := int64(GetCartTotal(&order.Cart, false))
	discountTotal := int64(GetCartDiscount(&order.Cart))
	var deliveryCost float64
	if !order.PickUp {
		deliveryCost, _ = dbHandler.GetDeliveryFeeV2(params.Data.Attributes.DeliveryServiceId, params.Data.Attributes.DailySlotId)
		handlingFee, _ := GetHandlingFeeFromCart(&order.Cart)
		deliveryCost = deliveryCost + handlingFee
	}
	serviceFee := helper.GetServiceFeeConfig()
	convenienceFee := helper.CalculateConvenienceFee(int64(orderSubTotalWithoutDiscount), storeID)
	orderTotal := (orderSubTotalWithoutDiscount + int64(deliveryCost) + convenienceFee + int64(serviceFee)) - discountTotal
	deliveryCostStr := strconv.FormatFloat(deliveryCost, 'f', 0, 64)
	convenienceFeeStr := strconv.FormatInt(convenienceFee, 10)
	serviceFeeStr := strconv.FormatFloat(serviceFee, 'f', 0, 64)
	tls := false
	if params.TLS == "1" {
		tls = true
	}

	thankYouURL := helper.GetThankYouPageURL(params.Data.Attributes.SoNumber, params.Host, tls)

	response.Data.Type = "success"
	response.Data.ID = params.Data.Attributes.SoNumber
	response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
	response.Data.Attributes.Title = "Success"
	response.Data.Attributes.Message = "Success"
	response.Data.Attributes.Url = thankYouURL
	response.Data.Attributes.SoNumber = params.Data.Attributes.SoNumber
	response.Data.Attributes.WaitingInterval = strconv.Itoa(config.GetInt(`payment.nobu.check_status_interval`))
	response.Data.Attributes.CountdownTimer = strconv.Itoa(config.GetInt(`payment.nobu.qr_valid_time`) + config.GetInt(`payment.nobu.buffer_time`) + config.GetInt(`payment.nobu.check_status_interval`) + config.GetInt(`payment.nobu.additional_time_correction`))
	response.Data.Attributes.PaymentCheckURL = helper.GetPaymentCheckURL(model.PAYMENT_BY_NOBU_QR, params.Data.Attributes.SoNumber, params.Host, params.TLS == "1")
	response.Data.Attributes.Pricing = model.Pricing{
		Currency:       helper.GetCurrencyText(),
		TotalPrice:     strconv.FormatInt(orderTotal, 10),
		Tax:            `0`,
		ShippingCost:   deliveryCostStr,
		ConvenienceFee: convenienceFeeStr,
		ServiceFee:     serviceFeeStr,
	}

	return response, nil
}

func (dbHandler *DBHandler) PaymentCallback(paymentMethod int, paymentStatusID int, order map[string]string, opts ...func(dbw *gorm.DB, dbHandler *DBHandler, updatedBy *string)) error {
	var SOHistoryUpdatedBy string

	if len(opts) > 0 {
		for _, opt := range opts {
			opt(dbHandler.DB(true), dbHandler, &SOHistoryUpdatedBy)
		}
	}

	orderID := order["id"]
	salesOrderID := order["so_id"]
	soNumber := order["so_number"]
	soStoreNumber := order["so_store_number"]
	storeID := order["store_id"]
	addressPhone := order["shipping_phone"]
	customerName := order["customer_name"]
	customerEmail := order["customer_email"]
	customerID := order["customer_id"]

	paymentResult := map[string]string{
		"vendor_payment_code":   order["vendor_payment_code"],
		"vendor_payment_source": order["vendor_payment_source"],
	}

	if SOHistoryUpdatedBy == "" {
		SOHistoryUpdatedBy = "OVO charge callback"
	}

	if paymentStatusID == model.PAYMENT_STATUS_FAILURE || paymentStatusID == model.PAYMENT_STATUS_CANCELED {
		fmt.Println("PaymentCallback: Cancelling payment ", soNumber)
		dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderID, paymentStatusID, SOHistoryUpdatedBy, true, 0)
		dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_CANCELED, SOHistoryUpdatedBy, ``, true, true)

	}

	if paymentStatusID == model.PAYMENT_STATUS_SUCCESS {
		fmt.Println("PaymentCallback: Succeed payment ", soNumber)
		dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderID, model.PAYMENT_STATUS_SUCCESS, SOHistoryUpdatedBy, true, 0)
		dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_PENDING_SHIPMENT, SOHistoryUpdatedBy, ``, true, true)
	}

	if paymentStatusID == model.PAYMENT_STATUS_SUCCESS {
		dbHandler._createOrderEmail(paymentResult,
			soNumber,
			salesOrderID,
			addressPhone,
			customerName,
			customerEmail,
			paymentMethod,
			model.PAYMENT_STATUS_SUCCESS,
			orderID,
			soStoreNumber,
			storeID,
			true)
	}

	if paymentStatusID == model.PAYMENT_STATUS_SUCCESS {
		mongoSession, err := component.MongoSession("")
		if err != nil {
			fmt.Println("Remove Cart Failed: " + err.Error())
			helper.Log(helper.ErrorLevelLog, "Mongo Session Err : "+err.Error(), "service.PaymentCallback.RemoveCart", "payment")
		}
		defer mongoSession.Close()

		mongoCartCollection := component.CartsCollection(mongoSession)
		storeIDInt, _ := strconv.Atoi(storeID)
		filter := bson.M{"store_id": storeIDInt, "customer_id": customerID} // @todo: should add 'uniqueid' too?!
		err = mongoCartCollection.Remove(filter)
		if err != nil {
			fmt.Println("Remove Cart Failed: " + err.Error())
			helper.Log(helper.ErrorLevelLog, "Remove Cart Failed : "+err.Error(), "service.PaymentCallback.RemoveCart", "payment")
		}
	}

	if paymentStatusID != model.PAYMENT_STATUS_WAITING_PAYMENT {
		//Set Redis cache for payment status
		fmt.Printf("PaymentCallback: Setcache redis %s status %d\n", soNumber, paymentStatusID)

		if err := NewRedisHandler(component.RedisClient("master")).SetPaymentStatus(
			orderID,
			soNumber,
			strconv.Itoa(paymentStatusID),
			"",
			paymentMethod,
		); err != nil {
			fmt.Println("SetRedis Err: " + err.Error())
			helper.Log(helper.ErrorLevelLog, "SetPaymentStatus RedisErr : "+err.Error(), "service.PaymentCallback.SetPaymentStatusRedis", "payment")
		}
	}

	return nil
}

func (DBHandler *DBHandler) GetPaymentStatus(paymentMethod int, soNumber string) (string, int, string, error) {
	var (
		OrderID            string
		PaymentStatusID    int
		PaymentStatus      string
		PaymentStatusCache string //"{order_id}|{payment_status_id}""
	)

	if paymentMethod == model.PAYMENT_BY_OVO && config.IsSet("ovopos.cache.redis.enabled") && config.GetBool("ovopos.cache.redis.enabled") {
		PaymentStatusCache, _ = NewRedisHandler(component.RedisClient("master")).GetPaymentStatus(soNumber, paymentMethod)
	}
	if paymentMethod == model.PAYMENT_BY_MIDTRANS && config.GetBool("payment.midtrans.cache.redis.enabled") {
		PaymentStatusCache, _ = NewRedisHandler(component.RedisClient("master")).GetPaymentStatus(soNumber, paymentMethod)
	}
	if paymentMethod == model.PAYMENT_BY_SHOPEEPAY && config.GetBool("payment.shopeepay.cache.redis.enabled") {
		PaymentStatusCache, _ = NewRedisHandler(component.RedisClient("master")).GetPaymentStatus(soNumber, paymentMethod)
	}
	if paymentMethod == model.PAYMENT_BY_BCA && config.GetBool("payment.bca.cache.redis.enabled") {
		PaymentStatusCache, _ = NewRedisHandler(component.RedisClient("master")).GetPaymentStatus(soNumber, paymentMethod)
	}
	if PaymentStatusCache == "" {
		_sql := `
			SELECT o.id, s.id, s.payment_status
			FROM orders o
			INNER JOIN master_payment_status s ON o.master_payment_status_id = s.id
			WHERE o.so_number = ? LIMIT 1`
		err := DBHandler.DB(true).Raw(_sql, soNumber).Row().Scan(&OrderID, &PaymentStatusID, &PaymentStatus)
		if err != nil {
			helper.Log(helper.ErrorLevelLog, "Sql Read Err : "+err.Error(), "service.GetPaymentStatus.ScanPaymentStatus", "payment")
			return "", 0, "", err
		}
	} else {
		o := strings.Split(PaymentStatusCache, "|")
		OrderID = o[0]
		PaymentStatusID = cast.ToInt(o[1])
		PaymentStatus = ""
		if len(o) >= 3 {
			PaymentStatus = o[2]
		}
	}
	return OrderID, PaymentStatusID, PaymentStatus, nil
}

func (dbHandler *DBHandler) ValidateandSaveQRData(qrData *nobu.NobuGenQRResponse, source, soNumber string, total float64, cart *model.Cart) error {

	if qrData.Data.TransNo != soNumber {
		return errors.New("SoNumber does not match Nobu Transaction number")
	}

	sql := `INSERT INTO payment_provider_nobuqr (customer_id, store_id, source, so_number, qris_data, amount, master_payment_status_id, created_time, expiration_time)
	VALUES (?,?,?,?,?,?,?,?,?)`
	dbResult := dbHandler.DB(true).Exec(sql, cart.CustomerId, cart.StoreId, source, soNumber, qrData.Data.QrisData, int64(total), model.PAYMENT_STATUS_WAITING_PAYMENT, qrData.CreatedTime, qrData.ExpirationTime)
	if dbResult.Error != nil {
		return dbResult.Error
	}
	return nil
}

func (dbHandler *DBHandler) GetQRDataforCancellation(soNumber string) (*nobu.NobuCancelQRParams, error) {

	var params nobu.NobuCancelQRParams
	var amount float64
	_sql := `
		SELECT amount,qris_data
		FROM payment_provider_nobuqr
		WHERE so_number = ? LIMIT 1`
	err := dbHandler.DB(false).Raw(_sql, soNumber).Row().Scan(&amount, &params.QrisData)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, "Sql Read Err : "+err.Error(), "service.CancelQR.ScanQRData", "payment")
		return &params, errors.New("Can't find QRIS Data")
	}
	params.TransNo = soNumber
	params.Amount = int(amount)
	return &params, nil
}

func (dbHandler *DBHandler) GetSavedQR(userId, storeId string, validTime int) ([]string, error) {

	savedQR := make([]string, 0)
	_sql := `
		SELECT so_number
		FROM payment_provider_nobuqr
		WHERE customer_id = ? AND TIMESTAMPDIFF(SECOND, created_time, NOW()) <= ? AND fg_cancelled = 0`
	rows, err := dbHandler.DB(false).Raw(_sql, userId, validTime).Rows()
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), "Saved QR", "fetch")
		return savedQR, err
	}
	defer rows.Close()
	var soNumber string
	for rows.Next() {
		if errScan := rows.Scan(&soNumber); errScan != nil {
			continue
		}
		savedQR = append(savedQR, soNumber)
	}
	return savedQR, nil
}

func (dbHandler *DBHandler) NobuQRPaymentCheck(soNumber string, waitingTime int) error {

	var count int
	_sql := `
		SELECT count(so_number)
		FROM payment_provider_nobuqr
		WHERE so_number = ? AND TIMESTAMPDIFF(SECOND, created_time, NOW()) >= ? LIMIT 1`
	err := dbHandler.DB(false).Raw(_sql, soNumber, waitingTime).Row().Scan(&count)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, "Sql Read Err : "+err.Error(), "service.NobuQRPaymentCheck.ScanQRData", "payment")
		return errors.New("Can't find Order Data")
	}
	if count < 1 {
		return errors.New("Waiting for Notification Callback")
	}

	err = dbHandler.CheckNobuQRPaymentStatus(soNumber, nobu.METHOD_CHECK_PAYMENT_STATUS, nil)
	if err != nil {
		return err
	}
	return nil
}

func (dbHandler *DBHandler) NobuQRPaymentNotification(soNumber string, res map[string]string) error {

	err := dbHandler.CheckNobuQRPaymentStatus(soNumber, nobu.METHOD_PAYMENT_NOTIFICATION, res)
	if err != nil {
		return err
	}

	return nil
}

func (dbHandler *DBHandler) CheckNobuQRPaymentStatus(soNumber, verifiedBy string, result map[string]string) error {

	ctx := "CheckNobuQRPaymentStatus"
	mongoSession, err := component.MongoSession("")
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "read order from mongo")
		return err
	}
	defer mongoSession.Close()

	filter := bson.M{"so_number": soNumber}
	order := new(model.Order)
	mongoCollection := component.OrdersCollection(mongoSession)
	err = mongoCollection.Find(filter).One(order)
	if err != nil {
		return errors.New("Order not found")
	}

	var orderID, salesOrderID, soStoreNumber, addressID, userID, storeID string
	var coupon sql.NullString
	err = dbHandler.DB(true).Raw(
		`SELECT o.id, o.customer_id, so.id, so.store_id, so.so_store_number, sos.customer_address_id, oc.coupon
		FROM orders as o
		INNER JOIN sales_orders so ON so.order_id = o.id
		INNER JOIN sales_order_shippings sos ON sos.sales_order_id = so.id
		LEFT JOIN order_coupons oc ON oc.order_id = o.id
		WHERE o.so_number = ?`, soNumber).Row().Scan(&orderID, &userID, &salesOrderID, &storeID, &soStoreNumber, &addressID, &coupon)

	if err != nil {
		return errors.New("Can't find the order")
	}

	paymentParams := make(map[string]string)
	if verifiedBy == nobu.METHOD_PAYMENT_NOTIFICATION {
		//Way to send notification params to Methods updating the DB
		paymentParams = result
	}

	paymentParams[`verifiedBy`] = verifiedBy
	paymentParams[`orderId`] = orderID
	paymentParams[`soNumber`] = soNumber

	userIDInt, _ := strconv.Atoi(userID)
	customer, err := dbHandler.GetCustomerById(userIDInt)

	if customer.Email == "" {
		customer.Email = config.GetString("default_email")
	}

	if err != nil {
		e := errors.New(`Can't load the customer.`)
		helper.Log(helper.InfoLevelLog, e.Error(), ctx, "getCustomerById")
		return e
	}

	address := &model.AddressAttributes{}
	if addressID != `0` {
		address, err = dbHandler.GetAddressByID(addressID, false)
		if err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), ctx, "getAddressID")
			return err
		}
	} else {
		address.Fullname = "Customer"
		address.Address = "Address"
		address.City = "City"
	}

	paymentResult, _ := Pay(dbHandler.DB(true), model.PAYMENT_BY_NOBU_QR, paymentParams, &order.Cart, customer, address)

	if paymentResult[`response_code`] == `211000` || paymentResult[`response_code`] == `921000` {
		dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderID, model.PAYMENT_STATUS_SUCCESS, `NobuQR charge`, true, 0)
		dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_PENDING_SHIPMENT, `NobuQR charge`, ``, true, true)

		mongoCartCollection := component.CartsCollection(mongoSession)
		storeIDInt, _ := strconv.Atoi(storeID)
		filter := bson.M{"store_id": storeIDInt, "customer_id": userID} // @todo: should add 'uniqueid' too?!
		err = mongoCartCollection.Remove(filter)
		if err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), ctx, "remove cart from mongo")
			return err
		}
	} else {
		return errors.New("Payment not complete")
	}

	return nil
}

/*
Update QR Status marks QR as cancelled in QR table
if cancelOrder = true marks order as cancelled in order table also
cancelOrder = false when we have to cancel previous QRs only and not the order while generating new QRs
*/
func (dbHandler *DBHandler) UpdateQRStatus(qrData *nobu.NobuCancelQRResponse, cancelOrder bool) error {

	dbResult := dbHandler.DB(true).Exec(`UPDATE payment_provider_nobuqr SET fg_cancelled = ?, cancellation_time = ?, qris_status = ? where so_number = ?`, 1, qrData.CancellationTime, qrData.Data.QrisStatus, qrData.Data.TransNo)
	if dbResult.Error != nil {
		return dbResult.Error
	}

	if cancelOrder {
		var orderID, salesOrderID, soStoreNumber, addressID, userID, storeID string
		err := dbHandler.DB(true).Raw(
			`SELECT o.id, o.customer_id, so.id, so.store_id, so.so_store_number, sos.customer_address_id
			FROM orders as o
			INNER JOIN sales_orders so ON so.order_id = o.id
			INNER JOIN sales_order_shippings sos ON sos.sales_order_id = so.id
			WHERE o.so_number = ?`, qrData.Data.TransNo).Row().Scan(&orderID, &userID, &salesOrderID, &storeID, &soStoreNumber, &addressID)

		if err == nil {
			dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderID, model.PAYMENT_STATUS_FAILURE, `NobuQR cancellation`, true, 0)
			dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_CANCELED, `NobuQR cancellation`, ``, true, true)
		}
	}
	return nil
}

func paymentCancelDiscount(SoNumber string) error {
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return err
	}
	defer mongoSession.Close()
	filter := bson.M{"so_number": SoNumber}
	order := new(model.Order)
	mongoCollection := component.OrdersCollection(mongoSession)
	err = mongoCollection.Find(filter).One(order)
	if err != nil {
		return errors.New("Order not found")
	}
	err_re := ReactiveCoupon(order.Cart.CustomerId, order.Cart.Coupon, order.Cart)
	if err_re != nil {
		return err_re
	}
	return nil
}

func GetMidtransOrderStatus(soNumber string) (int, error) {
	paymentStatus := model.PAYMENT_STATUS_WAITING_PAYMENT
	dbHandler := NewDBHandler()
	var orderId, paymentMethod, paymentStatusId, salesOrderID, customerId, storeId string
	err := dbHandler.DB(true).Raw(`Select o.id, o.payment_method_id, o.master_payment_status_id, o.customer_id, so.id, so.store_id from orders o 
	join sales_orders so on o.id = so.order_id where o.so_number = ?`, soNumber).Row().Scan(&orderId,
		&paymentMethod, &paymentStatusId, &customerId, &salesOrderID, &storeId)
	if err != nil {
		return paymentStatus, err
	}

	paymentMethodInt, _ := strconv.Atoi(paymentMethod)
	if paymentMethodInt != model.PAYMENT_BY_MIDTRANS {
		return paymentStatus, errors.New("Invalid payment method")
	}
	c := InitMidtransCore()
	transactionStatusResp, e := c.CheckTransaction(soNumber)
	// Add this response into order_payments table

	var removeMongoCart bool = true
	if e != nil {
		return paymentStatus, errors.New(e.GetMessage())
	} else {
		if transactionStatusResp != nil {
			if transactionStatusResp.TransactionStatus == "capture" {
				if transactionStatusResp.FraudStatus == "challenge" {
					//Action to be taken from dashboard, mark order as failed, but save transaction response in table
					paymentStatus = model.PAYMENT_STATUS_FAILURE
					removeMongoCart = false
				} else if transactionStatusResp.FraudStatus == "accept" {
					paymentStatus = model.PAYMENT_STATUS_SUCCESS
				}
			} else if transactionStatusResp.TransactionStatus == "settlement" {
				paymentStatus = model.PAYMENT_STATUS_SUCCESS
			} else if transactionStatusResp.TransactionStatus == "deny" {
				return paymentStatus, errors.New("Retry notification")
			} else if transactionStatusResp.TransactionStatus == "cancel" || transactionStatusResp.TransactionStatus == "expire" {
				paymentStatus = model.PAYMENT_STATUS_FAILURE
				removeMongoCart = false
			} else if transactionStatusResp.TransactionStatus == "pending" {
				return paymentStatus, errors.New("Retry notification")
			}
		}
	}
	paymentStatusIdInt, _ := strconv.Atoi(paymentStatusId)
	// Do not retry if same payment status except pending/waiting status
	if paymentStatus == paymentStatusIdInt {
		return paymentStatus, nil
	}

	if paymentStatus == model.PAYMENT_STATUS_SUCCESS {
		dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderId, model.PAYMENT_STATUS_SUCCESS, `Midtrans notification`, true, 0)
		dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_PENDING_SHIPMENT, `Midtrans notification`, ``, true, true)
		updateRedisPaymentStatus(soNumber, orderId, model.PAYMENT_STATUS_SUCCESS, paymentMethodInt)
	} else if paymentStatus == model.PAYMENT_STATUS_FAILURE {
		dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderId, model.PAYMENT_STATUS_FAILURE, `Midtrans notification`, true, 0)
		dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_CANCELED, `Midtrans notification`, ``, true, true)
		updateRedisPaymentStatus(soNumber, orderId, model.PAYMENT_STATUS_FAILURE, paymentMethodInt)
	}
	if removeMongoCart {
		mongoSession, err := component.MongoSession("")
		if err != nil {
			helper.Log(helper.ErrorLevelLog, "Mongo Session Err : "+err.Error(), "ProcessMitransNotification.RemoveCart", "payment")
		}
		defer mongoSession.Close()

		mongoCartCollection := component.CartsCollection(mongoSession)
		storeIDInt, _ := strconv.Atoi(storeId)
		filter := bson.M{"store_id": storeIDInt, "customer_id": customerId}
		err = mongoCartCollection.Remove(filter)
		if err != nil {
			helper.Log(helper.ErrorLevelLog, "Remove Cart Failed : "+err.Error(), "ProcessMitransNotification.RemoveCart", "payment")
			return paymentStatus, err
		}
	}
	sql := `INSERT into order_payments (order_id, so_number, transaction_id, approval_code, response_code, 
			transaction_status, transaction_message, vendor_payment_source) VALUES (?,?,?,?,?,?,?,?) `
	dbHandler.DB(true).Exec(sql, orderId, soNumber, transactionStatusResp.TransactionID, transactionStatusResp.ApprovalCode, transactionStatusResp.StatusCode,
		transactionStatusResp.TransactionStatus, transactionStatusResp.StatusMessage, transactionStatusResp.PaymentType)
	return paymentStatus, nil
}

func updateRedisPaymentStatus(soNumber, orderId string, paymentStatus, paymentMethod int) error {
	redisHandler := NewRedisHandler(component.RedisClient("master"))
	redisVal, _ := redisHandler.GetPaymentStatus(soNumber, paymentMethod)
	var msg string
	status := `waiting|`
	if paymentStatus == model.PAYMENT_STATUS_SUCCESS {
		status = `success|`
	} else if paymentStatus == model.PAYMENT_STATUS_FAILURE {
		status = `failed|`
	}
	if redisVal == "" {
		msg = status + strconv.Itoa(int(time.Now().Unix()))
	} else {
		redisValArr := strings.Split(redisVal, "|")
		if orderId != redisValArr[0] {
			return errors.New("Invalid order")
		}
		msg = status + redisValArr[3]
	}
	paymentStatusStr := strconv.Itoa(paymentStatus)
	redisHandler.SetPaymentStatus(orderId, soNumber, paymentStatusStr, msg, paymentMethod)
	return nil
}

func MidtransPaymentStatusCheck(soNumber, orderId string) (int, error) {
	paymentStatus := model.PAYMENT_STATUS_WAITING_PAYMENT
	redisHandler := NewRedisHandler(component.RedisClient("master"))
	redisVal, _ := redisHandler.GetPaymentStatus(soNumber, model.PAYMENT_BY_MIDTRANS)
	if redisVal == "" {
		return paymentStatus, errors.New("Value not found in redis")
	}
	redisValArr := strings.Split(redisVal, "|")
	redisPaymentStatus, _ := strconv.Atoi(redisValArr[1])
	timeStamp, _ := strconv.Atoi(redisValArr[3])
	currentTime := int(time.Now().Unix())
	if model.PAYMENT_STATUS_WAITING_PAYMENT == redisPaymentStatus && (currentTime-timeStamp) >= config.GetInt("payment.midtrans.check_status_threshold") {
		return GetMidtransOrderStatus(soNumber)
	}
	return paymentStatus, errors.New("In waiting status payment status check")
}

func UpdateShopeepayOrderStatus(payload model.ShopeePayNotification) (int, error) {
	soNumber := payload.Order.InvoiceNumber
	paymentStatus := model.PAYMENT_STATUS_WAITING_PAYMENT

	var removeMongoCart bool = true
	var transactionStatus = payload.Transaction.Status
	if transactionStatus == `SUCCESS` {
		paymentStatus = model.PAYMENT_STATUS_SUCCESS
	} else if transactionStatus == `FAILED` {
		paymentStatus = model.PAYMENT_STATUS_FAILURE
		removeMongoCart = false
	}

	dbHandler := NewDBHandler()
	var orderId, paymentMethod, paymentStatusId, salesOrderID, customerId, storeId string
	err := dbHandler.DB(true).Raw(`Select o.id, o.payment_method_id, o.master_payment_status_id, o.customer_id, so.id, so.store_id from orders o 
	join sales_orders so on o.id = so.order_id where o.so_number = ?`, soNumber).Row().Scan(&orderId,
		&paymentMethod, &paymentStatusId, &customerId, &salesOrderID, &storeId)
	if err != nil {
		return paymentStatus, err
	}

	paymentMethodInt, _ := strconv.Atoi(paymentMethod)
	if paymentMethodInt != model.PAYMENT_BY_SHOPEEPAY {
		return paymentStatus, errors.New("Invalid payment method")
	}

	paymentStatusIdInt, _ := strconv.Atoi(paymentStatusId)
	// Do not retry if same payment status except pending/waiting status
	if paymentStatus == paymentStatusIdInt {
		return paymentStatus, nil
	}

	if paymentStatus == model.PAYMENT_STATUS_SUCCESS {
		dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderId, model.PAYMENT_STATUS_SUCCESS, `Shopeepay notification`, true, 0)
		dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_PENDING_SHIPMENT, `Shopeepay notification`, ``, true, true)
		updateRedisPaymentStatus(soNumber, orderId, model.PAYMENT_STATUS_SUCCESS, paymentMethodInt)
	} else if paymentStatus == model.PAYMENT_STATUS_FAILURE {
		dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderId, model.PAYMENT_STATUS_FAILURE, `Shopeepay notification`, true, 0)
		dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_CANCELED, `Shopeepay notification`, ``, true, true)
		updateRedisPaymentStatus(soNumber, orderId, model.PAYMENT_STATUS_FAILURE, paymentMethodInt)
	}
	if removeMongoCart {
		mongoSession, err := component.MongoSession("")
		if err != nil {
			helper.Log(helper.ErrorLevelLog, "Mongo Session Err : "+err.Error(), "ProcessMitransNotification.RemoveCart", "payment")
		}
		defer mongoSession.Close()

		mongoCartCollection := component.CartsCollection(mongoSession)
		storeIDInt, _ := strconv.Atoi(storeId)
		filter := bson.M{"store_id": storeIDInt, "customer_id": customerId}
		err = mongoCartCollection.Remove(filter)
		if err != nil {
			helper.Log(helper.ErrorLevelLog, "Remove Cart Failed : "+err.Error(), "ProcessMitransNotification.RemoveCart", "payment")
			return paymentStatus, err
		}
	}
	var trasactionId, gatewayUserId string = "", ""
	for _, v := range payload.ShopeepayPayment.Identifier {
		if v.Name == "TRANSACTION_SN" {
			trasactionId = v.Value
		}
		if v.Name == "USER_ID_HASH" {
			gatewayUserId = v.Value
		}
	}
	sql := `INSERT into order_payments (order_id, so_number, transaction_id, response_code, 
			transaction_status, transaction_message, gateway_user_id, vendor_payment_source) VALUES (?,?,?,?,?,?,?,?) `
	dbHandler.DB(true).Exec(sql, orderId, soNumber, trasactionId, "200",
		transactionStatus, transactionStatus, gatewayUserId, "shopeepay")
	return paymentStatus, nil
}

func GetPaymentStatusShopeepay(soNumber, orderId string) (int, error) {
	paymentStatus := model.PAYMENT_STATUS_WAITING_PAYMENT
	redisHandler := NewRedisHandler(component.RedisClient("master"))
	redisVal, _ := redisHandler.GetPaymentStatus(soNumber, model.PAYMENT_BY_SHOPEEPAY)
	var timeStamp int
	if redisVal != "" {
		redisValArr := strings.Split(redisVal, "|")
		paymentStatus, _ = strconv.Atoi(redisValArr[1])
		timeStamp, _ = strconv.Atoi(redisValArr[3])
		currentTime := int(time.Now().Unix())
		if model.PAYMENT_STATUS_WAITING_PAYMENT == paymentStatus && (currentTime-timeStamp) >= config.GetInt("payment.shopeepay.check_status_threshold") {
			client := shopeepay.New()
			params, err := client.GetOrderStatus(soNumber)
			if err != nil {
				return paymentStatus, err
			}
			return UpdateShopeepayOrderStatus(params)
		}
	} else {
		client := shopeepay.New()
		params, err := client.GetOrderStatus(soNumber)
		if err != nil {
			return paymentStatus, err
		}
		return UpdateShopeepayOrderStatus(params)
	}
	return paymentStatus, nil
}

func GetPaymentStatusBCA(soNumber, orderId, vaNumber string) (int, error) {
	paymentStatus := model.PAYMENT_STATUS_WAITING_PAYMENT
	redisHandler := NewRedisHandler(component.RedisClient("master"))
	redisVal, _ := redisHandler.GetPaymentStatus(soNumber, model.PAYMENT_BY_BCA)
	redisVaData, err := redisHandler.GetBCAVirtualAccountData(vaNumber)
	if err != nil {
		return paymentStatus, err
	}
	var timeStamp int
	if redisVal != "" {
		redisValArr := strings.Split(redisVal, "|")
		paymentStatus, _ = strconv.Atoi(redisValArr[1])
		timeStamp, _ = strconv.Atoi(redisValArr[3])
		currentTime := int(time.Now().Unix())
		if model.PAYMENT_STATUS_WAITING_PAYMENT == paymentStatus && (currentTime-timeStamp) >= config.GetInt("payment.bca.check_status_threshold") {
			client := GetBCAClient()
			req := model.BCAPaymentStatusRequest{
				PartnerServiceId: config.GetString(`payment.bca.partner_service_id`),
				//PaymentRequestId: redisVaData[`inquiry_request_id`],
				InquiryRequestId: redisVaData[`inquiry_request_id`],
				CustomerNo:       fmt.Sprintf("%s%s", redisVaData[`customer_id`], redisVaData[`store_id`]),
				VirtualAccountNo: "   "+vaNumber,
			}
			res, err := client.PaymentStatus(req)
			if err != nil {
				return paymentStatus, err
			}
			if res.VirtualAccountData.PaymentFlagStatus == `00` {
				paymentStatus = model.PAYMENT_STATUS_SUCCESS
			}else if res.VirtualAccountData.PaymentFlagStatus == `01`{
				paymentStatus = model.PAYMENT_STATUS_FAILURE
			}else{
				paymentStatus = model.PAYMENT_STATUS_WAITING_PAYMENT
			}
			
			return UpdateBCAOrderStatus(paymentStatus, soNumber, vaNumber, redisVaData[`inquiry_request_id`])
		}
	} else {
		client := GetBCAClient()
		req := model.BCAPaymentStatusRequest{
			PartnerServiceId: config.GetString(`payment.bca.partner_service_id`),
			//PaymentRequestId: redisVaData[`inquiry_request_id`],
			InquiryRequestId: redisVaData[`inquiry_request_id`],
			CustomerNo:       fmt.Sprintf("%s%s", redisVaData[`customer_id`], redisVaData[`store_id`]),
			VirtualAccountNo: "   "+vaNumber,
		}

		res, err := client.PaymentStatus(req)
		if err != nil {
			return paymentStatus, err
		}
		if res.VirtualAccountData.PaymentFlagStatus == `00` {
			paymentStatus = model.PAYMENT_STATUS_SUCCESS
		}else if res.VirtualAccountData.PaymentFlagStatus == `01`{
			paymentStatus = model.PAYMENT_STATUS_FAILURE
		}else{
			paymentStatus = model.PAYMENT_STATUS_WAITING_PAYMENT
		}
		return UpdateBCAOrderStatus(paymentStatus, soNumber, vaNumber, redisVaData[`inquiry_request_id`])
	}
	return paymentStatus, nil
}

func UpdateBCAOrderStatus(paymentStatus int, soNumber, vaNumber, trxId string) (int, error) {
	//soNumber := payload.Order.InvoiceNumber
	var removeMongoCart bool = true
	if paymentStatus == model.PAYMENT_STATUS_FAILURE || paymentStatus == model.PAYMENT_STATUS_WAITING_PAYMENT{
		removeMongoCart = false
	}
	transactionStatus := `Success`
	dbHandler := NewDBHandler()
	var orderId, paymentMethod, paymentStatusId, salesOrderID, customerId, storeId string
	err := dbHandler.DB(true).Raw(`Select o.id, o.payment_method_id, o.master_payment_status_id, o.customer_id, so.id, so.store_id from orders o 
	join sales_orders so on o.id = so.order_id where o.so_number = ?`, soNumber).Row().Scan(&orderId,
		&paymentMethod, &paymentStatusId, &customerId, &salesOrderID, &storeId)
	if err != nil {
		return paymentStatus, err
	}

	paymentMethodInt, _ := strconv.Atoi(paymentMethod)
	if paymentMethodInt != model.PAYMENT_BY_BCA {
		return paymentStatus, errors.New("Invalid payment method")
	}

	paymentStatusIdInt, _ := strconv.Atoi(paymentStatusId)
	// Do not retry if same payment status except pending/waiting status
	if paymentStatus == paymentStatusIdInt {
		return paymentStatus, nil
	}

	if paymentStatus == model.PAYMENT_STATUS_SUCCESS {
		dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderId, model.PAYMENT_STATUS_SUCCESS, `BCA notification`, true, 0)
		dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_PENDING_SHIPMENT, `BCA notification`, ``, true, true)
		updateRedisPaymentStatus(soNumber, orderId, model.PAYMENT_STATUS_SUCCESS, paymentMethodInt)
	} else if paymentStatus == model.PAYMENT_STATUS_FAILURE {
		transactionStatus = `Failed`
		dbHandler.UpdatePaymentStatus(dbHandler.DB(true), orderId, model.PAYMENT_STATUS_FAILURE, `BCA notification`, true, 0)
		dbHandler.UpdateShippingStatus(dbHandler.DB(true), salesOrderID, model.ORDER_STATUS_CANCELED, `BCA notification`, ``, true, true)
		updateRedisPaymentStatus(soNumber, orderId, model.PAYMENT_STATUS_FAILURE, paymentMethodInt)
	}
	if removeMongoCart {
		mongoSession, err := component.MongoSession("")
		if err != nil {
			helper.Log(helper.ErrorLevelLog, "Mongo Session Err : "+err.Error(), "ProcessBCANotification.RemoveCart", "payment")
		}
		defer mongoSession.Close()

		mongoCartCollection := component.CartsCollection(mongoSession)
		storeIDInt, _ := strconv.Atoi(storeId)
		filter := bson.M{"store_id": storeIDInt, "customer_id": customerId}
		err = mongoCartCollection.Remove(filter)
		if err != nil {
			helper.Log(helper.ErrorLevelLog, "Remove Cart Failed : "+err.Error(), "ProcessBCANotification.RemoveCart", "payment")
			return paymentStatus, err
		}
	}

	sql := `INSERT into order_payments (order_id, so_number, transaction_id, response_code, 
			transaction_status, transaction_message, bca_va_number, vendor_payment_source) VALUES (?,?,?,?,?,?,?,?) `
	dbHandler.DB(true).Exec(sql, orderId, soNumber, trxId, "200",
		transactionStatus, transactionStatus, vaNumber, "bca")
	return paymentStatus, nil
}

func getOrderIdFromBCAPayload(payload model.BCAPaymentStatusResponse) string {
	return ""
}

func getOrderStatusFromPayload(payload model.BCAPaymentStatusResponse) string {
	return ""
}
func OvoWalletTransactionHistory(userId string, offset, limit int) ([]model.OvoTranactionsInc, []model.ItemData, int, error) {
	dbHandler := NewDBHandler()
	historyData := []model.OvoTranactionsInc{}
	itemData := []model.ItemData{}
	total := 0
	ctx := `OvoWalletTransactionHistory`
	if err := dbHandler.DB(false).Table(`orders as o`).Select(`count(o.id)`).
	Where("o.payment_method_id = ?", model.PAYMENT_BY_OVO_WALLET).
	Where("o.master_payment_status_id = ?", model.PAYMENT_STATUS_SUCCESS).
	Where("o.customer_id = ?", userId).Row().Scan(&total); err != nil {
		helper.Log(log.ErrorLevel, err.Error(), ctx, "getTotal")
		return historyData, itemData, total, nil
	}
	if total == 0 {
		return historyData, itemData, total, nil
	}

	rows, err := dbHandler.DB(false).Table(`orders as o`).
		Select(`o.id, o.so_number, o.created_time, hso.finalprice, s.name, op.ovo_cash_used, op.ovo_points_used`).
		Joins("JOIN sales_orders so on so.order_id = o.id").
		Joins("JOIN hyper_sales_orders hso on hso.sales_order_id = so.id").
		Joins("JOIN stores s on s.id = so.store_id").
		Joins("LEFT JOIN order_payments op on op.order_id = o.id").
		Where("o.customer_id = ?", userId).
		Where("o.payment_method_id = ?", model.PAYMENT_BY_OVO_WALLET).
		Where("o.master_payment_status_id = ?", model.PAYMENT_STATUS_SUCCESS).
		Limit(limit).Offset(offset).
		Order("o.id desc").
		Rows()
	if err != nil {
		return historyData, itemData, total, err
	}
	var (
		orderId, soNumber, createdTime, storeName 		string
		finalPrice, cashUsed, pointsUsed 			sql.NullString
	)
	defer rows.Close()
	for rows.Next() {
		inc := model.OvoTranactionsInc{}
		if err := rows.Scan(&orderId, &soNumber, &createdTime, &finalPrice, &storeName, &cashUsed, &pointsUsed); err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "OvoWalletTransactionHistory", "scan")
			continue
		}
		inc.ID = orderId
		inc.Type = `ovo_transaction`
		inc.Attributes.Amount = helper.FromNullString(finalPrice)
		inc.Attributes.SoNumber = soNumber
		inc.Attributes.Store = storeName
		inc.Attributes.CreatedTime = createdTime
		inc.Attributes.OrderId = orderId
		inc.Attributes.CashUsed = helper.FromNullString(cashUsed)
		inc.Attributes.PointsUsed = helper.FromNullString(pointsUsed)
		historyData = append(historyData, inc)
		itemData = append(itemData, model.ItemData{
			ID: orderId,
			Type: `ovo_transaction`,
		})
	}
	return historyData, itemData, total, err
}

func (db *DBHandler) GetAndSaveBcaExternalId(externalId string) (int, error){
	query := `select count(*) from payment_partners_api_requests where external_id = ? and date = ? `
	var count int
	t := time.Now().Format(`2006-01-02`)
	db.DB(false).Raw(query, externalId, t).Row().Scan(&count) 
	if count > 0 {
		return 1, nil
	}
	_sql := `INSERT INTO payment_partners_api_requests (external_id, payment_method_id, date) VALUES (?,?,?)`
	db.DB(true).Exec(_sql, externalId, model.PAYMENT_BY_BCA, t)
	return 0, nil
}

// Not in use
func (dbHandler *DBHandler) SaveDokuPaymentToken(token, userId string) (error){
	if token == `NULL` || token == `` {
		return nil
	}
	var (
		id, tokenDB string
	)
	err := dbHandler.DB(true).Raw(`SELECT  id, token from customer_tokens where customer_id = ? and payment_method_id = ? and type = ?`, userId, model.PAYMENT_BY_DOKU_CC, `payment`).
	Row().Scan(&id, &tokenDB)

	if err == sql.ErrNoRows {
		_sql := `INSERT INTO customer_tokens (customer_id, payment_method_id, type, token) VALUES (?,?,?,?)`
		dbResult := dbHandler.DB(true).Exec(_sql, userId, model.PAYMENT_BY_DOKU_CC, `payment`, token)
		if dbResult.Error != nil {
			return dbResult.Error
		}
	}
	return nil
}

// Not in use
func (dbHandler *DBHandler) GetDokuPaymentToken(userId string) (string){
	var (
		id, token  string
	)
	err := dbHandler.DB(true).Raw(`SELECT  id, token from customer_tokens where customer_id = ? and payment_method_id = ? and type = ?`, userId, model.PAYMENT_BY_DOKU_CC, `payment`).
	Row().Scan(&id, &token)
	if err == sql.ErrNoRows {
		return ``
	}
	return token
}

func (dbHandler *DBHandler) GetCreditCards(customerId string) ([]model.CreditCard, error) {
	cards := []model.CreditCard{}
	query := dbHandler.DB(false).Table(`customer_credit_cards`).Select(`id, credit_card_number, bank_name, saved_token_id, card_type, cc_default`).Where(`fg_deleted = ?`, 0)
	if customerId != ``{
		query = query.Where(`customer_id = ? `, customerId)
	}
	rows, err := query.Rows()
	if err != nil {
		return cards, err
	}
	defer rows.Close()
	var (
		cardNumber, bankName, cardType, token sql.NullString
	)
	for rows.Next() {
		card := model.CreditCard{}
		if err := rows.Scan(&card.Id, &cardNumber, &bankName, &token, &cardType, &card.IsDefault); err != nil {
			continue
		}
		card.CardNumber = helper.FromNullString(cardNumber)
		card.Bank = helper.FromNullString(bankName)
		card.Token = helper.FromNullString(token)
		card.CardType = helper.FromNullString(cardType)
		card.Image = NewRedisHandler(component.RedisClient("master")).GetCreditCardImage(card.CardType)
		cards = append(cards, card)
	}
	return cards, nil
}

func (dbHandler *DBHandler) SaveCreditCardToken(cardNumber, bank, token, userId string) (error){
	if token == `NULL` || token == `` || cardNumber == ``{
		return nil
	}

	var	id string
	err := dbHandler.DB(true).Raw(`SELECT id from customer_credit_cards where customer_id = ? and saved_token_id = ?`, userId, token).
	Row().Scan(&id)

	if err == sql.ErrNoRows {
		cardType := helper.CreditCardType(cardNumber)
		_sql := `INSERT INTO customer_credit_cards (customer_id, credit_card_number, bank_name, saved_token_id, card_type) VALUES (?,?,?,?,?)`
		dbResult := dbHandler.DB(true).Exec(_sql, userId, cardNumber, bank, token, cardType)
		if dbResult.Error != nil {
			return dbResult.Error
		}
	}
	return nil
}

func (dbHadler *DBHandler) DeleteCard(userId, cardId string) error{
	if userId == `` || cardId == `` {
		return errors.New(`user id and card id can not be empty`)
	}
	var count int 
	db := dbHadler.DB(true)
	db.Table(`customer_credit_cards`).
	Where(`id = ? `, cardId).Where(`customer_id = ? `, userId).Count(&count)
	if count <= 0 {
		return errors.New(`card not found`)
	}

	_sql := `DELETE from customer_credit_cards where id = ?`
	dbResult := db.Exec(_sql, cardId)
	if dbResult.Error != nil {
		return dbResult.Error
	}
	return nil
}
