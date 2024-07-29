package repository

import (
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
	"github.com/spf13/viper"
	config "github.com/spf13/viper"
	mgo "gopkg.in/mgo.v2"
)

func GetAvailablePaymentMethods(storeId, deliveryTimeID, deliveryType, userId, uniqueId, clientId string, clientVersion string, params map[string]string) (*model.ListPaymentResponse, error) {
	// get cart data
	cart, updateMsg, err := service.GetCartData(storeId, userId, uniqueId, false, false)
	if err != nil && err != mgo.ErrNotFound {
		return nil, err
	} else if err == mgo.ErrNotFound {
		return nil, errors.New("Cart was not found.")
	}

	// get total amount of cart
	var paymentData []model.ItemData
	var deliveryCost int64
	var payment []model.ListPaymentIncluded
	var store *model.Store

	totalWithoutDiscount := service.GetCartTotal(cart, false)
	totalDiscount := service.GetCartDiscount(cart)

	res := &model.ListPaymentResponse{}

	convenienceFee := helper.CalculateConvenienceFee(int64(totalWithoutDiscount), storeId)
	newDBHandler := service.NewDBHandler()
	store, err = newDBHandler.GetStoreById(storeId)
	if err != nil {
		return nil, errors.New(err.Error())
	}
	if deliveryType == `shipping` {
		deliveryCost, _ = helper.CalculateDeliveryCost(int64(totalWithoutDiscount), store.Attributes.StoreType, 0) // XXX we don't care about the exact shipping here, max is good enough
		handlingFee, _ := service.GetHandlingFeeFromCart(cart)
		deliveryCost = deliveryCost + int64(handlingFee)
	}
	serviceFee := helper.GetServiceFeeConfig()
	total := totalWithoutDiscount + float64(convenienceFee) + float64(deliveryCost) + serviceFee - totalDiscount
	BankInstallmentInc := service.GetBankInstallment(config.GetBool("payment.installment.show_all"), total)

	//XXX:totalWithoutDiscount below can be changed with any other amount if required
	err = checkOrderLimit(store.Attributes.StoreType, deliveryType, totalWithoutDiscount)
	if err != nil {
		return nil, err
	}
	
	if deliveryType == `shipping` {
		payment, err = service.NewDBHandler().GetAvailableShippingPaymentMethods(storeId, deliveryTimeID, clientId, clientVersion, total)

		if err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "Register", strconv.Itoa(int(total)))
			return nil, errors.New("Failed to get payment method data.")
		}

		for _, pay := range payment {
			if pay.ID == strconv.Itoa(model.PAYMENT_BY_OVO) && !config.GetBool("mmpayment.enabled") {
				continue
			}
			paymentData = append(paymentData, model.ItemData{Type: "payment_method", ID: pay.ID})
		}

	} else if deliveryType == `pickup` {
		payment, err = service.NewDBHandler().GetAvailablePickupPaymentMethods(storeId, deliveryTimeID, clientId, clientVersion, total)
		if err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "Register", strconv.Itoa(int(total)))
			return nil, errors.New("Failed to get payment method data.")
		}

		for _, pay := range payment {
			if pay.ID == strconv.Itoa(model.PAYMENT_BY_OVO) && !config.GetBool("mmpayment.enabled") {
				continue
			}
			paymentData = append(paymentData, model.ItemData{Type: "payment_method", ID: pay.ID})
		}

	} else if deliveryType == model.DIGITAL_DELIVERY_TYPE {
		if helper.IsDigitalStore(storeId) {
			payment, err = service.NewDBHandler().GetAvailableDigitalPaymentMethods(storeId, clientId, clientVersion, total)

			if err != nil {
				helper.Log(helper.InfoLevelLog, err.Error(), "Register", strconv.Itoa(int(total)))
				return nil, errors.New("Failed to get payment method data.")
			}

			for _, pay := range payment {
				if pay.ID == strconv.Itoa(model.PAYMENT_BY_OVO) && !config.GetBool("mmpayment.enabled"){
					continue
				}
				paymentData = append(paymentData, model.ItemData{Type: "payment_method", ID: pay.ID})
			}
		}
	}

	res.Data.Type = "list_payment_methods"
	res.Data.ID = helper.RandomString(10)
	res.Data.Attributes.Title = "List Payment Methods"
	res.Data.Attributes.Message = updateMsg
	res.Data.Relationships.Payment.Data = paymentData
	res.Included = append(payment, BankInstallmentInc...)

	return res, nil
}

//@TO-DO: refactor checkout review, move logic & data call to service!
func GetReview(storeId, userId, uniqueId, glossaryId, currentVersion string, distance int, params map[string]string) (*model.GetReviewResponse, error) {
	// get cart data
	cart, cartUpdated, err := service.GetCartData(storeId, userId, uniqueId, true, false)
	if err != nil && err != mgo.ErrNotFound {
		return nil, err
	} else if err == mgo.ErrNotFound {
		return nil, errors.New("cart was not found")
	}
	newDBHandler := service.NewDBHandler()
	store, err := newDBHandler.GetStoreById(storeId)
	if err != nil {
		return nil, errors.New("can't find the store")
	}
	// update the distance received from app to MongoDB
	if err := service.SetCurrentCartDistance(cart.Id, distance, store.Attributes.StoreType); err != nil {
		return nil, err
	}

	address, err := newDBHandler.GetAddressByID(params[`address_id`], false)
	if err != nil {
		return nil, err
	}
	createRequestOrder := false
	couponCode := ""
	defaultPMId := viper.GetString(`checkout.review.default_payment_method`)
	if err := service.SetCurrentCartPaymentMethod(cart.Id, defaultPMId); err != nil {
		return nil, err
	}

	deliveryMode := model.DELIVERY_MODE_SHIPPING // Default delivery method will be expres shipping
	defaultDeliveryService := helper.GetDefaultDeliveryServiceIdConfig()
	if err := service.SetCartDeliveryService(cart.Id, defaultDeliveryService, ``, deliveryMode); err != nil {
		return nil, err
	}
	newcart, err := service.ApplyDiscountRuleToCart(userId, uniqueId, storeId, couponCode, defaultPMId, deliveryMode, createRequestOrder)
	if err == nil {
		cart = newcart
	}
	// update the distance received from app to the loaded Cart object as well
	cart.Distance = distance
	cart.PaymentMethodId = defaultPMId
	// Collect product and category data
	// Get master code
	redisHandler := service.NewRedisHandler(component.RedisClient("master"))
	master_code, err := redisHandler.GetHyperCodeCategory()
	if err != nil {
		return nil, err
	}
	tls := false
	if params["tls"] == "1" {
		tls = true
	}
	// prepare response
	includedData := []interface{}{}
	// parse cart.Products
	var (
		total    float64
		totalQty int
		handlingFee float64
	)
	
	hyperParentCatID := config.GetInt("parent_category_id")
	parentCat := make(map[string]string)
	parentCatProd := make(map[string][]string)
	productCatIds := []string{}
	productBrandIds := []string{}
	cartProducts := []string{}
	for prodID, val := range cart.Products {
		var thumb string
		price, _ := val["price"].(float64)
		qty, _ := val["qty"].(string)
		intQty, _ := strconv.Atoi(qty)

		detail, _ := val["productdetail"].(map[string]interface{})
		cat_ids, _ := detail["category_ids"].([]interface{})
		cat_names, _ := detail["category_names"].([]interface{})
		attributes, _ := detail["attribute_ids"].([]interface{})
		images, iok := detail["images"].([]interface{})
		if iok && len(images) > 0 {
			thumb, _ = images[0].(string)
		}
		basePrice, _ := strconv.ParseFloat(detail["normal_price"].(string), 64)
		// effectivePrice, found := detail["effective_price"].(float64)
		// if !found {
		// 	effectivePrice, _ = strconv.ParseFloat(detail["effective_price"].(string), 64)
		// }
		brandName, _ := detail["brand_name"].(string)
		productCatIds = append(productCatIds, detail["category_id"].(string))
		productBrandIds = append(productBrandIds, detail["brand_id"].(string))
		cartProducts = append(cartProducts, prodID)
		// getting the parent categories
		var (
			n     int
			idx   int
			nName string
		)
		for k, cid := range cat_ids {
			fcid, _ := strconv.Atoi(cid.(string))
			if k == 0 {
				n = fcid
			}

			// check the smaller and not the parent cat of hyper
			if fcid < n && fcid != hyperParentCatID {
				n = fcid
				idx = k
			}
		}
		for l, cname := range cat_names {
			scname, _ := cname.(string)
			if l == idx {
				nName = scname
				continue
			}
		}
		// create the map
		str_n := strconv.Itoa(int(n))
		if _, ok := parentCat[str_n]; !ok {
			parentCat[str_n] = nName
		}

		var (
			attrCode float64
		)
		for i, attr := range attributes {
			if i == 0 {
				flattr, _ := attr.(float64)
				attrCode = flattr
			}
		}
		strAttrCode := strconv.Itoa(int(attrCode))
		variantValue := "-"
		if _, ok := detail["attribute_"+strAttrCode+"_value"]; ok {
			attrVal, _ := detail["attribute_"+strAttrCode+"_value"].(string)
			variantValue = attrVal
		}
		// append the data into parent category product
		parentCatProd[str_n] = append(parentCatProd[str_n], prodID)

		flQty, _ := strconv.ParseFloat(qty, 64)
		sbTotal := flQty * price
		totalQty += intQty

		handlingFee += (detail["handling_fee"].(float64) * flQty)
		totalBasePrice := basePrice * flQty
		// totalPrice := price * flQty
		
		productIncluded := model.GetReviewResponseIncludedProduct{
			Type: "cart_product",
			ID:   prodID,
			Links: model.Links{
				Self: helper.GetProductURL(prodID, params["host"], tls),
			},
		}
		promotionDiscounts, _ := val["discounts"].(map[string]interface{})
		promotionDiscAmount := 0.0
		itemDiscounts := []model.DiscountDetail{}
		for _, proDis := range promotionDiscounts {
			disc := proDis.(map[string]interface{})
			discountAmount := disc[`total_discount`].(float64)
			itemDiscounts = append(itemDiscounts, model.DiscountDetail{
				DiscountID: disc[`discount_id`].(string),
				DiscountName: disc[`discount_name`].(string),
				DiscountNominal: helper.FloatToString(discountAmount, 2),
			})
			promotionDiscAmount =  promotionDiscAmount + discountAmount
		}
		// totalPrice = totalPrice - promotionDiscAmount
		sbTotal = sbTotal - promotionDiscAmount
		total += sbTotal
		priceDiscount := helper.GetDiscount(totalBasePrice, sbTotal)

		productIncluded.Attributes.DiscountApplied = itemDiscounts
		productIncluded.Attributes.Title = val["variant_title"].(string)
		productIncluded.Attributes.VariantName = variantValue
		productIncluded.Attributes.ThumbnailUrl = thumb
		productIncluded.Attributes.Quantity = qty
		productIncluded.Attributes.Pricing = model.Pricing{
			Currency:       helper.GetCurrencyText(),
			BasePrice:      helper.FloatToString(totalBasePrice, 2),
			EffectivePrice: helper.FloatToString(price, 2),
			Discount:       helper.FloatToString(priceDiscount, 2),
			SubTotal:       helper.FloatToString(sbTotal, 2),
		}
		productIncluded.Attributes.Flash = service.GetFlashDetail(detail)
		productIncluded.Attributes.MaxQuantity = service.GetProductMaxQuantity(detail)    
		productIncluded.Attributes.BrandName = brandName
		productIncluded.Attributes.CategoryName = cat_names[0].(string)
		
		includedData = append(includedData, productIncluded)
	}

	parentCategoryData := []model.ItemData{}
	for pID := range parentCat {
		parentCategoryData = append(parentCategoryData, model.ItemData{Type: "parent_category", ID: pID})
	}
	for pID, names := range parentCatProd {
		prodData := []model.ItemData{}
		for _, name := range names {
			prodData = append(prodData, model.ItemData{Type: "cart_product", ID: name})
		}

		code := helper.GetHyperCategoryCode(master_code[pID])

		parentCategoryIncluded := model.GetReviewResponseIncludedParentCategory{}
		parentCategoryIncluded.Type = "parent_category"
		parentCategoryIncluded.ID = pID
		parentCategoryIncluded.Attributes.Title = parentCat[pID]
		parentCategoryIncluded.Attributes.Code = code
		parentCategoryIncluded.Relationships.Products.Data = prodData

		includedData = append(includedData, parentCategoryIncluded)
	}

	// END OF collect product and category data
	serviceItemData := []model.ItemData{}
	includeServiceSlots := []model.DeliveryServiceInclude{}
	now := time.Now()
	ds, err := newDBHandler.GetDeliveryServices()
	if err != nil {
		return nil, errors.New("delivery service not available")
	}
	var deliveryPrice int64 = 0
	for _ , deliveryService := range ds {
		serviceItemData = append(serviceItemData, model.ItemData{
			Type: `delivery_service`,
			ID: deliveryService.Id,
		})
		includeDailySlots := []model.DeliveryServiceInclude{}
		redisK := deliveryService.Attributes.Tag+`_display_msg`
		displayMsg := redisHandler.Translate(redisK, false, glossaryId)
		if displayMsg == `` || displayMsg == redisK {
			displayMsg = deliveryService.Attributes.DisplayMsg
		}
		serviceIncluded :=  model.DeliveryServiceInclude {
			Type: `delivery_service`,
			Id: deliveryService.Id,
			Attributes: model.GetReviewResponseIncludedDeliveryTimeAttributes{
				Title: deliveryService.Attributes.Title,
				Image: deliveryService.Attributes.Image,
				DispayMsg: displayMsg,
				HasSlots: deliveryService.Attributes.HasSlot,
				IsDefault: deliveryService.Attributes.IsDefault,
				Label: deliveryService.Attributes.Tag,
			},
		}
		if deliveryService.Id == defaultDeliveryService {
			dp, err := newDBHandler.GetDeliveryFeeV2(deliveryService.Id, ``)
			if err != nil {
				helper.Log(2, err.Error(), `GetDeliveryFeeV2`, "checkout review")
				return nil, errors.New("delivery service not found")
			}
			deliveryPrice = int64(dp)
		}
		if deliveryService.Attributes.HasSlot == "1" {
			if deliveryService.Attributes.Tag == `nextday` {
				slotData := []model.ItemData{}
				slots, _ := newDBHandler.GetNextDaySlots(storeId, deliveryService.Id)
				noDays := viper.GetInt(`checkout.review.number_of_days_nextday_slots`)
				for i := 1; i <= noDays; i++ {
					date := now.AddDate(0, 0, i)
					dateFormat := date.Format(`2006-01-02`)
					for _, slot := range slots {
						slotData = append(slotData, model.ItemData{
							Type: `daily_slot`,
							ID: dateFormat+"-"+slot[`slot_id`],
						})
						slotStart, _ := time.Parse("15:04:05", slot[`start_time`])
						slotEnd, _ := time.Parse("15:04:05", slot[`end_time`])
						includeDailySlots = append(includeDailySlots, model.DeliveryServiceInclude{
							Type: `daily_slot`,
							Id: dateFormat+"-"+slot[`slot_id`],
							Attributes: model.GetReviewResponseIncludedDeliveryTimeAttributes{
								Date: dateFormat,
								DeliveryId: "0",
								SlotId: slot[`slot_id`],
								StartTime: slotStart.Format("15:04"),
								EndTime: slotEnd.Format("15:04"),
								Price: slot[`price`],
								Enable: "1",
								Currency: helper.GetCurrencyText(),
							},
						})
					}
				}
				slotDataRelations := model.DeliverySlotData{}
				slotDataRelations.DailySlots.Data = slotData
				serviceIncluded.Relationships = &slotDataRelations
			}
		}
		includeServiceSlots = append(includeServiceSlots, serviceIncluded)
		if len(includeDailySlots) > 0 {
			includeServiceSlots = append(includeServiceSlots, includeDailySlots...)
		}
	}

	packageData := []model.ItemData{}
	packageIncluded := []model.Packages{}
	packages, err := newDBHandler.GetPackaging();
	if err != nil {
		return nil, errors.New("packaging method not found")
	}
	for _, pk := range packages {
		packageData = append(packageData, model.ItemData{
			Type: `package`,
			ID: pk.Id,
		})
		packageIncluded = append(packageIncluded, pk)
	}
	// Get default payment method
	
	paymentMethodInc, err := newDBHandler.GetPaymentMethodById(defaultPMId)
	if err != nil {
		return nil, errors.New("payment method not found")
	}
	pMethodData :=  model.ItemData{ Type: `payment_method`, ID: defaultPMId}
	//deliveryPrice, eligibleForFree := helper.GetDeliveryCostAndFreeness(int64(total), store.Attributes.StoreType, cart.Distance)
	// Fill the Response with data
	res := &model.GetReviewResponse{}
	res.Data.Type = "checkout_review"
	res.Data.ID = helper.RandomString(10)

	res.Data.Attributes.Title = "Checkout Review"

	uid, _ := strconv.Atoi(userId)
	user, err := service.NewDBHandler().GetCustomerById(uid)
	if err != nil {
		return nil, errors.New("invalid customer")
	}
	res.Data.Attributes.StoreType = store.Attributes.StoreType
	res.Data.Attributes.OvoID = user.OvoID
	res.Data.Attributes.OvoVerified = user.OvoVerified
	res.Data.Attributes.StoreName = store.Attributes.Name
	res.Data.Attributes.StoreType = store.Attributes.StoreType
	res.Data.Attributes.Latitude = store.Attributes.Latitude
	res.Data.Attributes.Longitude = store.Attributes.Longitude
	res.Data.Attributes.Message = cartUpdated
	params["clientVersion"] = currentVersion
	cartDetail, err := CartGetDetailByStoreID(storeId, userId, uniqueId, glossaryId, params, false)
	if err == nil {
		// cartDetailData := model.DetailCartResponseData{}
		// cartDetailData = cartDetail.Data
		totalDeliveryPrice := deliveryPrice + int64(handlingFee)
		if deliveryMode == model.DELIVERY_MODE_SHIPPING {
			cartDetail.Data.Attributes.DeliveryFee = strconv.FormatInt(totalDeliveryPrice, 10)
		}
		cartDetail.Data.Attributes.ServiceFee = strconv.FormatFloat(helper.GetServiceFeeConfig(), 'f', 0, 64) 
		res.Data.Relationships.Cart.Data = append(res.Data.Relationships.Cart.Data, model.ItemData{
			Type: `cart_items`,
			ID:   userId,
		})
		res.Included = append(res.Included, cartDetail.Data)
	}
	// Add recommended products
	recommendedProduct, _ := service.GetReviewRecommendationProducts(cartProducts, productCatIds, productBrandIds, storeId)
	if len(recommendedProduct) > 0 {
		recommendedProductData := []model.ItemData{}
		for _, prod := range recommendedProduct {
			productIncluded := model.GetReviewResponseIncludedProduct{
				Type: "recommended_product",
				ID:   prod.Get("id").(string),
				Links: model.Links{
					Self: helper.GetProductURL(prod.Get("id").(string), params["host"], tls),
				},
			}
			recommendedProductData = append(recommendedProductData, model.ItemData{
				Type: "recommended_product",
				ID:   prod.Get("id").(string),
			})
			discount := helper.GetDiscount(prod.Get("normal_price").(float64), prod.Get("effective_price").(float64))
			thumbnail, _ := prod.Get("images").([]interface{})
			var img string
			var ok bool
			for _, image := range thumbnail {
				img, ok = image.(string)
				if ok {
					break
				}
			}
			productIncluded.Attributes.Title = prod.Get("title").(string)
			productIncluded.Attributes.ThumbnailUrl = img
			productIncluded.Attributes.Flash = service.GetFlashDetail(prod.Attributes)
			productIncluded.Attributes.MaxQuantity = service.GetProductMaxQuantity(prod.Attributes)
			productIncluded.Attributes.Pricing = model.Pricing {
				Currency:       helper.GetCurrencyText(),
				BasePrice:      helper.FloatToString(prod.Get("normal_price").(float64), 2),
				EffectivePrice: helper.FloatToString(prod.Get("effective_price").(float64), 2),
				Discount:       helper.FloatToString(discount, 2),
			}
			includedData = append(includedData, productIncluded)
		}
		res.Data.Relationships.RecommendedProducts.Data = recommendedProductData
	}
	// Add store addrees in case customer chose park & pikup
	res.Data.Relationships.PickUpAddress.Data = model.ItemData{
			Type: "store",
			ID:   storeId,
	}
	res.Included = append(res.Included, store)

	// Add customer address in shipping case
	res.Data.Relationships.DeliveryAddress.Data = model.ItemData{
			Type: "delivery_address",
			ID:   params[`address_id`],
	}
	delivertAddressInc := model.DeliveryAddress {
		Type: `delivery_address`,
		Id: params[`address_id`],
		Attributes: address,
	}
	res.Included = append(res.Included, delivertAddressInc)
	if len(includedData) > 0 {
		for i := range includedData {
			res.Included = append(res.Included, includedData[i])
		}
	}
	res.Data.Relationships.DeliveryServices.Data = serviceItemData
	if len(includeServiceSlots) > 0 {
		for i := range includeServiceSlots {
			res.Included = append(res.Included, includeServiceSlots[i])
		}
	}

	res.Data.Relationships.Packages.Data = packageData
	if len(packageIncluded) > 0 {
		for i := range packageIncluded {
			res.Included = append(res.Included, packageIncluded[i])
		}
	}
	// Add paymentmethod in response
	res.Data.Relationships.PaymentMethod.Data = pMethodData
	res.Included = append(res.Included, paymentMethodInc)
	// Add Replacement to Relationshiop
	for _, v := range []string{`0`} { // turn off the 2nd replacement option "CALL ME ....", `1`} {
		res.Data.Relationships.Replacement.Data = append(res.Data.Relationships.Replacement.Data, model.ItemData{
			Type: `replacement_type`,
			ID:   v,
		})

		replacementIncluded := model.GetReviewResponseIncludedReplacementType{
			Type: `replacement_type`,
			ID:   v,
		}
		replacementIncluded.Attributes.Title = service.Translate(`checkout_replacement_`+v+`_title`, glossaryId, false)
		replacementIncluded.Attributes.Description = service.Translate(`checkout_replacement_`+v+`_description`, glossaryId, false)
		res.Included = append(res.Included, replacementIncluded)
	}
	return res, nil
}

func CreateRequestOrder(source, storeId, userId, uniqueId, clientId string, clientVersion string, params model.CreateFinalOrderRequest) (*model.CreateRequestOrderResponse, error) {
	// get cart data
	cart, _, err := service.GetCartData(storeId, userId, uniqueId, false, true)
	if err != nil && err != mgo.ErrNotFound {
		return nil, err
	} else if err == mgo.ErrNotFound {
		return nil, errors.New("cart was not found")
	}
	newDBHandler := service.NewDBHandler()
	deliveryService, err := newDBHandler.GetDeliveryServiceById(params.Data.Attributes.DeliveryServiceId)
	if err != nil {
		return nil, errors.New("delivery service not found")
	}

	//if daily_slot_id is present then validate slot is active here
	if params.Data.Attributes.DailySlotId != `` {
		dailySlot, err := newDBHandler.GetDailySlotById(params.Data.Attributes.DailySlotId)
		if err != nil {
			return nil, errors.New("invalid slot")
		}
		if dailySlot.Attributes.FgActive != `1` {
			return nil, errors.New("slot not active")
		}
		if params.Data.Attributes.DeliveryDate == `` {
			return nil, errors.New("invalid delivery date")
		}
	}
	
	// Validate payment method
	paymentMethod, err := newDBHandler.GetPaymentMethodById(params.Data.Attributes.Payment.PaymentMethodId)
	if err != nil || paymentMethod.Attributes.FgStatus != `1` {
		return nil, errors.New("payment method is not valid for this order")
	}

	// Validate store
	store, err := newDBHandler.GetStoreById(storeId)
	if err != nil {
		return nil, errors.New("can't find the store")
	}

	if params.Data.Attributes.DeliveryMethod != model.DIGITAL_DELIVERY_TYPE {
		if params.Data.Attributes.DeliveryMethod == `pickup` {
			// Add check for customer phone number here
			
		} else if params.Data.Attributes.DeliveryMethod == `shipping` {
			// Validate Address
			userIDInt, _ := strconv.Atoi(userId)
			AddressIDInt, _ := strconv.Atoi(params.Data.Attributes.AddressId)
			if !newDBHandler.IsAddressExist(userIDInt, AddressIDInt) {
				return nil, errors.New("address not valid")
			}
		}

		// Validate return type
		if params.Data.Attributes.ReturningType != `0` && params.Data.Attributes.ReturningType != `1` {
			return nil, errors.New("wrong value for 'returning_type'")
		}
	}
	params.Data.Attributes.DeliveryMethod = deliveryService.Attributes.ServiceType
	deliveryMode := deliveryService.Attributes.ServiceType
	couponOld := cart.Coupon

	createRequestOrder := true
	cart, err = service.ApplyDiscountRuleToCart(userId, uniqueId, storeId, couponOld, params.Data.Attributes.Payment.PaymentMethodId, deliveryMode, createRequestOrder)
	if err != nil {
		return nil, err
	}
	response, err := newDBHandler.CreateRequestOrder(store, source, userId, uniqueId, params, cart)
	if err != nil {
		if response != nil {
			redisHandler := service.NewRedisHandler(component.RedisClient("master"))
			response.Data.Attributes.Title = redisHandler.Translate(response.Data.Attributes.Title, true, params.GlossaryId)
			response.Data.Attributes.Message = redisHandler.Translate(response.Data.Attributes.Message, true, params.GlossaryId)
		}
		service.ReactiveCoupon(userId, couponOld, *cart)
		return response, err
	}

	return response, nil
}

func AddDigitalCheckout(storeId, userId, uniqueId, glossaryId, currentVersion string, params map[string]string) (*model.GetDigitalCheckoutResponse, error) {

	cart, cartUpdateMsg, err := service.GetCartData(storeId, userId, uniqueId, true, false)
	if err != nil && err != mgo.ErrNotFound {
		return nil, err
	} else if err == mgo.ErrNotFound {
		return nil, errors.New("Digital product cart was not found.")
	}

	// set the included products
	tls := false
	if params["tls"] == "1" {
		tls = true
	}

	includedData := []interface{}{}
	var (
		total    float64
		totalQty int
	)

	digitalType := cart.TypeDigital

	parentCat := make(map[string]string)
	parentCatProd := make(map[string][]string)
	for prodID, val := range cart.Products {
		var thumb string
		price, _ := val["price"].(float64)
		qty, _ := val["qty"].(string)
		intQty, _ := strconv.Atoi(qty)
		detail, _ := val["productdetail"].(map[string]interface{})

		var digitalNumber string
		digitalValue := "-"
		switch digitalType {
		case model.DIGITAL_PRODUCT_TYPE_PULSA:
			digitalNumber = cart.Nohp

			if _, ok := detail["attribute_"+model.PULSA_NOMINAL_ATTRID+"_value"]; ok {
				attrVal, _ := detail["attribute_"+model.PULSA_NOMINAL_ATTRID+"_value"].(string)
				digitalValue = attrVal
			}
		}

		store_name, _ := detail["store_name"].(string)
		//attributes, _ := detail["attribute_ids"].([]interface{})
		cat_ids, _ := detail["category_ids"].([]interface{})
		cat_names, _ := detail["category_names"].([]interface{})
		brand_name, _ := detail["brand_name"].(string)
		images, iok := detail["images"].([]interface{})
		if iok && len(images) > 0 {
			thumb, _ = images[0].(string)
		}
		basePrice, _ := strconv.ParseFloat(detail["normal_price"].(string), 64)
		effectivePrice, found := detail["effective_price"].(float64)
		if !found {
			effectivePrice, _ = strconv.ParseFloat(detail["effective_price"].(string), 64)
		}

		// getting the parent categories
		var (
			n     int
			idx   int
			nName string
		)

		for k, cid := range cat_ids {
			fcid, _ := strconv.Atoi(cid.(string))
			if k == 0 {
				n = fcid
			}

			// check the smaller and not the parent cat of hyper
			if fcid < n {
				n = fcid
				idx = k
			}
		}

		for l, cname := range cat_names {
			scname, _ := cname.(string)
			if l == idx {
				nName = scname
				continue
			}
		}

		// create the map
		str_n := strconv.Itoa(int(n))
		if _, ok := parentCat[str_n]; !ok {
			parentCat[str_n] = nName
		}

		// append the data into parent category product
		parentCatProd[str_n] = append(parentCatProd[str_n], prodID)

		flQty, _ := strconv.ParseFloat(qty, 64)
		sbTotal := flQty * price
		total += sbTotal
		totalQty += intQty

		discount := helper.GetDiscount(basePrice, effectivePrice)

		productIncluded := model.GetReviewResponseIncludedProduct{
			Type: "cart_product",
			ID:   prodID,
			Links: model.Links{
				Self: helper.GetProductURL(prodID, params["host"], tls),
			},
		}
		productIncluded.Attributes.Title = val["variant_title"].(string)
		productIncluded.Attributes.VariantName = val["variant_title"].(string) + " - " + digitalValue
		productIncluded.Attributes.ThumbnailUrl = thumb
		productIncluded.Attributes.Quantity = qty
		productIncluded.Attributes.Pricing = model.Pricing{
			Currency:       helper.GetCurrencyText(),
			BasePrice:      helper.FloatToString(basePrice, 2),
			EffectivePrice: helper.FloatToString(price, 2),
			Discount:       helper.FloatToString(discount, 2),
			SubTotal:       helper.FloatToString(sbTotal, 2),
		}

		productIncluded.Attributes.StoreName = store_name
		productIncluded.Attributes.BrandName = brand_name
		productIncluded.Attributes.CategoryName = nName

		productIncluded.Attributes.DigitalType = digitalType
		productIncluded.Attributes.DigitalNumber = digitalNumber
		productIncluded.Attributes.DigitalValue = digitalValue

		//set review list params
		var ReviewListIncluded []model.GetReviewListIncludedResponse
		productIncluded.Relationships.ReviewList.Data, ReviewListIncluded = getDigitalReviewList(
			prodID,
			digitalType,
			map[string]string{
				"store_name":     store_name,
				"thumb_url":      thumb,
				"variant_name":   val["variant_title"].(string) + " - " + digitalValue,
				"digital_number": digitalNumber,
			},
			glossaryId,
		)

		includedData = append(includedData, productIncluded)

		for _, r := range ReviewListIncluded {
			includedData = append(includedData, r)
		}
	}

	parentCategoryData := []model.ItemData{}
	for pID := range parentCat {
		parentCategoryData = append(parentCategoryData, model.ItemData{Type: "parent_category", ID: pID})
	}

	for pID, names := range parentCatProd {
		prodData := []model.ItemData{}
		for _, name := range names {
			prodData = append(prodData, model.ItemData{Type: "cart_product", ID: name})
		}

		parentCategoryIncluded := model.GetReviewResponseIncludedParentCategory{}
		parentCategoryIncluded.Type = "parent_category"
		parentCategoryIncluded.ID = pID
		parentCategoryIncluded.Attributes.Title = parentCat[pID]
		//parentCategoryIncluded.Attributes.Code = code
		parentCategoryIncluded.Relationships.Products.Data = prodData

		includedData = append(includedData, parentCategoryIncluded)
	}

	res := &model.GetDigitalCheckoutResponse{}
	res.Data.Type = "checkout_review"
	res.Data.ID = helper.RandomString(10)

	res.Data.Attributes.Title = "Checkout Review"
	res.Data.Attributes.Message = cartUpdateMsg
	uid, _ := strconv.Atoi(userId)
	user, err := service.NewDBHandler().GetCustomerById(uid)
	if err != nil {
		return nil, errors.New("Customer is Not Found.")
	}

	res.Data.Attributes.OvoID = user.OvoID
	res.Data.Attributes.OvoVerified = user.OvoVerified

	res.Data.Relationships.Cart.Data = append(res.Data.Relationships.Cart.Data, model.ItemData{
		Type: `cart_items`,
		ID:   userId,
	})

	detailCartResponse := &model.DetailCartResponse{}
	detailCartResponse.Data.Type = "cart_items"
	detailCartResponse.Data.ID = userId

	detailCartResponse.Data.Attributes.Quantity = strconv.Itoa(totalQty)
	detailCartResponse.Data.Attributes.StoreID = storeId
	detailCartResponse.Data.Attributes.Pricing.Currency = helper.GetCurrencyText()
	detailCartResponse.Data.Attributes.Pricing.SubTotal = helper.FloatToString(total, 0)
	detailCartResponse.Data.Relationships.ParentCategory.Data = parentCategoryData

	res.Included = append(res.Included, detailCartResponse.Data)

	if len(includedData) > 0 {
		for i := range includedData {
			res.Included = append(res.Included, includedData[i])
		}
	}

	return res, nil
}

func checkOrderLimit(storeType, deliveryType string, amount float64) error {
	maxOrderAmount, applicable := helper.GetMaxOrderAmountConfig(storeType, deliveryType)
	if applicable && amount > maxOrderAmount {
		return errors.New(fmt.Sprintf("Order Amount greater than %v is not allowed for this shipping method, Please adjust your cart" , maxOrderAmount))
	}
	return nil
}

func cekTimeSlot(startTime, endTime, storeType string, now, loopDate time.Time) bool {
	if storeType == model.STORE_TYPE_REGULAR {
		t1, _ := time.Parse(time.RFC3339, loopDate.Format(`2006-01-02T`)+startTime+`+07:00`)
		t2, _ := time.Parse(time.RFC3339, loopDate.Format(`2006-01-02T`)+endTime+`+07:00`)
		if now.After(t1) && now.Before(t2) { // In the delivery slot
			return true
		} else if now.After(t2) { // After the delivery slot
			return true
		}
	}
	return false

}
func getDigitalReviewList(productID, digitalType string, params map[string]string, glossaryId string) ([]model.ItemData, []model.GetReviewListIncludedResponse) {

	redisHandler := service.NewRedisHandler(component.RedisClient("master"))

	switch digitalType {
	case model.DIGITAL_PRODUCT_TYPE_PULSA:
		return []model.ItemData{
				{
					ID:   productID + "01",
					Type: "review_list_item",
				},
				{
					ID:   productID + "02",
					Type: "review_list_item",
				},
				{
					ID:   productID + "03",
					Type: "review_list_item",
				},
				{
					ID:   productID + "04",
					Type: "review_list_item",
				},
			},
			[]model.GetReviewListIncludedResponse{
				{
					Type: "review_list_item",
					ID:   productID + "01",
					Attributes: model.ReviewListAttribute{
						Title: redisHandler.Translate(`reviewlist_pulsa_seller_text`, false, glossaryId),
						Value: params["store_name"],
						Type:  "text",
					},
				},
				{
					Type: "review_list_item",
					ID:   productID + "02",
					Attributes: model.ReviewListAttribute{
						Title: redisHandler.Translate(`reviewlist_pulsa_operator_image`, false, glossaryId),
						Value: params["thumb_url"],
						Type:  "image",
					},
				},
				{
					Type: "review_list_item",
					ID:   productID + "03",
					Attributes: model.ReviewListAttribute{
						Title: redisHandler.Translate(`reviewlist_pulsa_nominal_text`, false, glossaryId),
						Value: params["variant_name"],
						Type:  "text",
					},
				},
				{
					Type: "review_list_item",
					ID:   productID + "04",
					Attributes: model.ReviewListAttribute{
						Title: redisHandler.Translate(`reviewlist_pulsa_number_text`, false, glossaryId),
						Value: params["digital_number"],
						Type:  "text",
					},
				},
			}
	}

	return nil, nil
}
func CheckTimeCheckout(storeID, glossaryID string) (*model.CheckResponse, error) {

	res := &model.CheckResponse{}
	res.Data.Type = "message"
	res.Data.ID = helper.RandomString(10)
	now := time.Now()
	todayWeekDay := int64(now.Weekday())
	if todayWeekDay == 0 { // Change weekday of Sunday from 0 to 7 (same as DB)
		todayWeekDay = 7
	}
	deliveryTimes, _ := service.NewDBHandler().GetCheckTimes(storeID, todayWeekDay)

	t1, _ := time.Parse(time.RFC3339, now.Format(`2006-01-02T`)+deliveryTimes[0].EndTime+`+07:00`)
	t2, _ := time.Parse(time.RFC3339, now.Format(`2006-01-02T`)+`23:59:59+07:00`)
	t3, _ := time.Parse(time.RFC3339, now.Format(`2006-01-02T`)+deliveryTimes[0].StartTime+`+07:00`)
	t1 = t1.Add(time.Minute * -5) // 5minute before endtime
	redisHandler := service.NewRedisHandler(component.RedisClient("master"))
	if now.After(t1) && now.Before(t2) {
		res.Data.Attributes.Title = redisHandler.Translate("dialogue_expresssdelivery_title_screen", false, glossaryID)
		res.Data.Attributes.Message = redisHandler.Translate("dialogue_expresss8pm_bodytext_screen", false, glossaryID)
	} else if now.Before(t3) {
		res.Data.Attributes.Title = redisHandler.Translate("dialogue_expresssdelivery_title_screen", false, glossaryID)
		res.Data.Attributes.Message = redisHandler.Translate("dialogue_expresssmidnight_bodytext_screen", false, glossaryID)
	}
	return res, nil
}

func GetPaymentMethods(storeId, deliveryServiceId, userId, uniqueId, clientId string, clientVersion string, params map[string]string) (*model.ListPaymentResponse, error) {
	// get cart data
	cart, updateMsg, err := service.GetCartData(storeId, userId, uniqueId, false, false)
	if err != nil && err != mgo.ErrNotFound {
		return nil, err
	} else if err == mgo.ErrNotFound {
		return nil, errors.New("Cart was not found")
	}
	newDBHandler := service.NewDBHandler()
	deliveryService, err := newDBHandler.GetDeliveryServiceById(deliveryServiceId)
	if err != nil {
		return nil, err
	}
	// get total amount of cart
	var labelData []model.ItemData
	var payment []model.ListPaymentIncluded

	totalWithoutDiscount := service.GetCartTotal(cart, false)

	res := &model.ListPaymentResponse{}
	if deliveryService.Attributes.ServiceType == `shipping`{
		key := `checkout.review.delivery_cost.max_order_amount.`+deliveryService.Attributes.Tag
		maxOrderAmount := config.GetFloat64(key)
		if maxOrderAmount > totalWithoutDiscount {
			return nil, fmt.Errorf("Order Amount greater than %v is not allowed for this shipping method, Please adjust your cart" , maxOrderAmount)
		}
	}
	payment, labelData, err = newDBHandler.GetPaymentMethods(userId, uniqueId)
	if err != nil {
		return nil, err
	}
	res.Data.Type = "list_payment_methods"
	res.Data.ID = helper.RandomString(10)
	res.Data.Attributes.Title = "Select Payment Methods"
	res.Data.Attributes.Message = updateMsg
	res.Included = payment
	res.Data.Relationships.Payment.Data = labelData
	return res, nil
}

func CartProductResponse(storeId, userId, uniqueId, glossaryId string, params map[string]string)(itemData []model.ItemData, data []interface{}) {
	data = []interface{}{}
	cartDetail, err := CartGetDetailByStoreID(storeId, userId, uniqueId, glossaryId, params, false)
	itemData = []model.ItemData{}
	if err == nil {
		itemData = append(itemData, model.ItemData{
			Type: `cart_items`,
			ID:   userId,
		})
		data = append(data, cartDetail.Data)
		for _, d := range cartDetail.Included {
			data = append(data, d)
		}
	}
	return itemData, data
}