package service

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gopkg.in/mgo.v2/bson"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cast"
)

func (dbHandler *DBHandler) GetOrderHistory(uid, offset, limit int, glossary_id string, params map[string]string) (*model.OrderHistoryResponse, int, error) {
	ctx := "GetOrderHistory"

	included_orders := []model.OrderHistoryIncluded{}
	data_relationships := []model.ItemData{}

	// set response
	res := &model.OrderHistoryResponse{}
	res.Data.Type = "order_list"
	res.Data.ID = strconv.Itoa(uid)
	res.Data.Attributes.Title = "Order List"
	res.Data.Relationships.Orders.Data = data_relationships
	res.Inculded = included_orders

	total := 0
	// count the total data
	_sqlTotal := `SELECT
				COUNT(o.so_number) AS total
			FROM sales_orders so
			JOIN orders o ON so.order_id = o.id
			JOIN stores s ON s.id = so.store_id
			JOIN master_sales_order_status sos ON sos.id = so.master_sales_order_status_id
			WHERE
				s.master_store_type_id IN (?, ?) AND
				o.so_number LIKE 'H%' AND
				(o.master_payment_status_id > 2 OR TIMESTAMPDIFF(HOUR, so.so_date, NOW()) <= 48) AND
				o.customer_id = ?`

	if err := dbHandler.DB(false).Raw(_sqlTotal, model.MASTER_STORE_TYPE_HYPER, model.MASTER_STORE_TYPE_API, uid).Row().Scan(&total); err != nil {
		err := errors.New("Failed to get total data.")
		helper.Log(log.ErrorLevel, err.Error(), ctx, "getTotal")

		return nil, total, err
	}

	// response when no orders
	if total == 0 {
		return res, total, nil
	}

	_sql := `SELECT
				soh.notif,
				o.so_number,
				s.name AS store_name,
				s.hyper_store_type as store_type,
				so.so_date,
				so.master_sales_order_status_id AS status_id,
				sos.sales_order_status AS so_status,
				o.created_time AS order_date,
				o.payment_method_id,
				IFNULL(hso.hyper_delivery_time_slot_id, 0),
				hdts.dayofweek,
				hdt.start_time,
				hdt.end_time,
				hcts.dayofweek,
				hct.start_time,
				hct.end_time,
				IFNULL(hso.fg_cnc, 0),
				hdsl.slot_start,
				hdsl.slot_end,
				hds.id,
				hso.hyper_delivery_slot_start,
				hso.hyper_delivery_slot_end
			FROM sales_orders so
			JOIN orders o ON so.order_id = o.id
			JOIN stores s ON s.id = so.store_id
			JOIN master_sales_order_status sos ON sos.id = so.master_sales_order_status_id
			LEFT JOIN hyper_sales_orders hso ON hso.sales_order_id = so.id
			-- JOIN table for getting hyper delivery time old orders
			LEFT JOIN hyper_delivery_time_slots hdts ON hdts.id = hso.hyper_delivery_time_slot_id
			LEFT JOIN hyper_delivery_times hdt ON hdt.id = hdts.hyper_delivery_time_id
			-- JOIN table for getting collect times old orders
			LEFT JOIN hyper_collect_time_slots hcts ON hcts.id = hso.hyper_delivery_time_slot_id
			LEFT JOIN hyper_collect_times hct ON hcts.hyper_collect_time_id = hct.id
			-- JOIN table for getting slots revamp flow
			LEFT JOIN hyper_delivery_services as hds on hds.id = hso.hyper_delivery_service_id
			LEFT JOIN hyper_daily_slots as hdsl on hdsl.id = hso.hyper_daily_slot_id
			LEFT JOIN sales_order_histories soh ON soh.sales_order_id = so.id AND soh.master_order_status_id = ?
			WHERE
				s.master_store_type_id IN (?, ?) AND
				o.so_number LIKE 'H%' AND
				(o.master_payment_status_id > 2 OR TIMESTAMPDIFF(HOUR, so.so_date, NOW()) <= 48) AND
				o.customer_id = ?
			ORDER BY o.id DESC
			LIMIT ?, ?`

	rows, err := dbHandler.DB(false).Raw(_sql, model.SOH_MASTER_ORDER_STATUS_SHIPPED, model.MASTER_STORE_TYPE_HYPER, model.MASTER_STORE_TYPE_API, uid, offset, limit).Rows()
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), ctx, "fetch")
		return nil, total, err
	}
	defer rows.Close()

	var (
		so_number, store_name, store_type, so_status, order_date, so_date string
		notif, hdsId                                                             sql.NullString
		start_time, end_time                                              sql.NullString
		start_time_ds, end_time_ds, delivery_time_start                   sql.NullString
		cnc_start_time, cnc_end_time, delivery_time_end                   sql.NullString
		hd_time_slot_id, status_id                                        int64
		payment_method_id                                                 int64
		fgCNC                                                             int64
		dayofweek, cnc_dayofweek                                          sql.NullInt64
	)

	host := params["host"]
	isTLS := false
	if params["tls"] == "1" {
		isTLS = true
	}

	for rows.Next() {
		if err := rows.Scan(&notif, &so_number, &store_name, &store_type, &so_date,
			&status_id, &so_status, &order_date,
			&payment_method_id,
			&hd_time_slot_id, &dayofweek,
			&start_time, &end_time,
			&cnc_dayofweek, &cnc_start_time, &cnc_end_time, &fgCNC,
			&start_time_ds, &end_time_ds, &hdsId, &delivery_time_start, &delivery_time_end); err != nil {
			helper.Log(log.ErrorLevel, err.Error(), "ctx", "scan")
			continue
		}

		// get title, status and status_code
		title, status, status_code := dbHandler.getTitleStatusData(so_status, status_id, payment_method_id, glossary_id)

		data_relationship := model.ItemData{
			Type: "order",
			ID:   so_number,
		}

		oDelInfo := model.OrderExpressDeliveryInfo{}
		json.Unmarshal([]byte(notif.String), &oDelInfo)
		
		oldOrder := true
		if helper.FromNullString(hdsId) != `` {
			oldOrder = false
		}
		var startTime, endTime, orderDate string
		if oldOrder {
			startTime =  helper.SetTimeHour(helper.FromNullString(start_time))
			endTime   =  helper.SetTimeHour(helper.FromNullString(end_time))
			orderDate =  helper.GetDeliveryDate(so_date, helper.FromNullInt(dayofweek))
		}else{
			startTime = helper.GetSlotFromDate(helper.FromNullString(delivery_time_start))
			endTime = helper.GetSlotFromDate(helper.FromNullString(delivery_time_end))
			orderDate = helper.GetDeliveryDateV2(helper.FromNullString(delivery_time_start))
		}
		// 
		included_order := model.OrderHistoryIncluded{
			Type: "order",
			ID:   so_number,
			Attributes: model.OrderHistoryAttributes{
				Title:     title,
				Status:    status,
				Code:      status_code,
				StoreName: store_name,
				StoreType: store_type,
				Date:      order_date,
				Delivery: model.Delivery{
					Date:              orderDate,
					Start:             startTime,
					End:               endTime,
					DriverName:        oDelInfo.DriverName,
					LiveTrackingUrl:   oDelInfo.LiveTrackingUrl,
					MotorLicensePlate: oDelInfo.MotorLicensePlate,
					PhoneNumber:       oDelInfo.PhoneNumber,
					ShippingProvider:  oDelInfo.ShippingProvider,
					TrackingNumber:    oDelInfo.TrackingNumber,
				},
				SO: so_number,
			},
			Links: model.Links{
				Self: helper.GetDetailOrderURL(so_number, host, isTLS),
			},
		}

		if fgCNC == 1 && oldOrder {
			included_order.Attributes.Delivery.Date = helper.GetDeliveryDate(so_date, helper.FromNullInt(cnc_dayofweek))
			included_order.Attributes.Delivery.Start = helper.SetTimeHour(helper.FromNullString(cnc_start_time))
			included_order.Attributes.Delivery.End = helper.SetTimeHour(helper.FromNullString(cnc_end_time))
		}

		data_relationships = append(data_relationships, data_relationship)
		included_orders = append(included_orders, included_order)
	}

	res.Data.Relationships.Orders.Data = data_relationships
	res.Inculded = included_orders

	return res, total, nil
}

func (dbHandler *DBHandler) checkIfCNC(so_number string) bool {
	var fgCNC int
	_sql := `
		SELECT hso.fg_cnc
		FROM hyper_sales_orders hso
		INNER JOIN sales_orders so on so.id = hso.sales_order_id
		INNER JOIN orders o ON o.id = so.order_id
		WHERE  o.so_number = ?`
	err := dbHandler.DB(false).Raw(_sql, so_number).Row().Scan(&fgCNC)
	if err != nil {
		return false
	}

	if fgCNC == 1 {
		return true
	}
	return false
}

func (dbHandler *DBHandler) GetDetailOrder(uid int, so_number, glossary_id string, params map[string]string) (*model.OrderDetailResponse, error) {
	ctx := "GetDetailOrder"

	totalQty := 0
	total := 0

	// get tls
	tls := true
	if params["tls"] == "0" {
		tls = false
	}

	var orderStoreID string
	if err := dbHandler.DB(true).Raw(`SELECT so.store_id FROM sales_orders so 
		INNER JOIN orders o ON o.id = so.order_id WHERE o.so_number = ?
		`, so_number).Row().Scan(&orderStoreID); err != nil {
		return nil, errors.New("order not found")
	}

	// is digital order or not
	isDigitalOrder := false
	var DigitalProductDetail *model.OrderDigitalDetail

	if helper.IsDigitalStore(orderStoreID) {
		isDigitalOrder = true
	}

	selects := `SELECT
		soh.notif,
		o.id,
		o.created_time,
		so.so_date,
		so.totalprice,
		o.customer_name,
		o.customer_email,
		o.payment_method_id,
		o.master_payment_status_id,
		h.payment_status,
		so.id AS sales_order_id,
		so.master_sales_order_status_id,
		d.sales_order_status AS so_status,
		so.store_id,
		st.name AS store_name,
		st.hyper_store_type AS store_type,
		st.address AS store_address,
		sos.discount AS discount_cost,
		op.bank_name,
		op.tenor,
		op.mandiri_biller_code,
		op.mandiri_bill_key,
		op.bca_va_number,
		op.permata_va_number,
		b.image,
		sos.id AS sales_order_shipping_id,
		IFNULL(sos.calculated_shipping_cost,0) AS shipping_cost,
		IFNULL(sos.convenience_fee,0) AS convenience_fee,
		IFNULL(sos.service_fee, 0) AS service_fee,
		sos.address,
		sos.customer_address_id AS address_id,
		CASE WHEN ca.fg_type = ?
			THEN 'home'
			ELSE 'office'
			END AS address_type,
		ca.fullname AS address_label,
		hso.finalprice,
		hso.hyper_delivery_slot_start,
		hso.hyper_delivery_slot_end,
		IFNULL(oc.coupon,"") AS coupon,
	`

	from := ` FROM orders o
		LEFT JOIN order_coupons oc ON o.id=oc.order_id
		LEFT JOIN payment_methods b ON o.payment_method_id = b.id
		LEFT JOIN sales_orders so ON o.id = so.order_id
		LEFT JOIN master_sales_order_status d ON d.id = so.master_sales_order_status_id
		LEFT JOIN stores st ON st.id = so.store_id
		LEFT JOIN sales_order_shippings sos ON sos.sales_order_id = so.id
		LEFT JOIN master_payment_status h ON h.id = o.master_payment_status_id
		LEFT JOIN order_payments op ON o.id = op.order_id
		LEFT JOIN customer_addresses ca ON ca.id = sos.customer_address_id
		LEFT JOIN hyper_sales_orders hso ON hso.sales_order_id = so.id
		LEFT JOIN sales_order_histories soh ON soh.sales_order_id = so.id AND soh.master_order_status_id = ?
	`

	if isDigitalOrder {
		// zero-ing other field which doesn't need on digital
		selects += `
			0,
			0,
			0,
			"",
			""
		`
	} else {
		selects += `
			-- getting detail collect / delivery time
			hso.hyper_delivery_time_slot_id,
			hso.fg_cnc,
			hxts.dayofweek,
			hxt.start_time,
			hxt.end_time,
			hxt.caption,
			hdsl.slot_start,
			hdsl.slot_end,
			hds.id,
			hds.title
		`

		if dbHandler.checkIfCNC(so_number) {
			from += `
				LEFT JOIN hyper_collect_time_slots hxts ON hxts.id = hso.hyper_delivery_time_slot_id
				LEFT JOIN hyper_collect_times hxt ON hxts.hyper_collect_time_id = hxt.id 
			`
		} else {
			from += `
				LEFT JOIN hyper_delivery_time_slots hxts ON hxts.id = hso.hyper_delivery_time_slot_id
				LEFT JOIN hyper_delivery_times hxt ON hxt.id = hxts.hyper_delivery_time_id 
			`
		}
		from += `
			LEFT JOIN hyper_delivery_services as hds on hds.id = hso.hyper_delivery_service_id
			LEFT JOIN hyper_daily_slots as hdsl on hdsl.id = hso.hyper_daily_slot_id
		`
	}

	// query for getting detail orders
	_sql := selects +
		from + `
			WHERE
				o.so_number = ?
				AND o.customer_id = ?
			GROUP BY so.id
			ORDER BY o.id DESC, so.id DESC`

	rows, err := dbHandler.DB(true).Raw(_sql, model.ADDR_TYPE_HYPER, model.SOH_MASTER_ORDER_STATUS_SHIPPED, so_number, uid).Rows()
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), ctx, "fetch")
		return nil, err
	}
	defer rows.Close()

	var (
		order_id, payment_id, payment_status_id                       int64
		so_id, store_id, so_status_id, shipping_id, address_id        int64
		coupon, cust_name, cust_email, order_date, so_status, address string
		payment_status, store_name, store_type, so_date               string
		address_type    											  string
		start_time, end_time, start_time_ds, end_time_ds, hds_id, delivery_time_start      	sql.NullString
		mandiri_code, mandiri_key, bca_va, permata_va, delivery_time_end, d_dervice                 	sql.NullString
		address_label, store_address, bank_name, notif, payment_image, hxt_caption                sql.NullString
		total_price                                                   float64
		discount_cost, shipping_cost, convenience_fee, final_price, service_fee    sql.NullFloat64
		tenor, hd_time_slot_id, dayofweek                             sql.NullInt64
		outOfStockPrice, replacementPrice, hyperDiscount              float64
		variant_ids                                                   []string
		fg_cnc                                                        bool
	)

	variantsIDMap := make(map[string]string)
	type variantsDetailStruct struct {
		title, sku, thumbnail    string
		price, qty, total, stock float64
	}

	variantsDetail := make(map[string]*variantsDetailStruct)

	res := &model.OrderDetailResponse{}
	realProducts := []model.ItemData{}
	replacementProducts := []model.ItemData{}
	replacedProducts := []model.ItemData{}
	canceledProducts := []model.ItemData{}

	for rows.Next() {
		// scan for errors
		if err := rows.Scan(
			&notif, &order_id, &order_date, &so_date, &total_price,
			&cust_name, &cust_email,
			&payment_id,
			&payment_status_id, &payment_status,
			&so_id, &so_status_id, &so_status,
			&store_id, &store_name, &store_type, &store_address,
			&discount_cost,
			&bank_name, &tenor, &mandiri_code, &mandiri_key, &bca_va, &permata_va, &payment_image,
			&shipping_id, &shipping_cost, &convenience_fee, &service_fee,
			&address, &address_id,
			&address_type, &address_label,
			&final_price, &delivery_time_start, &delivery_time_end, &coupon,
			&hd_time_slot_id, &fg_cnc, &dayofweek,
			&start_time, &end_time, &hxt_caption, &start_time_ds, &end_time_ds, &hds_id, &d_dervice); err != nil {
			helper.Log(log.ErrorLevel, err.Error(), ctx, "scan")
			return nil, err
		}

		// get detail items
		_sqlItems := `SELECT
					soi.product_variant_id,
					soi.variant_sku, soi.qty, soi.price,
					soi.replacement_for_item_id,
					soi.master_sales_order_item_status_id,
					p.name
				FROM sales_order_items AS soi
				INNER JOIN product_variants AS pv ON pv.id = soi.product_variant_id
				INNER JOIN products AS p ON p.id = pv.product_id
				WHERE soi.sales_order_id = ?
				ORDER BY soi.id ASC`

		rowitems, err := dbHandler.DB(true).Raw(_sqlItems, so_id).Rows()
		if err != nil {
			helper.Log(log.ErrorLevel, err.Error(), ctx, "fetch")
			return nil, err
		}
		defer rowitems.Close()

		var (
			replacement_id, so_item_status sql.NullInt64
			pv_id, qty                     int64
			price, sub_total               float64
			variant_sku, product_title     string
		)

		pvqty := make(map[string]int)
		replacedProductsMap := make(map[int]bool)

		if isDigitalOrder {
			DigitalProductDetail = dbHandler.GetDetailDigitalOrder(orderStoreID, so_id, ctx)
		}

		for rowitems.Next() {
			if err := rowitems.Scan(&pv_id, &variant_sku, &qty, &price, &replacement_id, &so_item_status, &product_title); err != nil {
				helper.Log(log.ErrorLevel, err.Error(), ctx, "scan")
				return nil, err
			}

			productVariantIDStr := strconv.Itoa(int(pv_id))
			qtyFloat64 := float64(qty)
			// set data based on status
			if helper.FromNullInt(so_item_status) == model.SO_ITEM_CANCELED {
				canceledProducts = append(canceledProducts, model.ItemData{Type: "product", ID: productVariantIDStr})
				outOfStockPrice += (qtyFloat64 * price)
			} else if helper.FromNullInt(so_item_status) == model.SO_ITEM_REPLACED {
				replacedProductsMap[int(pv_id)] = true
				replacedProducts = append(replacedProducts, model.ItemData{Type: "product", ID: productVariantIDStr})
				outOfStockPrice += (qtyFloat64 * price)
			} else if helper.FromNullInt(so_item_status) == model.SO_ITEM_REPLACEMENT {
				replacementProducts = append(replacementProducts, model.ItemData{Type: "product", ID: productVariantIDStr})
				replacementPrice += (qtyFloat64 * price)
				totalQty += int(qty)
				if _, found := replacedProductsMap[int(pv_id)]; found {
					outOfStockPrice -= (qtyFloat64 * price)
				}
				sub_total += (qtyFloat64 * price)
			} else {
				realProducts = append(realProducts, model.ItemData{Type: "product", ID: productVariantIDStr})
				totalQty += int(qty)
				sub_total += (qtyFloat64 * price)
			}
			variantsIDMap[productVariantIDStr] = productVariantIDStr

			variantsDetail[productVariantIDStr] = &variantsDetailStruct{
				title: strings.ToUpper(product_title),
				sku:   variant_sku,
				price: price,
				qty:   qtyFloat64,
				total: (qtyFloat64 * price),
				stock: float64(0),
			}

			if isDigitalOrder {
				variantsDetail[productVariantIDStr].thumbnail = DigitalProductDetail.ThumbnailURL
				variantsDetail[productVariantIDStr].stock = 0
			}

			pvqty[productVariantIDStr] = int(qty)

		}
		for _, v := range variantsIDMap {
			variant_ids = append(variant_ids, v)
		}

		// get title, status and status_code
		title, status, status_code := dbHandler.getTitleStatusData(so_status, so_status_id, payment_id, glossary_id)

		res.Data.Attributes.OrderDate = so_date
		// set expiration date only for VA transfer
		if payment_id == model.PAYMENT_BY_BANKTRANSFER_BCA || payment_id == model.PAYMENT_BY_MANDIRI_BILLPAYMENT || payment_id == model.PAYMENT_BY_BANKTRANSFER_PERMATA {
			st, e := helper.MysqlDateTimeToTime(so_date)
			if e != nil {
				return nil, e
			}
			exp_date := st.Add(time.Hour * 1).Format(model.DATE_LAYOUT)
			res.Data.Attributes.ExpirationDate = exp_date
		}
		res.Data.Attributes.Status = status
		res.Data.Attributes.StatusCode = status_code

		res.Data.Type = "order_detail"
		res.Data.ID = so_number
		res.Data.Attributes.Title = title
		res.Data.Attributes.Qty = strconv.Itoa(totalQty)

		res.Data.Attributes.Store.ID = strconv.Itoa(int(store_id))
		res.Data.Attributes.Store.Name = store_name
		res.Data.Attributes.Store.Type = store_type

		// check whether there is replacement or not
		if len(canceledProducts) > 0 || len(replacedProducts) > 0 {
			if replacementPrice > outOfStockPrice {
				hyperDiscount = replacementPrice - outOfStockPrice
			} else {
				hyperDiscount = 0.00
			}
			outOfStockPriceStr := "-" + helper.FloatToString(outOfStockPrice, 2)
			replacementPriceStr := helper.FloatToString(replacementPrice, 2)
			hyperDiscountStr := helper.FloatToString(hyperDiscount, 2)

			adj := model.OrderPricingAdjustment{}
			adj.OutOfStockProduct = &outOfStockPriceStr
			adj.Replacement = &replacementPriceStr
			adj.HyperDiscount = &hyperDiscountStr
			res.Data.Attributes.Pricing.Adjustment = adj
		}
		var totalDiscount, totalDiscount2 float64

		_sql := `SELECT IFNULL(SUM(d.qty*d.price),0) + IFNULL(b.discount,0) AS totalDiscount FROM sales_orders a LEFT JOIN sales_order_shippings b on b.sales_order_id = a.id LEFT JOIN sales_order_items c ON a.id=c.sales_order_id LEFT JOIN sales_order_item_discounts d ON c.id=d.sales_order_item_id WHERE a.order_id = ?`
		if err := dbHandler.DB(true).Raw(_sql, order_id).Row().Scan(&totalDiscount); err != nil {
			helper.Log(log.InfoLevel, err.Error(), ctx, "getTotalDiscount")
			err := errors.New("Failed to get total discount")
			return nil, err
		}
		_sql = `SELECT IFNULL(SUM(a.price),0) AS totalDiscount FROM sales_order_cart_discounts a LEFT JOIN sales_orders b ON a.sales_order_id = b.id WHERE b.order_id = ?`
		if err := dbHandler.DB(true).Raw(_sql, order_id).Row().Scan(&totalDiscount2); err != nil {
			helper.Log(log.InfoLevel, err.Error(), ctx, "getTotalDiscount")
			err := errors.New("Failed to get cart discount")
			return nil, err
		}
		totalDiscount = totalDiscount + totalDiscount2
		if totalDiscount != 0 {
			res.Data.Attributes.Pricing.Discount = model.OrderDiscount{
				CouponCode:     coupon,
				CouponDiscount: helper.FloatToString(totalDiscount, 0),
				TotalDiscount:  helper.FloatToString(totalDiscount, 0),
			}
		}

		totalPrice := helper.FromNullFloat(shipping_cost) + helper.FromNullFloat(convenience_fee) + helper.FromNullFloat(service_fee) + total_price - totalDiscount
		res.Data.Attributes.Pricing.Currency = helper.GetCurrencyText()
		res.Data.Attributes.Pricing.SubTotal = helper.FloatToString(sub_total, 2)
		res.Data.Attributes.Pricing.ShippingCost = helper.FloatToString(helper.FromNullFloat(shipping_cost), 2)
		res.Data.Attributes.Pricing.ConvenienceFee = helper.FloatToString(helper.FromNullFloat(convenience_fee), 2)
		res.Data.Attributes.Pricing.ServiceFee = helper.FloatToString(helper.FromNullFloat(service_fee), 2)
		res.Data.Attributes.Pricing.Total = helper.FloatToString(totalPrice, 2)
		
		var serviceMsg, dServiceName string
		if isDigitalOrder {
			res.Data.Attributes.Shipping = nil
			res.Data.Attributes.Pickup = nil
			res.Data.Attributes.Delivery = nil

			res.Data.Attributes.Digital = DigitalProductDetail

		} else {
			oldOrder := true
			hds_idStr := helper.FromNullString(hds_id)
			if hds_idStr != `` {
				oldOrder = false
			}
			redisHandler := NewRedisHandler(component.RedisClient("master"))
			
			if !oldOrder {
				serviceMsg = strings.ToUpper(redisHandler.Translate(`delivery_service_`+hds_idStr+`_label`, false, glossary_id))
				dServiceName = helper.FromNullString(d_dervice)
			}else{
				dServiceName = helper.FromNullString(hxt_caption)
			}
			
			if fg_cnc { // If Click & Collect
				res.Data.Attributes.Shipping = nil
				pickup := &model.Pickup{
					Address:   helper.FromNullString(store_address),
					StoreID:   strconv.FormatInt(store_id, 10),
					StoreName: store_name,
					DeliveryService: dServiceName,
					DeliveryServiceMsg: serviceMsg,
				}
				res.Data.Attributes.Pickup = pickup
			} else {
				res.Data.Attributes.Pickup = nil
				shipping := &model.Shipping{
					AddressID:    strconv.Itoa(int(address_id)),
					AddressLabel: helper.FromNullString(address_label),
					AddressType:  address_type,
					Fullname:     cust_name,
					Address:      address,
				}
				res.Data.Attributes.Shipping = shipping
			}

			oDelInfo := model.OrderExpressDeliveryInfo{}
			json.Unmarshal([]byte(notif.String), &oDelInfo)
			var startTime, endTime, orderDate string
			if oldOrder {
				startTime =  helper.FromNullString(start_time)
				endTime = helper.FromNullString(end_time)
				orderDate = helper.GetDeliveryDate(so_date, helper.FromNullInt(dayofweek))
			}else{
				startTime = helper.GetSlotFromDate(helper.FromNullString(delivery_time_start))
				endTime = helper.GetSlotFromDate(helper.FromNullString(delivery_time_end))
				orderDate = helper.GetDeliveryDateV2(helper.FromNullString(delivery_time_start))
			}

			res.Data.Attributes.Delivery = &model.Delivery{
				DriverName:        oDelInfo.DriverName,
				LiveTrackingUrl:   oDelInfo.LiveTrackingUrl,
				MotorLicensePlate: oDelInfo.MotorLicensePlate,
				PhoneNumber:       oDelInfo.PhoneNumber,
				ShippingProvider:  oDelInfo.ShippingProvider,
				TrackingNumber:    oDelInfo.TrackingNumber,
				Date:              orderDate,
				Start:             startTime,
				End:               endTime,
				Currency:          helper.GetCurrencyText(),
				Price:             helper.FloatToString(helper.FromNullFloat(shipping_cost), 2),
				// ID:       strconv.Itoa(int(hd_time_slot_id)),
				ID: strconv.FormatInt(helper.FromNullInt(hd_time_slot_id), 10),
				DeliveryService: dServiceName,
				DeliveryServiceMsg: fmt.Sprintf("%s%s%s%s", `DELIVERY TIME `, orderDate, " ", startTime),
			}
		}

		bank_name_str := helper.FromNullString(bank_name)
		tenor_str := strconv.FormatInt(helper.FromNullInt(tenor), 10)

		pm_title := payment_title[int(payment_id)]
		if int(payment_id) == model.PAYMENT_BY_VT_INSTALLMENT {
			pm_title = payment_title[int(payment_id)] + " " + bank_name_str + " " + tenor_str + " bulan"
		}
		res.Data.Attributes.PaymentMethod.ID = strconv.Itoa(int(payment_id))
		res.Data.Attributes.PaymentMethod.Title = pm_title
		res.Data.Attributes.PaymentMethod.Method = payment_method[int(payment_id)]
		res.Data.Attributes.PaymentMethod.Image = helper.FromNullString(payment_image)

		if int(payment_id) == model.PAYMENT_BY_BANKTRANSFER_BCA || int(payment_id) == model.PAYMENT_BY_MANDIRI_BILLPAYMENT || int(payment_id) == model.PAYMENT_BY_BANKTRANSFER_PERMATA {
			var (
				companycode, paymentcode string
			)
			if int(payment_id) == model.PAYMENT_BY_BANKTRANSFER_BCA {
				paymentcode = helper.FromNullString(bca_va)
			} else if int(payment_id) == model.PAYMENT_BY_BANKTRANSFER_PERMATA {
				paymentcode = helper.FromNullString(permata_va)
			} else if int(payment_id) == model.PAYMENT_BY_MANDIRI_BILLPAYMENT {
				paymentcode = helper.FromNullString(mandiri_key)
				companycode = helper.FromNullString(mandiri_code)
			}

			instruction := helper.GetInstructionURL(so_number, params["host"], tls)
			vaattr := model.VAAttr{
				PaymentCode: paymentcode,
				CompanyCode: companycode,
			}

			res.Data.Attributes.PaymentMethod.VAAttributes = &vaattr
			res.Data.Attributes.PaymentMethod.Instruction = &instruction
		}

		// relationships data
		res.Data.Relationships.Products.Data = realProducts
		res.Data.Relationships.Replacement.Data = replacementProducts
		res.Data.Relationships.Replaced.Data = replacedProducts
		res.Data.Relationships.Canceled.Data = canceledProducts

		// get detail products
		adapter, err := GetProdSrcAdapter()
		if err != nil {
			return nil, err
		}

		// load the product
		if !isDigitalOrder {
			productDocument, _ := adapter.GetByIds(variant_ids, -1, -1, "", true)
			// paymentMethodId, orderData, err := dbHandler.GetOrderData(soNumber)

			for _, val := range productDocument {
				productID, ok := val.Attributes["id"].(string)
				if ok {
					stock, ok2 := val.Attributes["stock_available"].(float64)
					if ok2 {
						if _, found := variantsDetail[productID]; found {
							variantsDetail[productID].stock = stock
						}
					}
					imgs, ok3 := val.Attributes["images"].([]interface{})
					if ok3 {
						for _, img := range imgs {
							variantsDetail[productID].thumbnail = img.(string)
							break
						}
					}
				}
			}
		}

		ips := []model.OrderDetailIncluded{}
		for variantID, variantDetail := range variantsDetail {

			ip := model.OrderDetailIncluded{}
			ip.Type = "product"
			ip.ID = variantID
			ip.Attributes.Title = strings.ToUpper(variantDetail.title)
			ip.Attributes.VariantName = variantDetail.sku
			ip.Attributes.Qty = helper.FloatToString(variantDetail.qty)
			ip.Attributes.StockAvailable = helper.FloatToString(variantDetail.stock)

			// discount := helper.GetDiscount(prod["normal_price"].(float64), prod["effective_price"].(float64))
			ip.Attributes.Pricing.Currency = helper.GetCurrencyText()
			// ip.Attributes.Pricing.BasePrice = helper.FloatToString(prod["normal_price"].(float64), 2)
			// ip.Attributes.Pricing.Discount = helper.FloatToString(discount, 2)
			ip.Attributes.Pricing.EffectivePrice = helper.FloatToString(variantDetail.price, 2)
			ip.Attributes.Pricing.SubTotal = helper.FloatToString(variantDetail.total, 2)

			ip.Links.Self = helper.GetProductURL(variantID, params["host"], tls)

			ip.Attributes.Thumbnail = variantDetail.thumbnail
			ips = append(ips, ip)
		}
		orderStatusDetails := dbHandler.getOrderStatusDetails(so_id, payment_status_id, so_status_id, pm_title, dServiceName, fg_cnc)
		res.Data.Attributes.StatusSteps = orderStatusDetails
		res.Inculded = ips
		// set total data to prevent not sql error
		total++
	}

	// check total data order
	if total < 1 {
		e := errors.New("Order can't be found.")
		helper.Log(log.ErrorLevel, e.Error(), ctx, "count")
		return nil, e
	}

	return res, nil
}

func (dbHandler *DBHandler) GetOrderData(so_number string) (int, map[string]string, error) {
	ctx := "GetOrderData"
	params := make(map[string]string)

	var (
		mandiri_biller_code, mandiri_bill_key, permata_va_number, bca_va_number, customer_name, customer_email, store_email, store_email_2, store_email_3                    sql.NullString
		shipping_address, shipping_phone, shipping_province, shipping_city, shipping_district, bank_name                                       sql.NullString
		id, so_id, so_store_number, so_date, payment_status, created_time, billing_phone, store_name, store_id, customer_id, payment_status_id string
		vendor_payment_code, vendor_payment_source, fgCnc, ob_number                                                                           sql.NullString
		total_price                                                                                                                            sql.NullFloat64
		total_discount, total_cart_discount                                                                                                    sql.NullFloat64
		payment_method_id                                                                                                                       int
		tenor, store_type                                                                                                                                  sql.NullInt64
		so_total_price                                                                                                                         float64
	)

	_sql := `SELECT o.id,
			       op.mandiri_biller_code,
			       op.mandiri_bill_key,
			       op.permata_va_number,
			       op.bca_va_number,
			       op.tenor,
			       op.bank_name,
			       o.payment_method_id,
			       o.created_time,
			       so.so_store_number,
			       so.so_date,
			       hso.fg_cnc,
			       hso.realprice,
			       h.payment_status,
			       cu.name AS customer_name,
			       cu.email AS customer_email,
			       ob.phone,
			       s.id,
			       s.name,
			       s.hyper_store_type,
			       s.store_email,
			       s.store_email_2,
			       s.store_email_3,
			       sos.address,
			       sos.phone,
			       sos.province,
			       sos.city,
			       sos.district,
			       (sum(soid.qty * soid.price) + IFNULL(sos.discount,0)) AS total_discount,
				   (sum(IFNULL(socd.price,0))) AS total_cart_discount,
			       so.id AS so_id,
			       op.vendor_payment_code,
			       op.vendor_payment_source,
			       cu.id AS customer_id,
			       h.id AS payment_status_id,
			       so.totalprice as so_total_price,
			       sos.ob_number
			FROM orders o
			LEFT JOIN customers AS cu ON cu.id = o.customer_id
			LEFT JOIN sales_orders so ON o.id = so.order_id
			LEFT JOIN stores AS s ON s.id = so.store_id
			LEFT JOIN master_payment_status h ON h.id = o.master_payment_status_id
			LEFT JOIN order_payments op ON o.id = op.order_id
			LEFT JOIN order_billings ob ON ob.order_id = o.id
			LEFT JOIN sales_order_shippings AS sos ON sos.sales_order_id = so.id
			LEFT JOIN sales_order_items AS soi ON soi.sales_order_id = so.id
			LEFT JOIN sales_order_item_discounts AS soid ON soid.sales_order_item_id = soi.id
			LEFT JOIN sales_order_cart_discounts AS socd ON socd.sales_order_id = so.id
			LEFT JOIN hyper_sales_orders hso ON hso.sales_order_id = so.id
			WHERE o.so_number = ?`

	if err := dbHandler.DB(true).Raw(_sql, so_number).Row().Scan(&id, &mandiri_biller_code, &mandiri_bill_key,
		&permata_va_number, &bca_va_number, &tenor, &bank_name, &payment_method_id, &created_time,
		&so_store_number, &so_date, &fgCnc, &total_price, &payment_status, &customer_name, &customer_email,
		&billing_phone, &store_id, &store_name, &store_type, &store_email, &store_email_2, &store_email_3,  &shipping_address, &shipping_phone, &shipping_province,
		&shipping_city, &shipping_district, &total_discount, &total_cart_discount, &so_id, &vendor_payment_code, &vendor_payment_source, &customer_id, &payment_status_id, &so_total_price, &ob_number); err != nil {
		helper.Log(log.ErrorLevel, err.Error(), ctx, "fetch")
		return payment_method_id, params, err
	}

	params["expiration_date"] = ""
	if payment_method_id == model.PAYMENT_BY_BANKTRANSFER_BCA || payment_method_id == model.PAYMENT_BY_MANDIRI_BILLPAYMENT || payment_method_id == model.PAYMENT_BY_BANKTRANSFER_PERMATA {
		st, e := helper.MysqlDateTimeToTime(so_date)
		if e != nil {
			st, _ = time.Parse("2006-01-02T15:04:05+07:00", so_date)
		}
		params["expiration_date"] = _getTransactionExpirationTime(payment_method_id, st)
	}

	var grandTotal float64

	if total_price.Valid {
		grandTotal = total_price.Float64
	} else {
		grandTotal = so_total_price
	}

	if total_discount.Valid {
		grandTotal -= total_discount.Float64
	}
	if total_cart_discount.Valid {
		grandTotal -= total_cart_discount.Float64
	}

	params[`id`] = id
	params[`so_id`] = so_id
	params["subtotal"] = helper.FloatToString(grandTotal, 2)
	params["total"] = helper.FloatToString(grandTotal)
	params["payment_status"] = payment_status
	params["payment_method"] = payment_title[payment_method_id]
	params["customer_id"] = customer_id
	params["customer_name"] = helper.FromNullString(customer_name)
	params["customer_email"] = helper.FromNullString(customer_email)
	params["created_time"] = created_time
	params["so_store_number"] = so_store_number
	params["store_id"] = store_id
	params["store_name"] = store_name
	params["store_type"] = strconv.FormatInt(helper.FromNullInt(store_type), 10)
	params["store_email"] = helper.FromNullString(store_email)
	params["store_email_cc"] = helper.ConcatIfNotNull(store_email_2,store_email_3)
	params["fg_cnc"] = helper.FromNullString(fgCnc)
	params["tenor"] = strconv.FormatInt(helper.FromNullInt(tenor), 10)
	params["bank_name"] = helper.FromNullString(bank_name)

	params["shipping_address"] = helper.FromNullString(shipping_address)
	params["shipping_phone"] = helper.FromNullString(shipping_phone)
	params["shipping_province"] = helper.FromNullString(shipping_province)
	params["shipping_city"] = helper.FromNullString(shipping_city)
	params["shipping_district"] = helper.FromNullString(shipping_district)

	params["va_number"] = ""
	params["billing_phone"] = billing_phone
	if model.PAYMENT_BY_BANKTRANSFER_BCA == payment_method_id {
		params["va_number"] = helper.FromNullString(bca_va_number)

	} else if model.PAYMENT_BY_MANDIRI_BILLPAYMENT == payment_method_id {
		params["va_number"] = helper.FromNullString(mandiri_bill_key)

	} else if model.PAYMENT_BY_BANKTRANSFER_PERMATA == payment_method_id {
		params["va_number"] = helper.FromNullString(permata_va_number)

	}
	params["mandiri_biller_code"] = helper.FromNullString(mandiri_biller_code)

	params["vendor_payment_code"] = helper.FromNullString(vendor_payment_code)
	params["vendor_payment_source"] = helper.FromNullString(vendor_payment_source)
	params["payment_status_id"] = payment_status_id

	//Set default digital information
	params["digital_type"] = ""
	params["digital_number"] = ""
	params["digital_nominal"] = ""
	params["digital_thumbnail_url"] = ""
	params["digital_title"] = ""

	if helper.IsDigitalStore(store_id) {
		digitalOrder := dbHandler.GetDetailDigitalOrder(store_id, cast.ToInt64(so_id), ctx)
		params["digital_type"] = digitalOrder.Type
		params["digital_number"] = digitalOrder.Number
		params["digital_nominal"] = digitalOrder.Value
		params["digital_thumbnail_url"] = digitalOrder.ThumbnailURL
		params["digital_title"] = digitalOrder.Title
	}

	return payment_method_id, params, nil
}

func (dbHandler *DBHandler) GetDetailOrderProducts(so_number string) ([]string, error) {

	var pv_ids []string
	ctx := "GetDetailOrderProduct"
	// get detail items
	_sqlItems := `SELECT soi.product_variant_id FROM  sales_order_items as soi
	LEFT JOIN orders o ON o.so_number = ?
	LEFT JOIN sales_orders so ON so.order_id = o.id
	WHERE soi.sales_order_id = so.id`

	rowitems, err := dbHandler.DB(false).Raw(_sqlItems, so_number).Rows()
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), ctx, "fetch")
		return nil, err
	}
	defer rowitems.Close()
	var pv_id int64

	for rowitems.Next() {
		if err := rowitems.Scan(&pv_id); err != nil {
			helper.Log(log.ErrorLevel, err.Error(), ctx, "scan")
			return nil, err
		}

		pv_ids = append(pv_ids, strconv.Itoa(int(pv_id)))
	}

	return pv_ids, nil
}

func (dbHandler *DBHandler) getTitleStatusData(so_status string, status_id, payment_method_id int64, glossary_id string) (string, string, string) {
	status := helper.GetGlossaryKeyword(so_status)
	title := Translate(status, glossary_id, false)
	// set status code and title
	var status_code string
	if status_id == model.ORDER_STATUS_CHECKOUT_COMPLETE ||
		status_id == model.ORDER_STATUS_PENDING_PAYMENT_COMPLETION {

		title = Translate(model.GLOSSARY_PENDING_PAYMENT, glossary_id, false)
		status_code = model.STATUS_CODE_PENDING_PAYMENT
	} else if status_id == model.ORDER_STATUS_PENDING_SHIPMENT {
		title = Translate(model.GLOSSARY_PENDING_SHIPMENT, glossary_id, false)
		status_code = model.STATUS_CODE_PENDING_SHIPMENT
	} else if status_id == model.ORDER_STATUS_SHIPPED {
		title = Translate(model.GLOSSARY_SHIPPED, glossary_id, false)
		status_code = model.STATUS_CODE_SHIPPED
	} else if status_id == model.ORDER_STATUS_COMPLETED || status_id == model.ORDER_STATUS_DELIVERED {
		title = Translate(model.GLOSSARY_DELIVERED, glossary_id, false)
		status_code = model.STATUS_CODE_DELIVERED
	} else if status_id == model.ORDER_STATUS_READY_TO_PICKUP {
		title = Translate(model.GLOSSARY_PICKUP, glossary_id, false)
		status_code = model.STATUS_CODE_READY_TO_PICKUP
	} else if status_id == model.ORDER_STATUS_CANCELED || status_id == model.ORDER_STATUS_CANCELED_BY_SELLER {
		// paid using VA
		if payment_method_id == model.PAYMENT_BY_BANKTRANSFER_BCA || payment_method_id == model.PAYMENT_BY_MANDIRI_BILLPAYMENT {
			title = Translate(model.GLOSSARY_TRANSFER_DECLINED, glossary_id, false)
		} else if payment_method_id == model.PAYMENT_BY_DOKU_CC || payment_method_id == model.PAYMENT_BY_VERITRANS_CC {
			title = Translate(model.GLOSSARY_CC_DECLINED, glossary_id, false)
		} else {
			title = Translate(model.GLOSSARY_CANCELED, glossary_id, false)
		}

		status_code = model.STATUS_CODE_CANCELED
	}

	return title, status, status_code
}

func (dbHandler *DBHandler) GetOrderByID(orderID int) (map[string]interface{}, error) {
	var (
		soNumber      string
		customerID    int
		soStoreNumber string
	)
	result := make(map[string]interface{})

	_sql := `
		SELECT o.so_number,
		       o.customer_id,
		       so.so_store_number
		FROM orders o
		INNER JOIN sales_orders so ON so.order_id = o.id
		WHERE o.id = ? LIMIT 1`
	err := dbHandler.DB(false).Raw(_sql, orderID).Row().Scan(&soNumber, &customerID, &soStoreNumber)
	if err != nil {
		return nil, err
	}

	result["so_number"] = soNumber
	result["customer_id"] = customerID
	result["so_store_number"] = soStoreNumber

	return result, nil
}

// GetDetailDigitalOrder to get id and value from digital order product
func (dbHandler *DBHandler) GetDetailDigitalOrder(storeID string, soID int64, ctx string) *model.OrderDigitalDetail {
	var sql, digitalType, digitalNumber, digitalValue, digitalTitle, variantID, digitalThumbnail string
	r := &model.OrderDigitalDetail{}

	// get digital type
	switch helper.GetDigitalType(storeID) {
	case model.DIGITAL_PRODUCT_TYPE_PULSA:
		digitalType = model.DIGITAL_PRODUCT_TYPE_PULSA
		sql = `SELECT sos.phone,
				      soi.product_variant_id
			   FROM sales_order_shippings sos,
				    sales_order_items soi
			   INNER JOIN product_attribute_values pav ON pav.product_variant_id = soi.product_variant_id
			   AND pav.product_attribute_id = ?
			   WHERE sos.sales_order_id = ?
				 AND soi.sales_order_id = ?`
		if e := dbHandler.DB(false).Raw(sql, model.PULSA_NOMINAL_ATTRID, soID, soID).Row().Scan(&digitalNumber, &variantID); e != nil {
			helper.Log(log.ErrorLevel, e.Error(), ctx, "digitalorder")
			return r
		}

		pulsaInfo, variantInfo, _ := NewRedisHandler(component.RedisClient("master")).GetPulsaInfoByVariant(variantID)
		if len(pulsaInfo.Images) > 0 {
			digitalThumbnail = pulsaInfo.Images[0]
		}

		digitalValue = strings.Trim(variantInfo.PulsaValue, " ")
		digitalTitle = pulsaInfo.Title

	}

	r.Type = digitalType
	r.Number = digitalNumber
	r.Value = digitalValue
	r.Title = digitalTitle
	r.ThumbnailURL = digitalThumbnail

	return r
}

func (*DBHandler) GetMongoOrder(soNumber string) (*model.Order, error) {
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, err
	}
	defer mongoSession.Close()

	filter := bson.M{"so_number": soNumber}
	order := new(model.Order)
	mongoCollection := component.OrdersCollection(mongoSession)
	err = mongoCollection.Find(filter).One(order)
	if err != nil {
		return nil, errors.New("Order not found")
	}

	return order, nil
}

func (dbHandler *DBHandler) GetPaymentProviderResponse(soNumber string, paymentMethodID int) (string, error) {
	var (
		providerResponse string
	)

	_sql := `
		SELECT p.provider_response
		FROM payment p
		WHERE p.order_id = ?
		  AND p.payment_method_id = ? 
		LIMIT 1`

	err := dbHandler.DB(false).Raw(_sql, soNumber, paymentMethodID).Row().Scan(&providerResponse)
	if err != nil {
		return "", err
	}

	return providerResponse, nil
}

func (dbHandler *DBHandler) getOrderStatusDetails(soId, paymentStatusId, soStatusId int64, pmTitle, dServiceName string, fgCnc bool)([]model.StatusSteps) {
	// Find order history
	orderStatusDetails := []model.StatusSteps{}
	if paymentStatusId == model.PAYMENT_STATUS_WAITING_PAYMENT {
		orderStatusDetails = append(orderStatusDetails, model.StatusSteps{
			Id: strconv.Itoa(model.PAYMENT_STATUS_WAITING_PAYMENT),
			Status: "Pending Payment",
			Info: "Payment is pending, please complete the payment.",
			UpdatedAt: "",
			Stepstatus: "1",
		}, model.StatusSteps{
			Id: strconv.Itoa(model.PAYMENT_STATUS_WAITING_PAYMENT),
			Status: "Order Processed",
			Info: "",
			UpdatedAt: "",
			Stepstatus: "0",
		}, model.StatusSteps{
			Id: strconv.Itoa(model.PAYMENT_STATUS_WAITING_PAYMENT),
			Status: "On Delivery",
			Info: "",
			UpdatedAt: "",
			Stepstatus: "0",
		}, model.StatusSteps{
			Id: strconv.Itoa(model.PAYMENT_STATUS_WAITING_PAYMENT),
			Status: "Order Completed",
			Info: "",
			UpdatedAt: "",
			Stepstatus: "0",
		})
	}else if paymentStatusId == model.PAYMENT_STATUS_FAILURE || 
		soStatusId == model.ORDER_STATUS_CANCELED || 
		soStatusId == model.ORDER_STATUS_CANCELED_BY_SELLER {
		orderStatusDetails = dbHandler.getFailedStatusDetails(soId, soStatusId, pmTitle, fgCnc)
	}else if paymentStatusId == model.PAYMENT_STATUS_SUCCESS {
		orderStatusDetails = dbHandler.getSuccessStatusDetails(soId, soStatusId, pmTitle, dServiceName, fgCnc)
	}

	return orderStatusDetails
}

func (dbHandler *DBHandler) getFailedStatusDetails(soId, soStatusId int64, pmTitle string, fgCnc bool)([]model.StatusSteps) {
	ctx := "getFailedStatusDetails"
	hQuery := `SELECT master_order_status_id, created_time from sales_order_histories where sales_order_id = ?  group by master_order_status_id order by created_time`
	rowHistory, err := dbHandler.DB(true).Raw(hQuery, soId).Rows()
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), ctx, "fetch")
		return nil
	}
	defer rowHistory.Close()
	var moSatusId, cTime string 
	orderStatusDetails := []model.StatusSteps{}

	for rowHistory.Next() {
		err := rowHistory.Scan(&moSatusId, &cTime)
		if err != nil && err != sql.ErrNoRows {
			helper.Log(log.ErrorLevel, err.Error(), ctx, "scan")
			orderStatusDetails = append(orderStatusDetails, model.StatusSteps{
				Id: strconv.Itoa(int(soStatusId)),
				Status: "Order Cancelled",
				Info: "Your order has been cancelled.",
				UpdatedAt: "",
				Stepstatus: "1",
			})
			return orderStatusDetails
		}
		updateTime, _ := helper.MysqlDateTimeToTime(cTime)
		intSatusId, _ := strconv.Atoi(moSatusId)
		if intSatusId == model.ORDER_STATUS_PENDING_SHIPMENT {
			orderStatusDetails = append(orderStatusDetails, model.StatusSteps{
				Id: moSatusId,
				Status: "Payment Successful",
				Info: "Using " + pmTitle + " method",
				UpdatedAt: updateTime.Format("2006-01-02 15:04:05"),
				Stepstatus: "1",
			})
		}else if intSatusId == model.ORDER_STATUS_SHIPPED {
			orderStatusDetails = append(orderStatusDetails, model.StatusSteps{
				Id: moSatusId,
				Status: "Order Processed",
				Info: "2 hour estimation",
				UpdatedAt: updateTime.Format("2006-01-02 15:04:05"),
				Stepstatus: "1",
			})
		}else if intSatusId == model.ORDER_STATUS_CANCELED ||  soStatusId == model.ORDER_STATUS_CANCELED_BY_SELLER{
			orderStatusDetails = append(orderStatusDetails, model.StatusSteps{
				Id: moSatusId,
				Status: "Order Cancelled",
				Info: "Your order has been cancelled",
				UpdatedAt: updateTime.Format("2006-01-02 15:04:05"),
				Stepstatus: "1",
			})
		}
	}
	return orderStatusDetails
}

func (dbHandler *DBHandler) getSuccessStatusDetails(soId, soStatusId int64, pmTitle, dServiceName string, fgCnc bool)([]model.StatusSteps) {
	ctx := "getSuccessStatusDetails"
	orderStatusDetails := []model.StatusSteps{}
	hQuery := `SELECT master_order_status_id, created_time from sales_order_histories where sales_order_id = ? group by master_order_status_id order by created_time`
	rowHistory, err := dbHandler.DB(true).Raw(hQuery, soId).Rows()
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), ctx, "fetch")
		return orderStatusDetails
	}
	defer rowHistory.Close()
	var (
		moSatusId, cTime string 
	)
	orderProcessed, orderDelivered := false, false
	for rowHistory.Next() {
		err := rowHistory.Scan(&moSatusId, &cTime)
		if err != nil && err != sql.ErrNoRows {
			return orderStatusDetails
		}
		intSatusId, _ := strconv.Atoi(moSatusId)
		updateTime, _ := helper.MysqlDateTimeToTime(cTime)
		oProcessCNC := fgCnc && intSatusId == model.ORDER_STATUS_PENDING_SHIPMENT
		if intSatusId == model.ORDER_STATUS_PENDING_SHIPMENT {
			orderStatusDetails = append(orderStatusDetails, model.StatusSteps{
				Id: moSatusId,
				Status: "Payment Successful",
				Info: "Using " + pmTitle + " method",
				UpdatedAt: updateTime.Format("2006-01-02 15:04:05"),
				Stepstatus: "1",
			})
		}
		if intSatusId == model.ORDER_STATUS_SHIPPED || soStatusId == model.ORDER_STATUS_READY_TO_PICKUP || oProcessCNC {
			// for pickup order ORDER_STATUS_SHIPPED is not saved in DB
			orderStatusDetails = append(orderStatusDetails, model.StatusSteps{
				Id: moSatusId,
				Status: "Order Processed",
				Info: "2 hour estimation",
				UpdatedAt: updateTime.Format("2006-01-02 15:04:05"),
				Stepstatus: "1",
			})
			orderProcessed = true
		}
		if intSatusId == model.ORDER_STATUS_DELIVERED {
			status := "Order Delivered"
			// TODO : Get actual delivery type
			info := "Using "+dServiceName
			if fgCnc {
				info = "Using park & pickup"
				status = "Order Picked"
			}
			orderStatusDetails = append(orderStatusDetails, model.StatusSteps{
				Id: moSatusId,
				Status: status,
				Info: info,
				UpdatedAt: updateTime.Format("2006-01-02 15:04:05"),
				Stepstatus: "1",
			})
			orderStatusDetails = append(orderStatusDetails, model.StatusSteps{
				Id: strconv.Itoa(model.ORDER_STATUS_COMPLETED),
				Status: "Order Completed",
				Info: "Your order has been received",
				UpdatedAt: updateTime.Format("2006-01-02 15:04:05"),
				Stepstatus: "1",
			})
			orderDelivered = true
		}
	}
	if !orderProcessed {
		orderState := model.StatusSteps{
			Id: strconv.Itoa(model.ORDER_STATUS_SHIPPED),
			Status: "Order Processed",
			Info: "2 hour estimation",
			UpdatedAt: "",
			Stepstatus: "0",
		}
		// Add deliver state 
		orderStatusDetails = append(orderStatusDetails, orderState)
		info := "Order Delivered"
		status := "Using "+dServiceName
		if fgCnc {
			info = "Using park & pickup"
			status = "Order Picked"
		}
		orderState.Id = strconv.Itoa(model.ORDER_STATUS_DELIVERED)
		orderState.Status = status
		orderState.Info = info
		orderStatusDetails = append(orderStatusDetails, orderState)
		// Add complete state 
		orderState.Id = strconv.Itoa(model.ORDER_STATUS_COMPLETED)
		orderState.Status = "Order Completed"
		orderState.Info = "Your order has been received"
		orderStatusDetails = append(orderStatusDetails, orderState)
		orderDelivered = true
	}
	if !orderDelivered {
		info := "Order Delivered"
		status := "Using "+dServiceName
		if fgCnc {
			info = "Using park & pickup"
			status = "Order Picked"
		}
		orderState := model.StatusSteps{
			Id: strconv.Itoa(model.ORDER_STATUS_DELIVERED),
			Status: status,
			Info: info,
			UpdatedAt: "",
			Stepstatus: "0",
		}
		orderStatusDetails = append(orderStatusDetails, orderState)
		orderState.Id = strconv.Itoa(model.ORDER_STATUS_COMPLETED)
		orderState.Status = "Order Completed"
		orderState.Status = "Your order has been received"
		orderStatusDetails = append(orderStatusDetails, orderState)
	}
	return orderStatusDetails
}

func (dbHandler *DBHandler) OrderPaidAmount(soNumber string) float64 {
	_sql := `SELECT hso.finalprice from orders o JOIN sales_orders so on so.order_id = o.id 
	JOIN hyper_sales_orders hso on hso.sales_order_id = so.id WHERE o.so_number = ? `
	var finalAmount float64
	err := dbHandler.DB(false).Raw(_sql, soNumber).Row().Scan(&finalAmount)
	if err == nil {
		return finalAmount
	}
	return 0
}