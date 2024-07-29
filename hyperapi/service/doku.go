package service

import (
	"bytes"
	"errors"
	"fmt"
	"strconv"

	"github.com/mataharimall/hyperapi/component/doku"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	mgo "gopkg.in/mgo.v2"

	config "github.com/spf13/viper"
)

func GetDokuSDK() *doku.Client {
	return doku.New(
		config.GetString("payment.doku.api_url"),
		config.GetString("payment.doku.mall_id"),
		config.GetString("payment.doku.merchant_chain"),
		config.GetString("payment.doku.shared_key"),
		config.GetString("payment.doku.public_key"))
}

func HyperizeDokuResult(dokuResult map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	if val, ok := dokuResult[`res_response_code`]; ok {
		result[`status_code`], _ = val.(string)
	}
	if val, ok := dokuResult[`res_response_msg`]; ok {
		result[`status_message`], _ = val.(string)
	}
	if val, ok := dokuResult[`res_approval_code`]; ok {
		result[`approval_code`], _ = val.(string)
	}
	if val, ok := dokuResult[`res_mid`]; ok {
		result[`transaction_id`], _ = val.(string)
	}
	if val, ok := dokuResult[`res_edu_status`]; ok {
		result[`transaction_status`], _ = val.(string)
	}
	if val, ok := dokuResult[`res_verify_status`]; ok {
		result[`fraud_status`], _ = val.(string)
	}
	if val, ok := dokuResult[`res_mcn`]; ok {
		result[`masked_card`], _ = val.(string)
	}
	if btokenMap, ok := dokuResult[`res_bundle_token`]; ok {
		btoken := btokenMap.(map[string]interface{})
		result[`res_token_payment`], _ = btoken[`res_token_payment`].(string)
	}
	if val, ok := dokuResult[`res_bank`]; ok {
		result[`bank`], _ = val.(string)
	}
	return result
}

func CartProducts2Basket(products map[string]map[string]interface{}) (string) {
	var buffer bytes.Buffer
	buffer.WriteString("[")
	n := 0
	for _, val := range products {
		title, _ := val["variant_title"].(string)
		price, _ := val["price"].(float64)
		qty, _ := val["qty"].(string)
		flQty, _ := strconv.ParseFloat(qty, 64)
		sbTotal := price * flQty
		if n > 0 {
			buffer.WriteString(",")
		}
		buffer.WriteString(fmt.Sprintf(
			"{\"name\":\"%s\",\"amount\":\"%.02f\",\"quantity\":\"%s\",\"subtotal\":\"%.02f\"}",
			title, price, qty, sbTotal))
		n++
	}
	buffer.WriteString("]")
	return buffer.String()
}

func GetCartTotalAndBasket(storeId string, userId string, deviceId string, paymentMethodId string, deliveryServiceId, dailySlotId string, kickDiscount bool) (*model.Cart, float64, string, string, error) {
	cart, cartUpdateMsg, err := GetCartData(storeId, userId, deviceId, false, false)
	if err != nil && err != mgo.ErrNotFound {
		return nil, 0.0, ``, cartUpdateMsg, err
	} else if err == mgo.ErrNotFound {
		return nil, 0.0, ``, cartUpdateMsg, errors.New("cart was not found")
	}

	couponOld := cart.Coupon
	if deliveryServiceId == ``{
		deliveryServiceId = helper.GetDefaultDeliveryServiceIdConfig()
	}
	dbHandler := NewDBHandler()
	deliveryService, err := dbHandler.GetDeliveryServiceById(deliveryServiceId)
	if err != nil {
		return nil, 0.0, ``, ``, errors.New("delivery service not found")
	}

	deliveryMode := deliveryService.Attributes.ServiceType
	if !kickDiscount {
		cart, err = ApplyDiscountRuleToCart(userId, deviceId, storeId, couponOld, paymentMethodId, deliveryMode, false)
		if err != nil {
			return nil, 0.0, ``, cartUpdateMsg, err
		}
	}
	
	// Validate payment method
	totalWithoutDiscount := GetCartTotal(cart, false)
	discountTotal := GetCartDiscount(cart)
	deliveryCost, err := dbHandler.GetDeliveryFeeV2(deliveryServiceId, dailySlotId)
	if err != nil {
		return nil, 0.0, ``, cartUpdateMsg, err
	}
	if deliveryCost > 0 && deliveryMode == `shipping` {
		handlingFee, _ := GetHandlingFeeFromCart(cart)
		deliveryCost = deliveryCost + handlingFee
	}
	serviceFee := helper.GetServiceFeeConfig()
	convenienceFee := helper.CalculateConvenienceFee(int64(totalWithoutDiscount), storeId)
	total := totalWithoutDiscount + deliveryCost + float64(convenienceFee) + serviceFee - discountTotal
	basket := CartProducts2Basket(cart.Products)
	return cart, total, basket, cartUpdateMsg, nil
}
