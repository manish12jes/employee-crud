package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"gopkg.in/mgo.v2/bson"

	"github.com/spf13/cast"

	"github.com/mataharimall/hyperapi/component"
	discountcomp "github.com/mataharimall/hyperapi/component/discounts"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	config "github.com/spf13/viper"
)

func Logindiscount() string {
	if config.IsSet("discount.auth_required") && !config.GetBool("discount.auth_required") {
		return ""
	}

	redisClient := component.RedisClient("master")
	discounts := discountcomp.New(
		config.GetString("discount.base_url"),
		"",
		config.GetString("discount.bearer"),
	)

	loginParam := discountcomp.AuthRequest{}
	loginParam.Data.Attributes.Username = config.GetString("discount.username")
	loginParam.Data.Attributes.Password = config.GetString("discount.password")

	responseByte, err := discounts.Login(loginParam)

	if err != nil {
		return ""
	}
	var responses discountcomp.AuthResponse
	if err := json.Unmarshal(responseByte, &responses); err != nil {
		return responses.Data.Attributes.Token
	}
	redisClient.HSet("discount_rule_modules_token", "token", responses.Data.Attributes.Token)
	return responses.Data.Attributes.Token
}

func retrieveToken() string {
	if config.IsSet("discount.auth_required") && !config.GetBool("discount.auth_required") {
		return ""
	}

	redisClient := component.RedisClient("master")
	token, err := redisClient.HGet("discount_rule_modules_token", "token").Result()
	if err != nil || token == "" {
		token = Logindiscount()
	}
	return token
}

func ApplyDiscount(payload interface{}) (*discountcomp.CartResponse, error) {
	token := retrieveToken()
	discounts := discountcomp.New(
		config.GetString("discount.base_url"),
		token,
		config.GetString("discount.bearer"),
	)
	responseByte, err := discounts.ApplyDiscount(payload)
	if err != nil {
		if err.Error() == "401" || err.Error() == "500" {
			token = Logindiscount() // this should update Redis
			if token == "" { // i.e. login failed
				return nil, errors.New("Unable to apply discount")
			}
			return ApplyDiscount(payload) // recursion
		}
		return nil, err
	}
	var r discountcomp.CartResponse
	if err := json.Unmarshal(responseByte, &r); err != nil {
		return nil, err
	}
	return &r, nil
}

func CancelDiscount(payload interface{}) (*discountcomp.CancelResponse, error) {
	token := retrieveToken()
	discounts := discountcomp.New(
		config.GetString("discount.base_url"),
		token,
		config.GetString("discount.bearer"),
	)
	responseByte, err := discounts.CancelDiscount(payload)
	if err != nil {
		if err.Error() == "401" || err.Error() == "500" {
			token = Logindiscount() // this should update Redis
			if token == "" { // i.e. login failed
				return nil, errors.New("Unable to handle discount")
			}
			return CancelDiscount(payload) // recursion
		}
		return nil, err
	}
	var r discountcomp.CancelResponse
	if err := json.Unmarshal(responseByte, &r); err != nil {
		return &r, err
	}
	return &r, nil
}

func MapCartToDiscountCancelRequest(cart model.Cart, couponCode string) (cancelDiscountRequest discountcomp.CancelRequest) {
	discountRuleIDs := []string{}
	for _, v := range cart.Discounts {
		vmap, ok := v.(bson.M)
		if !ok {
			vmap, ok = v.(map[string]interface{})
		}
		discID, _ := vmap["discount_id"].(string)
		discountRuleIDs = append(discountRuleIDs, discID)
	}
	cancelDiscountRequest.Data.Attributes.Source = cart.Source
	cancelDiscountRequest.Data.Attributes.Customer.ID = cart.CustomerId
	cancelDiscountRequest.Data.Attributes.Customer.Email = cart.CustomerEmail
	cancelDiscountRequest.Data.Attributes.Coupon = couponCode
	cancelDiscountRequest.Data.Attributes.DiscountRuleID = discountRuleIDs
	return cancelDiscountRequest
}

func MapCartToDiscountRequest(cart *model.Cart, couponCode string) (cartRequest discountcomp.CartRequest) {
	var store discountcomp.Store
	var stores []discountcomp.Store
	var product discountcomp.Product
	var products []discountcomp.Product
	var customer discountcomp.Customer

	cartRequest.Data.Attributes.CardNumber = cart.CardNumber
	cartRequest.Data.Attributes.Source = cart.Source
	if couponCode != "" {
		cartRequest.Data.Attributes.Coupon = strings.ToUpper(couponCode)
	}
	if cart.CreateRequestOrder == true {
		cartRequest.Data.Attributes.IsOrderCreated = "1"
	}
	cartRequest.Data.Attributes.CheckNonVoucherDiscount = "1"
	if cart.PaymentMethodId == "" {
		cartRequest.Data.Attributes.PaymentMethodID = ""
	} else {
		cartRequest.Data.Attributes.PaymentMethodID = cart.PaymentMethodId
	}

	cartRequest.Data.Attributes.DeliveryType = cart.DeliveryType
	storeID := strconv.Itoa(cart.StoreId)
	store.ID = storeID
	var storeName string
	var total, handlingFee float64
	store.ID = storeID
	for key, prod := range cart.Products {
		var flashApplicable, ok bool
		if flashApplicable, ok = prod[`flash_applied`].(bool); !ok{
			flashApplicable = false
		}
		productDetail, _ := prod["productdetail"].(map[string]interface{})
		storeName = cast.ToString(productDetail["store_name"])
		brandID := cast.ToString(productDetail["brand_id"])
		categoryIDS := cast.ToStringSlice(productDetail["category_ids"])
		product.ID = key
		product.Qty = cast.ToString(prod["qty"])
		product.Title = cast.ToString(productDetail["title"])
		product.ProductSKU = cast.ToString(productDetail["product_sku"])
		product.VariantSKU = cast.ToString(productDetail["variant_sku"])
		product.StoreSKU = cast.ToString(productDetail["store_sku"])
		product.Price = cast.ToString(prod["price"])
		product.NormalPrice = cast.ToString(productDetail["normal_price"])
		product.EffectivePrice = cast.ToString(productDetail["effective_price"])
		product.PackageWeight = cast.ToString(productDetail["weight"])
		product.PackageDimension = cast.ToString(productDetail["package_dimension"])
		product.UPC = cast.ToString(productDetail["upc"])
		product.BrandID = brandID
		product.BrandName = cast.ToString(productDetail["brand_name"])
		product.Categories = categoryIDS
		product.StoreID = storeID
		product.FlashApplied = flashApplicable
		flQty, _ := strconv.ParseFloat(product.Qty, 64)
		price, _ := strconv.ParseFloat(product.Price, 64)
		sbTotal := flQty * price
		total += sbTotal
		handlingFee += productDetail["handling_fee"].(float64) * flQty
		products = append(products, product)
	}
	dailySlotId := cart.DailySlotId
	dServiceId := cart.DeliveryServiceId
	if dServiceId == `` {
		dServiceId = helper.GetDefaultDeliveryServiceIdConfig()
	}
	store.Name = storeName
	store.Products = products
	deliveryPrice, _ := NewDBHandler().GetDeliveryFeeV2(dServiceId, dailySlotId)
	deliveryPriceTotal := int64(deliveryPrice) + int64(handlingFee)

	store.CalculatedShippingCost.ShippingCost = strconv.FormatInt(deliveryPriceTotal, 10)

	stores = append(stores, store)
	cartRequest.Data.Attributes.Store = stores

	customer.Email = strings.ToLower(cart.CustomerEmail)
	customer.ID = cart.CustomerId
	cartRequest.Data.Attributes.Customer = customer
	cartRequest.Data.Attributes.DeliveryService = dServiceId
	return cartRequest
}

func MappingCartDiscountApplied(cart *model.Cart, discountResponse *discountcomp.CartResponse) *model.Cart {
	if discountResponse.Data.Attributes.DiscountApplied == "1" && discountResponse.Data.Attributes.Error == "false" {
		for variantId, variant := range cart.Products {
			for _, include := range discountResponse.Included {
				if include.Type == "product_item" {
					if include.ID == variantId {
						if len(include.Attributes.ProRateDiscounts) > 0 {
							discounts := make(map[string]interface{})
							for _, diskon := range include.Attributes.ProRateDiscounts {
								discountRuleID := diskon.DiscountID
								priceDiscount, _ := strconv.ParseFloat(diskon.PriceDiscount, 64)
								totalDiscount, _ := strconv.ParseFloat(diskon.TotalDiscount, 64)
								discounts[discountRuleID] = map[string]interface{}{
									"discount_id":    discountRuleID,
									"discount_name":  diskon.DiscountName,
									"qty":            diskon.Qty,
									"price_discount": priceDiscount,
									"total_discount": totalDiscount,
									"image": diskon.Image,
								}
								variant["discounts"] = discounts
								cart.Products[variantId] = variant
							}
						}
					}

				}
			}
		} 
		discountsSummary := []interface{}{}
		for _, include := range discountResponse.Included {
			if include.Type == "discount_item" {
				discountTotal, _ := strconv.ParseFloat(include.Attributes.TotalDiscount, 64)
				mappingDiscount := map[string]interface{}{
					"discount_id":    include.ID,
					"discount_name":  include.Attributes.DiscountName,
					"discount_total": discountTotal,
					"image": include.Attributes.Image,
					"shipping_cost_discount": include.Attributes.ShippingCostDiscount,
				}
				discountsSummary = append(discountsSummary, mappingDiscount)
				cart.Discounts = discountsSummary
				if strings.Contains(include.Attributes.DiscountName, "bin") {
					cart.RuleIdBin = include.ID
				}
				cart.DiscountRuleApplied = "1"
				if discountResponse.Data.Attributes.Coupon != "" {
					cart.Coupon = discountResponse.Data.Attributes.Coupon
				}
			}
		}
	}

	cart.PromotionQualifier = getCartPromotionQualifier(discountResponse.Data.Attributes.PromotionQualifier, cart.StoreId)
	return cart
}

func getCartPromotionQualifier(qualifier []discountcomp.PromotionQualifier, storeId int) []string{
	var qualifierString []string
	if len(qualifier) == 0 {
		return qualifierString
	}
	totalQualifier := config.GetInt("discount.promotion_qualifier_count")
	for _, q := range qualifier[0:totalQualifier] {
		productSkus := strings.Split(q.Items, ",") 
		storeIdStr := strconv.Itoa(storeId)
		products, err := GetProductByStoreSkus(productSkus, storeIdStr)
		if len(products) == 0 || err != nil {
			continue
		}
		var prNames []string
		for _, prod := range products {
			prNames = append(prNames, prod.Get("title").(string))
		}
		
		qualifierString = append(qualifierString, fmt.Sprintf("%s\n%s", q.Message, strings.Join(prNames, " OR ")))
	}
	return qualifierString
}