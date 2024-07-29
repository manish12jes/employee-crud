package service

import (
	/*	"fmt"
		"bytes"
		"strconv"
		"errors"
	*/
	"github.com/mataharimall/hyperapi/component/nobu"
	/*	"github.com/mataharimall/hyperapi/helper"
		"github.com/mataharimall/hyperapi/model"
		mgo "gopkg.in/mgo.v2"
	*/
	config "github.com/spf13/viper"
)

func GetNobuSDK() *nobu.Client {
	return nobu.New(
		config.GetString("payment.nobu.login"),
		config.GetString("payment.nobu.password"),
		config.GetString("payment.nobu.merchant_id"),
		config.GetString("payment.nobu.store_id"),
		config.GetString("payment.nobu.pos_id"),
		config.GetString("payment.nobu.secret_key"),
		config.GetInt("payment.nobu.qr_valid_time"),
		config.GetString("payment.nobu.init_url"),
		config.GetString("payment.nobu.charge_url"),
		config.GetString("payment.nobu.cancel_url"),
		config.GetString("payment.nobu.refund_url"),)
}

/*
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
*/
