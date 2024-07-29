package repository

import (
	"fmt"
	"net/http"
	"strconv"
	"time"

	"errors"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
	config "github.com/spf13/viper"
	"gopkg.in/mgo.v2"
	"gopkg.in/mgo.v2/bson"
)

func AddShoppingListToCart(source, hosturl, storeId, shoppingListId, quantity, userId, uniqueId, glossary, tls string) (*model.ProductOnCartResponse, error) {

	shoppingListDetail, err := ShoppinglistGetDetail(hosturl, userId, shoppingListId)
	if err != nil {
		return nil, err
	}

	response := &model.ProductOnCartResponse{}
	response.Data.Type = "add_to_cart"
	response.Data.ID = storeId
	response.Data.Attributes.Title = "Add product to cart"
	response.Data.Attributes.StoreId = storeId
	response.Data.Relationships.Products.Data = []model.ItemData{}
	response.Included = []interface{}{}
	dailySlot := ``
	deliverySetviceId := ``
	params := map[string]string{
		`host`: hosturl,
		`tls`: tls, 
	}
	for _, val := range shoppingListDetail.Data.Relationships.Product.Data {
		if val.Type == "product" {
			productId := val.ID

			addProductToCartResult, err := AddProductToCart(source, storeId, productId, quantity, userId, uniqueId, glossary, deliverySetviceId, dailySlot, params)
			if err != nil {
				productItem := model.ItemData{
					Type: "product",
					ID:   productId,
				}
				response.Data.Relationships.Products.Data = append(response.Data.Relationships.Products.Data, productItem)

				cartIncluded := model.CartIncluded{}
				cartIncluded.Type = "product"
				cartIncluded.Id = productId
				cartIncluded.Attributes.Title = ""
				cartIncluded.Attributes.Status = "401"
				cartIncluded.Attributes.Message = err.Error()
				cartIncluded.Attributes.Quantity = "0"
				cartIncluded.Attributes.MaxQuantity = "0"
				response.Included = append(response.Included, cartIncluded)
			} else {
				for _, val := range addProductToCartResult.Data.Relationships.Products.Data {
					response.Data.Relationships.Products.Data = append(response.Data.Relationships.Products.Data, val)

				}

				for _, val := range addProductToCartResult.Included {
					response.Included = append(response.Included, val)
				}
				response.Data.Attributes.Cart = addProductToCartResult.Data.Attributes.Cart
			}
		}
	}

	return response, nil
}


func AddProductToCart(source, storeId, productId, quantity, userId, uniqueId, glossary, dServiceId, dailySlotId string, param map[string]string) (*model.ProductOnCartResponse, error) {
	if dServiceId == ``{
		dServiceId = helper.GetDefaultDeliveryServiceIdConfig()
	}
	dbHandle := service.NewDBHandler()
	deliveryService, err := dbHandle.GetDeliveryServiceById(dServiceId)
	if err != nil {
		return nil, err
	}
	// storing these data in cart because delete cart api does not allow slot parameters
	extraParams := map[string]interface{}{
		`slot_data`: map[string]string{
			`delivery_service_id`: dServiceId,
			`daily_slot_id`: dailySlotId,
		},
	}
	product, addedQty, err := service.Add2Cart(source, storeId, productId, quantity, userId, uniqueId, extraParams)
	if err != nil {
		return nil, err
	}
	
	deliveryMode := deliveryService.Attributes.ServiceType
	cart := &model.Cart{}
	cart, _, _ = service.GetCartData(storeId, userId, uniqueId, false, false)
    if userId != "1" && userId != "0" {
        createRequestOrder := false
        paymentMethodID := cart.PaymentMethodId
        couponCode := ""
        cart, err = service.ApplyDiscountRuleToCart(userId, uniqueId, storeId, couponCode, paymentMethodID, deliveryMode, createRequestOrder)
        if err != nil {
            return nil, err
        }
    }
	cartSum, total, _ := service.GetCartByProductidStoreid(userId, uniqueId, storeId, productId)
	storeType := dbHandle.GetStoreType(storeId)
	var deliveryFee float64
	deliveryFee, _ = dbHandle.GetDeliveryFeeV2(dServiceId, dailySlotId)
	if deliveryFee > 0 && deliveryMode == `shipping`{
		handlingFee, _ := service.GetHandlingFeeFromCart(cart)
		totaldeliveryFee := int64(deliveryFee) + int64(handlingFee)
		cartSum.DeliveryFee = strconv.FormatInt(totaldeliveryFee, 10)
	}

	response := &model.ProductOnCartResponse{}
	response.Data.Type = "update_cart"
	response.Data.ID = storeId
	response.Data.Attributes.Cart = cartSum
	response.Data.Attributes.FreeShipping = service.GetFreeShippingConfig(
		cart.Distance, total, storeType, glossary)
	if userId != "0" && userId != "1" {
		response.Data.Attributes.Discount = getDiscountSummary(cart)
		response.Data.Attributes.NewDiscount = getNewDiscountSummary(cart)
	}
	response.Data.Attributes.Title = "Update product to cart"
	response.Data.Attributes.StoreId = storeId

	productItemSlice := []model.ItemData{
		{
			Type: "product",
			ID:   product[`id`].(string),
		},
	}
	include := []interface{}{}
	cartIncluded := model.CartIncluded{}
	cartIncluded.Type = "product"
	cartIncluded.Id = product[`id`].(string)
	cartIncluded.Attributes.Title = product[`title`].(string)
	cartIncluded.Attributes.Status = "200"
	cartIncluded.Attributes.Message = "Success update Product to Cart."
	cartIncluded.Attributes.Quantity = addedQty
	cartIncluded.Attributes.MaxQuantity = service.GetProductMaxQuantity(product)
	
	// cartIncludedSlice := []model.CartIncluded{}
	include = append(include, cartIncluded)
	response.Data.Relationships.Products.Data = productItemSlice
	cartItem, data := CartProductResponse(storeId, userId, uniqueId, glossary, param)
	if len(cartItem) > 0 && len(data) > 0 {
		response.Data.Relationships.Cart.Data = cartItem
		for _, d := range data {
			include = append(include, d)		
		}
	}
	response.Included = include

	return response, nil
}

func DeleteProduct(storeId, productId, userId, uniqueId, glossary string, params map[string]string) (*model.ProductOnCartResponse, error) {

	storeIdInt, err := strconv.Atoi(storeId)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("invalid parameter Store ID: %v", storeId))
	}

	productIdInt, err := strconv.Atoi(productId)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("'product_id' is not numeric: %v", productId))
	}

	// Load the product
	// @todo: following few lines for loading the product should be moved to product repository
	adapter, err := service.GetProdSrcAdapter()
	if err != nil {
		return nil, err
	}
	productDocument, err := adapter.GetByID(productIdInt)
	if err != nil {
		return nil, errors.New(fmt.Sprintf("product with id:%s can not be found", productId))
	}

	product := productDocument.Attributes

	// Validation if store id from the request matches product's real store id
	if val, found := product["store_id"].(string); !found || val != storeId {
		return nil, errors.New(fmt.Sprintf("Product's store id doesn't match with store id from request"))
	}

	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, err
	}
	defer mongoSession.Close()

	filter := bson.M{"customer_id": userId, "store_id": storeIdInt}
	if userId == "1" {
		filter["uniqueid"] = uniqueId
	}

	cart := &model.Cart{}
	mongoCollection := component.CartsCollection(mongoSession)
	cartDocErr := mongoCollection.Find(filter).One(&cart)
	if cartDocErr != nil && cartDocErr != mgo.ErrNotFound {
		return nil, cartDocErr
	} else if cartDocErr == mgo.ErrNotFound { // Cart doesn't exists
		return nil, errors.New("Cart was not found.")
	}

	if _, ok := (*cart).Products[productId]; !ok { // If product does not exists in the cart
		return nil, errors.New("Product was not found on the cart.")
	}

	delete((*cart).Products, productId)
	cart.ModifiedTime = time.Now()

	if len((*cart).Products) == 0 { // Remove the cart if not product is left on the cart
		err = mongoCollection.RemoveId((*cart).Id)
	} else { // Only remove the product
		err = mongoCollection.UpdateId((*cart).Id, bson.M{"$set": bson.M{"modified_time": cart.ModifiedTime}, "$unset": bson.M{"items." + productId: ""}})
	}

	if err != nil {
		return nil, err
	}
	service.RemoveDiscountRuleFromCart(userId, uniqueId, storeId, cart.Coupon)

	createRequestOrder := false
	paymentMethodID := ""
	couponCode := ""
	dbHandler := service.NewDBHandler()
	deliveryServiceId := cart.DeliveryServiceId
	if deliveryServiceId == ``{
		deliveryServiceId = helper.GetDefaultDeliveryServiceIdConfig()
	}
	deliveryService, err := dbHandler.GetDeliveryServiceById(deliveryServiceId)
	if err != nil {
		return nil, err
	}
	deliveryMode := deliveryService.Attributes.ServiceType
	if len((*cart).Products) != 0 {
		paymentMethodID = cart.PaymentMethodId
		cart, err = service.ApplyDiscountRuleToCart(userId, uniqueId, storeId, couponCode, paymentMethodID, deliveryMode, createRequestOrder)
		if err != nil {
			return nil, err
		}
	}
	cartSum, total, _ := service.GetCartByProductidStoreid(userId, uniqueId, storeId, productId)
	storeType := dbHandler.GetStoreType(storeId)
	var deliveryFee float64
	dailySlotId := cart.DailySlotId
	deliveryFee, err = dbHandler.GetDeliveryFeeV2(deliveryServiceId, dailySlotId)
	if deliveryFee > 0 && deliveryMode == model.DELIVERY_MODE_SHIPPING {
		handlingFee, _ := service.GetHandlingFeeFromCart(cart)
		totalDeliveryFee := int64(deliveryFee) + int64(handlingFee)
		cartSum.DeliveryFee = strconv.FormatInt(totalDeliveryFee, 10)
	}

	response := &model.ProductOnCartResponse{}
	response.Data.Type = "update_cart"
	response.Data.ID = storeId
	response.Data.Attributes.Cart = cartSum
	response.Data.Attributes.FreeShipping = service.GetFreeShippingConfig(
		cart.Distance, total, storeType, glossary)
	response.Data.Attributes.Discount = getDiscountSummary(cart)
	response.Data.Attributes.NewDiscount = getNewDiscountSummary(cart)
	response.Data.Attributes.Title = "Update product to cart"
	response.Data.Attributes.StoreId = storeId

	productItemSlice := []model.ItemData{
		{
			Type: "product",
			ID:   product[`id`].(string),
		},
	}
	include := []interface{}{}
	cartIncluded := model.CartIncluded{}
	cartIncluded.Type = "product"
	cartIncluded.Id = product[`id`].(string)
	cartIncluded.Attributes.Title = product[`title`].(string)
	cartIncluded.Attributes.Status = "200"
	cartIncluded.Attributes.Message = "Success delete Product to Cart."
	cartIncluded.Attributes.Quantity = "0"
	include = append(include, cartIncluded)
	response.Data.Relationships.Products.Data = productItemSlice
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

func CartStoreActive(userId, uniqueId string) (*model.GetActiveStoreResponse, error) {
	if userId == "" || uniqueId == "" {
		return nil, errors.New("invalid userId or uniqueId")
	}

	response := &model.GetActiveStoreResponse{}
	response.Data.Type = "active_stores"
	timeID := int(time.Now().Unix())
	response.Data.ID = strconv.Itoa(timeID)
	response.Data.Attributes.Title = "Shopping List"
	rows, err := service.NewDBHandler().CartStoreActive(userId, uniqueId)
	if err != nil {
		return nil, errors.New(err.Error())
	}

	if len(rows) > 0 {
		response.Data.Relationships.Stores.Data = CartStoreActiveTransformer(rows)
		response.Included = CartStoreActiveIncludedTransformer(rows)
	} else {
		response.Data.Relationships.Stores.Data = make([]model.ItemData, 0)
		response.Included = make([]model.DataIncludedGetActiveStoreResponse, 0)
	}
	return response, nil
}

func CartStoreActiveTransformer(rows []*model.ActiveStoreCartRows) []model.ItemData {
	var rsX []model.ItemData
	for _, v := range rows {
		x := model.ItemData{
			Type: "store",
			ID:   v.ID,
		}
		rsX = append(rsX, x)
	}
	return rsX
}

func CartStoreActiveIncludedTransformer(rows []*model.ActiveStoreCartRows) []model.DataIncludedGetActiveStoreResponse {
	var rsX []model.DataIncludedGetActiveStoreResponse
	for _, v := range rows {
		x := model.DataIncludedGetActiveStoreResponse{
			Type: "store",
			ID:   v.ID,
			Attributes: model.DataIncludedGetActiveStoreResponseAttribute{
				Image:     v.Image,
				StoreName: v.StoreName,
				StoreType: v.StoreType,
				Latitude:  v.Latitude,
				Longitude: v.Longitude,
				Items:     v.Items,
			},
		}
		rsX = append(rsX, x)
	}
	return rsX
}

func CartDeleteByStoreID(storeId, userId, uniqueId string) (*model.SuccessResponse, error) {
	if userId == "" || uniqueId == "" {
		return nil, errors.New("invalid userId or uniqueId")
	}

	err := service.CartDeleteByStoreID(storeId, userId, uniqueId)
	if err != nil {
		return nil, errors.New(err.Error())
	}

	response := &model.SuccessResponse{}
	response.Data.Type = `success`
	response.Data.ID = storeId
	response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
	response.Data.Attributes.Title = "Success"
	response.Data.Attributes.Message = "Success delete cart."

	return response, nil
}

func CartGetDetailByStoreID(storeId, userId, uniqueId, glossary string, params map[string]string, kickDiscount bool) (*model.DetailCartResponse, error) {
	// get cart data
	cart, cartUpdateMsg, err := service.GetCartData(storeId, userId, uniqueId, kickDiscount, false)
	if err != nil && err != mgo.ErrNotFound {
		return nil, err
	} else if err == mgo.ErrNotFound {
		return nil, errors.New("Cart was not found.")
	}
	
	res := &model.DetailCartResponse{}
	res.Data.Type = "cart_items"
	res.Data.ID = userId

	pcData, includedData, total, totalQty, _ := service.GetCartIncluded(cart, params)
	dailySlotId := cart.DailySlotId
	deliveryServiceId := cart.DeliveryServiceId
	dbHandler := service.NewDBHandler()
	storeType := dbHandler.GetStoreType(storeId)
	var totalDeliveryFee int64
	deliveryFee, _ := dbHandler.GetDeliveryFeeV2(deliveryServiceId, dailySlotId)
	if deliveryFee > 0 {
		handlingFee, _ := service.GetHandlingFeeFromCart(cart)
		totalDeliveryFee = int64(deliveryFee) + int64(handlingFee)
	}
	serviceFee := helper.GetServiceFeeConfig()
	res.Data.Attributes.FreeShipping = service.GetFreeShippingConfig(
		cart.Distance, total, storeType, glossary)
	res.Data.Attributes.Quantity = strconv.Itoa(totalQty)
	res.Data.Attributes.StoreID = storeId
	res.Data.Attributes.Message = cartUpdateMsg
	res.Data.Attributes.Pricing.Currency = helper.GetCurrencyText()
	res.Data.Attributes.Pricing.SubTotal = helper.FloatToString(total, 0)
	res.Data.Attributes.ConvenienceFee = helper.CalculateConvenienceFee(int64(total), storeId)
	res.Data.Attributes.Discount = getDiscountSummary(cart)
	res.Data.Attributes.NewDiscount = getNewDiscountSummary(cart)
	res.Data.Attributes.DeliveryFee = strconv.FormatInt(totalDeliveryFee, 10)
	res.Data.Attributes.ServiceFee = strconv.FormatFloat(serviceFee, 'f', 0, 64)
	res.Data.Relationships.ParentCategory.Data = pcData
	
	res.Data.Attributes.PromotionQualifier = cart.PromotionQualifier

	res.Included = includedData

	return res, nil
}

// function for setting shipping caption
func SetShipText(total float64, glossary string) string {
	var stat string
	if total > 0 && total < config.GetFloat64("checkout.review.delivery_cost.default.default.free_above") {
		stat = "cheap"
	} else {
		stat = "expensive"
	}

	// when the total amount is 0
	if total == 0 {
		return ""
	}

	redisHandler := service.NewRedisHandler(component.RedisClient("master"))
	var ShipText map[string]map[string]string = map[string]map[string]string{
		"en": {
			"cheap":     redisHandler.Translate(`checkout_non_free_shipping`, false, "en"),
			"expensive": redisHandler.Translate(`checkout_get_free_shipping`, false, "en"),
		},
		"id": {
			"cheap":     redisHandler.Translate(`checkout_non_free_shipping`, false, "id"),
			"expensive": redisHandler.Translate(`checkout_get_free_shipping`, false, "id"),
		},
	}

	return ShipText[glossary][stat]
}

func AddToCartBySoNumber(source, hosturl, storeId, SoNumber, quantity, userId, deviceId, glossaryId, tls string) (*model.ProductOnCartResponse, error) {

	orderDetailProducts, err := service.NewDBHandler().GetDetailOrderProducts(SoNumber)
	if err != nil {
		return nil, err
	}

	response := &model.ProductOnCartResponse{}
	response.Data.Type = "add_to_cart"
	response.Data.ID = storeId
	response.Data.Attributes.Title = "Add product to cart"
	response.Data.Attributes.StoreId = storeId
	response.Data.Relationships.Products.Data = []model.ItemData{}
	response.Included = []interface{}{}
	dailySlot := ``
	deliverySetviceId := ``
	params := map[string]string{
		`host`: hosturl,
		`tls`: tls, 
	}
	for _, val := range orderDetailProducts {

		addProductToCartResult, err := AddProductToCart(source, storeId, val, quantity, userId, deviceId, glossaryId, deliverySetviceId, dailySlot, params)
		if err != nil {
			productItem := model.ItemData{
				Type: "product",
				ID:   val,
			}
			response.Data.Relationships.Products.Data = append(response.Data.Relationships.Products.Data, productItem)

			cartIncluded := model.CartIncluded{}
			cartIncluded.Type = "product"
			cartIncluded.Id = val
			cartIncluded.Attributes.Title = ""
			cartIncluded.Attributes.Status = "401"
			cartIncluded.Attributes.Message = err.Error()
			cartIncluded.Attributes.Quantity = "0"
			response.Included = append(response.Included, cartIncluded)
		} else {
			response.Data.Relationships.Products.Data = append(response.Data.Relationships.Products.Data, addProductToCartResult.Data.Relationships.Products.Data...)
			response.Included = append(response.Included, addProductToCartResult.Included...)
		}
		response.Data.Attributes.Cart = addProductToCartResult.Data.Attributes.Cart
	}

	return response, nil
}

func AddDigitalProductToCart(source, storeId, productId, quantity, digitalNumber, digitalType, userId, uniqueId, glossary string) error {

	if err := service.CartDeleteByUserID(storeId, userId, uniqueId); err != nil {
		return err
	}

	digitalExtras := helper.SetDigitalCartExtras(digitalType, digitalNumber)
	_, _, err := service.Add2Cart(source, storeId, productId, quantity, userId, uniqueId, digitalExtras)
	if err != nil {
		return err
	}
	return nil
}

func CartUpdateCheckout(source, host, tls, userId, uniqueId, storeId, glossary, packageId, deliveryServiceId, dailySlotId string) (*model.CartCheckoutUpdateResponse, error){
	var cart *model.Cart
	var err error
	var updateMsg string

	store, err := service.NewDBHandler().GetStoreById(storeId)
	if err != nil {
		return nil, errors.New("can't find the store")
	}
	dbHandler := service.NewDBHandler()
	if deliveryServiceId == ``{
		deliveryServiceId = helper.GetDefaultDeliveryServiceIdConfig()
	}
	deliveryService, err := dbHandler.GetDeliveryServiceById(deliveryServiceId)
	if err != nil {
		return nil, err
	}
	if deliveryService.Attributes.HasSlot == `1` && dailySlotId == `` {
		return nil, errors.New(`delivery slot is missing`)
	}
	deliveryMode := deliveryService.Attributes.ServiceType
	cart, updateMsg, err = service.GetCartData(storeId, userId, uniqueId, true, false)
	if err != nil {
		return nil, errors.New(`cart not found`)
	}
	
	paymentMethodID := cart.PaymentMethodId
	if paymentMethodID == `` {
		paymentMethodID = helper.GetDefaultPaymentMethodIdConfig()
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

	newcart, err1 := service.ApplyCardNumberToCart(userId, uniqueId, storeId, "", paymentMethodID, deliveryMode, false)
	if err1 == nil {
		cart = newcart
	}

	cartSum, total, _ := service.GetCartByProductidStoreid(userId, uniqueId, storeId, "")

	deliveryFee, err := dbHandler.GetDeliveryFeeV2(deliveryServiceId, dailySlotId)
	if err != nil {
		return nil, err
	}
	if deliveryFee > 0 && deliveryService.Attributes.ServiceType == model.DELIVERY_MODE_SHIPPING {
		handlingFee, _ := service.GetHandlingFeeFromCart(cart)
		deliveryFeeTotal := int64(deliveryFee) + int64(handlingFee)
		cartSum.DeliveryFee = strconv.FormatInt(deliveryFeeTotal, 10)
	}
	serviceFee := helper.GetServiceFeeConfig()	
	cartSum.ServiceFee = strconv.FormatFloat(serviceFee, 'f', 0, 64)
	//var packagePrice float64
	if packageId != `` {
		pk, err := dbHandler.GetPackageById(packageId)
		if err != nil {
			return nil, err
		}
		cartSum.PackageFee = pk.Attributes.Price
		// packagePrice, _ = strconv.ParseFloat(pk.Attributes.Price, 64)
	}

	response := &model.CartCheckoutUpdateResponse{}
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
	// totalPayment := service.GetCartTotal(cart, true)
	// convenienceFee := helper.CalculateConvenienceFee(int64(totalPayment), storeId)
	//totalPayment = totalPayment + float64(deliveryFee) + packagePrice + serviceFee + float64(convenienceFee)

	// ListBanks := service.GetBanks(config.GetBool("payment.installment.show_all"), totalPayment)
	// items := []model.ItemData{}
	// for k := range ListBanks {
	// 	item := model.ItemData{}
	// 	item.ID = strconv.Itoa(k)
	// 	item.Type = "bank"

	// 	items = append(items, item)
	// }
	// BankInstallmentInc := service.GetBankInstallment(config.GetBool("payment.installment.show_all"), totalPayment)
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