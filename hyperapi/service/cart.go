package service

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	log "github.com/sirupsen/logrus"
	config "github.com/spf13/viper"
	mgo "gopkg.in/mgo.v2"
	"gopkg.in/mgo.v2/bson"
)

const (
	COMMERCE_VA          = "commerce_virtual_account"
	COMMERCE_CC          = "commerce_credit_card"
	COMMERCE_COD         = "commerce_cod"
	COMMERCE_VA_BCA      = "commerce_bca_virtual_account"
	COMMERCE_VA_MDR      = "commerce_mandiri_virtual_account"
	COMMERCE_GRATIS      = "commerce_gratis"
	COMMERCE_INSTALLMENT = "commerce_installment"
	COMMERCE_OVO         = "commerce_ovo"
	COMMERCE_QRIS        = "commerce_qris"
	COMMERCE_MIDTRANS    = "commerce_midtrans"
	COMMERCE_SHOPEEPAY   = "commerce_shopeepay"
	COMMERCE_OVO_WALLET  = "commerce_ovo_wallet"
	COMMERCE_BCA  		 = "commerce_bca_virtualaccount"
)

var payment_method map[int]string = map[int]string{
	model.PAYMENT_BY_BANKTRANSFER_PERMATA: COMMERCE_VA,
	model.PAYMENT_BY_VERITRANS_CC:         COMMERCE_CC,
	model.PAYMENT_BY_DOKU_CC:              COMMERCE_CC,
	model.PAYMENT_BY_COD:                  COMMERCE_COD,
	model.PAYMENT_BY_BANKTRANSFER_BCA:     COMMERCE_VA_BCA,
	model.PAYMENT_BY_MANDIRI_BILLPAYMENT:  COMMERCE_VA_MDR,
	model.PAYMENT_BY_GRATIS:               COMMERCE_GRATIS,
	model.PAYMENT_BY_VT_INSTALLMENT:       COMMERCE_INSTALLMENT,
	model.PAYMENT_BY_OVO:                  COMMERCE_OVO,
	model.PAYMENT_BY_NOBU_QR:              COMMERCE_QRIS,
	model.PAYMENT_BY_MIDTRANS:             COMMERCE_MIDTRANS,
	model.PAYMENT_BY_SHOPEEPAY:            COMMERCE_SHOPEEPAY,
	model.PAYMENT_BY_OVO_WALLET:           COMMERCE_OVO_WALLET,
	model.PAYMENT_BY_BCA:				   COMMERCE_BCA,
}
var payment_method_desc map[int]string = map[int]string{
	model.PAYMENT_BY_BANKTRANSFER_PERMATA: "Biaya Transaksi Rp 6.500",
	model.PAYMENT_BY_VERITRANS_CC:         "Bayar dengan kartu kredit/debit online Anda",
	model.PAYMENT_BY_DOKU_CC:              "Bayar dengan kartu kredit/debit online Anda",
	model.PAYMENT_BY_COD:                  "Bayar dengan uang tunai saat Anda menerima pesanan Anda",
	model.PAYMENT_BY_BANKTRANSFER_BCA:     "",
	model.PAYMENT_BY_MANDIRI_BILLPAYMENT:  "",
	model.PAYMENT_BY_GRATIS:               "",
	model.PAYMENT_BY_VT_INSTALLMENT:       "Nikmati cicilan 0% untuk produk yang anda inginkan",
	model.PAYMENT_BY_OVO:                  "Bayar melalui aplikasi OVO",
	model.PAYMENT_BY_NOBU_QR:              "Bayar melalui kode QRIS dengan aplikasi uang digital Anda",
	model.PAYMENT_BY_MIDTRANS:             "Bayar melalui MIDTRANS",
	model.PAYMENT_BY_SHOPEEPAY:            "Bayar melalui ShopeePay",
	model.PAYMENT_BY_OVO_WALLET:           "Bayar melalui OVO Wallet",
	model.PAYMENT_BY_BCA:           	   "Bayar melalui BCA Virtual Account",
}

var payment_title map[int]string = map[int]string{
	model.PAYMENT_BY_BANKTRANSFER_PERMATA: "Bank Transfer - Bank Lainnya Virtual Account",
	model.PAYMENT_BY_VERITRANS_CC:         "Credit Card/Debit Card",
	model.PAYMENT_BY_DOKU_CC:              "Credit Card/Debit Card",
	model.PAYMENT_BY_COD:                  "Bayar Di Tempat*",
	model.PAYMENT_BY_BANKTRANSFER_BCA:     "Bank Transfer - BCA Virtual Account (Real Time)*",
	model.PAYMENT_BY_MANDIRI_BILLPAYMENT:  "Bank Transfer - Mandiri Virtual Account (Real Time)*",
	model.PAYMENT_BY_GRATIS:               "Gratis",
	model.PAYMENT_BY_VT_INSTALLMENT:       "Cicilan 0%",
	model.PAYMENT_BY_OVO:                  "OVO Payment",
	model.PAYMENT_BY_NOBU_QR:              "QRContactless by Nobu Bank",
	model.PAYMENT_BY_MIDTRANS:             "GoPay",
	model.PAYMENT_BY_SHOPEEPAY:            "ShopeePay",
	model.PAYMENT_BY_OVO_WALLET:           "OVO Wallet",
	model.PAYMENT_BY_BCA:           	   "BCA Virtual Account",
}

func (this *DBHandler) CartStoreActive(userId, uniqueId string) ([]*model.ActiveStoreCartRows, error) {
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, err
	}
	defer mongoSession.Close()

	filter := bson.M{"customer_id": userId}
	if userId == "1" {
		filter["uniqueid"] = uniqueId
	}

	var carts []*model.Cart
	mongoCollection := component.CartsCollection(mongoSession)
	err = mongoCollection.Find(filter).Sort("-modified_time").All(&carts)
	if err != nil {
		return nil, errors.New("failed get carts")
	}
	rows := []*model.ActiveStoreCartRows{}
	for _, v := range carts {
		sid := strconv.Itoa(v.StoreId)
		store, err := this.GetStoreById(sid)
		var totalQty int = 0
		for _, v2 := range v.Products {
			temp, _ := strconv.Atoi(v2[`qty`].(string))
			totalQty += temp
		}
		//to avoid null from store (store not find)
		if err == nil {
			row := &model.ActiveStoreCartRows{
				ID:        sid,
				StoreName: store.Attributes.Name,
				StoreType: store.Attributes.StoreType,
				Latitude:  store.Attributes.Latitude,
				Longitude: store.Attributes.Longitude,
				Image:     store.Attributes.StoreLogo,
				Items:     strconv.Itoa(totalQty),
			}
			rows = append(rows, row)
		}
	}
	return rows, nil

}

func GetCartByProductidStoreid(userId, uniqueId, storeID, productID string) (*model.ActiveStoreCartSummary, float64, error) {
	if storeID == "" {
		return nil, 0, errors.New("failed get GetCartByProductidStoreid")
	}
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, 0, err
	}
	defer mongoSession.Close()

	filter := bson.M{"customer_id": userId}
	if userId == "1" {
		filter["uniqueid"] = uniqueId
	}
	storeIDint, _ := strconv.Atoi(storeID)
	filter["store_id"] = storeIDint
	var carts []*model.Cart

	//Include storeID to check whether its a digital store or not
	mongoCollection := component.CartsCollection(mongoSession, storeID)
	err = mongoCollection.Find(filter).All(&carts)
	if err != nil {
		return nil, 0, errors.New("failed get carts")
	}

	var product_in_cart, total_product_in_cart, total_price_in_cart int = 0, 0, 0
	for _, v := range carts {
		for kp, vp := range v.Products {
			qtyInt, _ := strconv.Atoi(vp["qty"].(string))
			if productID != "" && qtyInt >= 0 && kp == productID {
				product_in_cart = qtyInt
			}
			total_product_in_cart += qtyInt
			var priceFlt float64
			if val, found := vp["price"].(string); found {
				priceFlt, _ = strconv.ParseFloat(val, 64)
			} else {
				priceFlt = vp["price"].(float64)
			}
			priceInt := int(priceFlt)
			total_price_in_cart += qtyInt * priceInt
			promotionDiscAmount := 0.0
			promotionDiscounts, _ := vp["discounts"].(map[string]interface{})
			for _, proDis := range promotionDiscounts {
				disc := proDis.(map[string]interface{})
				promotionDiscAmount =  promotionDiscAmount + disc[`total_discount`].(float64)
			}
			total_price_in_cart = total_price_in_cart - int(promotionDiscAmount)
		}
	}

	cart := &model.ActiveStoreCartSummary{
		Currency:           helper.GetCurrencyText(),
		TotalProductInCart: strconv.Itoa(total_product_in_cart),
		TotalPriceInCart:   strconv.Itoa(total_price_in_cart),
		ConvenienceFee:     strconv.FormatInt(helper.CalculateConvenienceFee(int64(total_price_in_cart), storeID), 10),
		ServiceFee: strconv.FormatFloat(helper.GetServiceFeeConfig(), 'f', 0, 64) ,
	}
	if productID != "" {
		cart.ProductInCart = strconv.Itoa(product_in_cart)
	}

	total := float64(total_price_in_cart)

	return cart, total, nil

}

//remove product  from cart that not exist in SOLR
func RemoveCartProductDetail(storeId int, userId string, productId []string) error {

	mongoSession, err := component.MongoSession("")
	if err != nil {
		return err
	}
	defer mongoSession.Close()
	data := bson.M{}
	for _, v := range productId {
		data["items."+v] = 1
	}
	mongoCollection := component.CartsCollection(mongoSession)
	err = mongoCollection.Update(bson.M{"customer_id": userId, "store_id": storeId}, bson.M{"$unset": data})
	if err != nil {
		return errors.New("Removing Item in the current cart failed ( " + err.Error() + " )")
	}
	return nil
}

func CartDelete(cartId interface{}) error {

	mongoSession, err := component.MongoSession("")
	if err != nil {
		return err
	}
	defer mongoSession.Close()

	mongoCollection := component.CartsCollection(mongoSession)
	err = mongoCollection.RemoveId(cartId)
	if err != nil {
		fmt.Println(err.Error())
		return err
	}
	return nil
}

func CartDeleteByStoreID(storeId, userId, uniqueId string) error {
	storeIdInt, err := strconv.Atoi(storeId)
	if err != nil {
		return errors.New(fmt.Sprintf("invalid parameter Store ID: %v", storeId))
	}
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return err
	}
	defer mongoSession.Close()

	cart := &model.Cart{}
	filter := bson.M{"customer_id": userId, "store_id": storeIdInt}
	if userId == "1" {
		filter["uniqueid"] = uniqueId
	}
	mongoCollection := component.CartsCollection(mongoSession)
	cartDocErr := mongoCollection.Find(filter).One(&cart)
	if cartDocErr != nil && cartDocErr != mgo.ErrNotFound {
		return cartDocErr
	} else if cartDocErr == mgo.ErrNotFound { // Cart doesn't exists
		return errors.New("Cart was not found.")
	}

	err = mongoCollection.RemoveId((*cart).Id)
	return err
}

func MergeCart(source, userId, uniqueId string) error {
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return err
	}
	defer mongoSession.Close()

	filter := bson.M{"customer_id": "1", "uniqueid": uniqueId}
	var carts []*model.Cart
	mongoCollection := component.CartsCollection(mongoSession)
	err = mongoCollection.Find(filter).All(&carts)
	if err != nil {
		return errors.New("failed get carts")
	}

	for _, v := range carts {
		err := MergeCartEachStores(mongoSession, source, strconv.Itoa(v.StoreId), userId, uniqueId)
		if err != nil {
			return err
		}
	}
	return nil
}

func MergeCartEachStores(mongoSession *mgo.Session, source, storeID, userId, uniqueId string) error {
	if storeID == "" {
		return errors.New("invalid storeID")
	}

	filter := bson.M{"customer_id": "1", "uniqueid": uniqueId}
	storeIDint, _ := strconv.Atoi(storeID)
	filter["store_id"] = storeIDint
	var carts []*model.Cart
	mongoCollection := component.CartsCollection(mongoSession)
	err := mongoCollection.Find(filter).All(&carts)
	if err != nil {
		return errors.New("failed get carts for anonymous user")
	}
	for _, v := range carts {
		for kp, vp := range v.Products {
			_, _, err := Add2Cart(source, storeID, kp, vp["qty"].(string), userId, "")
			if err != nil {
				return err
			}
		}
	}
	//remove cart anonymous
	e := CartDeleteByStoreID(storeID, "1", uniqueId)
	if e != nil {
		return e
	}
	return nil
}

func setDigitalCartAttributes(cart *model.Cart, extras []map[string]interface{}) {
	var extraData interface{}
	var isDigital bool

	if len(extras) > 0 {
		extraData, isDigital = extras[0]["digital"]
	}

	if isDigital {
		digitalData := extraData.(map[string]string)
		cart.TypeDigital = digitalData["type"]
		switch digitalData["type"] {
		case model.DIGITAL_PRODUCT_TYPE_PULSA:
			cart.Nohp = digitalData["number"]
		}
	}
}

func Add2Cart(source, storeId, productId, quantity, userId, uniqueId string, extras ...map[string]interface{}) (map[string]interface{}, string, error) {

	RemoveDiscountRuleFromCart(userId, uniqueId, storeId, "")

	storeIdInt, err := strconv.Atoi(storeId)
	if err != nil {
		return nil, quantity, errors.New(fmt.Sprintf("invalid parameter Store ID: %v", storeId))
	}

	productIdInt, err := strconv.Atoi(productId)
	if err != nil {
		return nil, quantity, errors.New(fmt.Sprintf("'product_id' is not numeric: %v", productId))
	}

	quantityInt, err := strconv.Atoi(quantity)
	if err != nil || quantityInt < 1 {
		return nil, quantity, errors.New(fmt.Sprintf("'quantity' is not numeric or out of range: %s", quantity))
	}

	adapter, err := GetProdSrcAdapter()
	if err != nil {
		return nil, quantity, err
	}
	// Load the product
	productDocument, err := adapter.GetByID(productIdInt)
	if err != nil {
		return nil, quantity, errors.New(fmt.Sprintf("product with id:%s can not be found", productId))
	}

	product := productDocument.Attributes

	// Validation if store id from the request matches product's real store id
	var f float64
	if val, found := product["store_id"].(string); found {
		f, _ = strconv.ParseFloat(val, 64)
	} else {
		f = product["store_id"].(float64)
	}
	if int(f) != storeIdInt {
		return nil, quantity, errors.New(fmt.Sprintf("Product's store id doesn't match with store id from request"))
	}

	// Check the stock availability
	isActive, applicablePrice, availableStock, errStock := GetApplicablePrice(product)
	/* Quantity validations */
	quantityInt, quantity = GetQtyAllowed(product, quantity, isActive)

	if errStock {
		return nil, quantity, errors.New("Available stock is not accessible.")
	} else {
		availableStockInt := int(availableStock)
		if availableStockInt <= 0 {
			return nil, quantity, errors.New("Stock is zero.")
		}
		if quantityInt > availableStockInt {
			return nil, quantity, errors.New(fmt.Sprintf("Product stock only available : %v", availableStockInt))
		}
	}

	/* END Of Quantity validations */

	//@TO-DO: create proper mongo connection
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, quantity, err
	}
	defer mongoSession.Close()

	mongoCollection := component.CartsCollection(mongoSession, storeId)
	filter := bson.M{"customer_id": userId, "store_id": storeIdInt}
	if userId == "1" {
		filter["uniqueid"] = uniqueId
	}

	cart := &model.Cart{}
	existingCart := true
	cartDocErr := mongoCollection.Find(filter).One(&cart)
	if cartDocErr != nil && cartDocErr != mgo.ErrNotFound {
		return nil, quantity, cartDocErr
	} else if cartDocErr == mgo.ErrNotFound { // Cart doesn't exists
		//get customer email
		existingCart = false
		userIdInt, _ := strconv.Atoi(userId)
		rsUser, err := NewDBHandler().GetCustomerById(userIdInt)
		if err != nil {
			return nil, quantity, err
		}
		(*cart).CustomerId = userId
		(*cart).Uniqueid = uniqueId
		(*cart).StoreId = storeIdInt
		(*cart).Source = source
		(*cart).CustomerEmail = rsUser.Email
		(*cart).CreatedTime = time.Now()
		dSlot := ``
		dSerId := helper.GetDefaultDeliveryServiceIdConfig()
		slotData, ok := extras[0][`slot_data`]
		if ok {
			dsMap := slotData.(map[string]string)
			s, dSer := dsMap[`delivery_service_id`]
			if dSer {
				dSerId = s
			}
			dSlot = dsMap[`daily_slot_id`]
		}
		(*cart).DeliveryServiceId = dSerId
		(*cart).DailySlotId = dSlot
	}
	// logic here if cart is existing
	if existingCart && config.GetBool("miscellaneous.cooking_oil_restrictions.enabled") {
		var weightage float64 = 0.0
		count := 0
		productInRestriction := false
		storeSku := product["store_sku"].(string)
		configMaps := config.GetStringMap("miscellaneous.cooking_oil_restrictions.groups")
		for _, group := range configMaps {
			groupData := group.(map[string]interface{})
			groupSkus := groupData[`store_skus`].([]interface{})
			if helper.HasStringInSlice(groupSkus, storeSku) {
				weightage = weightage + groupData[`weightage`].(float64)
				productInRestriction = true
				count++
			}
			for _, product  := range cart.Products {
				proDetails := product[`productdetail`].(map[string]interface{})
				cartProductStoreSku := proDetails[`store_sku`].(string)
				if helper.HasStringInSlice(groupSkus, cartProductStoreSku) {
					count++
					// if product is already in cart
					if cartProductStoreSku == storeSku {
						weightage = weightage + (groupData[`weightage`].(float64) * float64(quantityInt - 1))
					}else {
						qInt, _ := strconv.Atoi(product[`qty`].(string))
						weightage = weightage + (groupData[`weightage`].(float64) * float64(qInt))
					}
				}
			}
		}
		actualWeightage := weightage/2
		allowedQuantity := config.GetString("miscellaneous.cooking_oil_restrictions.allowed_limit")
		allowedQuantityFloat, _ := strconv.ParseFloat(allowedQuantity, 64);
		if productInRestriction && actualWeightage > float64(allowedQuantityFloat) && count > 1{
			return nil, allowedQuantity, errors.New("Maximum allowed quantity for cooking oil is " + allowedQuantity + " ltr.")
		}
	}

	setDigitalCartAttributes(cart, extras)

	(*cart).ModifiedTime = time.Now() // Update cart's modification time

	if _, ok := (*cart).Products[productId]; ok { //If product already exists in the cart
		return UpdateProduct(mongoSession, storeId, productId, quantity, userId, uniqueId, source)
		//return nil, errors.New("Product already exists on the cart, use other endpoints if you want to change quantity or remove the product")
	} else if len((*cart).Products) == 0 { // If there is no product in the cart
		(*cart).Products = make(map[string]map[string]interface{}, 1)
		//(*cart).Products[productId] = make(map[string]interface{}, 1)
	} else { // If cart is not empty but there's no item from the store id
		(*cart).Products[productId] = make(map[string]interface{}, 1)
	}

	// create product line item
	productMap := make(map[string]interface{}, 5)
	productMap[`qty`] = quantity
	productMap[`variant_sku`] = product[`variant_sku`]
	productMap[`variant_title`] = product[`title`]
	productMap[`price`] = applicablePrice
	productMap[`flash_applied`] = isActive
	productMap[`productdetail`] = product

	// Add the product line item to cart
	(*cart).Products[productId] = productMap

	if cartDocErr == mgo.ErrNotFound { // If cart isn't found on mongo we insert new cart
		err = mongoCollection.Insert(cart)
		if err != nil {
			return nil, quantity, errors.New("Creating new Cart failed")
		}
	} else { // If cart is already on mongo we update it
		err = mongoCollection.UpdateId((*cart).Id, bson.M{"$set": bson.M{"modified_time": cart.ModifiedTime, "items." + productId: (*cart).Products[productId]}})
		if err != nil {
			return nil, quantity, errors.New("Updating the current cart failed")
		}
	}
	//mongoSession.Close()
	return product, quantity, nil
}

func UpdateCartProductDetail(cart *model.Cart, oproduct model.Product, price float64, isActive bool) error {

	product := oproduct.Attributes
	productId := product["id"].(string)
	qty := product["qty"].(string)
	//@TO-DO: create proper mongo connection
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return err
	}
	defer mongoSession.Close()

	mongoCollection := component.CartsCollection(mongoSession)

	(*cart).ModifiedTime = time.Now()

	if _, ok := (*cart).Products[productId]; !ok {
		return nil
	}

	//TO DO: Multiple product processing
	dataSet := bson.M{
		"modified_time": cart.ModifiedTime,
		"items." + productId + ".productdetail.effective_price": price,
		"items." + productId + ".price":                         price,
		"items." + productId + ".qty":                           qty,
		"items." + productId + ".flash_applied":                 isActive,
	}

	err = mongoCollection.UpdateId((*cart).Id, bson.M{"$set": dataSet})
	if err != nil {
		return errors.New("Updating the current cart failed")
	}

	cart.Products[productId]["productdetail"].(map[string]interface{})["effective_price"] = price
	cart.Products[productId]["price"] = price
	cart.Products[productId]["qty"] = qty
	cart.Products[productId]["flash_applied"] = isActive

	return nil
}

func GetQtyAllowed(product map[string]interface{}, quantity string, isActive bool) (int, string) {

	defaultMaximumOnCart := config.GetString("product.maximum_on_cart")
	quantityInt, _ := strconv.Atoi(quantity)
	maxQuantity, _ := strconv.Atoi(product["limit_quantity_on_cart"].(string))
	if isActive {
		//@TODO:Set actual default current value is 2
		defaultMaximumOnCart = config.GetString("product.maximum_on_cart_sale")
		maxQuantity = int(product["limit_quantity_on_cart_sale"].(float64))
	}
	defaultMaximumOnCartInt, _ := strconv.Atoi(defaultMaximumOnCart)
	if maxQuantity > 0 {
		if quantityInt > maxQuantity {
			quantity = strconv.Itoa(maxQuantity)
			quantityInt = maxQuantity
		}
	} else {
		if quantityInt > defaultMaximumOnCartInt {
			quantity = defaultMaximumOnCart
			quantityInt = defaultMaximumOnCartInt
		}
	}
	return quantityInt, quantity
}

//@TO-DO: merge this method to Add2Cart, use 'mode' instead of create similar 2 method
func UpdateProduct(mongoSession *mgo.Session, storeId, productId, quantity, userId, uniqueId string, source string) (map[string]interface{}, string, error) {

	storeIdInt, err := strconv.Atoi(storeId)
	if err != nil {
		return nil, quantity, errors.New(fmt.Sprintf("invalid parameter Store ID: %v", storeId))
	}

	productIdInt, err := strconv.Atoi(productId)
	if err != nil {
		return nil, quantity, errors.New(fmt.Sprintf("'product_id' is not numeric: %v", productId))
	}

	quantityInt, err := strconv.Atoi(quantity)
	if err != nil || quantityInt < 1 {
		return nil, quantity, errors.New(fmt.Sprintf("'quantity' is not numeric or out of range: %s", quantity))
	}

	adapter, err := GetProdSrcAdapter()
	if err != nil {
		return nil, quantity, err
	}
	productDocument, err := adapter.GetByID(productIdInt)
	if err != nil {
		return nil, quantity, errors.New(fmt.Sprintf("product with id:%s can not be found", productId))
	}

	product := productDocument.Attributes

	// Validation if store id from the request matches product's real store id
	var f float64
	if val, found := product["store_id"].(string); found {
		f, _ = strconv.ParseFloat(val, 64)
	} else {
		f = product["store_id"].(float64)
	}
	if int(f) != storeIdInt {
		return nil, quantity, errors.New(fmt.Sprintf("Product's store id doesn't match with store id from request"))
	}

	// Check the stock availability
	isActive, applicablePrice, availableStock, errStock := GetApplicablePrice(product)

	/* Quantity validations */
	quantityInt, quantity = GetQtyAllowed(product, quantity, isActive)

	var availableStockString string
	if errStock {
		return nil, quantity, errors.New("Available stock is not accessible.")
	} else {
		availableStockInt := int(availableStock)
		availableStockString = strconv.Itoa(availableStockInt)
		if availableStockInt == 0 {
			return nil, quantity, errors.New("Stock is zero.")
		}
		if quantityInt > availableStockInt {
			quantity = availableStockString
			quantityInt = availableStockInt
		}
	}

	/* END Of Quantity validations */

	mongoCollection := component.CartsCollection(mongoSession)
	filter := bson.M{"customer_id": userId, "store_id": storeIdInt}
	if userId == "1" {
		filter["uniqueid"] = uniqueId
	}

	cart := &model.Cart{}
	cartDocErr := mongoCollection.Find(filter).One(&cart)
	if cartDocErr != nil && cartDocErr != mgo.ErrNotFound {
		return nil, quantity, cartDocErr
	} else if cartDocErr == mgo.ErrNotFound { // Cart doesn't exists
		return nil, quantity, errors.New("Cart was not found.")
	}

	if _, ok := (*cart).Products[productId]; !ok { //If product does not exists in the cart
		return nil, quantity, errors.New("Product was not found on the cart.")
	}

	// if (*cart).Products[productId]["qty"] == quantity {
	// 	if (*cart).Products[productId]["qty"] == availableStockString {
	// 		return nil, errors.New("Available Stock is same as current quantity.")
	// 	} else {
	// 		return nil, errors.New("Provided quantity is same as current quantity.")
	// 	}
	// }

	// re-create product line item and replace the current one
	productMap := make(map[string]interface{}, 5)
	productMap[`qty`] = quantity
	productMap[`variant_sku`] = product[`variant_sku`]
	productMap[`variant_title`] = product[`title`]
	productMap[`price`] = applicablePrice
	productMap[`productdetail`] = product
	productMap[`flash_applied`] = isActive

	// Add the product line item to cart
	(*cart).Products[productId] = productMap

	// only update the quantity field of the document
	//err = mongoCollection.UpdateId((*cart).Id, bson.M{"$set": bson.M{"products." + productId + ".qty": quantity}})
	//err = mongoCollection.UpdateId((*cart).Id, cart)
	err = mongoCollection.UpdateId((*cart).Id, bson.M{"$set": bson.M{"modified_time": cart.ModifiedTime, "items." + productId: (*cart).Products[productId]}})
	if err != nil {
		return nil, quantity, errors.New("Updating the current cart failed.")
	}
	return product, quantity, nil
}

// SetCurrentCartDistance updates the distance in mongo for the provided cartId
func SetCurrentCartDistance(cartId bson.ObjectId, distance int, storeType string) (error) {
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return err
	}
	defer mongoSession.Close()
	mongoCollection := component.CartsCollection(mongoSession)
    return mongoCollection.UpdateId(cartId, bson.M{"$set": bson.M{"distance": distance, "store_type": storeType}})
}

func SetCurrentCartPaymentMethod(cartId bson.ObjectId, paymentMethodId string) (error) {
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return err
	}
	defer mongoSession.Close()
	mongoCollection := component.CartsCollection(mongoSession)
    return mongoCollection.UpdateId(cartId, bson.M{"$set": bson.M{"payment_method_id": paymentMethodId}})
}

func SetCartDeliveryService(cartId bson.ObjectId, deliveryServiceId, dailySlotId, mode string) (error) {
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return err
	}
	defer mongoSession.Close()
	if mode == `` {
		mode = `shipping`
	}
	mongoCollection := component.CartsCollection(mongoSession)
    return mongoCollection.UpdateId(cartId, bson.M{"$set": bson.M{"delivery_service_id": deliveryServiceId, "daily_slot_id": dailySlotId, "delivery_type": mode}})
}

func GetCartData(storeId, userId, uniqueId string, kickDiscount, paymentCompleted bool) (*model.Cart, string, error) {
	if kickDiscount {
		RemoveDiscountRuleFromCart(userId, uniqueId, storeId, "")
	}

	storeIdInt, err := strconv.Atoi(storeId)
	if err != nil {
		return nil, "", errors.New(fmt.Sprintf("invalid parameter Store ID: %v", storeId))
	}

	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, "", err
	}
	defer mongoSession.Close()

	filter := bson.M{"customer_id": userId, "store_id": storeIdInt}
	if userId == "1" || userId == "0"{
		filter["uniqueid"] = uniqueId
	}

	cart := &model.Cart{}
	mongoCollection := component.CartsCollection(mongoSession, storeId)
	e := mongoCollection.Find(filter).One(&cart)
	if e != nil {
		return nil, "", e
	}

	if paymentCompleted {
		return cart, "", nil
	}
	if !helper.IsDigitalStore(storeId) {
		// Check latest price from solr, update cart object if needed
		adapter, err := GetProdSrcAdapter()
		if err != nil {
			return nil, "", errors.New("Latest price check failure (" + err.Error() + ")")
		}
		oldCartProductCount := len(cart.Products)
		updatedProducts, err2 := adapter.UpdateLatestPrice(cart)
		if err2 != nil {
			return nil, "", errors.New("Latest price check failure (" + err.Error() + ")")
		}
		removedProducts := oldCartProductCount - len(cart.Products)
		updatedProductsCount := len(updatedProducts)
		if removedProducts > 0 && updatedProductsCount > 0 {
			return cart, "Removed " + strconv.Itoa(removedProducts) + " Products Due To Stock Restrictions." + "Updated Price for " + strconv.Itoa(updatedProductsCount) + " Products Due to Sale", nil
		} else if updatedProductsCount > 0 {
			return cart, "Updated Price for " + strconv.Itoa(updatedProductsCount) + " Products Due to Sale", nil
		} else if removedProducts > 0 {
			return cart, "Removed " + strconv.Itoa(removedProducts) + " Products Due to Stock Restrictions", nil
		}
	}
	return cart, "", nil
}

func GetCartIncluded(cart *model.Cart, params map[string]string) (pcData []model.ItemData, includedData []model.DataIncludedCart, total float64, totalQty int, err error) {
	if cart == nil {
		err = errors.New("the cart is empty")
		return
	}
	includedData = []model.DataIncludedCart{}
	pcData = []model.ItemData{}
	//get master code
	master_code, err := NewRedisHandler(component.RedisClient("master")).GetHyperCodeCategory()
	if err != nil {
		return pcData, includedData, total, totalQty, err
	}

	tls := false
	if params["tls"] == "1" {
		tls = true
	}

	hyperParentCatID := config.GetInt("parent_category_id")
	parentCat := make(map[string]string)
	parentCatProd := make(map[string][]string)
	for prodID, val := range cart.Products {
		var thumb string
		price, ok := val["price"].(float64)
		if !ok {
			price, _ = strconv.ParseFloat(val["price"].(string), 64)
		}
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
		basePrice, _ := detail["normal_price"].(string)
		// effectivePrice, _ := detail["effective_price"].(float64)
		brandName, _ := detail["brand_name"].(string)

		// getting the parent categories
		var (
			n     int
			idx   int
			nName string
		)
		// fmt.Print(cat_ids)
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
		flQty, _ := strconv.ParseFloat(qty, 64)
		sbTotal := flQty * price
		sbTotal = sbTotal - promotionDiscAmount

		total += sbTotal
		totalQty += intQty
		basePriceFloat, _ := strconv.ParseFloat(basePrice, 64)
		totalBasePriceFloat := basePriceFloat * flQty
		discount := helper.GetDiscount(totalBasePriceFloat, sbTotal)
		prodIncluded := model.DataIncludedCart{
			Type: "cart_product",
			ID:   prodID,
			Attributes: model.IncludedAttributeCart{
				Title:     val["variant_title"].(string),
				Variant:   variantValue,
				Thumbnail: thumb,
				Pricing: &model.Pricing{
					Currency:       helper.GetCurrencyText(),
					BasePrice:      helper.FloatToString(totalBasePriceFloat, 2),
					EffectivePrice: helper.FloatToString(price, 2),
					Discount:       helper.FloatToString(discount, 2),
					SubTotal:       helper.FloatToString(sbTotal, 2),
				},
				Quantity:     qty,
				BrandName:    brandName,
				CategoryName: cat_names[0].(string),
			},
			Links: &model.Links{
				Self: helper.GetProductURL(prodID, params["host"], tls),
			},
		}
		
		prodIncluded.Attributes.DiscountApplied = itemDiscounts
		prodIncluded.Attributes.Flash = GetFlashDetail(detail)
		prodIncluded.Attributes.MaxQuantity = GetProductMaxQuantity(detail)
		includedData = append(includedData, prodIncluded)
	}

	for pID := range parentCat {
		pcData = append(pcData, model.ItemData{Type: "parent_category", ID: pID})
	}

	for pID, names := range parentCatProd {
		prodData := []model.ItemData{}
		for _, name := range names {
			prodData = append(prodData, model.ItemData{Type: "cart_product", ID: name})
		}

		code := helper.GetHyperCategoryCode(master_code[pID])
		pcIncluded := model.DataIncludedCart{
			Type: "parent_category",
			ID:   pID,
			Attributes: model.IncludedAttributeCart{
				Title: parentCat[pID],
				Code:  code,
			},
			Relationships: &model.CartProduct{
				Products: &model.CartProductData{
					Data: prodData,
				},
			},
		}
		includedData = append(includedData, pcIncluded)
	}

	return pcData, includedData, total, totalQty, nil
}

/**
return cart/order.cart total amount (after deducting the discount)
*/
func GetCartTotal(cart *model.Cart, includeDiscount bool) float64 {
	var total float64
	for _, val := range cart.Products {
		var promotionDiscAmount float64
		priceString := strconv.FormatFloat(val[`price`].(float64), 'f', 0, 64)
		price, _ := strconv.ParseFloat(priceString, 64)
		qty, _ := val["qty"].(string)
		flQty, _ := strconv.ParseFloat(qty, 64)
		promotionDiscounts, _ := val["discounts"].(map[string]interface{})
		for _, proDis := range promotionDiscounts {
			disc := proDis.(map[string]interface{})
			promotionDiscAmount =  promotionDiscAmount + disc[`total_discount`].(float64)
		}
		total += flQty * price
		total = total - promotionDiscAmount
	}

	if includeDiscount {
		total -= GetCartDiscount(cart)
	}

	// @todo: is necessary?! should we log?
	if total < 0 {
		total = 0
	}
	return total
}

/**
returns total discount of the cart
*/
func GetCartDiscount(cart *model.Cart) (totalDiscount float64) {
	if len(cart.Discounts) > 0 {
		for _, v := range cart.Discounts {
			vmap, ok := v.(bson.M)
			if !ok {
				vmap, ok = v.(map[string]interface{})
			}
			discount, ok2 := vmap["discount_total"].(float64)
			if ok && ok2 {
				totalDiscount += discount
			}
		}
	}

	return
}

func (this *DBHandler) GetAvailableShippingPaymentMethods(storeId, deliveryTimeID, clientId string, clientVersion string, total float64) ([]model.ListPaymentIncluded, error) {
	ctx := "GetAvailablePaymentMethods"
	dataPayments := []model.ListPaymentIncluded{}
	if total == 0 {
		pay := model.ListPaymentIncluded{}
		pay.Type = "payment_method"
		pay.ID = strconv.Itoa(model.PAYMENT_BY_GRATIS)
		pay.Attributes.Title = payment_title[model.PAYMENT_BY_GRATIS]
		pay.Attributes.Method = payment_method[model.PAYMENT_BY_GRATIS]
		pay.Attributes.Description = payment_method_desc[model.PAYMENT_BY_GRATIS]
		dataPayments = append(dataPayments, pay)
	} else {
		_sql := `SELECT a.id, a.min_amount AS min, a.max_amount AS max
						FROM payment_methods a
						INNER JOIN hyper_delivery_time_payments b ON b.payment_method_id=a.id
						INNER JOIN hyper_delivery_time_slots c ON c.hyper_delivery_time_id = b.hyper_delivery_time_id AND c.fg_active = 1 AND c.store_id = ?
						INNER JOIN hyper_delivery_times hdt ON hdt.id = c.hyper_delivery_time_id
						WHERE `

		if !config.GetBool("payment.show_all") {
			_sql = _sql + `a.fg_status = 1 AND `
		}

		_sql = _sql + `a.id IN (?) AND c.id = ?
							AND
							(
								time_to_sec(timediff(CONCAT(DATE_ADD(CURDATE(), INTERVAL IF((c.dayofweek - (WEEKDAY(NOW()) + 1) >= 0), (c.dayofweek - (WEEKDAY(NOW()) + 1)), (7 - (WEEKDAY(NOW()) + 1) + c.dayofweek )) DAY), " ", hdt.start_time), NOW() )) / 3600 > b.max_paid_before_hour + 1
								OR b.max_paid_before_hour IS NULL
								OR b.max_paid_before_hour = "0.0"
							) order by a.fg_sequence ASC
							`
		var (
			id  int64
			min float64
			max float64
		)

		isNewer, _ := helper.IsVersionLower(model.MINIMUM_VERSION_PAYMENT_METHODS_INSTALLMENT, clientVersion)
		paymentModel := model.AllowedPaymentMethodsNonInstallment
		if isNewer {
			paymentModel = model.AllowedPaymentMethods
		}

		isOVOapplied, _ := helper.IsVersionLower(model.MINIMUM_VERSION_PAYMENT_METHODS_OVO, clientVersion)
		if isOVOapplied {
			paymentModel = append(paymentModel, model.PAYMENT_BY_OVO)
		}
		isQRISapplied, _ := helper.IsVersionLower(model.MINIMUM_VERSION_PAYMENT_METHODS_NOBU_QRIS, clientVersion)
		if isQRISapplied {
			paymentModel = append(paymentModel, model.PAYMENT_BY_NOBU_QR)
		}
		isMIDTRANSapplied, _ := helper.IsVersionLower(model.MINIMUM_VERSION_PAYMENT_METHODS_MIDTRANS, clientVersion)
		if isMIDTRANSapplied {
			paymentModel = append(paymentModel, model.PAYMENT_BY_MIDTRANS)
		}
		isSHOPEEPAYapplied, _ := helper.IsVersionLower(model.MINIMUM_VERSION_PAYMENT_METHODS_SHOPEEPAY, clientVersion)
		if isSHOPEEPAYapplied {
			paymentModel = append(paymentModel, model.PAYMENT_BY_SHOPEEPAY)
		}
		rows, err := this.DB(false).Raw(_sql, storeId, paymentModel, deliveryTimeID).Rows()
		if err != nil {
			helper.Log(log.ErrorLevel, err.Error(), ctx, "fetch")
			return dataPayments, err
		}
		defer rows.Close()

		// declare address structure
		for rows.Next() {
			if err := rows.Scan(&id, &min, &max); err != nil {
				helper.Log(log.ErrorLevel, err.Error(), "ctx", "scan")
				continue
			}

			// check the minimum & max amount
			if (total >= min || min == 0) && (total <= max || max == 0) {
				pay := model.ListPaymentIncluded{}
				pay.Type = "payment_method"
				pay.ID = strconv.Itoa(int(id))
				pay.Attributes.Title = payment_title[int(id)]
				pay.Attributes.Method = payment_method[int(id)]
				pay.Attributes.Description = payment_method_desc[int(id)]

				if int(id) != model.PAYMENT_BY_DOKU_CC && (payment_method[int(id)] == COMMERCE_CC || payment_method[int(id)] == COMMERCE_INSTALLMENT) {
					pay.Attributes.Settings = &model.PaymentSetting{}
					pay.Attributes.Settings.ClientKey = config.GetString("payment.veritrans.client_id")
					pay.Attributes.Settings.ApiURL = config.GetString("payment.veritrans.api_url")
				}

				if payment_method[int(id)] == COMMERCE_INSTALLMENT {
					items := []model.ItemData{}
					ListBanks := GetBanks(config.GetBool("payment.installment.show_all"), total)
					for k := range ListBanks {
						item := model.ItemData{}
						item.ID = strconv.Itoa(k)
						item.Type = "bank"

						items = append(items, item)
					}
					pay.Relationships.Banks.Data = items
				}

				if payment_method[int(id)] == COMMERCE_VA_BCA {
					bcaVaAppMinVersion := ""

					if clientId == "hyper_ios_phone" {
						bcaVaAppMinVersion = model.MINIMUM_VERSION_PAYMENT_METHODS_BCA_VA_IOS
					} else if clientId == "hyper_droid_phone" {
						bcaVaAppMinVersion = model.MINIMUM_VERSION_PAYMENT_METHODS_BCA_VA_ANDROID
					}

					if bcaVaAppMinVersion != "" {
						isAllowedBCAVa, _ := helper.IsVersionLower(bcaVaAppMinVersion, clientVersion)
						if isAllowedBCAVa {
							dataPayments = append(dataPayments, pay)
						}
					}

					continue
				}

				dataPayments = append(dataPayments, pay)
			}
		}
	}

	return dataPayments, nil
}

func (this *DBHandler) GetAvailablePickupPaymentMethods(storeId, deliveryTimeID, clientId string, CurrentVersion string, total float64) ([]model.ListPaymentIncluded, error) {
	ctx := "GetAvailablePaymentMethods"
	dataPayments := []model.ListPaymentIncluded{}
	if total == 0 {
		pay := model.ListPaymentIncluded{}
		pay.Type = "payment_method"
		pay.ID = strconv.Itoa(model.PAYMENT_BY_GRATIS)
		pay.Attributes.Title = payment_title[model.PAYMENT_BY_GRATIS]
		pay.Attributes.Method = payment_method[model.PAYMENT_BY_GRATIS]
		pay.Attributes.Description = payment_method_desc[model.PAYMENT_BY_GRATIS]
		dataPayments = append(dataPayments, pay)
	} else {

		_sql := `SELECT a.id, a.min_amount AS min, a.max_amount AS max
						FROM payment_methods a
						INNER JOIN hyper_collect_time_payments b ON b.payment_method_id=a.id
						INNER JOIN hyper_collect_time_slots c ON c.hyper_collect_time_id = b.hyper_collect_time_id AND c.fg_active = 1 AND c.store_id = ?
						INNER JOIN hyper_collect_times hdt ON hdt.id = c.hyper_collect_time_id
						WHERE `

		if !config.GetBool("payment.show_all") {
			_sql = _sql + `a.fg_status = 1 AND `
		}

		_sql += `a.id IN (?) AND c.id = ?
							AND
							(
								time_to_sec(timediff(CONCAT(DATE_ADD(CURDATE(), INTERVAL IF((c.dayofweek - (WEEKDAY(NOW()) + 1) >= 0), (c.dayofweek - (WEEKDAY(NOW()) + 1)), (7 - (WEEKDAY(NOW()) + 1) + c.dayofweek )) DAY), " ", hdt.start_time), NOW() )) / 3600 > b.max_paid_before_hour + 1
								OR b.max_paid_before_hour IS NULL
								OR b.max_paid_before_hour = "0.0"
							) order by a.fg_sequence ASC
							`
		var (
			id  int64
			min float64
			max float64
		)

		isNewer, _ := helper.IsVersionLower(model.MINIMUM_VERSION_PAYMENT_METHODS_INSTALLMENT, CurrentVersion)
		paymentModel := model.AllowedPaymentMethodsNonInstallment
		if isNewer {
			paymentModel = model.AllowedPaymentMethods
		}

		isOVOapplied, _ := helper.IsVersionLower(model.MINIMUM_VERSION_PAYMENT_METHODS_OVO, CurrentVersion)
		if isOVOapplied {
			paymentModel = append(paymentModel, model.PAYMENT_BY_OVO)
		}
		isQRISapplied, _ := helper.IsVersionLower(model.MINIMUM_VERSION_PAYMENT_METHODS_NOBU_QRIS, CurrentVersion)
		if isQRISapplied {
			paymentModel = append(paymentModel, model.PAYMENT_BY_NOBU_QR)
		}
		isMIDTRANSapplied, _ := helper.IsVersionLower(model.MINIMUM_VERSION_PAYMENT_METHODS_MIDTRANS, CurrentVersion)
		if isMIDTRANSapplied {
			paymentModel = append(paymentModel, model.PAYMENT_BY_MIDTRANS)
		}
		isSHOPEEPAYapplied, _ := helper.IsVersionLower(model.MINIMUM_VERSION_PAYMENT_METHODS_SHOPEEPAY, CurrentVersion)
		if isSHOPEEPAYapplied {
			paymentModel = append(paymentModel, model.PAYMENT_BY_SHOPEEPAY)
		}
		rows, err := this.DB(false).Raw(_sql, storeId, paymentModel, deliveryTimeID).Rows()
		if err != nil {
			helper.Log(log.ErrorLevel, err.Error(), ctx, "fetch")
			return dataPayments, err
		}
		defer rows.Close()

		// declare address structure
		for rows.Next() {
			if err := rows.Scan(&id, &min, &max); err != nil {
				helper.Log(log.ErrorLevel, err.Error(), "ctx", "scan")
				continue
			}

			// check the minimum & max amount
			if (total >= min || min == 0) && (total <= max || max == 0) {
				pay := model.ListPaymentIncluded{}
				pay.Type = "payment_method"
				pay.ID = strconv.Itoa(int(id))
				pay.Attributes.Title = payment_title[int(id)]
				pay.Attributes.Method = payment_method[int(id)]
				pay.Attributes.Description = payment_method_desc[int(id)]

				if payment_method[int(id)] == COMMERCE_CC || payment_method[int(id)] == COMMERCE_INSTALLMENT {
					pay.Attributes.Settings = &model.PaymentSetting{}
					pay.Attributes.Settings.ClientKey = config.GetString("payment.veritrans.client_id")
					pay.Attributes.Settings.ApiURL = config.GetString("payment.veritrans.api_url")
				}

				if payment_method[int(id)] == COMMERCE_INSTALLMENT {
					items := []model.ItemData{}
					ListBanks := GetBanks(config.GetBool("payment.installment.show_all"), total)
					for k := range ListBanks {
						item := model.ItemData{}
						item.ID = strconv.Itoa(k)
						item.Type = "bank"

						items = append(items, item)
					}
					pay.Relationships.Banks.Data = items
				}

				if payment_method[int(id)] == COMMERCE_VA_BCA {
					bcaVaAppMinVersion := ""

					if clientId == "hyper_ios_phone" {
						bcaVaAppMinVersion = model.MINIMUM_VERSION_PAYMENT_METHODS_BCA_VA_IOS
					} else if clientId == "hyper_droid_phone" {
						bcaVaAppMinVersion = model.MINIMUM_VERSION_PAYMENT_METHODS_BCA_VA_ANDROID
					}

					if bcaVaAppMinVersion != "" {
						isAllowedBCAVa, _ := helper.IsVersionLower(bcaVaAppMinVersion, CurrentVersion)
						if isAllowedBCAVa {
							dataPayments = append(dataPayments, pay)
						}
					}

					continue
				}

				dataPayments = append(dataPayments, pay)
			}
		}
	}

	return dataPayments, nil
}

func (this *DBHandler) GetAvailableDigitalPaymentMethods(storeId, clientId string, clientVersion string, total float64) ([]model.ListPaymentIncluded, error) {
	ctx := "GetAvailablePaymentMethods"
	dataPayments := []model.ListPaymentIncluded{}
	if total == 0 {
		pay := model.ListPaymentIncluded{}
		pay.Type = "payment_method"
		pay.ID = strconv.Itoa(model.PAYMENT_BY_GRATIS)
		pay.Attributes.Title = payment_title[model.PAYMENT_BY_GRATIS]
		pay.Attributes.Method = payment_method[model.PAYMENT_BY_GRATIS]
		pay.Attributes.Description = payment_method_desc[model.PAYMENT_BY_GRATIS]
		dataPayments = append(dataPayments, pay)
	} else {
		_sql := `SELECT a.id, a.min_amount AS min, a.max_amount AS max
						FROM payment_methods a
						WHERE
							a.fg_status = 1 AND
							a.id IN (?)
							`
		var (
			id  int64
			min float64
			max float64
		)

		paymentModel := model.AllowedDigitalPaymentMethods

		rows, err := this.DB(false).Raw(_sql, paymentModel).Rows()
		if err != nil {
			helper.Log(log.ErrorLevel, err.Error(), ctx, "fetch")
			return dataPayments, err
		}
		defer rows.Close()

		// declare address structure
		for rows.Next() {
			if err := rows.Scan(&id, &min, &max); err != nil {
				helper.Log(log.ErrorLevel, err.Error(), "ctx", "scan")
				continue
			}

			// check the minimum & max amount
			if (total >= min || min == 0) && (total <= max || max == 0) {
				pay := model.ListPaymentIncluded{}
				pay.Type = "payment_method"
				pay.ID = strconv.Itoa(int(id))
				pay.Attributes.Title = payment_title[int(id)]
				pay.Attributes.Method = payment_method[int(id)]
				pay.Attributes.Description = payment_method_desc[int(id)]

				if payment_method[int(id)] == COMMERCE_CC {
					pay.Attributes.Settings = &model.PaymentSetting{}
					pay.Attributes.Settings.ClientKey = config.GetString("payment.veritrans.client_id")
					pay.Attributes.Settings.ApiURL = config.GetString("payment.veritrans.api_url")
				}

				if payment_method[int(id)] == COMMERCE_VA_BCA {
					bcaVaAppMinVersion := ""

					if clientId == "hyper_ios_phone" {
						bcaVaAppMinVersion = model.MINIMUM_VERSION_PAYMENT_METHODS_BCA_VA_IOS
					} else if clientId == "hyper_droid_phone" {
						bcaVaAppMinVersion = model.MINIMUM_VERSION_PAYMENT_METHODS_BCA_VA_ANDROID
					}

					if bcaVaAppMinVersion != "" {
						isAllowedBCAVa, _ := helper.IsVersionLower(bcaVaAppMinVersion, clientVersion)
						if isAllowedBCAVa {
							dataPayments = append(dataPayments, pay)
						}
					}

					continue
				}

				dataPayments = append(dataPayments, pay)
			}
		}
	}

	return dataPayments, nil
}

func ApplyDiscountRuleToCart(userId, uniqueId, storeID, couponCode, paymentMethodID, deliveryMode string, createRequestOrder bool) (*model.Cart, error) {
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, err
	}
	defer mongoSession.Close()

	storeIDint, _ := strconv.Atoi(storeID)

	//Include store id to switch cart if its a digital store
	mongoCollection := component.CartsCollection(mongoSession, storeID)
	filter := bson.M{"customer_id": userId, "store_id": storeIDint}
	if userId == strconv.Itoa(GUEST_ID) {
		filter["uniqueid"] = uniqueId
	}

	cart := &model.Cart{}
	cartDocErr := mongoCollection.Find(filter).One(&cart)
	if cartDocErr != nil && cartDocErr != mgo.ErrNotFound {
		return nil, cartDocErr
	} else if cartDocErr == mgo.ErrNotFound {
		return nil, errors.New("cart was not found")
	}
	if !createRequestOrder {
		cart, err = RemoveDiscountRuleFromCart(userId, uniqueId, storeID, couponCode)
		if err != nil {
			return nil, err
		}
	}
	if createRequestOrder {
		cart.CreateRequestOrder = true
	}
	if err := SetCurrentCartPaymentMethod(cart.Id, paymentMethodID); err != nil {
		return nil, err
	}
	cart.PaymentMethodId = paymentMethodID
	cart.DeliveryType = deliveryMode
	//rs := ProcessDiscountRule(mongoSession, cart, couponCode)
	rs := ProcessDiscountRuleService(cart, couponCode)
	if rs["status"] == "1" {
		newcart := rs["cart"].(*model.Cart)
		update := bson.M{"modified_time": time.Now(), "items": newcart.Products, "discount_rule_applied": newcart.DiscountRuleApplied, 
		"coupon": newcart.Coupon, "discounts": newcart.Discounts, "promotion_qualifier": newcart.PromotionQualifier}
		err := mongoCollection.UpdateId(cart.Id, bson.M{"$set": update})
		if err != nil {
			return nil, errors.New("Updating the current cart failed")
		}
		return newcart, nil
	} else {
		_, err := RemoveDiscountRuleFromCart(userId, uniqueId, storeID, couponCode)
		if err != nil {
			return nil, err
		}
	}
	return nil, errors.New(rs["msg"].(string))
}

func RemoveDiscountRuleFromCart(userId, uniqueId, storeID, couponCode string) (*model.Cart, error) {

	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, err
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
		return nil, cartDocErr
	} else if cartDocErr == mgo.ErrNotFound {
		return nil, errors.New("Cart was not found.")
	}

	newcart := removeDiscountRule(mongoSession, cart, couponCode)
	update := bson.M{"modified_time": time.Now(), "items": newcart.Products, "card_number": newcart.CardNumber, "discount_rule_applied": newcart.DiscountRuleApplied, "coupon": newcart.Coupon, "discounts": newcart.Discounts}
	e := mongoCollection.UpdateId(cart.Id, bson.M{"$set": update})
	if e != nil {
		return nil, errors.New("Updating the current cart failed")
	}
	return newcart, nil
}

func ApplyCardNumberToCart(userId, uniqueId, storeID, binCode string, paymentMethodID, deliveryMode string, removeCoupon bool) (*model.Cart, error) {

	mongoSession, err := component.MongoSession("")
	if err != nil {
		return nil, err
	}
	defer mongoSession.Close()

	storeIDint, _ := strconv.Atoi(storeID)
	mongoCollection := component.CartsCollection(mongoSession)
	filter := bson.M{"customer_id": userId, "store_id": storeIDint}
	if userId == "1" {
		filter["uniqueid"] = uniqueId
	}

	cart := &model.Cart{}
	cartDocErr := mongoCollection.Find(filter).One(&cart)
	if cartDocErr != nil && cartDocErr != mgo.ErrNotFound {
		return nil, cartDocErr
	} else if cartDocErr == mgo.ErrNotFound {
		return nil, errors.New("Cart was not found.")
	}
	if err := SetCurrentCartPaymentMethod(cart.Id, paymentMethodID); err != nil {
		return nil, err
	}
	newcart := removeDiscountBinRule(mongoSession, cart, removeCoupon)
	updateCart := bson.M{"modified_time": time.Now(), "items": newcart.Products, "discount_rule_applied": newcart.DiscountRuleApplied, 
	"discounts": newcart.Discounts, "rule_id_bin": "", "card_number": binCode, "coupon": newcart.Coupon }
	err = mongoCollection.UpdateId(cart.Id, bson.M{"$set": updateCart})
	if err != nil {
		return nil, errors.New("Updating the current cart failed")
	}

	cartDocErr = mongoCollection.Find(filter).One(&cart)
	if cartDocErr != nil && cartDocErr != mgo.ErrNotFound {
		return nil, cartDocErr
	} else if cartDocErr == mgo.ErrNotFound {
		return nil, errors.New("Cart was not found.")
	}
	cart.DeliveryType = deliveryMode
	cart.Coupon = ""
	rs := ProcessBinRule(mongoSession, cart, binCode, paymentMethodID)
	if rs["status"] == "1" {
		newcart := rs["cart"].(*model.Cart)
		updateCart := bson.M{"modified_time": time.Now(), "items": newcart.Products, "discount_rule_applied": newcart.DiscountRuleApplied, "discounts": newcart.Discounts}
		err := mongoCollection.UpdateId(cart.Id, bson.M{"$set": updateCart})
		if err != nil {
			return nil, errors.New("Updating the current cart failed")
		}
		cartDocErr = mongoCollection.Find(filter).One(&cart)
		if cartDocErr != nil && cartDocErr != mgo.ErrNotFound {
			return nil, cartDocErr
		} else if cartDocErr == mgo.ErrNotFound {
			return nil, errors.New("Cart was not found.")
		}

		return cart, nil
	} else {
		return nil, errors.New(rs["msg"].(string))
	}
}

func CartDeleteByUserID(storeId, userId, uniqueId string) error {
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return err
	}
	defer mongoSession.Close()

	cart := &model.Cart{}
	filter := bson.M{"customer_id": userId}
	if userId == "1" {
		filter["uniqueid"] = uniqueId
	}
	mongoCollection := component.CartsCollection(mongoSession, storeId)
	cartDocErr := mongoCollection.Find(filter).One(&cart)
	if cartDocErr != nil && cartDocErr != mgo.ErrNotFound {
		return cartDocErr
	} else if cartDocErr == mgo.ErrNotFound {
		//Do not return err if there is no record found
		return nil
	}

	err = mongoCollection.RemoveId((*cart).Id)
	return err
}

func GetHandlingFeeFromCart(cart *model.Cart) (handlingFee float64, err error) {
	if cart == nil {
		err := errors.New("the cart is empty")
		return handlingFee, err
	}
	for _, product := range cart.Products {
		productDetail, _ := product["productdetail"].(map[string]interface{})
		hFee, _ := productDetail["handling_fee"].(float64)
		qty, _ := product["qty"].(string)
		flotQty, _ := strconv.ParseFloat(qty, 64)
		handlingFee +=  (hFee * flotQty)
	}
	return handlingFee, nil
}


func (this *DBHandler) GetCategoryById(id interface{}) (model.Category, error) {
	ctx := "GetCategoryById"
	catID := ``
	switch v := id.(type) {
	case string:
		catID = v
	case int, int8, int16, int32, int64:
		catID = fmt.Sprintf("%v", v)
	}
	category := model.Category{Type: "category", ID: catID}
	_sql := "SELECT id, code, category from categories WHERE id = ?"
	
	err := this.DB(false).Raw(_sql, catID).Row().Scan(&category.Attributes.ID, &category.Attributes.Code, &category.Attributes.Category)
	if err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "GetCategoryById")
		return category, nil
	}
	return category, nil
}

func (db *DBHandler) GetPaymentMethods(userId, uniqueId string) (dataPayments []model.ListPaymentIncluded, items []model.ItemData, err error) {
	ctx := "GetAvailablePaymentMethods"
	var (
		rows *sql.Rows
		id, method, labelId, label 	string
		image 	sql.NullString
	)
	// TODO : Send wallet amount in payment method response (OVO)
	items = []model.ItemData{}
	dataPayments = []model.ListPaymentIncluded{}
	_sql := `SELECT pm.id, pm.payment_method, pm.payment_label_id, pm.image, label FROM payment_methods pm 
	JOIN payment_labels on payment_labels.id = pm.payment_label_id WHERE pm.fg_status = 1 
	ORDER BY payment_labels.sequence, pm.fg_sequence`
	rows, err = db.DB(false).Raw(_sql).Rows()
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), ctx, "fetch")
		return
	}
	defer rows.Close()
	ok := rows.Next()
	if err = rows.Scan(&id, &method, &labelId, &image, &label); err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "ctx", "scan")
		return
	}
	prevLabelId := labelId
	for ok {
		labelInclude := model.ListPaymentIncluded {
			Type: `label`,
			ID: labelId,
		}
		labelInclude.Attributes.Name = label
		labelInclude.Attributes.Title = label
		items = append(items, model.ItemData{Type: `label`, ID: labelId})
		paymentData := []model.ItemData{}
		for {
			paymentData = append(paymentData, model.ItemData{Type: `payment_method`, ID: id})
			dataPayment := model.ListPaymentIncluded{
				Type: `payment_method`,
				ID: id,
			}
			logo := helper.FromNullString(image)
			if logo == `` {
				logo = config.GetString(`default_images.payment`)
			}
			dataPayment.Attributes.Name = method
			dataPayment.Attributes.Title = method
			dataPayment.Attributes.Image = logo
			IdInt, _ := strconv.Atoi(id)
			if IdInt == model.PAYMENT_BY_OVO_WALLET {
				ovoBalance, _ := db.OvoWalletBalance(userId, uniqueId)
				if ovoBalance.Data.Attributes.OvoWalletBindStatus == `1` {
					dataPayment.Attributes.AccountInfo = ovoBalance.Data.Attributes.AccountInfo
				}
			}
			dataPayments = append(dataPayments, dataPayment)
			ok = rows.Next()
			if !ok {
				break
			}
			if err = rows.Scan(&id, &method, &labelId, &image, &label); err != nil {
				helper.Log(helper.InfoLevelLog, err.Error(), "ctx", "scan")
				return
			}
			if prevLabelId != labelId {
				break
			}
		}
		labelInclude.Relationships.PaymentMethods.Data = paymentData
		dataPayments = append(dataPayments, labelInclude)
	}
	return
}

func GetCartOriginalTotal(cart *model.Cart) float64 {
	var total float64
	for _, val := range cart.Products {
		priceString := strconv.FormatFloat(val[`price`].(float64), 'f', 0, 64)
		price, _ := strconv.ParseFloat(priceString, 64)
		qty, _ := val["qty"].(string)
		flQty, _ := strconv.ParseFloat(qty, 64)
		
		total += flQty * price
	}
	if total < 0 {
		total = 0
	}
	return total
}

func GetCartFinalTotal(storeId string, userId string, deviceId string, paymentMethodId string, deliveryServiceId, dailySlotId string) (*model.Cart, float64, error) {
	cart, _, err := GetCartData(storeId, userId, deviceId, false, true)
	if err != nil && err != mgo.ErrNotFound {
		return cart, 0.0, err
	} else if err == mgo.ErrNotFound {
		return cart, 0.0, errors.New("cart was not found")
	}

	if deliveryServiceId == ``{
		deliveryServiceId = helper.GetDefaultDeliveryServiceIdConfig()
	}
	dbHandler := NewDBHandler()
	deliveryService, err := dbHandler.GetDeliveryServiceById(deliveryServiceId)
	if err != nil {
		return cart, 0.0, errors.New("delivery service not found")
	}

	deliveryMode := deliveryService.Attributes.ServiceType
	// Validate payment method
	totalWithoutDiscount := GetCartTotal(cart, false)
	discountTotal := GetCartDiscount(cart)
	deliveryCost, err := dbHandler.GetDeliveryFeeV2(deliveryServiceId, dailySlotId)
	if err != nil {
		return cart, 0.0, err
	}
	if deliveryCost > 0 && deliveryMode == `shipping` {
		handlingFee, _ := GetHandlingFeeFromCart(cart)
		deliveryCost = deliveryCost + handlingFee
	}
	serviceFee := helper.GetServiceFeeConfig()
	convenienceFee := helper.CalculateConvenienceFee(int64(totalWithoutDiscount), storeId)
	total := totalWithoutDiscount + deliveryCost + float64(convenienceFee) + serviceFee - discountTotal
	return cart, total, nil
}

func CartExpired(cart *model.Cart) bool {
	if cart == nil {
		return false
	}
	cartExpiryDays := config.GetInt(`cart.expiry_days`)
	cartTime := cart.ModifiedTime.AddDate(0, 0, cartExpiryDays)
	return time.Now().After(cartTime)
}