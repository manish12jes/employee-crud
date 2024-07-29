package repository

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
	config "github.com/spf13/viper"
	"gopkg.in/mgo.v2"
	"gopkg.in/mgo.v2/bson"
)

func AddCoupon(source, host, tls, userId, uniqueId, storeId, couponCode, paymentMethodId, glossary, deliveryServiceId, dailySlotId, packageId string) (*model.AddCouponResponse, error) {

	service.SetLanguageSource(glossary)

	if strings.TrimSpace(couponCode) == "" {
		errMsg := service.Translate(`error_coupon_empty`, glossary, false)
		return nil, errors.New(errMsg)
	}
	userIDInt, _ := strconv.Atoi(userId)
	db := service.NewDBHandler()
	//To apply couponCode must validate user phone number
	_, err := db.GetCustomerById(userIDInt)
	if err != nil {
		return nil, errors.New("Customer is Not Found")
	}
	// if user.Phone == "" {
	// 	return nil, errors.New("User Phone Number is required")
	// }
	createRequestOrder := false
	if deliveryServiceId == ``{
		deliveryServiceId = helper.GetDefaultDeliveryServiceIdConfig()
	}
	deliveryService, err := db.GetDeliveryServiceById(deliveryServiceId)
	if err != nil {
		return nil, err
	}
	deliveryMode := deliveryService.Attributes.ServiceType
	cart, _, err := service.GetCartData(storeId, userId, uniqueId, false, false)
	if err != nil && err != mgo.ErrNotFound {
		return nil, err
	} else if err == mgo.ErrNotFound {
		return nil, errors.New("cart was not found")
	}

	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, err
	}
	defer mongoSession.Close()
	
	cart.DeliveryServiceId = deliveryServiceId
	cart.DailySlotId = dailySlotId
	cart.PackageId = packageId
	cart.ModifiedTime = time.Now()
	cart.DeliveryType = deliveryMode
	mongoCollection := component.CartsCollection(mongoSession, ``)

	err = mongoCollection.UpdateId(cart.Id, bson.M{"$set": bson.M{"modified_time": cart.ModifiedTime, "delivery_service_id": cart.DeliveryServiceId,
			"daily_slot_id": cart.DailySlotId, "package_id": cart.PackageId, "delivery_type": cart.DeliveryType}})
	if err != nil {
		return nil, errors.New("updating the current cart failed")
	}

	cart, err = service.ApplyDiscountRuleToCart(userId, uniqueId, storeId, couponCode, paymentMethodId, deliveryMode, createRequestOrder)
	if err != nil {
		return nil, err
	}

	cartSum, total, _ := service.GetCartByProductidStoreid(userId, uniqueId, storeId, "")

	storeType := db.GetStoreType(storeId)
	deliveryFee, err := db.GetDeliveryFeeV2(deliveryServiceId, dailySlotId)
	if err != nil {
		return nil, err
	}
	if deliveryFee > 0 && deliveryMode == model.DELIVERY_MODE_SHIPPING {
		handlingFee, _ := service.GetHandlingFeeFromCart(cart)
		totalDeliveryFee := int64(deliveryFee) + int64(handlingFee)
		cartSum.DeliveryFee = strconv.FormatInt(totalDeliveryFee, 10)
	}
	if packageId != `` {
		pk, err := db.GetPackageById(packageId)
		if err != nil {
			return nil, err
		}
		cartSum.PackageFee = pk.Attributes.Price
	}

	response := &model.AddCouponResponse{}
	response.Data.Type = "update_cart"
	response.Data.ID = storeId
	response.Data.Attributes.Title = "Update the cart"
	response.Data.Attributes.StoreId = storeId
	response.Data.Attributes.Cart = cartSum
	response.Data.Attributes.FreeShipping = service.GetFreeShippingConfig(
		cart.Distance, total, storeType, glossary)
	response.Data.Attributes.Discount = getDiscountSummary(cart)
	response.Data.Attributes.NewDiscount = getNewDiscountSummary(cart)
	include := []interface{}{}
	params := map[string]string{
		`host`: host,
		`tls`: tls, 
	}
	cartItem, data := CartProductResponse(storeId, userId, uniqueId, glossary, params)
	if len(cartItem) > 0 && len(data) > 0 {
		response.Data.Relationships.Cart.Data = cartItem
		for _, d := range data {
			include = append(include, d)		
		}
	}
	response.Included = include
	return response, nil
}

func getDiscountSummary(cart *model.Cart) (discountResponse *model.DiscountResponse) {

	var couponCode string = cart.Coupon
	var binPromoName string
	var couponDiscount, totalDiscount, binPromoDiscount float64 = 0, 0, 0
	lenDisc := len(cart.Discounts)
	var i int = 0
	for _, v := range cart.Discounts {
		i++
		vmap, ok := v.(bson.M)
		if !ok {
			// var ok bool
			// var vmap map[string]interface{}
			vmap, ok = v.(map[string]interface{})
		}
		distot, ok2 := vmap["discount_total"].(float64)
		if couponCode != "" && lenDisc == i {
			if ok && ok2 {
				couponDiscount = distot
				totalDiscount = totalDiscount + distot
			}
		} else {
			binPromoName, _ = vmap["discount_name"].(string)
			if ok && ok2 {
				binPromoDiscount = binPromoDiscount + distot
				totalDiscount = totalDiscount + distot
			}

		}
	}
	discountResponse = &model.DiscountResponse{
		CouponCode:       couponCode,
		CouponDiscount:   helper.FloatToString(couponDiscount),
		BinPromo:         binPromoName,
		BinPromoDiscount: helper.FloatToString(binPromoDiscount),
		TotalDiscount:    helper.FloatToString(totalDiscount),
	}
	return discountResponse
}

func getNewDiscountSummary(cart *model.Cart) (discountResponse []model.DiscountDetail) {
	var totalDiscount float64 = 0
	arrDiscount := []model.DiscountDetail{}
	for _, v := range cart.Discounts {
		vmap, ok := v.(bson.M)
		if !ok {
			// var ok bool
			// var vmap map[string]interface{}
			vmap, ok = v.(map[string]interface{})
		}
		image := vmap["image"].(string)
		if image == ``{
			image = config.GetString(`default_images.voucher`)
		}
		discDetail := model.DiscountDetail{
			DiscountID:      vmap["discount_id"].(string),
			DiscountName:    vmap["discount_name"].(string),
			DiscountNominal: helper.FloatToString(vmap["discount_total"].(float64)),
			Image: image,
		}
		distot, ok2 := vmap["discount_total"].(float64)
		if ok && ok2 {
			totalDiscount = totalDiscount + distot
		}
		arrDiscount = append(arrDiscount, discDetail)
	}
	return arrDiscount
}

func RemoveCoupon(source, host, tls, userId, uniqueId, storeId, couponCode, glossary string) (*model.AddCouponResponse, error) {

	cart, err := service.RemoveDiscountRuleFromCart(userId, uniqueId, storeId, couponCode)
	if err != nil {
		return nil, err
	}
	dbHandler := service.NewDBHandler()
	dailySlotId := cart.DailySlotId
	deliveryServiceId := cart.DeliveryServiceId
	packageId := cart.PackageId
	if deliveryServiceId == `` {
		deliveryServiceId = helper.GetDefaultDeliveryServiceIdConfig()
	}
	deliveryService, err := dbHandler.GetDeliveryServiceById(deliveryServiceId)
	if err != nil {
		return nil, err
	}
	cart.DeliveryType = deliveryService.Attributes.ServiceType
	rs := service.ProcessDiscountRuleService(cart, couponCode)
	if rs["status"] == "1" {
		mongoSession, err := component.MongoSession("")
		if err != nil {
			return nil, err
		}
		defer mongoSession.Close()
		mongoCollection := component.CartsCollection(mongoSession, storeId)
		newcart := rs["cart"].(*model.Cart)
		update := bson.M{"modified_time": time.Now(), "items": newcart.Products, "discount_rule_applied": newcart.DiscountRuleApplied, "coupon": newcart.Coupon, "discounts": newcart.Discounts}
		err = mongoCollection.UpdateId(cart.Id, bson.M{"$set": update})
		if err != nil {
			return nil, errors.New("Updating the current cart failed")
		}
	}

	cartSum, total, _ := service.GetCartByProductidStoreid(userId, uniqueId, storeId, "")

	storeType := dbHandler.GetStoreType(storeId)
	deliveryFee, err := dbHandler.GetDeliveryFeeV2(deliveryServiceId, dailySlotId)
	if err != nil {
		return nil, err
	}
	if deliveryFee > 0 && deliveryService.Attributes.ServiceType == model.DELIVERY_MODE_SHIPPING {
		handlingFee, _ := service.GetHandlingFeeFromCart(cart)
		deliveryFeeTotal := int64(deliveryFee) + int64(handlingFee)
		cartSum.DeliveryFee = strconv.FormatInt(deliveryFeeTotal, 10)
	}
	if packageId != `` {
		pk, err := dbHandler.GetPackageById(packageId)
		if err != nil {
			return nil, err
		}
		cartSum.PackageFee = pk.Attributes.Price
	}
	response := &model.AddCouponResponse{}
	response.Data.Type = "update_cart"
	response.Data.ID = storeId
	response.Data.Attributes.Title = "Update the cart"
	response.Data.Attributes.StoreId = storeId
	response.Data.Attributes.Cart = cartSum
	response.Data.Attributes.FreeShipping = service.GetFreeShippingConfig(
		cart.Distance, total, storeType, glossary)
	response.Data.Attributes.Discount = getDiscountSummary(rs["cart"].(*model.Cart))
	response.Data.Attributes.NewDiscount = getNewDiscountSummary(rs["cart"].(*model.Cart))
	include := []interface{}{}
	params := map[string]string{
		`host`: host,
		`tls`: tls, 
	}
	cartItem, data := CartProductResponse(storeId, userId, uniqueId, glossary, params)
	if len(cartItem) > 0 && len(data) > 0 {
		response.Data.Relationships.Cart.Data = cartItem
		for _, d := range data {
			include = append(include, d)		
		}
	}
	response.Included = include
	return response, nil
}

func AddBinCode(source, host, tls, userId, uniqueId, storeId, binCode, glossary string, paymentMethodID, deliveryServiceId, dailySlotId string) (*model.AddCouponResponse, error) {

	var cart *model.Cart
	var err error
	var updateMsg string
	dbHandler := service.NewDBHandler()
	store, err := dbHandler.GetStoreById(storeId)
	if err != nil {
		return nil, errors.New("Can't find the store")
	}
	deliveryService, err := dbHandler.GetDeliveryServiceById(deliveryServiceId)
	if err != nil {
		return nil, err
	}
	deliveryMode := deliveryService.Attributes.ServiceType
	removeCoupon := true
	cart, err = service.ApplyCardNumberToCart(userId, uniqueId, storeId, binCode, paymentMethodID, deliveryMode, removeCoupon)
	if err != nil || cart == nil {
		cart, updateMsg, err = service.GetCartData(storeId, userId, uniqueId, false, false)
	}

	cartSum, total, _ := service.GetCartByProductidStoreid(userId, uniqueId, storeId, "")

	deliveryFee, err := dbHandler.GetDeliveryFeeV2(deliveryServiceId, dailySlotId)
	if err != nil {
		return nil, err
	}
	if deliveryFee > 0 && deliveryMode == model.DELIVERY_MODE_SHIPPING {
		handlingFee, _ := service.GetHandlingFeeFromCart(cart)
		deliveryFee = deliveryFee + handlingFee
		cartSum.DeliveryFee = strconv.FormatFloat(deliveryFee, 'f', 0, 64)
	}
	serviceFee := helper.GetServiceFeeConfig() 
	cartSum.ServiceFee = strconv.FormatFloat(serviceFee, 'f', 0, 64)
	response := &model.AddCouponResponse{}
	response.Data.Type = "update_cart"
	response.Data.ID = storeId
	response.Data.Attributes.Title = "Update the cart"
	response.Data.Attributes.Message = updateMsg
	response.Data.Attributes.StoreId = storeId
	response.Data.Attributes.Cart = cartSum
	response.Data.Attributes.FreeShipping = service.GetFreeShippingConfig(
		cart.Distance, total, store.Attributes.StoreType, glossary)
	response.Data.Attributes.Discount = getDiscountSummary(cart)
	response.Data.Attributes.NewDiscount = getNewDiscountSummary(cart)
	
	//totalPayment := service.GetCartTotal(cart, true)
	// convenienceFee := helper.CalculateConvenienceFee(int64(total), storeId)
	// totalPayment = totalPayment + float64(deliveryFee) + float64(convenienceFee) + serviceFee
	
	include := []interface{}{}
	params := map[string]string{
		`host`: host,
		`tls`: tls, 
	}
	cartItem, data := CartProductResponse(storeId, userId, uniqueId, glossary, params)
	if len(cartItem) > 0 && len(data) > 0 {
		response.Data.Relationships.Cart.Data = cartItem
		for _, d := range data {
			include = append(include, d)		
		}
	}
	response.Included = include
	// ListBanks := service.GetBanks(config.GetBool("payment.installment.show_all"), totalPayment)
	// items := []model.ItemData{}
	// for k := range ListBanks {
	// 	item := model.ItemData{}
	// 	item.ID = strconv.Itoa(k)
	// 	item.Type = "bank"

	// 	items = append(items, item)
	// }
	// BankInstallmentInc := service.GetBankInstallment(config.GetBool("payment.installment.show_all"), totalPayment)

	// response.Data.Relationships.Banks.Data = items
	// response.Included = BankInstallmentInc
	return response, nil
}

func GetCoupons(userId, uniqueId, storeId string) (model.VouchersResponse, error) {
	res := model.VouchersResponse{}
	dbHandler := service.NewDBHandler()
	cart, _, err := service.GetCartData(storeId, userId, uniqueId, false, false)
	if err != nil {
		return res, err
	}
	couponData, freeShipData, cashBackData, included, err := dbHandler.GetAllActiveCoupons(cart)
	if err != nil {
		return res, err
	}
	res.Data.Type = `coupons`
	res.Data.ID = helper.RandomString(6)
	res.Data.Attributes.Title = `Voucher`
	res.Data.Attributes.Message = ``
	res.Data.Attributes.StoreId = storeId
	res.Data.Relationships.CashBacks.Data = cashBackData
	res.Data.Relationships.Coupons.Data = couponData
	res.Data.Relationships.FreeShippings.Data = freeShipData
	res.Included = included
	return res, nil
}

func ReactivateCoupon(userId, uniqueId, storeID string) error{
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil
	}
	defer mongoSession.Close()

	storeIDint, _ := strconv.Atoi(storeID)

	//Include store id to switch cart if its a digital store
	mongoCollection := component.CartsCollection(mongoSession, storeID)
	filter := bson.M{"customer_id": userId, "store_id": storeIDint}
	if userId == "1" {
		filter["uniqueid"] = uniqueId
	}

	cart := &model.Cart{}
	cartDocErr := mongoCollection.Find(filter).One(&cart)
	if cartDocErr != nil && cartDocErr != mgo.ErrNotFound {
		return nil
	} else if cartDocErr == mgo.ErrNotFound {
		return nil
	}
	if cart.Coupon == "" {
		return nil
	}
	service.ReactiveCoupon(userId, cart.Coupon, *cart)
	return nil
}