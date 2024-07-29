package service

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"math"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/jinzhu/gorm"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cast"
	config "github.com/spf13/viper"
	"gopkg.in/mgo.v2/bson"
)

const (
	PROVIDER_SPRINT = "sprint"
	PROVIDER_VT     = "veritrans"
)

func (db *DBHandler) GetCheckTimes(storeID string, todayWeekDay int64) ([]model.GetDeliveryTime, error) {
	var (
		_sql, deliveryId, start_time, end_time string
		args                                   []interface{}
	)
	_sql = `SELECT hdts.hyper_delivery_time_id, start_time, end_time
		FROM hyper_delivery_times as hdt LEFT JOIN hyper_delivery_time_slots as hdts ON hdt.id = hdts.hyper_delivery_time_id
		where fg_status = 1 AND hdts.store_id = ? and dayofweek = ?
		order by start_time asc`
	args = []interface{}{storeID, todayWeekDay}

	rows, err := db.DB(true).Raw(_sql, args...).Rows()
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	// errors.As()
	// errors.Is()
	// declare address structure
	deliveryTimes := []model.GetDeliveryTime{}
	for rows.Next() {
		if err := rows.Scan(&deliveryId, &start_time, &end_time); err != nil {
			continue
		}

		deliveryTime := model.GetDeliveryTime{
			Id:        deliveryId,
			StartTime: start_time,
			EndTime:   end_time,
		}

		deliveryTimes = append(deliveryTimes, deliveryTime)
	}

	return deliveryTimes, nil
}

//GetDeliveryTimes: get Hyper Delivery Times and Delivery Time Slots
func (db *DBHandler) GetDeliveryTimes(storeID string, storeType string, dayRange []uint64) ([]model.GetDeliveryTime, map[string]string, error) {
	var (
		_sql, deliveryId, deliverySlotId, start_time, end_time string
		args                                                   []interface{}
	)

	_sql = `SELECT id, start_time, end_time
		FROM hyper_delivery_times
		where fg_status = 1 and store_type = ?
		order by start_time asc`
	args = []interface{}{storeType}

	rows, err := db.DB(true).Raw(_sql, args...).Rows()
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	// declare address structure
	deliveryTimes := []model.GetDeliveryTime{}
	for rows.Next() {
		if err := rows.Scan(&deliveryId, &start_time, &end_time); err != nil {
			continue
		}

		deliveryTime := model.GetDeliveryTime{
			Id:        deliveryId,
			StartTime: start_time,
			EndTime:   end_time,
		}

		deliveryTimes = append(deliveryTimes, deliveryTime)
	}

	_sql = `SELECT hdts.hyper_delivery_time_id, hdts.id, hdts.dayofweek, hdts.order_capacity, count(o.id)
		FROM hyper_delivery_time_slots AS hdts
		INNER JOIN hyper_delivery_times AS hdt ON hdt.id = hdts.hyper_delivery_time_id
		LEFT JOIN hyper_sales_orders AS hso ON hdts.id = hso.hyper_delivery_time_slot_id
		LEFT JOIN sales_orders AS so ON so.id = hso.sales_order_id
		LEFT JOIN orders AS o ON so.order_id = o.id AND (
			(o.payment_method_id IN (?) AND o.master_payment_status_id IN (?)) OR
			(o.payment_method_id IN (?) AND o.master_payment_status_id IN (?))
		)
		where hdt.fg_status = 1 AND hdts.store_id = ? AND hdts.dayofweek IN (?) AND hdts.fg_active = 1  AND
		(
			time_to_sec(timediff(CONCAT(DATE_ADD(CURDATE(), INTERVAL IF((hdts.dayofweek - (WEEKDAY(NOW()) + 1) >= 0), (hdts.dayofweek - (WEEKDAY(NOW()) + 1)), (7 - (WEEKDAY(NOW()) + 1) + hdts.dayofweek )) DAY), " ", hdt.start_time), NOW() )) / 3600 > hdt.max_order_hour_before
			OR hdt.max_order_hour_before IS NULL
			OR hdt.max_order_hour_before = "0.0"
		)
		AND hdt.store_type = ?
		group by hdts.id
		order by dayofweek asc, start_time asc`

	var (
		at_day                   string
		slotCapacity, slotFilled float64
	)

	rows1, err := db.DB(true).Raw(_sql, model.AllowedPaymentMethods, model.PAYMENT_STATUS_SUCCESS, model.PAYMENT_BY_COD, model.PAYMENT_STATUS_WAITING_PAYMENT, storeID, dayRange, storeType).Rows()
	if err != nil {
		return deliveryTimes, nil, err
	}
	defer rows1.Close()

	deliveryTimeSlots := make(map[string]string)
	for rows1.Next() {
		if err := rows1.Scan(&deliveryId, &deliverySlotId, &at_day, &slotCapacity, &slotFilled); err != nil {
			continue
		}

		if slotCapacity > slotFilled {
			deliveryTimeSlots[at_day+"-"+deliveryId] = deliverySlotId
		}
	}

	return deliveryTimes, deliveryTimeSlots, nil
}

//GetCollectTimes: Get hyper_collect_times and hyper_collect_times_slot data
func (db *DBHandler) GetCollectTimes(storeID string, storeType string, dayRange []uint64) ([]model.GetCollectTime, map[string]string, error) {
	sql := `SELECT id, start_time, end_time
		FROM hyper_collect_times
		where fg_status = 1 and store_type = ?
		order by start_time asc
	`

	var (
		collectID, collectSlotID, StartTime, EndTime string
	)

	rows, err := db.DB(true).Raw(sql, storeType).Rows()
	if err != nil {
		return nil, nil, err
	}

	defer rows.Close()

	collectTimes := []model.GetCollectTime{}
	for rows.Next() {
		if err := rows.Scan(&collectID, &StartTime, &EndTime); err != nil {
			continue
		}

		collectTime := model.GetCollectTime{
			ID:        collectID,
			StartTime: StartTime,
			EndTime:   EndTime,
		}

		collectTimes = append(collectTimes, collectTime)
	}

	sql = `SELECT hcts.hyper_collect_time_id, hcts.id, hcts.dayofweek, hcts.order_capacity, count(o.id)
		FROM hyper_collect_time_slots AS hcts
		INNER JOIN hyper_collect_times AS hct ON hct.id = hcts.hyper_collect_time_id
		LEFT JOIN hyper_sales_orders AS hso ON hcts.id = hso.hyper_delivery_time_slot_id AND(
			hso.fg_cnc = 1
		)
		LEFT JOIN sales_orders AS so ON so.id = hso.sales_order_id
		LEFT JOIN orders AS o ON so.order_id = o.id AND (
			(o.payment_method_id IN (?) AND o.master_payment_status_id IN (?)) OR
			(o.payment_method_id IN (?) AND o.master_payment_status_id IN (?))
		)
		WHERE hct.fg_status = 1 AND hcts.store_id = ? AND hcts.dayofweek IN (?) AND hcts.fg_active = 1 AND hct.store_type = ?
		AND
		(
			time_to_sec(timediff(CONCAT(DATE_ADD(CURDATE(), INTERVAL IF((hcts.dayofweek - (WEEKDAY(NOW()) + 1) >= 0), (hcts.dayofweek - (WEEKDAY(NOW()) + 1)), (7 - (WEEKDAY(NOW()) + 1) + hcts.dayofweek )) DAY), " ", hct.end_time), NOW() )) / 3600 > "0.0"
		)
		group by hcts.id
		order by dayofweek asc, start_time asc`

	var (
		atDay                    string
		slotCapacity, slotFilled float64
	)

	rows1, err := db.DB(true).Raw(sql, model.AllowedPaymentMethods, model.PAYMENT_STATUS_SUCCESS, model.PAYMENT_BY_COD, model.PAYMENT_STATUS_WAITING_PAYMENT, storeID, dayRange, storeType).Rows()
	if err != nil {
		return collectTimes, nil, err
	}
	defer rows1.Close()

	collectTimeSlots := make(map[string]string)

	for rows1.Next() {
		if err := rows1.Scan(&collectID, &collectSlotID, &atDay, &slotCapacity, &slotFilled); err != nil {
			continue
		}

		if slotCapacity > slotFilled {
			collectTimeSlots[atDay+"-"+collectID] = collectSlotID
		}
	}
	return collectTimes, collectTimeSlots, nil
}

func (this *DBHandler) getCommisionFromVariantId(productID string) (string, string, error) {
	var (
		commision_sku, commision_store, commision_category, effective_price, commision_value float64
		store_id                                                                             int
		commision_level                                                                      string
	)
	_sql := `SELECT COALESCE(a.commission,0) AS commision_sku, COALESCE(d.commision,0) AS commision_store, COALESCE(f.commision,0) AS commision_category, b.effective_price, c.store_id
					FROM product_variants a
					LEFT JOIN product_variant_prices b ON b.product_variant_id=a.id
					LEFT JOIN products c ON c.id=a.product_id
					LEFT JOIN stores d ON d.id=c.store_id
					LEFT JOIN product_categories e ON e.product_id=c.id
					LEFT JOIN categories f ON f.id=e.category_id
					WHERE a.id=?`
	if err := this.DB(false).Raw(_sql, productID).Row().Scan(&commision_sku, &commision_store, &commision_category, &effective_price, &store_id); err != nil {
		err := errors.New("Failed to get commision data.")
		return "", "", err
	}
	if commision_sku > 0 {
		commision_value = (commision_sku / 100) * effective_price
		commision_level = "sku"
	} else if commision_category > 0 {
		commision_value = (commision_category / 100) * effective_price
		commision_level = "category"
	} else if commision_store > 0 {
		commision_value = (commision_store / 100) * effective_price
		commision_level = "category"
	} else {
		commision_value = 0
		commision_level = ""
	}
	return helper.FloatToString(commision_value), commision_level, nil
}

func (dbHandler *DBHandler) CreateRequestOrder(store *model.Store, source, userId, uniqueId string, params model.CreateFinalOrderRequest, cart *model.Cart) (*model.CreateRequestOrderResponse, error) {
	ctx := "CreateRequestOrder"
	response := new(model.CreateRequestOrderResponse)
	var err, paymentErr error
	paymentMethodId := params.Data.Attributes.Payment.PaymentMethodId
	paymentMethodIdInt, _ := strconv.Atoi(paymentMethodId)
	addressId := params.Data.Attributes.AddressId
	paymentResult := make(map[string]string)
	var soNumber, salesOrderId, orderId, soStoreNumber, hyperSOId string
	var masterPaymentStatusId int
	address := &model.AddressAttributes{}
	customer := &model.User{}

	tx := dbHandler.DB(true).Begin()
	defer func() {
		if err != nil {
			helper.Log(log.ErrorLevel, err.Error(), ctx, "rollback")
			tx.Rollback()
		} else {
			tx.Commit()
			// The first two condition is from `createOrder` function in src/Core/Orders.php, the next 4 conditions are from `pay` function in src/MMPayment.php
			if paymentMethodIdInt == model.PAYMENT_BY_COD ||
				(paymentMethodIdInt == model.PAYMENT_BY_MANDIRI_BILLPAYMENT && paymentErr == nil) ||
				(paymentMethodIdInt == model.PAYMENT_BY_BANKTRANSFER_PERMATA && paymentErr == nil) ||
				(paymentMethodIdInt == model.PAYMENT_BY_BANKTRANSFER_BCA && paymentErr == nil) {
				dbHandler._createOrderEmail(paymentResult, soNumber, salesOrderId, address.Phone, customer.Name, customer.Email, paymentMethodIdInt, masterPaymentStatusId, orderId, soStoreNumber, store.ID, true)
			}
		}
	}()

	userIdInt, _ := strconv.Atoi(userId)
	customer, err = dbHandler.GetCustomerById(userIdInt)
	if err != nil {
		err = errors.New(`Can't load the customer.`)
		return response, err
	}

	if len(cart.Products) == 0 {
		err = errors.New(`CHECKOUT_REQUEST_CART_EMPTY`)
		return response, err
	}

	var orderSubTotal, productPrice int64
	productsPrice := make(map[string]int64)
	productVariantsQuantity := make(map[string]int64)
	for productId, product := range cart.Products {
		qty := product[`qty`].(string)
		qtyInt64, _ := strconv.ParseInt(qty, 10, 64)
		productVariantsQuantity[productId] = qtyInt64
		productPrice = int64(product[`price`].(float64))
		orderSubTotal += productPrice * qtyInt64
		productsPrice[productId] = productPrice

	}

	redisHandler := NewRedisHandler(component.RedisClient("master"))

	// Stock validation
	if params.Data.Attributes.DeliveryMethod != model.DIGITAL_DELIVERY_TYPE {
		if listOfStocks, ok := _checkStock(tx, productVariantsQuantity); !ok {
			isOutOfStock := 0
			isNotEnough := 0
			var outOfStockMessages []bytes.Buffer
			var notEnoughMessages []bytes.Buffer
			var message bytes.Buffer

			for variantId, availableStock := range listOfStocks {

				availableStockStr, _ := strconv.Atoi(availableStock)
				availableStockInt64 := int64(availableStockStr)
				if availableStock == `0` {
					isOutOfStock++
					message := bytes.Buffer{}
					message.WriteString(cart.Products[variantId][`variant_title`].(string))
					outOfStockMessages = append(outOfStockMessages, message)
				} else if availableStockInt64 < productVariantsQuantity[variantId] {
					isNotEnough++
					message := bytes.Buffer{}
					message.WriteString(cart.Products[variantId][`variant_title`].(string) + ` ` + redisHandler.Translate(`CHECKOUT_STOCK_NOT_ENOUGH_STOCK_SUFFIX`, true, params.GlossaryId, availableStockInt64) + "\n")
					notEnoughMessages = append(notEnoughMessages, message)
				} else {
					continue
				}
			}

			response.Data.Type = `out_of_stock`
			response.Data.ID = helper.RandomString(10)
			response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
			if isNotEnough > 0 {
				response.Data.Attributes.Title = redisHandler.Translate(`CHECKOUT_STOCK_TITLE_MIXED`, true, params.GlossaryId)
				for _, v := range outOfStockMessages {
					v.WriteString(` ` + redisHandler.Translate(`CHECKOUT_STOCK_OUT_OF_STOCK_SUFFIX`, true, params.GlossaryId) + "\n")
					message.WriteString(v.String())
				}
				for _, v := range notEnoughMessages {
					message.WriteString(v.String())
				}
			} else if isNotEnough == 0 && isOutOfStock > 1 {
				response.Data.Attributes.Title = redisHandler.Translate(`CHECKOUT_STOCK_TITLE_OUT_OF_STOCK_MULTIPLE`, true, params.GlossaryId)
				for _, v := range outOfStockMessages {
					v.WriteString("\n")
					message.WriteString(v.String())
				}
			} else if isNotEnough == 0 && isOutOfStock == 1 {
				response.Data.Attributes.Title = redisHandler.Translate(`CHECKOUT_STOCK_TITLE_OUT_OF_STOCK_SINGLE`, true, params.GlossaryId)
				for _, v := range outOfStockMessages {
					message.WriteString(v.String())
				}
			}

			response.Data.Attributes.Message = message.String()

			err = errors.New(redisHandler.Translate(`CHECKOUT_REQUEST_STOCK_ERROR`, true, params.GlossaryId))
			return response, err
		}
	}

	// Payment status
	if _, ok := model.AllowedPaymentMethodsMap[paymentMethodIdInt]; !ok {
		err = fmt.Errorf(redisHandler.Translate(`CHECKOUT_REQUEST_STOCK_ERROR`, true, params.GlossaryId, paymentMethodId))
		return response, err
	}

	masterPaymentStatusId = model.PAYMENT_STATUS_WAITING_PAYMENT
	if paymentMethodIdInt == model.PAYMENT_BY_GRATIS {
		masterPaymentStatusId = model.PAYMENT_STATUS_WAITING_VERIFICATION
	}

	if params.Data.Attributes.SoNumber == `` {
		soNumber = helper.GenerateSoNumber()
	} else {
		soNumber = params.Data.Attributes.SoNumber
	}

	// Check for duplicate so_number
	var id string
	_sql := `SELECT id FROM orders WHERE so_number = ? LIMIT 1`
	tx.Raw(_sql, soNumber).Row().Scan(&id)
	if id != `` {
		err = fmt.Errorf("%v already used", soNumber)
		helper.Log(log.ErrorLevel, err.Error(), ctx, "checkSONumber")
		return response, err
	}

	fgCNC := 0
	fgShippingType := 1
	shippingPhone := "" // in order to put phone number as pulsa destination (when order for pulsa - digital product)
	if params.Data.Attributes.DeliveryMethod == model.DIGITAL_DELIVERY_TYPE && cart.TypeDigital == model.DIGITAL_PRODUCT_TYPE_PULSA {
		var addressResponse *model.AddressResponse
		addressResponse, err = dbHandler.GetAddressesByCustID(customer.ID, 1, 1, "")
		if err != nil {
			return response, err
		}

		addressId = "0"
		if len(addressResponse.Included) > 0 {
			addressId = addressResponse.Included[0].ID
			address.Fullname = addressResponse.Included[0].Attributes.Fullname
			address.Phone = addressResponse.Included[0].Attributes.Phone
		} else {
			address.Fullname = customer.Name
			address.Phone = ""
		}
		shippingPhone = cart.Nohp // sent to pulsa provider
	} else if params.Data.Attributes.DeliveryMethod == `shipping` {
		address, err = dbHandler.GetAddressByID(addressId, false)
		if err != nil {
			return response, err
		}
		shippingPhone = address.Phone
		params.Data.Attributes.OrderNotes = address.Note
	} else if params.Data.Attributes.DeliveryMethod == `pickup` {
		//userAddress, err := dbHandler.GetAddressByID(addressId, false)
		//if err != nil {
		//	return response, err
		//}
		//if userAddress.Phone == `` {
		//	return response, errors.New(`Please update phone number in address`)
		//}
		addressId = "0" // Make sure the addressId is 0 in case of pickup delivery method
		address.Fullname = customer.Name
		address.Country = store.Attributes.Country
		address.Address = store.Attributes.Address
		address.District = store.Attributes.District
		address.City = store.Attributes.City
		address.Province = store.Attributes.Province
		address.Zip = ``
		address.Latitude = store.Attributes.Latitude
		address.Longitude = store.Attributes.Longitude
		address.Phone = customer.Phone
		fgCNC = 1
		fgShippingType = 2
		shippingPhone = customer.Phone
	}

	if cart.TypeDigital == model.DIGITAL_PRODUCT_TYPE_PULSA {
		source = "pulsa" + source
	}

	_sql = `INSERT INTO orders (so_number, customer_id, customer_name, customer_email, payment_method_id, master_payment_status_id, source, created_time)
	VALUES (?,?,?,?,?,?,?,?)`
	dbResult := tx.Exec(_sql, soNumber, userId, customer.Name, customer.Email, paymentMethodId, masterPaymentStatusId, source, time.Now())
	if dbResult.Error != nil {
		err = dbResult.Error
		return response, err
	}

	tx.Raw(`SELECT LAST_INSERT_ID()`).Row().Scan(&orderId)

	if cart.Coupon != "" {
		_sql = `INSERT INTO order_coupons (order_id, coupon)
		VALUES (?,?)`
		dbResult := tx.Exec(_sql, orderId, cart.Coupon)
		if dbResult.Error != nil {
			err = dbResult.Error
			return response, err
		}
	}

	_sql = `INSERT INTO order_billings (order_id, customer_address_id, customer_name, country, address, city, province, zipcode, phone)
	VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
	dbResult = tx.Exec(_sql, orderId, addressId, customer.Name, address.Country, address.Address, address.City, address.Province, address.Zip, address.Phone)
	if dbResult.Error != nil {
		//fmt.Printf("dbResult order_billings: %v\n", dbResult.Error.Error())
		err = dbResult.Error
		return response, err
	}
	masterSalesOrderStatusId := model.ORDER_STATUS_PENDING_PAYMENT_COMPLETION
	if paymentMethodIdInt == model.PAYMENT_BY_COD {
		masterSalesOrderStatusId = model.ORDER_STATUS_PENDING_SHIPMENT
	}

	soStoreNumber = helper.GenerateSoStoreNumber()
	var totalWeight int64
	_, totalWeight, _, err = _calculateProductsTotalAndWeight(productVariantsQuantity)
	if err != nil {
		return response, err
	}

	var deliveryCost float64
	if params.Data.Attributes.DeliveryMethod == `shipping` {
		deliveryCost, err = dbHandler.GetDeliveryFeeV2(params.Data.Attributes.DeliveryServiceId, params.Data.Attributes.DailySlotId)
		if err != nil {
			return response, err
		}
		handlingFee, _  := GetHandlingFeeFromCart(cart)
		deliveryCost = deliveryCost + handlingFee
	}
	
	deliveryCostStr := strconv.FormatInt(int64(deliveryCost), 10)
	convenienceFee := helper.CalculateConvenienceFee(orderSubTotal, store.ID)
	convenienceFeeStr := strconv.FormatInt(convenienceFee, 10)
	serviceCharge := helper.GetServiceFeeConfig()
	serviceChargeStr := strconv.FormatFloat(serviceCharge, 'f', 0, 64)
	orderTotal := orderSubTotal + int64(deliveryCost) + convenienceFee + int64(serviceCharge)
	if masterSalesOrderStatusId == model.ORDER_STATUS_PENDING_SHIPMENT {
		totalDiscount := GetCartDiscount(cart)
		if totalDiscount >= 10000000 {
			masterSalesOrderStatusId = model.ORDER_STATUS_PENDING_PAYMENT_COMPLETION
		}
	}

	_sql = `INSERT INTO sales_orders (order_id, so_store_number, store_id, totalprice, master_sales_order_status_id, so_date, delivered_time) VALUES (?, ?, ?, ?, ?, ?, NULL)`
	dbResult = tx.Exec(_sql, orderId, soStoreNumber, store.ID, orderSubTotal, masterSalesOrderStatusId, time.Now())
	if dbResult.Error != nil {
		err = dbResult.Error
		return response, err
	}

	tx.Raw(`SELECT LAST_INSERT_ID()`).Row().Scan(&salesOrderId)

	// don't insert if digital products
	if params.Data.Attributes.DeliveryMethod != model.DIGITAL_DELIVERY_TYPE {
		var deliverySlotStart, deliverySlotEnd *time.Time
		deliverySlotStart, deliverySlotEnd, err = _getDeliverySlotV2(tx, params.Data.Attributes.DeliveryServiceId, params.Data.Attributes.DailySlotId, params.Data.Attributes.DeliveryDate)
		if err != nil {
			helper.Log(log.ErrorLevel, err.Error(), ctx, "_getDeliverySlotV2")
			return response, err
		}
		slot := params.Data.Attributes.DailySlotId
		if slot == ``{
			slot = "0"
		}
		_sql = `INSERT INTO hyper_sales_orders (sales_order_id, finalprice, realprice, hyper_delivery_time_slot_id, hyper_delivery_slot_start, hyper_delivery_slot_end, hyper_delivery_service_id, hyper_daily_slot_id, fg_returning_type, fg_cnc) VALUES(?, NULL, ?, ?, ?, ?, ?, ?, ?, ?)`
		dbResult = tx.Exec(_sql, salesOrderId, orderTotal, params.Data.Attributes.DeliveryId, deliverySlotStart, deliverySlotEnd, params.Data.Attributes.DeliveryServiceId, slot, params.Data.Attributes.ReturningType, fgCNC)
		if dbResult.Error != nil {
			helper.Log(log.ErrorLevel, err.Error(), ctx, "insert hyper_sales_orders")
			err = dbResult.Error
			return response, err
		}
		tx.Raw(`SELECT LAST_INSERT_ID()`).Row().Scan(&hyperSOId)
	}
	_sql = `INSERT INTO sales_order_shippings (sales_order_id, customer_address_id, customer_name, country, address, district, city, province, zipcode, latitude, longitude, phone, fg_shipping_type, weight, discount, calculated_shipping_cost, convenience_fee, delivery_distance, shipping_note, service_fee)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '0', ?, ?, ?, ?, ?)`
	dbResult = tx.Exec(_sql, salesOrderId, addressId, address.Fullname,
							address.Country, address.Address, address.District,
							address.City, address.Province, address.Zip, address.Latitude, address.Longitude,
							shippingPhone, fgShippingType, totalWeight, deliveryCost,
							convenienceFee, cart.Distance, params.Data.Attributes.OrderNotes, serviceCharge)
	if dbResult.Error != nil {
		err = dbResult.Error
		return response, err
	}
	var salesOrderShippingId string
	tx.Raw(`SELECT LAST_INSERT_ID()`).Row().Scan(&salesOrderShippingId)

	var (
		flashApplicable, ok bool
	)
	for productId, product := range cart.Products {
		var commision, commisionlevel string
		variantSku := product[`variant_sku`].(string)
		qty := product[`qty`].(string)
		qtyInt64, _ := strconv.ParseInt(qty, 10, 0)
		
		//calculate commision
		commision, commisionlevel, err = dbHandler.getCommisionFromVariantId(productId)
		if err != nil {
			return response, err
		}

		if flashApplicable, ok = product[`flash_applied`].(bool); !ok{
			flashApplicable = false
		}
		variantShippingCost := float64(0)
		if deliveryCost != 0 {
			variantShippingCost = math.Floor(float64((((productsPrice[productId] * qtyInt64) / orderSubTotal) * int64(deliveryCost))))
		}
		_sql = `INSERT INTO sales_order_items (sales_order_id, product_variant_id, variant_sku, qty, price, commision, commision_level, original_shipping_cost, fg_flash_applicable)
                        VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)`
		dbResult = tx.Exec(_sql, salesOrderId, productId, variantSku, qty, productsPrice[productId], commision, commisionlevel, variantShippingCost, flashApplicable)
		if dbResult.Error != nil {
			err = dbResult.Error
			return response, err
		}

		var salesOrderItemId string
		tx.Raw(`SELECT LAST_INSERT_ID()`).Row().Scan(&salesOrderItemId)

		var totalItemDiscount float64
		// var totalDiscountInt int64
		if product["discounts"] != nil {
			discountMap, _ := product["discounts"].(map[string]interface{})
			for _, v := range discountMap {
				vmap, ok := v.(bson.M)
				if !ok {
					vmap, _ = v.(map[string]interface{})
				}
				price_discount, okd1 := vmap["price_discount"].(float64)
				total_discount, okd4 := vmap["total_discount"].(float64)
				discount_id, okd2 := vmap["discount_id"].(string)
				discount_name, okd3 := vmap["discount_name"].(string)
				if okd1 && okd2 && okd3 && okd4 {
					_sql = `INSERT INTO sales_order_item_discounts (sales_order_item_id,discount_id,discount_name,qty,price)  VALUES(?, ?, ?, ?, ?)`
					dbResult = tx.Exec(_sql, salesOrderItemId, discount_id, discount_name, qty, price_discount)
					if dbResult.Error != nil {
						err = dbResult.Error
						return nil, err
					}
					totalItemDiscount += total_discount
					// totalPriceDiscount = totalPriceDiscount + float64(qtyInt64) * price_discount
				} else {
					helper.Log(log.ErrorLevel, "error data assertion", ctx, "error INSERT INTO sales_order_item_discounts "+soStoreNumber)
				}
			}
			orderTotal = orderTotal - int64(totalItemDiscount)
		}
		_sql = `INSERT INTO sales_order_item_shippings (sales_order_item_id,sales_order_shipping_id) VALUES(?, ?)`
		dbResult = tx.Exec(_sql, salesOrderItemId, salesOrderShippingId)
		if dbResult.Error != nil {
			//fmt.Printf("dbResult sales_order_item_shippings: %v\n", dbResult.Error.Error())
			err = dbResult.Error
			return nil, err
		}
	}

	if cart.DiscountRuleApplied == "1" {
		var xyDiscountTotal float64 = 0
		for _, vds := range cart.Discounts {
			vd, _ := vds.(map[string]interface{})
			shipD, ok := vd["shipping_cost_discount"].(string); if !ok {
				shipD = "0"
			}
			shipDisc, _ := strconv.ParseFloat(shipD, 64)
			// a discount can have both shipping and order level discount
			orderDiscAmount := vd["discount_total"].(float64) - shipDisc
			if orderDiscAmount >= 1 {
				_sql = `INSERT INTO sales_order_cart_discounts (sales_order_id, discount_id, discount_name, price, is_shipping)  VALUES(?, ?, ?, ?, ?)`
				dbResult = tx.Exec(_sql, salesOrderId, vd["discount_id"], vd["discount_name"], orderDiscAmount, 0)
				if dbResult.Error != nil {
					err = dbResult.Error
					return nil, err
				}
			}
			if shipDisc >= 1 {
				_sql = `INSERT INTO sales_order_cart_discounts (sales_order_id, discount_id, discount_name, price, is_shipping)  VALUES(?, ?, ?, ?, ?)`
				dbResult = tx.Exec(_sql, salesOrderId, vd["discount_id"], vd["discount_name"], shipDisc, 1)
				if dbResult.Error != nil {
					err = dbResult.Error
					return nil, err
				}
			}
			xyDiscountTotal += vd["discount_total"].(float64)
		}
		orderTotal = orderTotal - int64(xyDiscountTotal)
	}
	if hyperSOId != `` {
		// Update finalprice
		_sql = `UPDATE hyper_sales_orders SET finalprice = ? WHERE id = ?`
		dbResult = tx.Exec(_sql, orderTotal, hyperSOId)
		if dbResult.Error != nil {
			err = dbResult.Error
			return nil, err
		}
	}
	//Handled by discount rule service
	// for _, v := range cart.Discounts {
	// 	vmap, ok := v.(bson.M)
	// 	if !ok {
	// 		// var ok bool
	// 		// var vmap map[string]interface{}
	// 		vmap, ok = v.(map[string]interface{})
	// 	}
	// 	discId, _ := vmap["discount_id"].(string)
	// 	CheckoutDiscount(tx, userId, customer.Email, cart.Coupon, discId)
	// }

	isRecalculateStock := true
	if masterSalesOrderStatusId == model.ORDER_STATUS_PENDING_PAYMENT_COMPLETION {
		pendingPaymentProcess(tx, salesOrderId, isRecalculateStock)
	} else if masterSalesOrderStatusId == model.ORDER_STATUS_PENDING_SHIPMENT {
		pendingShipmentProcess(tx, salesOrderId, soStoreNumber, isRecalculateStock)
	}

	if masterSalesOrderStatusId == model.ORDER_STATUS_PENDING_SHIPMENT {
		if store.Attributes.Email != `` || len(store.Attributes.Emailcsv) > 0{
			dataEmail := map[string]string{
				`to`:       store.Attributes.Email,
				`provider`: `amazon`,
				`subject`:  `New Order Coming With ID : ` + soStoreNumber,
				`cc`:        store.Attributes.Emailcsv,
			}
			dataEmail[`[order_summary]`] = _genereateSellercOrderSummary(soNumber, cart)
			dataEmail[`[order_number]`] = soNumber
			dataEmail[`[store_order_number]`] = soStoreNumber
			dataEmail[`[store_title]`] = store.Attributes.Name
			dataEmail[`[shipment_name]`] = address.Fullname
			dataEmail[`[shipment_address]`] = address.Address
			dataEmail[`[shipment_telephone]`] = shippingPhone

			component.TriggerSendEmailFromTemplate(`sc_commerce_order_order_pending_shipment`, dataEmail)
		}
	}

	//dataEvent := map[string]string{
	//	"order_id":       orderId,
	//	"customer_email": customer.Email,
	//}
	// TriggerEvent("orderCreated", dataEvent)

	order := &model.Order{}
	order.Cart = (*cart)
	order.Id = ``
	order.PaymentMethodId = paymentMethodId
	order.SoNumber = soNumber
	order.Time = time.Now()
	order.Source = source
	if params.Data.Attributes.DeliveryMethod == `pickup` {
		order.PickUp = true
	} else if params.Data.Attributes.DeliveryMethod == `shipping` {
		order.PickUp = false
	}

	mongoSession, mgoErr := component.MongoSession("")
	if mgoErr != nil {
		err = mgoErr
		return response, err
	}
	defer mongoSession.Close()

	mongoOrderCollection := component.OrdersCollection(mongoSession)
	err = mongoOrderCollection.Insert(order)
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), ctx, "insert order to mongo")
		return response, errors.New("Creating new Order failed.")
	}

	//bankName := _getBankName(params.Data.Attributes.Payment.Bank)
	paymentParams := make(map[string]string)
	paymentParams[`orderId`] = orderId
	paymentParams[`soNumber`] = soNumber
	paymentParams[`orderTotal`] = strconv.FormatInt(orderTotal, 10)
	paymentParams[`deliveryCost`] = deliveryCostStr
	paymentParams[`convenienceFee`] = convenienceFeeStr
	paymentParams[`serviceFee`] 	= serviceChargeStr
	paymentParams[`orderCreated`] = order.Time.Format("2006-01-02 15:04:05")

	if paymentMethodIdInt != model.PAYMENT_BY_GRATIS &&
		paymentMethodIdInt != model.PAYMENT_BY_COD &&
		paymentMethodIdInt != model.PAYMENT_BY_DOKU_CC &&
		paymentMethodIdInt != model.PAYMENT_BY_VERITRANS_CC &&
		paymentMethodIdInt != model.PAYMENT_BY_VT_INSTALLMENT &&
		paymentMethodIdInt != model.PAYMENT_BY_NOBU_QR &&
		paymentMethodIdInt != model.PAYMENT_BY_OVO &&
		paymentMethodIdInt != model.PAYMENT_BY_MIDTRANS &&
		paymentMethodIdInt != model.PAYMENT_BY_SHOPEEPAY && 
		paymentMethodIdInt != model.PAYMENT_BY_OVO_WALLET &&
		paymentMethodIdInt != model.PAYMENT_BY_BCA {
		paymentResult, paymentErr = Pay(tx, paymentMethodIdInt, paymentParams, cart, customer, address)
		if paymentErr != nil {
			helper.Log(log.ErrorLevel, paymentErr.Error(), ctx, "payment error")
			order.PaymentResult = false
			err = nil // important: no need to rollback the transaction if the payment has failed (check defer call in current func)

			return nil, errors.New("Payment failed")
		}
	}

	paymentResult["order_id"] = orderId
	paymentResult["customer_email"] = customer.Email
	paymentResult["customer_phone"] = customer.Phone

	//TriggerEvent("paymentCreated", paymentResult)

	order.PaymentResult = true

	if paymentMethodIdInt != model.PAYMENT_BY_VERITRANS_CC && paymentMethodIdInt != model.PAYMENT_BY_OVO &&
	paymentMethodIdInt != model.PAYMENT_BY_NOBU_QR && paymentMethodIdInt != model.PAYMENT_BY_DOKU_CC && 
	paymentMethodIdInt != model.PAYMENT_BY_MIDTRANS && paymentMethodIdInt != model.PAYMENT_BY_SHOPEEPAY && 
	paymentMethodIdInt != model.PAYMENT_BY_OVO_WALLET && paymentMethodIdInt != model.PAYMENT_BY_BCA {
		mongoCartCollection := component.CartsCollection(mongoSession, store.ID)
		err = mongoCartCollection.RemoveId(cart.Id)
		if err != nil {
			helper.Log(log.ErrorLevel, err.Error(), ctx, "remove cart from mongo")
			return nil, errors.New("Creating new Order failed")
		}
	}

	tls := false
	if params.Tls == "1" {
		tls = true
	}

	thankYouURL := helper.GetThankYouPageURL(soNumber, params.Host, tls)

	response.Data.Type = "success"
	response.Data.ID = orderId
	response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
	response.Data.Attributes.Title = "Success"
	response.Data.Attributes.Message = "Success"
	response.Data.Attributes.Url = thankYouURL
	response.Data.Attributes.SoNumber = soNumber
	response.Data.Attributes.Pricing = model.Pricing{
		Currency:     helper.GetCurrencyText(),
		TotalPrice:   strconv.FormatInt(orderTotal, 10),
		Tax:          `0`,
		ShippingCost: deliveryCostStr,
		ConvenienceFee: convenienceFeeStr,
		ServiceFee: serviceChargeStr,
	}

	return response, nil
}

func _calculateProductsTotalAndWeight(productIds map[string]int64) (totalOrder, totalWeight int64, prices map[string]int64, err error) {
	adapter, err := GetProdSrcAdapter()
	if err != nil {
		return
	}

	prices = make(map[string]int64)
	for productId, qty := range productIds {
		productIdInt, _ := strconv.Atoi(productId)

		productDocument, err := adapter.GetByID(productIdInt)
		if err != nil {
			return totalOrder, totalWeight, prices, err
		}
		var productWeight float64
		var found bool

		if productWeight, found = productDocument.Attributes[`package_weight`].(float64); !found {
			productWeight, _ = strconv.ParseFloat(productDocument.Attributes[`package_weight`].(string), 64)
		}
		totalWeight += int64(productWeight) * qty

	}

	return
}

func _checkStock(tx *gorm.DB, productVariants map[string]int64) (map[string]string, bool) {
	allHaveStock := true
	listOfStock := make(map[string]string)

	var productIds []string
	for i := range productVariants {
		productIds = append(productIds, i)
	}
	_sql := `SELECT pv.id, pvs.stock_available, IFNULL(pvs.stock_onhold, 0)
                    FROM product_variant_stocks pvs
                    INNER JOIN product_variants pv ON pv.id = pvs.product_variant_id
                    INNER JOIN products p ON p.id = pv.product_id
                    WHERE pv.id IN (?) AND pv.master_product_variant_status_id = '1'`
                    //FOR UPDATE`
                    // WHERE pv.id IN (?) AND pv.master_product_variant_status_id = '1' AND p.fg_active = '1' AND pv.fg_active = '1'

	rows, err := tx.Raw(_sql, productIds).Rows()
	if err != nil {
		allHaveStock = false
		return listOfStock, allHaveStock
	}
	defer rows.Close()

	// declare address structure
	var (
		id                          string
		stockAvailable, stockOnHold int64
	)

	productVariantsStock := make(map[string]struct {
		stockAvailable, stockOnHold int64
	})
	for rows.Next() {
		if err := rows.Scan(&id, &stockAvailable, &stockOnHold); err != nil {
			continue
		}
		productVariantsStock[id] = struct {
			stockAvailable, stockOnHold int64
		}{
			stockAvailable: stockAvailable,
			stockOnHold:    stockOnHold,
		}

	}

	type updateStockquery struct {
		variantId string
		qty       int64
	}

	var updateStockQueries []updateStockquery

	for variantId, qty := range productVariants {
		if _, ok := productVariantsStock[variantId]; !ok {
			listOfStock[variantId] = `0`
			allHaveStock = false
			continue
		}

		sellableStock := productVariantsStock[variantId].stockAvailable - productVariantsStock[variantId].stockOnHold
		listOfStock[variantId] = strconv.FormatInt(sellableStock, 10)

		if sellableStock < 1 {
			allHaveStock = false
			continue
		}

		if sellableStock < qty {
			allHaveStock = false
			continue
		}

		queryTemp := updateStockquery{
			variantId: variantId,
			qty:       qty,
		}
		updateStockQueries = append(updateStockQueries, queryTemp)
	}

	if allHaveStock {
		/*for _, v := range updateStockQueries {
			dbResult := tx.Exec(`UPDATE product_variant_stocks SET stock_onhold = stock_onhold + ? WHERE product_variant_id = ?`, v.qty, v.variantId)
			if dbResult.Error != nil {
				allHaveStock = false
				break
			}
		}*/

	}

	return listOfStock, allHaveStock
}

func pendingPaymentProcess(tx *gorm.DB, salesOrderId string, isRecalculateStock bool) {
	if isRecalculateStock {
		_recalculateStockOnHoldBySalesOrder(tx, salesOrderId)
	}
}

func pendingShipmentProcess(tx *gorm.DB, salesOrderId, salesOrderNumber string, isRecalculateStock bool) {
	if isRecalculateStock {
		_recalculateStockOnHoldBySalesOrder(tx, salesOrderId)
		_decreaseStockBySalesOrder(tx, salesOrderId)
	}
	// component.TriggerSalesOrderJob(salesOrderId, salesOrderNumber)
}

func rejectionProcess(tx *gorm.DB, salesOrderId string, isRecalculateStock bool) {
	if isRecalculateStock {
		_increaseStockBySalesOrder(tx, salesOrderId)
	}
}

func cancelationProcess(tx *gorm.DB, salesOrderId string, isRecalculateStock bool) {
	if isRecalculateStock {
		_recalculateStockOnHoldBySalesOrder(tx, salesOrderId)
	}
}

func _increaseStockBySalesOrder(tx *gorm.DB, salesOrderId string) bool {
	return _changeStockBySalesOrder(tx, salesOrderId, true)
}

func _decreaseStockBySalesOrder(tx *gorm.DB, salesOrderId string) bool {
	return _changeStockBySalesOrder(tx, salesOrderId, false)
}

/**
@param increase bool if true increase the stock if it's false then decrease the stock
*/
func _changeStockBySalesOrder(tx *gorm.DB, salesOrderId string, increase bool) bool {

	_sql := `SELECT soi.product_variant_id, soi.qty, soi.fg_flash_applicable, pvs.stock_available, IFNULL(pvs.flash_sale_stock,0) FROM sales_order_items soi
            INNER JOIN product_variant_stocks pvs ON pvs.product_variant_id = soi.product_variant_id WHERE soi.sales_order_id = ?`
	rows, err := tx.Raw(_sql, salesOrderId).Rows()
	if err != nil {
		return false
	}
	defer rows.Close()

	var productVariantId, productQty, productStockAvailable, saleStockAvailable int64
	var flashApplicable bool
	var indexUpdates []map[string]string
	type availableStockStruct struct{
		availableStock     int64
		availableSaleStock int64
	}
	productMap := make(map[int64]availableStockStruct)

	for rows.Next() {
		if err := rows.Scan(&productVariantId, &productQty, &flashApplicable, &productStockAvailable, &saleStockAvailable); err != nil {
			continue
		}

		var stockAvailable, saleStockRemaining int64
		if increase {
			stockAvailable = productStockAvailable + productQty
		} else {
			stockAvailable = productStockAvailable - productQty
			if flashApplicable {
				saleStockRemaining = saleStockAvailable - productQty
				if saleStockRemaining < 0 {
					saleStockRemaining = 0
				}
			}
		}
		productMap[productVariantId] = availableStockStruct {
			availableStock    : stockAvailable,
			availableSaleStock: saleStockRemaining,
		}
	}

	for productVariantID, v := range productMap {
		dbResult := tx.Exec(`UPDATE product_variant_stocks SET stock_available = ? , flash_sale_stock = ? WHERE product_variant_id = ?`, v.availableStock, v.availableSaleStock, productVariantID)
		if dbResult.Error != nil {
			continue
		}

		productVariantIDStr := strconv.FormatInt(productVariantID, 10)
		stockAvailableStr := strconv.FormatInt(v.availableStock, 10)

		component.TriggerUpdateProduct(productVariantIDStr)

		indexUpdate := map[string]string{
			`id`:              productVariantIDStr,
			`stock_available`: stockAvailableStr,
		}
		indexUpdates = append(indexUpdates, indexUpdate)
	}

	if len(indexUpdates) > 0 {
		NewRedisHandler(component.RedisClient("master")).updateMultipleVariants(indexUpdates)
	}

	return true
}

func _recalculateStockOnHoldBySalesOrder(tx *gorm.DB, salesOrderId string) bool {
	var paymentMethodId int
	err := tx.Raw(`SELECT payment_method_id FROM orders o JOIN sales_orders so ON so.order_id=o.id WHERE so.id = ?`, salesOrderId).Row().Scan(&paymentMethodId)
	if err != nil {
		return false
	}
	if paymentMethodId != model.PAYMENT_BY_COD {
		// should no-op if payment menthod is NOT COD
		return true
	}

	_sql := `SELECT soi.product_variant_id, SUM(soi.qty) stock_onhold
            FROM sales_orders so
            INNER JOIN sales_order_items soi ON soi.sales_order_id = so.id
            WHERE so.master_sales_order_status_id = ?
            GROUP BY soi.product_variant_id HAVING soi.product_variant_id IN
            (SELECT soi2.product_variant_id FROM sales_order_items soi2 WHERE soi2.sales_order_id = ?)`
	rows, err := tx.Raw(_sql, model.ORDER_STATUS_PENDING_PAYMENT_COMPLETION, salesOrderId).Rows()
	if err != nil {
		return false
	}
	defer rows.Close()

	var productVariantId, stockOnHold int64
	products := make(map[int64]int64)

	found := false
	for rows.Next() {
		found = true
		if err := rows.Scan(&productVariantId, &stockOnHold); err != nil {
			continue
		}
		products[productVariantId] = stockOnHold
	}

	if !found {
		_sql = `SELECT soi.product_variant_id, 0 AS stock_onhold FROM sales_order_items soi WHERE soi.sales_order_id = ?`
		rows, err := tx.Raw(_sql, salesOrderId).Rows()
		if err != nil {
			return false
		}
		defer rows.Close()

		for rows.Next() {
			if err := rows.Scan(&productVariantId, &stockOnHold); err != nil {
				continue
			}
			products[productVariantId] = stockOnHold
		}
	}

	var indexUpdates []map[string]string

	_sql = `UPDATE product_variant_stocks SET stock_onhold = ? WHERE product_variant_id = ?`
	for productVariantId, productStockOnHold := range products {
		tx.Exec(_sql, productStockOnHold, productVariantId)
		productVariantIdStr := strconv.FormatInt(productVariantId, 10)
		component.TriggerUpdateProduct(productVariantIdStr)

		productStockOnHoldStr := strconv.FormatInt(productStockOnHold, 10)
		indexUpdate := map[string]string{
			`id`:           productVariantIdStr,
			`stock_onhold`: productStockOnHoldStr,
		}
		indexUpdates = append(indexUpdates, indexUpdate)
	}

	if len(indexUpdates) > 0 {
		NewRedisHandler(component.RedisClient("master")).updateMultipleVariants(indexUpdates)
	}

	return true
}

func (this RedisHandler) updateMultipleVariants(listOfVariants []map[string]string) error {

	request := make(map[string]map[string][]map[string]string)
	request[`update`] = make(map[string][]map[string]string)
	request[`update`][`variants`] = listOfVariants

	listOfVariantsJson, err := json.Marshal(request)
	if err != nil {
		return err
	}

	_, err = this.client.RPush(`sc_es`, listOfVariantsJson).Result()
	if err != nil {
		return err
	}

	return nil
}

func (this *RedisHandler) _getBankName(card_number string) (bankName string) {
	card_number = strings.Replace(card_number, ` `, ``, -1)
	card_number = card_number[0:6]

	result, err := this.client.HGet(`banks-cc`, card_number).Result()
	if err != nil {
		return
	}
	bankName = result
	return
}

//@TO-DO:  use transaction instead of dbwrite query, use only dbhandler or tx
func (dbHandler *DBHandler) UpdatePaymentStatus(tx *gorm.DB, orderId string, paymentStatusId int, updatedBy string, sendNotification bool, shipmentStatus int) error {
	if updatedBy == "" {
		updatedBy = "system"
	}

	var rsOrder struct {
		soNumber, customerId, customerEmail    string
		paymentMethodId, masterPaymentStatusId int
	}

	err := tx.Raw(`SELECT so_number, customer_id, master_payment_status_id, payment_method_id, customer_email FROM orders WHERE id = ?`, orderId).Row().Scan(&rsOrder.soNumber, &rsOrder.customerId, &rsOrder.masterPaymentStatusId, &rsOrder.paymentMethodId, &rsOrder.customerEmail)
	if err != nil {
		return err
	}
	if rsOrder.masterPaymentStatusId == paymentStatusId {
		return errors.New(`Payment status should be different than existing`)
	}

	/* if this is changes from Cancel to Success, Check Stock First. if Stock Not Available to reduce then Throw Error */
	if rsOrder.masterPaymentStatusId == model.PAYMENT_STATUS_CANCELED && paymentStatusId == model.PAYMENT_STATUS_SUCCESS {
		var (
			product_variant_id, variant_sku, store_id string
			qty                                       int64
		)
		rows, err := tx.Raw("SELECT a.product_variant_id, a.qty, a.variant_sku, b.store_id FROM sales_order_items a LEFT JOIN sales_orders b ON a.sales_order_id = b.id WHERE b.order_id = ?", orderId).Rows()
		if err != nil {
			return err
		}
		defer rows.Close()

		for rows.Next() {
			err := rows.Scan(&product_variant_id, &qty, &variant_sku, &store_id)
			if err != nil {
				return err
			}

			if helper.IsDigitalStore(store_id) {
				continue
			}

			var stock_available int64
			err = tx.Raw(`SELECT stock_available from product_variant_stocks where product_variant_id = ?`, product_variant_id).Row().Scan(&stock_available)
			if err != nil {
				return err
			}

			var onhold int64
			err = tx.Raw(`SELECT sum(qty) onhold FROM sales_order_items JOIN sales_orders ON sales_order_items.sales_order_id = sales_orders.id
			WHERE sales_orders.master_sales_order_status_id = 3 AND sales_order_items.product_variant_id = ?
			GROUP BY sales_order_items.product_variant_id`, product_variant_id).Row().Scan(&onhold)
			if err != nil {
				return err
			}

			if qty > (stock_available - onhold) {
				errStr := fmt.Sprintf("%v SKU is Out Of Stock, Try To Reduce %v From %v Stock - %v Stock On Hold", variant_sku, qty, stock_available, onhold)
				return errors.New(errStr)
			}

		}
	}
	/* End Of Check Stock */

	dbResult := tx.Exec(`UPDATE orders SET master_payment_status_id = ?  WHERE id = ?`, paymentStatusId, orderId)
	if dbResult.Error != nil {
		return dbResult.Error
	}

	if rsOrder.paymentMethodId == model.PAYMENT_BY_NOBU_QR {
		dbResult = tx.Exec(`UPDATE payment_provider_nobuqr SET master_payment_status_id = ?  WHERE so_number = ?`, paymentStatusId, rsOrder.soNumber)
		if dbResult.Error != nil {
			return dbResult.Error
		}
	}

	if ((rsOrder.masterPaymentStatusId == model.PAYMENT_STATUS_PENDING || rsOrder.masterPaymentStatusId == model.PAYMENT_STATUS_WAITING_PAYMENT || rsOrder.masterPaymentStatusId == model.PAYMENT_STATUS_WAITING_VERIFICATION) && paymentStatusId == model.PAYMENT_STATUS_SUCCESS) ||
		shipmentStatus != 0 {
		if shipmentStatus == 0 {
			shipmentStatus = model.ORDER_STATUS_PENDING_SHIPMENT
		}

		if sendNotification &&
			((paymentStatusId == model.PAYMENT_STATUS_SUCCESS &&
			(rsOrder.masterPaymentStatusId == model.PAYMENT_STATUS_PENDING ||
			rsOrder.masterPaymentStatusId == model.PAYMENT_STATUS_WAITING_PAYMENT ||
			rsOrder.masterPaymentStatusId == model.PAYMENT_STATUS_WAITING_VERIFICATION)) ||
			(rsOrder.masterPaymentStatusId != model.PAYMENT_STATUS_CANCELED &&
			paymentStatusId == model.PAYMENT_STATUS_CANCELED)) {
			// async'ed/go-routined coz the file read and db read etc in this are taking way too long
			go dbHandler._updatePaymentStatusEmail(rsOrder.soNumber, rsOrder.paymentMethodId, paymentStatusId)
		}

		if rsOrder.paymentMethodId != model.PAYMENT_BY_COD {
			rows, err := tx.Raw(`SELECT id FROM sales_orders WHERE order_id = ?`, orderId).Rows()
			if err != nil {
				return err
			}
			defer rows.Close()
			
			var salesOrderId string
			var updateShipmentErrors []error

			for rows.Next() {
				err := rows.Scan(&salesOrderId)
				if err != nil {
					continue
				}
				err = dbHandler.UpdateShippingStatus(tx, salesOrderId, shipmentStatus, updatedBy, ``, sendNotification, true)
				if err != nil {
					updateShipmentErrors = append(updateShipmentErrors, err)
				}
			}

			if len(updateShipmentErrors) > 0 {
				buffer := bytes.Buffer{}
				for _, v := range updateShipmentErrors {
					buffer.WriteString(v.Error() + "\n")
				}
				return errors.New(buffer.String())
			}
		}
	}

	dbResult = tx.Exec(`INSERT INTO order_histories VALUES (NULL, ?, ?, ?, ?)`, orderId, paymentStatusId, updatedBy, time.Now())
	if dbResult.Error != nil {
		return dbResult.Error
	}

//	component.TriggerESOrder(orderId)

	if paymentStatusId == model.PAYMENT_STATUS_CANCELED || paymentStatusId == model.PAYMENT_STATUS_FAILURE {
		err = paymentCancelDiscount(rsOrder.soNumber)
		if err != nil && updatedBy != "hyper-scheduler" { // silently ignore discount errors for scheduler at-least
			return err
		}
	}

	if paymentStatusId == model.PAYMENT_STATUS_CANCELED {
		var paymentProviderId int
		err = tx.Raw(`SELECT payment_provider_id FROM payment_methods WHERE id=?`, rsOrder.paymentMethodId).Row().Scan(&paymentProviderId)
		if err != nil {
			return err
		}
		if paymentProviderId == model.PAYMENT_BY_VERITRANS_PROVIDER {
			CancelVt(rsOrder.soNumber)
		}
	}

	return nil
}

func (dbHandler *DBHandler) UpdateShippingStatus(tx *gorm.DB, salesOrderId string, shippingStatusId int, updatedBy string, updateNotification string, enableNotification, statusUpdateStock bool) error {
	var (
		sales_id, order_id, store_id, so_store_number, fg_sync_wh, source string
		old_shipping_status, master_payment_status_id, payment_method_id  int
		isRecalculateStock                                                bool
	)
	err := tx.Raw(`SELECT so.id, so.order_id, so.store_id, so.master_sales_order_status_id, so.so_store_number, s.fg_sync_wh, o.source, o.master_payment_status_id, o.payment_method_id
		FROM sales_orders so
		LEFT JOIN orders o ON o.id=so.order_id
		LEFT JOIN stores s ON so.store_id = s.id
		WHERE so.id=?`, salesOrderId).Row().Scan(&sales_id, &order_id, &store_id, &old_shipping_status, &so_store_number, &fg_sync_wh, &source, &master_payment_status_id, &payment_method_id)
	if err != nil {
		return nil
	}

	isRecalculateStock = true

	//Do not update nor recalculate stock for digital store
	if helper.IsDigitalStore(store_id) {
		statusUpdateStock = false
		isRecalculateStock = false
	}

	if old_shipping_status == shippingStatusId {
		if updatedBy == "hyper-scheduler" { // silently ignore discount errors for scheduler at-least
			return nil
		}
		return errors.New(`already in intended status`)
	}

	var dbResult *gorm.DB
	if shippingStatusId == model.ORDER_STATUS_DELIVERED {
		dbResult = tx.Exec(`UPDATE sales_orders SET master_sales_order_status_id = ?, delivered_time = ? WHERE id = ?`, shippingStatusId, time.Now(), sales_id)
	} else if shippingStatusId == model.ORDER_STATUS_COLLECTION {
		dbResult = tx.Exec(`UPDATE sales_orders SET master_sales_order_status_id = ?, collection_time = ? WHERE id = ?`, shippingStatusId, time.Now(), sales_id)
	} else {
		dbResult = tx.Exec(`UPDATE sales_orders SET master_sales_order_status_id = ? WHERE id = ?`, shippingStatusId, sales_id)
	}
	if dbResult.Error != nil {
		helper.Log(helper.ErrorLevelLog, salesOrderId+" UpdateShippingStatus :"+strconv.Itoa(shippingStatusId)+" Err :"+dbResult.Error.Error(), "service.UpdateShippingStatus", "UpdateShippingStatus")
		return dbResult.Error
	}

	/*
		// product: Not necessary for hyper
		if shippingStatusId == model.ORDER_STATUS_SHIPPED && fg_sync_wh == `1` {
			component.TriggerGenerateInvoice(salesOrderId)
		}
	*/

	//Calculate OVO point
	//Do not at point for digital store
	/* Commented out because loyalty-back has been replaced with POS payment
	if !helper.IsDigitalStore(store_id) && shippingStatusId == model.ORDER_STATUS_DELIVERED {

		orderID, errC := strconv.Atoi(order_id)
		if errC != nil {
			log.Println("Ovo Error: ", err.Error())
			helper.Log(helper.ErrorLevelLog, order_id+":"+err.Error(), "service.UpdateShippingStatus", "OVO")
		} else {
			customerID, orderID, soNumber, ovoData, err := GetOvoPointData(orderID)
			if err != nil {
				helper.Log(helper.ErrorLevelLog, order_id+":"+err.Error(), "service.UpdateShippingStatus", "OVO")
				log.Println("Ovo Error: ", err.Error())
			}

			helper.Log(helper.InfoLevelLog, "Adding Point for OrderID:"+order_id+" SoNumber:"+soNumber, "service.UpdateShippingStatus", "OVO")
			fmt.Println("Adding Point for OrderID:" + order_id + " SoNumber: " + soNumber)
			fmt.Printf("OvoData: %#v \n", ovoData)
			if err := CalculateOvoPoint(int64(customerID), int64(orderID), soNumber, ovoData, true); err != nil {
				helper.Log(helper.ErrorLevelLog, order_id+":"+err.Error(), "service.UpdateShippingStatus", "OVO")
				fmt.Println("Ovo Error: ", err.Error())
			}
		}
	}*/

	addSalesOrderHistory(tx, salesOrderId, shippingStatusId, updatedBy, updateNotification)
	if payment_method_id == model.PAYMENT_BY_COD {
		rows, err := tx.Raw(`SELECT master_sales_order_status_id FROM sales_orders WHERE order_id = ?`, order_id).Rows()
		if err != nil {
			defer rows.Close()
			var totalOrder, totalCanceled, totalDelivered, salesOrdersCnt int64
			for rows.Next() {
				salesOrdersCnt++
				err := rows.Scan(&old_shipping_status)
				if err != nil {
					if old_shipping_status != model.ORDER_STATUS_CANCELED_BY_SELLER {
						totalOrder++
					} else {
						totalCanceled++
					}
					if old_shipping_status == model.ORDER_STATUS_DELIVERED {
						totalDelivered++
					}
				}
			}
			paymentStatus := model.PAYMENT_STATUS_WAITING_PAYMENT
			if totalCanceled == salesOrdersCnt {
				paymentStatus = model.PAYMENT_STATUS_CANCELED
			} else if totalDelivered > 0 {
				if totalOrder == totalDelivered {
					paymentStatus = model.PAYMENT_STATUS_SUCCESS
				} else {
					paymentStatus = model.PAYMENT_STATUS_PARTIAL_PAYMENT
				}
			}

			if master_payment_status_id != paymentStatus {
				dbHandler.UpdatePaymentStatus(tx, order_id, paymentStatus, updatedBy, false, 0)
			}
		}
	}

	if enableNotification && (shippingStatusId == model.ORDER_STATUS_PENDING_SHIPMENT || shippingStatusId == model.ORDER_STATUS_SHIPPED || shippingStatusId == model.ORDER_STATUS_CANCELED_BY_SELLER || shippingStatusId == model.ORDER_STATUS_READY_TO_PICKUP || shippingStatusId == model.ORDER_STATUS_DELIVERED) {
		dbHandler.triggerEmailJobs(tx, salesOrderId, shippingStatusId, order_id, so_store_number, store_id)
	}

	if isPendingShipment(old_shipping_status, shippingStatusId) {
		pendingShipmentProcess(tx, salesOrderId, so_store_number, isRecalculateStock)
	} else if statusUpdateStock && isCanceled(old_shipping_status, shippingStatusId) {
		rejectionProcess(tx, salesOrderId, isRecalculateStock)
	} else if isNotPaid(old_shipping_status, shippingStatusId) {
		cancelationProcess(tx, salesOrderId, isRecalculateStock)
	}

	//component.TriggerESOrder(order_id)

	return nil
}

func (dbHandler *DBHandler) _updatePaymentStatusEmail(soNumber string, paymentMethodId, paymentStatusId int) error {

	paymentMethodId, orderData, err := dbHandler.GetOrderData(soNumber)
	if err != nil {
		return err
	}

	order_created, _ := helper.MysqlDateTimeToTime(orderData[`created_time`])
	data := map[string]string{
		"to":              orderData[`customer_email`],
		"provider":        "amazon",
		"[order_number]":  soNumber,
		"[customer_name]": orderData[`customer_name`],
		"[order_created]": helper.FormatTimeForEmail(order_created),
		"[order_summary]": _genereateOrderSummary(soNumber, orderData[`so_store_number`], true, false),
		"[order_total]":   _genereateOrderSummary(soNumber, orderData[`so_store_number`], true, true),
	}

	storeData, err := dbHandler.GetStoreById(orderData[`store_id`])
	if orderData[`fg_cnc`] == `1` && err == nil {
		data[`[pickup_store_name]`] = storeData.Attributes.Name
		data[`[pickup_address]`] = storeData.Attributes.Address
		data[`[pickup_city]`] = storeData.Attributes.City
		data[`[pickup_province]`] = storeData.Attributes.Province
	}

	var templateName, smsTemplateName string
	if paymentStatusId == model.PAYMENT_STATUS_SUCCESS {
		if orderData[`fg_cnc`] == `1` {
			templateName = `commerce_order_order_paid_in_full_o2o`
			smsTemplateName = `commerce_order_payment_full_o2o`
		} else {
			templateName = `commerce_order_payment_full`
			smsTemplateName = `commerce_order_payment_full`
		}
		data[`subject`] = `Pembayaran untuk No. Pesanan ` + soNumber + ` telah berhasil diverifikasi`
		if paymentMethodId == model.PAYMENT_BY_VT_INSTALLMENT {
			templateName = `commerce_order_payment_full_installment`
			data[`[cicilan_bank_name]`] = orderData[`bank_name`]
			data[`[cicilan_tenor]`] = orderData[`tenor`]
		}

		component.TriggerSendEmailFromTemplate(templateName, data)
		if paymentMethodId != model.PAYMENT_BY_COD {
			data[`provider`] = `jatis`
			data[`to`] = orderData[`billing_phone`]

			fmt.Printf("\ncheckout:_updatePaymentStatusEmail:TriggerSendSmsFromTemplate\n")
			fmt.Printf("data: %#v\n\n", data)

			if data[`to`] != `` {
				component.TriggerSendSmsFromTemplate(smsTemplateName, data)
			}
		}
	} else if paymentStatusId == model.PAYMENT_STATUS_CANCELED {
		templateName = `commerce_order_payment_cancelled`
		data[`subject`] = `Konfirmasi Pesanan ` + soNumber + ` telah dibatalkan`
		component.TriggerSendEmailFromTemplate(templateName, data)
	}

	return nil
}

func (dbHandler *DBHandler) triggerEmailJobs(tx *gorm.DB, salesOrderId string, shippingStatusId int, orderId, soStoreNumber, storeId string) error {
	var soNumber string
	err := tx.Raw(`SELECT so_number FROM orders WHERE id = ?`, orderId).Row().Scan(&soNumber)
	if err != nil {
		return err
	}

	paymentMethodId, orderData, err := dbHandler.GetOrderData(soNumber)
	if err != nil {
		return err
	}

	dataEmail := map[string]string{
		`to`:       orderData[`customer_email`],
		`provider`: `amazon`,
	}

	order_created, _ := helper.MysqlDateTimeToTime(orderData[`created_time`])
	orderCreationTimeFormatted := helper.FormatTimeForEmail(order_created)

	dataEmail[`[order_number]`] = soNumber
	dataEmail[`[store_order_number]`] = soStoreNumber
	dataEmail[`[customer_name]`] = orderData[`customer_name`]
	dataEmail[`[order_created]`] = orderCreationTimeFormatted
	dataEmail[`[store_title]`] = orderData[`store_name`]

	storeEmail := ``
	storeEmailcc := ``
	if shippingStatusId == model.ORDER_STATUS_PENDING_SHIPMENT || shippingStatusId == model.ORDER_STATUS_CANCELED_BY_SELLER || shippingStatusId == model.ORDER_STATUS_SHIPPED {
		storeEmail = orderData[`store_email`]
		storeEmailcc = orderData[`store_email_cc`]

		if shippingStatusId == model.ORDER_STATUS_PENDING_SHIPMENT || shippingStatusId == model.ORDER_STATUS_SHIPPED {
			dataEmail[`[shipment_name]`] = orderData[``]
			dataEmail[`[shipment_address]`] = orderData[`shipping_address`]
			dataEmail[`[shipment_telephone]`] = orderData[`shipping_phone`]
			dataEmail[`[shipment_province]`] = orderData[`shipping_province`]
			dataEmail[`[shipment_city]`] = orderData[`shipping_city`]
			dataEmail[`[shipment_district]`] = orderData[`shipping_district`]
		}
	}

	mongoSession, err := component.MongoSession("")
	if err != nil {
		return err
	}
	defer mongoSession.Close()
	mongoOrderCollection := component.OrdersCollection(mongoSession)

	var order model.Order
	err = mongoOrderCollection.Find(bson.M{"so_number": soNumber}).One(&order)
	if err != nil {
		return err
	}

	if shippingStatusId == model.ORDER_STATUS_PENDING_SHIPMENT {
		dataEmail[`[order_summary]`] = _genereateSellercOrderSummary(soNumber, &order.Cart)
	} else {
		if shippingStatusId == model.ORDER_STATUS_SHIPPED || shippingStatusId == model.ORDER_STATUS_DELIVERED {
			dataEmail[`[order_summary]`] = _genereateOrderSummary(soNumber, soStoreNumber, false, false)
		} else {
			dataEmail[`[order_summary]`] = _genereateOrderSummary(soNumber, soStoreNumber, true, false)
		}
		var awb sql.NullString
		tx.Raw(`SELECT awb FROM sales_order_shippings WHERE sales_order_id = ?`, salesOrderId).Row().Scan(&awb)

		dataEmail[`[shipping_tracking_id]`] = helper.FromNullString(awb)
	}

	templateName := ``
	if shippingStatusId == model.ORDER_STATUS_SHIPPED {
		dataEmail[`subject`] = `Pesanan Anda dengan No. Pesanan ` + soNumber + ` sedang dikirimkan`
		if paymentMethodId == model.PAYMENT_BY_COD {
			templateName = `commerce_order_order_shipped_by_store_cod`
		} else {
			templateName = `commerce_order_order_shipped_by_store`
		}
	} else if shippingStatusId == model.ORDER_STATUS_DELIVERED {
		templateName = `commerce_order_order_delivered`
		dataEmail[`subject`] = `Pesanan Anda dengan No. Pesanan ` + soNumber + ` telah sampai di alamat pengiriman Anda`

		var created_time string

		err := tx.Raw(`SELECT created_time FROM sales_order_histories WHERE sales_order_id = ? AND master_order_status_id = ? ORDER BY id DESC`, salesOrderId, model.ORDER_STATUS_SHIPPED).Row().Scan(&created_time)
		if err != nil {
			dataEmail[`[order_created]`] = helper.FormatTimeForEmail(time.Now())
		} else {
			time, _ := helper.MysqlDateTimeToTime(created_time)
			dataEmail[`[order_created]`] = helper.FormatTimeForEmail(time)
		}

	} else if shippingStatusId == model.ORDER_STATUS_PENDING_SHIPMENT {
		templateName = `sc_commerce_order_order_pending_shipment`
		dataEmail[`subject`] = `New Order Coming With ID : ` + soStoreNumber

		if storeEmail != `` || len(storeEmailcc) > 0 {
			dataEmail[`to`] = storeEmail
			dataEmail[`cc`] = storeEmailcc
			component.TriggerSendEmailFromTemplate(templateName, dataEmail)
			dataEmail[`reply-to`] = orderData[`customer_email`] // Set back the recipient email address to the customer
		}
	} else if shippingStatusId == model.ORDER_STATUS_CANCELED {
		templateName = `commerce_order_order_cancelled`
		dataEmail[`subject`] = `Konfirmasi Pesanan ` + soNumber + ` telah dibatalkan`
		dataEmail[`[order_created]`] = orderCreationTimeFormatted

	}

	if shippingStatusId == model.ORDER_STATUS_CANCELED_BY_SELLER {
		var notif string
		tx.Raw(`SELECT notif FROM sales_order_histories WHERE sales_order_id = ? AND master_order_status_id= ? ORDER BY id DESC`, salesOrderId, model.ORDER_STATUS_CANCELED_BY_SELLER).Row().Scan(&notif)
		dataEmail[`[cancellation_reason]`] = notif

		templateName = `commerce_order_order_cancelled2_customer`
		dataEmail[`subject`] = `Maaf, No. Pesanan ` + soNumber + ` tidak dapat dipenuhi`
		component.TriggerSendEmailFromTemplate(templateName, dataEmail)

		templateName = `commerce_order_order_cancelled2_seller`
		dataEmail[`subject`] = `Konfirmasi Pesanan ` + soNumber + ` telah dibatalkan`

		/*
			// product: No need for hyper
			dataEmail[`to`] = `sellersupport@mataharimall.com`
			component.TriggerSendEmailFromTemplate(templateName, dataEmail)
		*/
		dataEmail[`to`] = `help@mataharimall.com`
		component.TriggerSendEmailFromTemplate(templateName, dataEmail)

	} else if shippingStatusId != model.ORDER_STATUS_PENDING_SHIPMENT {
		component.TriggerSendEmailFromTemplate(templateName, dataEmail)
	}

	return nil
}

func _genereateSellercOrderSummary(soNumber string, cart *model.Cart) (result string) {
	template := _getTemplate(`sc_order_summary1`)
	for _, product := range cart.Products {
		productDetail, ok := product[`productdetail`].(map[string]interface{})
		if ok {
			// productColor, _ := productDetail[`attribute_101_value`].(string)
			// productSize, _ := productDetail[`attribute_102_value`].(string)
			storeSku, _ := productDetail[`store_sku`].(string)
			replacer := strings.NewReplacer(
				"[product_title]", product[`variant_title`].(string),
				"[product_seller_sku]", storeSku,
				// "[product_color]", productColor,
				// "[product_size]", productSize,
				"[product_qty]", product[`qty`].(string),
			)
			result += replacer.Replace(template)
		}

	}

	return result
}

func (dbHandler *DBHandler) _createOrderEmail(paymentResult map[string]string, soNumber, salesOrderId, customerPhone, customerName, customerEmail string, paymentMethod, paymentStatus int, orderId, soStoreNumber, storeId string, sendSms bool) error {

	paymentMethodId, orderData, err := dbHandler.GetOrderData(soNumber)
	if err != nil {
		return err
	}

	dataEmail := map[string]string{
		`to`:              orderData[`customer_email`],
		`provider`:        `amazon`,
		`[order_number]`:  soNumber,
		`[customer_name]`: customerName,
		`[order_created]`: helper.FormatTimeForEmail(time.Now()),
	}

	dataSms := map[string]string{
		`to`:       customerPhone,
		`provider`: `jatis`,
	}

	var templateName string
	dataEmail[`subject`] = `Pembayaran untuk No. Pesanan ` + soNumber + ` telah berhasil diverifikasi`
	if orderData[`fg_cnc`] == `1` {
		templateName = `commerce_order_order_paid_in_full_o2o`

		storeData, err := dbHandler.GetStoreById(storeId)
		if err == nil {
			dataEmail[`[pickup_store_name]`] = storeData.Attributes.Name
			dataEmail[`[pickup_address]`] = storeData.Attributes.Address
			dataEmail[`[pickup_city]`] = storeData.Attributes.City
			dataEmail[`[pickup_province]`] = storeData.Attributes.Province
		}

	} else if paymentMethodId == model.PAYMENT_BY_OVO {
		templateName = `commerce_order_payment_ovo`
	} else {
		templateName = `commerce_order_payment_full`
	}
	if paymentMethodId == model.PAYMENT_BY_COD {
		templateName = `commerce_order_order_payment_with_cod`
		dataEmail[`subject`] = `Konfirmasi No. Pesanan ` + soNumber
	} else {

		if paymentMethodId == model.PAYMENT_BY_MANDIRI_BILLPAYMENT {
			templateName = `commerce_order_order_payment_with_mandiribillpayment`
			dataEmail[`subject`] = `Konfirmasi No. Pesanan ` + soNumber
			dataEmail[`[biller_code]`] = paymentResult[`biller_code`]
			dataEmail[`[bill_key]`] = paymentResult[`bill_key`]
			dataEmail[`[trx_expired_time]`] = _getTransactionExpirationTime(paymentMethodId, time.Now())
		} else if paymentMethodId == model.PAYMENT_BY_BANKTRANSFER_PERMATA {
			templateName = `commerce_order_order_payment_with_permatava`
			dataEmail[`subject`] = `Konfirmasi No. Pesanan ` + soNumber
			dataEmail[`[permata_va_number]`] = paymentResult[`permata_va_number`]
			dataEmail[`[trx_expired_time]`] = _getTransactionExpirationTime(paymentMethodId, time.Now())
		} else if paymentMethodId == model.PAYMENT_BY_BANKTRANSFER_BCA {
			templateName = `commerce_order_order_payment_with_bca`
			dataEmail[`subject`] = `Konfirmasi No. Pesanan ` + soNumber
			dataEmail[`[bca_va_number]`] = paymentResult[`bca_va_number`]
			dataEmail[`[trx_expired_time]`] = _getTransactionExpirationTime(paymentMethodId, time.Now())
		} else if paymentMethodId == model.PAYMENT_BY_VERITRANS_CC && paymentStatus == model.PAYMENT_STATUS_PENDING {
			// FIXME G10 is DOKU_CC check needed here ????
			templateName = `commerce_order_payment_challenge_vt`
			dataEmail[`subject`] = `Pembayaran untuk No. Pesanan ` + soNumber + ` sedang diverifikasi`
		}

		if orderData[`fg_cnc`] == `1` {
			if sendSms && paymentStatus == model.PAYMENT_STATUS_SUCCESS {
				helper.CopyStringMap(dataEmail, &dataSms, `to`, `provider`)
				component.TriggerSendSmsFromTemplate(`commerce_order_payment_full_o2o`, dataSms)
			}
		}

		if sendSms && paymentMethodId == model.PAYMENT_BY_OVO && paymentStatus == model.PAYMENT_STATUS_SUCCESS {
			helper.CopyStringMap(dataEmail, &dataSms, `to`, `provider`)
			component.TriggerSendSmsFromTemplate(`commerce_order_payment_full_ovo`, dataSms)
		}
	}

	dataEmail[`[order_summary]`] = _genereateOrderSummary(soNumber, soStoreNumber, true, false)

	component.TriggerSendEmailFromTemplate(templateName, dataEmail)

	if sendSms && dataSms[`to`] != `` {
		switch paymentMethodId {
		case model.PAYMENT_BY_MANDIRI_BILLPAYMENT:
			dataSms[`[order_total]`] = _genereateOrderSummary(soNumber, soStoreNumber, true, true)
			helper.CopyStringMap(dataEmail, &dataSms, `to`, `provider`)
			component.TriggerSendSmsFromTemplate(`commerce_order_order_waiting_payment_mandiri`, dataSms)
		case model.PAYMENT_BY_BANKTRANSFER_PERMATA:
			dataSms[`[order_total]`] = _genereateOrderSummary(soNumber, soStoreNumber, true, true)
			helper.CopyStringMap(dataEmail, &dataSms, `to`, `provider`)
			component.TriggerSendSmsFromTemplate(`commerce_order_order_waiting_payment_permata`, dataSms)
		case model.PAYMENT_BY_BANKTRANSFER_BCA:
			dataSms[`[order_total]`] = _genereateOrderSummary(soNumber, soStoreNumber, true, true)
			helper.CopyStringMap(dataEmail, &dataSms, `to`, `provider`)
			component.TriggerSendSmsFromTemplate(`commerce_order_order_waiting_payment_bca`, dataSms)
		case model.PAYMENT_BY_GRATIS:
			dataSms[`[order_total]`] = _genereateOrderSummary(soNumber, soStoreNumber, true, true)
			helper.CopyStringMap(dataEmail, &dataSms, `to`, `provider`)
			component.TriggerSendSmsFromTemplate(`commerce_order_order_waiting_payment_gratis`, dataSms)
		}
	}

	return nil
}

func _genereateOrderSummary(soNumber, soStoreNumber string, showOrderTotal, onlyReturnTotal bool) (summary string) {
	var subTemplate1, subTemplate2 string
	var isDigitalOrder bool
	if !onlyReturnTotal {
		subTemplate1 = _getTemplate(`order_summary1`)
		subTemplate2 = _getTemplate(`order_summary2`)
	}

	mongoSession, err := component.MongoSession("")
	if err != nil {
		return
	}
	defer mongoSession.Close()
	mongoOrderCollection := component.OrdersCollection(mongoSession)

	var order model.Order
	err = mongoOrderCollection.Find(bson.M{"so_number": soNumber}).One(&order)
	if err != nil {
		return
	}

	if helper.IsDigitalStore(cast.ToString(order.StoreId)) {
		isDigitalOrder = true
	}

	var orderSubtotal, totalDiscount int64
	firstIteration := true

	if showOrderTotal {
		totalDiscount = int64(GetCartDiscount(&order.Cart))
	}

	for _, product := range order.Products {

		if firstIteration {
			url := ``
			productDetail, ok := product[`productdetail`].(map[string]interface{})
			if ok {
				url, _ = productDetail[`store_name`].(string)
			}
			replacer := strings.NewReplacer(
				"[store_url]", url,
				"[store_order_number]", soStoreNumber,
			)
			summary += replacer.Replace(subTemplate1)

			firstIteration = false
		}

		var productTotalFormatted string
		priceFloat, ok := product[`price`].(float64)
		if !ok {
			priceStr, ok := product[`price`].(string)
			if ok {
				priceFloat, _ = strconv.ParseFloat(priceStr, 64)
			}
		}
		productPrice := int64(priceFloat)
		productPriceFormatted := helper.PriceFormat(productPrice)
		qtyStr, _ := product[`qty`].(string)
		qtyInt64, _ := strconv.ParseInt(qtyStr, 10, 64)
		if showOrderTotal {
			productTotal := productPrice * qtyInt64
			orderSubtotal += productTotal
			productTotalFormatted = helper.PriceFormat(productTotal)

		}

		productImage := ``
		productDetail, ok := product[`productdetail`].(map[string]interface{})
		if ok {
			productImages, ok := productDetail[`images`].([]interface{})
			if ok && len(productImages) > 0 {
				productImage, _ = productImages[0].(string)
			}
		}

		if !onlyReturnTotal {
			replacer := strings.NewReplacer(
				"[product_image]", productImage,
				"[product_title]", product[`variant_title`].(string),
				"[product_sku]", product[`variant_sku`].(string),
				"[product_qty]", qtyStr,
				"[product_price]", productPriceFormatted,
				"[product_total_price]", productTotalFormatted,
			)

			summary += replacer.Replace(subTemplate2)
		}
	}

	if showOrderTotal {
		subTemplate3 := _getTemplate(`order_summary3`)
        strID := strconv.Itoa(order.StoreId)
		var deliveryCost int64
		//ADD EXCEPTION FOR DIGITAL ORDER
		if !order.PickUp && !isDigitalOrder {
			newDBHandler := NewDBHandler()
			thisStore, err := newDBHandler.GetStoreById(strID)
			if err != nil {
				return
			}
			deliveryCost, _ = helper.CalculateDeliveryCost(orderSubtotal, thisStore.Attributes.StoreType, 0) // FIXME G10 distance should be loaded from the DB somehow
			handlingFee, _ := GetHandlingFeeFromCart(&order.Cart)
			deliveryCost = deliveryCost + int64(handlingFee)
		}
		convenienceFee := helper.CalculateConvenienceFee(int64(orderSubtotal), strID)
		serviceFee := helper.GetServiceFeeConfig()
		orderTotal := orderSubtotal + deliveryCost + convenienceFee + int64(serviceFee) - totalDiscount
		if onlyReturnTotal {
			return helper.PriceFormat(orderTotal)
		}
		replacer := strings.NewReplacer(
			"[order_subtotal]", helper.PriceFormat(orderSubtotal),
			"[shipping]", strconv.FormatInt(deliveryCost, 10),
			"[convenience]", helper.PriceFormat(convenienceFee),
			"[servicefee]", helper.PriceFormat(int64(serviceFee)),
			"[discount]", helper.PriceFormat(totalDiscount),
			"[order_total]", helper.PriceFormat(orderTotal),
		)
		summary += replacer.Replace(subTemplate3)

	}

	return
}

func _getTemplate(templateName string) string {
	templateDirectory := config.GetString(`directory.email_notification_templates`)
	content, err := ioutil.ReadFile(templateDirectory + `hyper_` + templateName + `.html`)
	if err != nil {
		return ``
	}

	return string(content)
}

func _getTransactionExpirationTime(paymentMethod int, t time.Time) string {
	return t.Add(time.Hour * 1).Format(`02-01-2006 15:04`)
}

func addSalesOrderHistory(tx *gorm.DB, salesOrderId string, shippingStatusId int, updatedBy, updateNotification string) {
	tx.Exec(`INSERT INTO sales_order_histories
            (sales_order_id, master_order_status_id, notif, updated_by, created_time)
            VALUES (?, ?, ?, ?, ?)`, salesOrderId, shippingStatusId, updateNotification, updatedBy, time.Now())
}

func isPendingShipment(oldStatus, newStatus int) bool {

	return (oldStatus == model.ORDER_STATUS_CHECKOUT_COMPLETE || oldStatus == model.ORDER_STATUS_PENDING_PAYMENT_COMPLETION) && newStatus == model.ORDER_STATUS_PENDING_SHIPMENT
}

func isCanceled(oldStatus, newStatus int) bool {

	return (oldStatus == model.ORDER_STATUS_PENDING_SHIPMENT || oldStatus == model.ORDER_STATUS_SHIPPED || oldStatus == model.ORDER_STATUS_READY_TO_PICKUP) &&
		(newStatus == model.ORDER_STATUS_CANCELED_BY_SELLER || newStatus == model.ORDER_STATUS_CANCELED)
}

func isNotPaid(oldStatus, newStatus int) bool {
	return (oldStatus == model.ORDER_STATUS_CHECKOUT_COMPLETE || oldStatus == model.ORDER_STATUS_PENDING_PAYMENT_COMPLETION) &&
		(newStatus == model.ORDER_STATUS_CANCELED_BY_SELLER || newStatus == model.ORDER_STATUS_CANCELED)
}

func _getDeliverySlot(tx *gorm.DB, deliveryId string, fgCNC int) (*time.Time, *time.Time, error) {
	var (
		day_of_Week          int
		start_time, end_time string
		startTime, endTime   time.Time
	)
	var query string
	if fgCNC == 0 {
		query = `SELECT hdts.dayofweek, hdt.start_time, hdt.end_time FROM hyper_delivery_time_slots AS hdts INNER JOIN hyper_delivery_times AS hdt on hdts.hyper_delivery_time_id = hdt.id WHERE hdts.id = ?`
	} else {
		query = `SELECT hdts.dayofweek, hdt.start_time, hdt.end_time FROM hyper_collect_time_slots AS hdts INNER JOIN hyper_collect_times AS hdt on hdts.hyper_collect_time_id = hdt.id WHERE hdts.id = ?`
	}
	err := tx.Raw(query, deliveryId).Row().Scan(&day_of_Week, &start_time, &end_time)
	if err != nil {
		return nil, nil, err
	}

	startTime, _ = time.Parse("15:04:05", start_time)
	endTime, _ = time.Parse("15:04:05", end_time)
	//fmt.Printf("%v -> %v\n", start_time, end_time)
	//fmt.Printf("%v -> %v\n", startTime, endTime)

	now := time.Now()
	weekDay := now.Weekday()
	if weekDay == 0 {
		weekDay = 7
	}
	weekDayInt := int(weekDay)

	var difference int
	if day_of_Week >= weekDayInt {
		difference = day_of_Week - weekDayInt
	} else {
		difference = 7 - weekDayInt + day_of_Week
	}

	deliveryDate := now.AddDate(0, 0, difference)

	location, err := time.LoadLocation(`Asia/Jakarta`)
	if err != nil {
		return nil, nil, err
	}

	deliveryStartDateTime := time.Date(deliveryDate.Year(), deliveryDate.Month(), deliveryDate.Day(), startTime.Hour(), startTime.Minute(), startTime.Second(), 0, location)
	deliveryEndDateTime := time.Date(deliveryDate.Year(), deliveryDate.Month(), deliveryDate.Day(), endTime.Hour(), endTime.Minute(), endTime.Second(), 0, location)

	//fmt.Printf("%v -> %v\n", deliveryStartDateTime, deliveryEndDateTime)

	return &deliveryStartDateTime, &deliveryEndDateTime, nil

}

func (dbHandler *DBHandler) SendPaymentReminder(tx *gorm.DB, soNumber, notificationType, event string) error {
	paymentMethodID, orderData, err := dbHandler.GetOrderData(soNumber)
	if err != nil {
		return err
	}

	addOrderEventState(tx, orderData[`id`], event)

	orderCreated := ``
	orderCreatedTime, err := helper.MysqlDateTimeToTime(orderData[`created_time`])
	if err == nil {
		orderCreated = helper.FormatTimeForEmail(orderCreatedTime)
	}

	data := map[string]string{
		`to`:                 orderData[`customer_email`],
		`[order_number]`:     soNumber,
		`[customer_name]`:    orderData[`customer_name`],
		`[order_summary]`:    _genereateOrderSummary(soNumber, orderData[`so_store_number`], true, false),
		`[order_created]`:    orderCreated,
		`subject`:            `Silahkan Lakukan Pembayaran Untuk Pesanan ` + soNumber,
		`[order_total]`:      orderData[`total`],
		`[trx_expired_time]`: orderData[`expiration_date`],
	}

	templateSuffix := ``
	switch paymentMethodID {
	case model.PAYMENT_BY_MANDIRI_BILLPAYMENT:
		templateSuffix = `mandiri`
		data[`[biller_code]`] = orderData[`mandiri_biller_code`]
		data[`[bill_key]`] = orderData[`va_number`]
	case model.PAYMENT_BY_BANKTRANSFER_PERMATA:
		templateSuffix = `permata`
		data[`[permata_va_number]`] = orderData[`va_number`]
	case model.PAYMENT_BY_BANKTRANSFER_BCA:
		templateSuffix = `bca`
		data[`[bca_va_number]`] = orderData[`va_number`]
	}

	if notificationType == `email` {
		component.TriggerSendEmailFromTemplate(`commerce_order_schedule_bt_payment_reminder_email_`+templateSuffix, data)
	} else if notificationType == `sms` {
		data[`to`] = orderData[`billing_phone`]
		component.TriggerSendSmsFromTemplate(`commerce_order_schedule_bt_payment_reminder_`+templateSuffix, data)
	}

	return nil
}

func addOrderEventState(tx *gorm.DB, id, event string) {
	tx.Exec(`INSERT INTO order_state_notifications (order_ref, event, created_at) VALUES (?,?,?)`, id, event, time.Now())
}

func GetBanks(ShowAll bool, total float64) []model.BankInstallment {
	redisHandler := NewRedisHandler(component.RedisClient("master"))
	StringJson, _ := redisHandler.GetBanks()

	StringJson = strings.Replace(StringJson, "\\r", "", -1)
	StringJson = strings.Replace(StringJson, "\\n", "", -1)
	StringJson = strings.Replace(StringJson, "\\", "", -1)
	StringJson = strings.Replace(StringJson, "\"{", "{", -1)
	StringJson = strings.Replace(StringJson, "}\"", "}", -1)
	// ToJson := helper.Stringify(StringJson)
	content := model.BlockContent{}

	err1 := json.Unmarshal([]byte(StringJson), &content)
	if err1 != nil {
		fmt.Println("error:", err1)
	}

	banks := NewBankInstallment()
	var exist bool = true
	mapBni := model.BniInstallmentRules
	for k, v := range content.Block {
		if (k == "BNI" && mapBni["minimal"] <= int(total)) || k != "BNI" {

			if !ShowAll {
				exist, _ = helper.InArray(k, model.InstallmentVeritrans)
			}

			if exist {
				bank := model.BankInstallment{
					Bank:     k,
					Provider: PROVIDER_VT,
					Tenor:    v,
				}
				banks = append(banks, bank)
			}
		}
	}

	return banks
}

func NewBankInstallment() (banks []model.BankInstallment) {
	banks = append(banks, model.BankInstallment{
		Bank:     "Mandiri",
		Provider: PROVIDER_VT,
		Tenor: map[string]string{
			"3":  "Mandiri3",
			"6":  "Mandiri6",
			"12": "Mandiri12",
		},
	})
	return
}

func GetBankInstallment(ShowAll bool, total float64) (resp []model.ListPaymentIncluded) {

	ListBanks := GetBanks(ShowAll, total)
	InsIncs := []model.ListPaymentIncluded{}
	for k, v := range ListBanks {
		provider := PROVIDER_VT
		exist, _ := helper.InArray(v.Bank, model.InstallmentVeritrans)
		if !exist {
			provider = PROVIDER_SPRINT
		}
		res := model.ListPaymentIncluded{}
		res.ID = strconv.Itoa(k)
		res.Type = "bank"
		res.Attributes.Name = v.Bank
		res.Attributes.Provider = provider

		Inst := []model.ItemData{}

		for k2, v2 := range v.Tenor {

			if (v.Bank == "BNI" && validTenorBni(int(total), k2)) || v.Bank != "BNI" {
				Ins := model.ItemData{}
				Ins.ID = v2
				Ins.Type = "installment"
				Inst = append(Inst, Ins)
				InsInc := model.ListPaymentIncluded{}
				f, _ := strconv.ParseFloat(k2, 64)
				amount := math.Ceil(float64(total) / f)
				InsInc.ID = v2
				InsInc.Type = "installment"
				InsInc.Attributes.Term = k2
				InsInc.Attributes.Amount = helper.Dot(int64(amount))
				InsInc.Attributes.Description = k2 + " Bulan Rp " + helper.Dot(int64(amount)) + " /bulan"
				InsInc.Attributes.SiteID = v2

				InsIncs = append(InsIncs, InsInc)
			}

		}
		res.Relationships.Installment.Data = Inst

		resp = append(resp, res)
	}
	resp = append(resp, InsIncs...)
	return resp
}

func validTenorBni(total int, tenor string) bool {
	mapBni := model.BniInstallmentRules

	if mapBni[tenor] <= total {
		return true
	}
	return false
}

func (db *DBHandler) GetNextDaySlots(storeId, dsId string) ([]map[string]string, error) {
	// TODO Revamp: Add logic for calculating total slot filled. Count total orders in that slot
	query := `SELECT hds.id, hds.slot_start, hds.slot_end, hds.order_capacity, hds.price
	FROM hyper_daily_slots hds WHERE hds.hyper_delivery_service_id = ? AND hds.fg_active = 1`
	var (
		slotId, startTime, endTime, orderCapacity 	string
		price float64
	)
	var slots []map[string]string
	rows, err := db.DB(false).Raw(query, dsId).Rows()
	if err != nil {
		return slots, err
	}
	defer rows.Close()
	for rows.Next() {
		tempMap := make(map[string]string)
		if err := rows.Scan(&slotId, &startTime, &endTime, &orderCapacity, &price); err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "ctx", "scan")
			continue
		}
		tempMap[`slot_id`] = slotId
		tempMap[`start_time`] = startTime
		tempMap[`end_time`] = endTime
		tempMap[`order_capacity`] = orderCapacity
		tempMap[`order_filled`] = "100"
		tempMap[`price`] = strconv.FormatFloat(price, 'f', 0, 64)
		slots = append(slots, tempMap)
	}
	return slots, nil
}

func (db *DBHandler) GetPackaging() ([]model.Packages, error){
	query := `SELECT id, title, image, fg_active, price from packaging where fg_active = 1`
	var (
		id, title, price, fgActive 	string
		image 						sql.NullString
	)
	packages := []model.Packages{}
	rows, err := db.DB(false).Raw(query).Rows()
	if err != nil {
		return packages, err
	}
	defer rows.Close()
	pk := model.Packages{}
	for rows.Next() {
		if err = rows.Scan(&id, &title, &image, &fgActive, &price); err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "ctx", "scan packaging row")
			continue
		} 
		pk.Type = `package`
		pk.Id = id
		pk.Attributes.FgActive = fgActive
		pk.Attributes.Image = helper.FromNullString(image)
		pk.Attributes.Price = price
		pk.Attributes.Title = title
		packages = append(packages, pk)
	}
	return packages, nil
}

func (db *DBHandler) GetDeliveryServices() ([]model.DeliveryService, error){
	query := `SELECT id, title, service_type, tag, display_message, image, slot_size_hourly, fg_active, is_default, has_slots, price from hyper_delivery_services where fg_active = 1`
	var (
		id, title, serviceType, tag, slotSizeHourly, isDefault, hasSlots, price, fgActive 	string
		image, displayMessage 						sql.NullString
	)
	dServices := []model.DeliveryService{}
	rows, err := db.DB(false).Raw(query).Rows()
	if err != nil {
		return dServices, err
	}
	defer rows.Close()
	ds := model.DeliveryService{}
	for rows.Next() {
		if err = rows.Scan(&id, &title, &serviceType, &tag, &displayMessage, &image, &slotSizeHourly, &fgActive, &isDefault, &hasSlots, &price); err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "ctx", "scan hyper_delivery_services row")
			continue
		} 
		ds.Type = `delivery_service`
		ds.Id = id
		ds.Attributes.FgActive = fgActive
		ds.Attributes.Image = helper.FromNullString(image)
		ds.Attributes.DisplayMsg = helper.FromNullString(displayMessage)
		ds.Attributes.Price = price
		ds.Attributes.ServiceType = serviceType
		ds.Attributes.SlotSize = slotSizeHourly
		ds.Attributes.IsDefault = isDefault
		ds.Attributes.Tag = tag
		ds.Attributes.HasSlot = hasSlots
		ds.Attributes.Title = title
		dServices = append(dServices, ds)
	}
	return dServices, nil
}

func (db *DBHandler) GetPaymentMethodById(id interface{}) (model.PaymentMethod, error) {
	ctx := "GetPaymentMethodById"
	pID := ``
	switch v := id.(type) {
	case string:
		pID = v
	case int, int8, int16, int32, int64:
		pID = fmt.Sprintf("%v", v)
	}
	pm := model.PaymentMethod{Type: "payment_method", ID: pID}
	_sql := "SELECT payment_method, image, fg_status, min_amount, max_amount from payment_methods WHERE id = ?"
	var (
		method, fgStatus, maxAmount, minAmount 		string
		image  										sql.NullString
	)
	err := db.DB(false).Raw(_sql, pID).Row().Scan(&method, &image, &fgStatus, &maxAmount, &minAmount)
	if err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "GetPaymentMethodById")
		return pm, err
	}
	pm.Attributes.ID = pID
	pm.Attributes.Image = helper.FromNullString(image)
	pm.Attributes.PaymentMethod = method
	pm.Attributes.FgStatus = fgStatus
	pm.Attributes.MaxAmount = maxAmount
	pm.Attributes.MinAmount = minAmount
	return pm, nil
}

func (db *DBHandler) GetDeliveryServiceById(idX interface{}) (model.DeliveryService, error){
	dID := ``
	switch v := idX.(type) {
	case string:
		dID = v
	case int, int8, int16, int32, int64:
		dID = fmt.Sprintf("%v", v)
	}
	query := `SELECT id, title, service_type, tag, display_message, image, slot_size_hourly, fg_active, is_default, has_slots, price from hyper_delivery_services where id = ?`
	var (
		id, title, serviceType, tag, slotSizeHourly, isDefault, hasSlots, price, fgActive 	string
		image, displayMessage 						sql.NullString
	)
	ds := model.DeliveryService{}
	err := db.DB(false).Raw(query, dID).Row().Scan(&id, &title, &serviceType, &tag, &displayMessage, &image, &slotSizeHourly, &fgActive, &isDefault, &hasSlots, &price)
	if err != nil {
		return ds, err
	}
	ds.Type = `delivery_service`
	ds.Id = id
	ds.Attributes.FgActive = fgActive
	ds.Attributes.Image = helper.FromNullString(image)
	ds.Attributes.DisplayMsg = helper.FromNullString(displayMessage)
	ds.Attributes.Price = price
	ds.Attributes.ServiceType = serviceType
	ds.Attributes.SlotSize = slotSizeHourly
	ds.Attributes.IsDefault = isDefault
	ds.Attributes.Tag = tag
	ds.Attributes.HasSlot = hasSlots
	ds.Attributes.Title = title
	return ds, nil
}

func (db *DBHandler) GetDailySlotById(sId interface{}) (model.DailySlot, error){
	dID := ``
	switch v := sId.(type) {
	case string:
		dID = v
	case int, int8, int16, int32, int64:
		dID = fmt.Sprintf("%v", v)
	}
	query := `SELECT id, slot_start, slot_end, hyper_delivery_service_id, fg_active, order_capacity, price from hyper_daily_slots where id = ?`
	var (
		id, slotStart, slotEnd, hdsi, orderCapacity, price, fgActive 	string
	)
	ds := model.DailySlot{}
	err := db.DB(false).Raw(query, dID).Row().Scan(&id, &slotStart, &slotEnd, &hdsi, &fgActive, &orderCapacity, &price)
	if err != nil {
		return ds, err
	}
	ds.Type = `daily_slot`
	ds.ID = id
	ds.Attributes.FgActive = fgActive
	ds.Attributes.Price = price
	ds.Attributes.SlotEnd = slotEnd
	ds.Attributes.SlotStart = slotStart
	ds.Attributes.DeliveyServiceId = hdsi
	ds.Attributes.OrderCapacity = orderCapacity
	return ds, nil
}

func (db *DBHandler) GetDeliveryFeeV2(delSerId, dailySlotId string) (float64, error){
	if dailySlotId == `` && delSerId == `` {
		return 0.0, errors.New(`delivery service or slot not found`)
	}
	deliveryService, err := db.GetDeliveryServiceById(delSerId)
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), `GetDeliveryFeeV2`, "delivery service")
		return 0.0, errors.New(`delivery service not found`)
	}

	if deliveryService.Attributes.HasSlot == `1` && dailySlotId == ``{
		return 0.0, errors.New(`daily slot is missing`)
	}
	var deliveryFee float64
	if dailySlotId != ``{
		dailySlot, err := db.GetDailySlotById(dailySlotId)
		if err != nil {
			return 0.0, err
		}
		deliveryFee, _ = strconv.ParseFloat(dailySlot.Attributes.Price, 64)
	}else{
		var price string
		query := `SELECT hd.price from hyper_daily_slots hd 
		JOIN hyper_delivery_services hds on hds.id = hd.hyper_delivery_service_id where hds.id = ? and hds.has_slots = 0`
		err = db.DB(true).Raw(query, delSerId).Row().Scan(&price)
		if err == nil {
			deliveryFee, _ = strconv.ParseFloat(price, 64)
		}else{
			helper.Log(log.ErrorLevel, err.Error(), `GetDeliveryFeeV2`, "delivery price")
			deliveryFee, _ = strconv.ParseFloat(deliveryService.Attributes.Price, 64)
		}
	}
	return deliveryFee, nil
}

func (db *DBHandler) GetPackageById(idP interface{}) (model.Packages, error){
	dID := ``
	switch v := idP.(type) {
	case string:
		dID = v
	case int, int8, int16, int32, int64:
		dID = fmt.Sprintf("%v", v)
	}
	query := `SELECT id, title, image, fg_active, price from packaging where id = ?`
	var (
		id, title, fgActive, price 	string
		image 						sql.NullString
	)
	pk := model.Packages{}
	err := db.DB(false).Raw(query, dID).Row().Scan(&id, &title, &image, &fgActive, &price)
	if err != nil {
		return pk, err
	}
	pk.Type = `package`
	pk.Id = id
	pk.Attributes.FgActive = fgActive
	pk.Attributes.Image = helper.FromNullString(image)
	pk.Attributes.Price = price
	pk.Attributes.Title = title
	return pk, nil
}

func _getDeliverySlotV2(tx *gorm.DB, deliveryServiceId, dailySlotId, deliveryDateStr string) (*time.Time, *time.Time, error) {
	var (
		start_time, end_time, query string
		startTime, endTime   time.Time
		err error
	)
	if dailySlotId != `` {
		query = `SELECT slot_start, slot_end from hyper_daily_slots where id = ?`  
		err = tx.Raw(query, dailySlotId).Row().Scan(&start_time, &end_time)
	}else{
		query = `SELECT slot_start, slot_end from hyper_daily_slots hd 
		JOIN hyper_delivery_services hds on hds.id = hd.hyper_delivery_service_id where hds.id = ? and hds.has_slots = 0`  
		err = tx.Raw(query, deliveryServiceId).Row().Scan(&start_time, &end_time)
	}
	if err != nil {
		return nil, nil, err
	}
	startTime, _ = time.Parse("15:04:05", start_time)
	endTime, _ = time.Parse("15:04:05", end_time)
	var location *time.Location
	now := time.Now()
	deliveryDate := now
	if deliveryDateStr == `` {
		// if user is placing order after day's slot end time
		if deliveryDate.Hour() >= endTime.Hour() {
			deliveryDate = now.AddDate(0, 0, 1)
		}
	}else{
		deliveryDate, err = time.Parse("2006-01-02", deliveryDateStr)
		if err != nil {
			return nil, nil, errors.New(`invalid delivery date format`)
		}
	}
	
	location, err = time.LoadLocation(`Asia/Jakarta`)
	if err != nil {
		return nil, nil, err
	}

	deliveryStartDateTime := time.Date(deliveryDate.Year(), deliveryDate.Month(), deliveryDate.Day(), startTime.Hour(), startTime.Minute(), startTime.Second(), 0, location)
	deliveryEndDateTime := time.Date(deliveryDate.Year(), deliveryDate.Month(), deliveryDate.Day(), endTime.Hour(), endTime.Minute(), endTime.Second(), 0, location)
	
	return &deliveryStartDateTime, &deliveryEndDateTime, nil

}
