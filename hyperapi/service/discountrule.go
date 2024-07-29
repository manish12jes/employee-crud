package service

import (
	"errors"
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
	mgo "gopkg.in/mgo.v2"
	"gopkg.in/mgo.v2/bson"
)

const (
	MONGO_CART_COLLECTION                     = "hyper_carts"
	MONGO_DISCOUNT_RULE_COLLECTION            = "discount_rules"
	MONGO_COUPON_COLLECTION                   = "coupons"
	MONGO_DISCOUNT_CUSTOMER_COLLECTION        = "discount_customers"
	MONGO_COUPON_CUSTOMER_COLLECTION          = "coupon_customers"
	MYSQL_DISCOUNT_RULE_TABLE_NAME            = "discount_rules"
	MYSQL_DISCOUNT_RULE_CONDITION_TABLE_NAME  = "discount_rule_conditions"
	MYSQL_DISCOUNT_ACTION_TABLE_NAME          = "discount_actions"
	MYSQL_COUPON_TABLE_NAME                   = "coupons"
	MYSQL_DISCOUNT_RULE_HAS_COUPON_TABLE_NAME = "discount_rules_has_coupons"
	MYSQL_COUPON_EMAIL_TABLE_NAME             = "coupon_emails"

	TYPE_PRODUCT             = 1
	TYPE_SKU                 = 2
	TYPE_CATEGORY            = 3
	TYPE_MERCHANDISING_CLASS = 4
	TYPE_BRAND               = 5
	TYPE_STORE               = 6
	TYPE_SHIPPING_METHOD     = 7
	TYPE_QTY                 = 8
	TYPE_PRICE               = 9
	TYPE_USER                = 10
	TYPE_PAYMENT_METHOD      = 11
	TYPE_BIN                 = 12
	TYPE_SPEND               = 13
	TYPE_SOURCE              = 14
	TYPE_DEALS               = 15
	TYPE_O2O                 = 16
	TYPE_SELLER_SKU          = 17
	TYPE_CART_TOTAL          = 18
	TYPE_DELIVERY_SERVICE    = 19

	FORFEIT_ON_CHECK_OUT_SUCCESS = 1
	FORFEIT_ON_CHECK_OUT_FAIL    = 2
	FORFEIT_ON_CHECK_OUT_BOTH    = 3

	GUEST_ID = 1

	ERROR_UNKNOWN                               = 0
	ERROR_COUPON_NOT_FOUND                      = 1
	ERROR_COUPON_INVALID                        = 2
	ERROR_COUPON_HAVE_NO_FORFEIT_ON             = 3
	ERROR_DISCOUNT_RULE_NOT_FOUND               = 4
	ERROR_COUPON_NOT_COMPATIBLE                 = 5
	ERROR_COUPON_HAVE_NO_EFFECT                 = 6
	ERROR_COUPON_CANNOT_BE_USED_BY_SAME_VISITOR = 7
	ERROR_COUPON_CUSTOMER_USAGE_WAS_ZERO        = 8
	ERROR_COUPON_VISITOR_USAGE_WAS_ZERO         = 9
	ERROR_DISCOUNT_CUSTOMER_USAGE_WAS_ZERO      = 10
	ERROR_DISCOUNT_VISITOR_USAGE_WAS_ZERO       = 11

	//additional error msg, not original one
	ERROR_INVALID_COUPON_EMAILS = 12
)

var errorMessages []string = []string{
	"Maaf ada kesalahan, silahkan kembali lagi nanti.",
	"Kode voucher tidak ditemukan.",
	"Voucher tidak dapat digunakan.",
	"Voucher tidak memiliki data 'forfeit_on'",
	"Voucher tidak ditemukan atau sudah digunakan lebih dari batas yang sudah ditetapkan.", //Diskon rule tidak ditemukan
	"Voucher tidak dapat digabungkan dengan promo yang sedang berlangsung.",
	"Voucher tidak berlaku untuk item pada cart.",
	"Kode voucher tidak dapat digunakan lagi untuk email yang sama.",
	"Jumlah penggunaan voucher oleh customer sudah melewati batas limit",
	"Jumlah penggunaan voucher oleh visitor sudah melewati batas limit",
	"Voucher sudah digunakan lebih dari batas yang sudah ditetapkan", //Jumlah penggunaan diskon rule oleh customer sudah melewati batas limit
	"Voucher sudah digunakan lebih dari batas yang sudah ditetapkan", //Jumlah penggunaan diskon rule oleh visitor sudah melewati batas limit
	"Anda tidak memenuhi syarat untuk voucher ini",                   //Anda tidak eligible untuk coupon ini
}

var dayList map[string]int = map[string]int{"Monday": 1, "Tuesday": 2, "Wednesday": 3, "Thursday": 4, "Friday": 5, "Saturday": 6, "Sunday": 7}

var ruleAppliedError map[int]bool

func removeDiscountRule(mongoSession *mgo.Session, cart *model.Cart, couponCode string) *model.Cart {

	newcart := cart
	for variantId, v := range cart.Products {
		v["discounts"] = nil
		newcart.Products[variantId] = v
	}
	newcart.CardNumber = ""
	newcart.Coupon = ""
	newcart.DiscountRuleApplied = ""
	newcart.Discounts = []interface{}{}

	return newcart
}

func ProcessDiscountRuleService(cart *model.Cart, couponCode string) map[string]interface{} {
	if !config.IsSet("discount.enabled") || !config.GetBool("discount.enabled") {
		return successResponse(cart)
	}
	cartRequest := MapCartToDiscountRequest(cart, couponCode)
	applyingDiscountService, err := ApplyDiscount(cartRequest)

	if err != nil {
		return failResponse(ERROR_COUPON_INVALID, err)
	}

	cart = MappingCartDiscountApplied(cart, applyingDiscountService)
	if cart.DiscountRuleApplied == "1" {
		return successResponse(cart)
	} else if cart.DiscountRuleApplied == "" && applyingDiscountService.Data.Attributes.Error == "false" {
		return successResponse(cart)
	} else {
		var errMsgRule string = Translate(`checkout_request_coupon_not_exist`, "", false)

		if applyingDiscountService.Errors.Detail != "" {
			errMsgRule = applyingDiscountService.Errors.Detail
		}

		if applyingDiscountService.Data.Attributes.Error == "true" {
			errMsgRule = Translate(applyingDiscountService.Data.Attributes.ErrorMessage, "", false)
		}
		return failResponse(-1, errors.New(errMsgRule))
	}
	return failResponse(ERROR_UNKNOWN, nil)

}
func ProcessDiscountRule(mongoSession *mgo.Session, cart *model.Cart, couponCode string) map[string]interface{} {
	if couponCode != "" {
		customer := &model.User{
			Email: "",
			ID:    GUEST_ID,
		}
		if cart.CustomerId != strconv.Itoa(customer.ID) {
			userIdInt, err := strconv.Atoi(cart.CustomerId)
			if err != nil {
				return failResponse(-1, errors.New("invalid customer identifier"))
			}
			c, err := NewDBHandler().GetCustomerById(userIdInt)
			if err != nil {
				return failResponse(-1, errors.New("customer with given identifier is not found"))
			}
			customer = c
		}
		couponCode := strings.ToUpper(couponCode)
		coupon, err := processCoupon(mongoSession, cart, couponCode)

		if err != nil {
			return failResponse(-1, err)
		}
		rules, err := getCouponRules(mongoSession, coupon)

		if err != nil {
			return failResponse(-1, err)
		}
		if !isValidEmail(coupon, customer) {
			return failResponse(ERROR_INVALID_COUPON_EMAILS, nil)
		}
		if !isCouponValid(coupon) || !canCustomerUseThisCoupon(customer, coupon) {
			return failResponse(ERROR_COUPON_INVALID, nil)
		}
		if !checkDiscountMaxUsagePerVisitor(mongoSession, rules, customer) {
			return failResponse(ERROR_COUPON_CANNOT_BE_USED_BY_SAME_VISITOR, nil)
		}
		if !checkCouponMaxUsagePerVisitor(mongoSession, coupon, customer) {
			return failResponse(ERROR_COUPON_CANNOT_BE_USED_BY_SAME_VISITOR, nil)
		}
		if !checkCouponMaxUsage(coupon) {
			return failResponse(ERROR_COUPON_CUSTOMER_USAGE_WAS_ZERO, nil)
		}

		rules = filterValidRules(rules)

		for _, rule := range rules {
			cart = applyDiscountRule(mongoSession, rule, cart, couponCode)
		}
		if cart.DiscountRuleApplied == "1" {
			return successResponse(cart)
		} else {
			//var errMsgRule string = errorMessages[ERROR_COUPON_HAVE_NO_EFFECT]
			var errMsgRule string = Translate(`checkout_request_coupon_not_exist`, "", false)
			if len(rules) > 0 {
				errMsgRule, _ = rules[0]["error_message"].(string)
			}

			if x, found := ruleAppliedError[TYPE_STORE]; found && !x {
				errMsgRule = Translate(`checkout_request_coupon_invalid_store`, "", false)
			}

			if x, found := ruleAppliedError[TYPE_USER]; found && !x {
				errMsgRule = Translate(`checkout_request_coupon_invalid_customer`, "", false)
			}

			if x, found := ruleAppliedError[TYPE_SOURCE]; found && !x {
				errMsgRule = Translate(`checkout_request_coupon_not_exist`, "", false)
			}

			if errMsgRule == "" {
				errMsgRule = Translate(`checkout_request_coupon_invalid_cart`, "", false)
			}
			return failResponse(-1, errors.New(errMsgRule))
		}
	}
	return failResponse(ERROR_UNKNOWN, nil)
}

func processCoupon(mongoSession *mgo.Session, cart *model.Cart, couponCode string) (*model.Coupon, error) {

	coupon, err := findCoupon(mongoSession, couponCode)
	if err != nil {
		return nil, err
	}
	return coupon, nil
}

func findCoupon(mongoSession *mgo.Session, couponCode string) (*model.Coupon, error) {

	coupon := &model.Coupon{}
	mongoCollection := component.GetCollection(mongoSession, MONGO_COUPON_COLLECTION)
	filter := bson.M{"code": couponCode}
	cartDocErr := mongoCollection.Find(filter).One(&coupon)
	if cartDocErr != nil && cartDocErr != mgo.ErrNotFound {
		return nil, cartDocErr
	} else if cartDocErr == mgo.ErrNotFound {
		//return nil, errors.New(errorMessages[ERROR_COUPON_NOT_FOUND])
		return nil, errors.New(Translate(`checkout_request_coupon_not_exist`, "", false))
	}
	return coupon, nil
}

func getCouponRules(mongoSession *mgo.Session, coupon *model.Coupon) (rules []map[string]interface{}, err error) {

	if len(coupon.RuleIds) < 1 {
		return nil, errors.New(errorMessages[ERROR_DISCOUNT_RULE_NOT_FOUND])
	}
	mongoCollection := component.GetCollection(mongoSession, MONGO_DISCOUNT_RULE_COLLECTION)
	filter := bson.M{"id": bson.M{"$in": coupon.RuleIds}}
	err = mongoCollection.Find(filter).All(&rules)
	if err != nil {
		return nil, errors.New(errorMessages[ERROR_DISCOUNT_RULE_NOT_FOUND])
	}
	if len(rules) < 1 {
		return nil, errors.New(errorMessages[ERROR_DISCOUNT_RULE_NOT_FOUND])
	}
	return rules, nil
}

func isValidEmail(coupon *model.Coupon, user *model.User) bool {
	if len(coupon.Emails) > 0 {
		if user.ID == GUEST_ID {
			return true //just return true because in hyper customer always login before go to checkout review screen
		} else {
			return helper.StringInSlice(user.Email, coupon.Emails)
		}
	}
	return true
}

func isCouponValid(coupon *model.Coupon) bool {
	/* ignoring start time & end time
	format := "2006-01-02 15:04:05"
	now, _ := time.Parse(format, time.Now().Format(format))
	startTime, _ := time.Parse(format, coupon.StartTime)
	endTime, _ := time.Parse(format, coupon.EndTime)
	*/
	return coupon.FgActive && !coupon.Fgforfeited
}

func canCustomerUseThisCoupon(customer *model.User, coupon *model.Coupon) bool {
	if coupon.CustomerId == "" || coupon.CustomerId == strconv.Itoa(GUEST_ID) {
		return true
	}
	return coupon.CustomerId == strconv.Itoa(customer.ID)
}

func checkDiscountMaxUsagePerVisitor(mongoSession *mgo.Session, rules []map[string]interface{}, customer *model.User) bool {
	col := component.GetCollection(mongoSession, MONGO_DISCOUNT_CUSTOMER_COLLECTION)
	for _, rule := range rules {
		ruleID := cast.ToInt(rule["id"])

		maxUsage := cast.ToInt(rule["max_usage_per_visitor"])
		usage := countDiscountVisitorUsage(col, ruleID, customer.Email, customer.ID)
		if usage >= maxUsage {
			return false
		}
	}
	return true
}

func countDiscountVisitorUsage(collection *mgo.Collection, ruleId int, visitorEmail string, customerID int) int {

	var rs []bson.M
	if visitorEmail == "" && customerID == GUEST_ID {
		return 0
	}
	filter := bson.M{
		"discount_rule_id": ruleId,
		"$or": []bson.M{
			{"visitor_email": visitorEmail},
			{"customer_id": customerID},
		},
	}
	err := collection.Find(filter).All(&rs)
	if err != nil {
		return 0
	}
	return len(rs)
}

func checkCouponMaxUsagePerVisitor(mongoSession *mgo.Session, coupon *model.Coupon, customer *model.User) bool {

	if coupon.MaxUsagePerVisitor == "" {
		return true
	}
	MaxUsagePerVisitorInt, _ := strconv.Atoi(coupon.MaxUsagePerVisitor)
	return countCouponVisitorUsage(mongoSession, coupon.Code, customer.Email, customer.ID) < MaxUsagePerVisitorInt

}

func checkCouponMaxUsage(coupon *model.Coupon) bool {

	VisitorUsageCountInt := cast.ToInt(coupon.VisitorUsageCount)
	MaxVisitorUsageInt := cast.ToInt(coupon.MaxVisitorUsage)
	CustomerUsageCountInt := cast.ToInt(coupon.CustomerUsageCount)
	MaxCustomerUsageInt := cast.ToInt(coupon.MaxCustomerUsage)

	if (VisitorUsageCountInt >= MaxVisitorUsageInt && MaxVisitorUsageInt > 0) || (CustomerUsageCountInt >= MaxCustomerUsageInt && MaxCustomerUsageInt > 0) {
		return false
	}
	return true
}

func countCouponVisitorUsage(mongoSession *mgo.Session, couponCode, visitorEmail string, customerID int) int {

	var rs []bson.M
	if visitorEmail == "" && customerID == GUEST_ID {
		return 0
	}
	mongoCollection := component.GetCollection(mongoSession, MONGO_COUPON_CUSTOMER_COLLECTION)
	filter := bson.M{
		"coupon_code": couponCode,
		"$or": []bson.M{
			{"visitor_email": visitorEmail},
			{"customer_id": customerID},
		},
	}
	err := mongoCollection.Find(filter).All(&rs)
	if err != nil {
		return 0
	}
	return len(rs)
}

func filterValidRules(rules []map[string]interface{}) (newrules []map[string]interface{}) {
	var valid bool
	var isValidDay bool = true
	format := "2006-01-02 15:04:05"
	now, _ := time.Parse(format, time.Now().Format(format))
	dayNumber := dayList[time.Now().Weekday().String()]

	for _, v := range rules {

		startTime, _ := time.Parse(format, v["start_time"].(string))
		endTime, _ := time.Parse(format, v["end_time"].(string))

		customer_usage_count, _ := v["customer_usage_count"].(string)
		max_customer_usage, _ := v["max_customer_usage"].(string)

		visitor_usage_count, _ := v["visitor_usage_count"].(string)
		max_visitor_usage, _ := v["max_visitor_usage"].(string)

		customer_usage_counts, _ := strconv.Atoi(customer_usage_count)
		max_customer_usages, _ := strconv.Atoi(max_customer_usage)

		visitor_usage_counts, _ := strconv.Atoi(visitor_usage_count)
		max_visitor_usages, _ := strconv.Atoi(max_visitor_usage)

		if days, ok := v["days"].(string); ok {
			if !isDaysMatched(days, dayNumber) {
				isValidDay = false
			}
		}

		if v["fg_active"].(bool) == false ||
			v["fg_invalidated"].(bool) == true ||
			v["fg_successor"].(bool) == true ||
			v["fg_deleted"].(bool) == true ||
			isValidDay == false ||
			startTime.After(now) || endTime.Before(now) ||
			(customer_usage_counts >= max_customer_usages) ||
			(visitor_usage_counts >= max_visitor_usages) {
			valid = false
		} else {
			valid = true
		}
		if valid {
			newrules = append(newrules, v)
		}
	}
	return newrules
}

func applyDiscountRule(mongoSession *mgo.Session, discountRule map[string]interface{}, cart *model.Cart, couponCode string) *model.Cart {

	isRulesApplied := isRulesApplied(discountRule, cart)

	if isRulesApplied && cart.Products != nil {
		cart = handleDiscount(discountRule, cart, couponCode)
	}
	return cart
}

func handleDiscount(discountRule map[string]interface{}, cart *model.Cart, couponCode string) *model.Cart {

	var totalDiscount float64 = 0

	action, ok := discountRule["action"].(map[string]interface{})
	if ok {
		totalSpend := countCartTotalSpend(cart)
		if action["discount1_amount"] != nil {
			discount1_amount, err := strconv.ParseFloat(action["discount1_amount"].(string), 64)
			if err == nil {
				totalDiscount = discount1_amount
			}
		}
		if action["discount1_percentage"] != nil {
			discount1_percentage, _ := strconv.ParseFloat(action["discount1_percentage"].(string), 64)
			totalDiscount = (discount1_percentage / 100) * totalSpend
			max_discount1, err := strconv.ParseFloat(action["max_discount1"].(string), 64)
			if err == nil && max_discount1 >= 0 && totalDiscount > max_discount1 {
				totalDiscount = max_discount1
			}
		}

		if totalDiscount > totalSpend {
			totalDiscount = totalSpend
		}
		if totalDiscount > 0 {
			cart = applyProrateDiscount(discountRule, cart, totalDiscount, totalSpend, couponCode)
		}
	}
	cart.TotalSpendCategory = 0
	return cart
}

func applyProrateDiscount(discountRule map[string]interface{}, cart *model.Cart, totalDiscount, totalSpend float64, couponCode string) *model.Cart {
	var totalSpendItemLevel float64 = 0
	var totalDiscountOnCart float64 = 0
	newcart := cart
	for variantId, v := range cart.Products {
		pdp, _ := v["productdetail"].(map[string]interface{})
		condition, ok := discountRule["condition"].(map[string]interface{})
		if !ok {
			continue
		}
		isProductDetailRuleMatched := isProductDetailRuleMatched(condition, pdp, cart)
		if !isProductDetailRuleMatched {
			continue
		}
		qty, err := strconv.ParseFloat(v["qty"].(string), 64)
		if err == nil {
			totalSpendItemLevel = qty * v["price"].(float64)
		}

		totalDiscountItemLevel := (totalSpendItemLevel / totalSpend) * totalDiscount
		priceDiscountItemLevel := helper.RoundFloat(totalDiscountItemLevel/qty, 0)
		totalDiscountOnCart += totalDiscountItemLevel

		discounts := make(map[string]interface{})
		if v["discounts"] != nil {
			for kd, vd := range v["discounts"].(map[string]interface{}) {
				discounts[kd] = vd
			}
		}

		discounts[discountRule["id"].(string)] = map[string]interface{}{
			"discount_id":    discountRule["id"].(string),
			"discount_name":  discountRule["name"].(string),
			"qty":            qty,
			"price_discount": priceDiscountItemLevel,
			"total_discount": totalDiscountItemLevel,
			"image": discountRule["image"].(string),
		}
		v["discounts"] = discounts

		newcart.Products[variantId] = v

	}

	discountsSummary := []interface{}{}
	if cart.Discounts != nil {

		for kds, vds := range cart.Discounts {
			vmap, ok := vds.(bson.M)
			if !ok {
				// var ok bool
				// var vmap map[string]interface{}
				vmap, ok = vds.(map[string]interface{})
			}
			dId, _ := vmap["discount_id"].(string)
			if discountRule["id"].(string) == dId {
				cart.Discounts = append(cart.Discounts[:kds])
			}
		}
		discountsSummary = cart.Discounts
	}

	x := map[string]interface{}{
		"discount_id":    discountRule["id"].(string),
		"discount_name":  discountRule["name"].(string),
		"discount_total": totalDiscountOnCart,
		"image":  discountRule["image"].(string),
	}
	discountsSummary = append(discountsSummary, x)
	newcart.Discounts = discountsSummary
	newcart.DiscountRuleApplied = "1"
	if couponCode != "" {
		newcart.Coupon = couponCode
	}
	return newcart
}

func isRulesApplied(discountRule map[string]interface{}, cart *model.Cart) bool {
	var result bool = true
	condition, ok := discountRule["condition"].(map[string]interface{})

	if ok {
		result = testRuleConditionRecursive(condition, cart)
	}
	return result
}

func testRuleConditionRecursive(condition map[string]interface{}, cart *model.Cart) bool {
	var result1, result2, resultRecursive, result bool = true, true, true, true
	if condition["type1"] != nil && condition["value1"] != nil {
		result1 = testRuleOnCart(condition["type1"], condition["value1"], condition["fg_negate1"], cart)
	}
	if condition["type2"] != nil && condition["value2"] != nil {
		result2 = testRuleOnCart(condition["type2"], condition["value2"], condition["fg_negate2"], cart)
	}
	if condition["child1"] != nil {
		conditionChild, ok := condition["child1"].(map[string]interface{})
		if ok {
			resultRecursive = testRuleConditionRecursive(conditionChild, cart)
		}
	}
	fgAnd, ok := condition["fg_and"].(bool)
	// check the type2 whether empty or not
	// if empty just check the result1 and result
	if (condition["type1"] != nil && condition["value1"] != nil) && (condition["type2"] == nil && condition["value2"] == nil) {
		result = result1 && resultRecursive

	} else if (condition["type1"] == nil && condition["value1"] == nil) && (condition["type2"] != nil && condition["value2"] != nil) {
		result = result2 && resultRecursive

	} else {
		if ok && fgAnd {
			result = result1 && result2 && resultRecursive
		}
		if ok && !fgAnd {
			result = result1 || result2 || resultRecursive
		}
	}
	return result
}

func testRuleOnCart(condType, condValue, fgNegate interface{}, cart *model.Cart) (result bool) {
	cond, _ := strconv.Atoi(condType.(string))
	ruleAppliedError = make(map[int]bool)
	switch cond {
	case TYPE_PRODUCT:
		result = isProductSKUMatched(condValue.(string), cart, fgNegate)
		ruleAppliedError[TYPE_PRODUCT] = result
		break
	case TYPE_SKU:
		result = isVariantSKUMatched(condValue.(string), cart, fgNegate)
		ruleAppliedError[TYPE_SKU] = result
		break
	case TYPE_CATEGORY:
		result = isCategoryMatched(condValue.(string), cart, fgNegate)
		ruleAppliedError[TYPE_CATEGORY] = result
		break
	case TYPE_MERCHANDISING_CLASS:
		result = isMerchandisingclassMatched(condValue.(string), cart, fgNegate)
		ruleAppliedError[TYPE_MERCHANDISING_CLASS] = result
	case TYPE_BRAND:
		result = isBrandMatched(condValue.(string), cart, fgNegate)
		ruleAppliedError[TYPE_BRAND] = result
		break
	case TYPE_STORE:
		result = isStoreMatched(condValue.(string), cart, fgNegate)
		ruleAppliedError[TYPE_STORE] = result
		break
	//this part not implemented yet,  there's no shipping address info in hyper cart
	case TYPE_SHIPPING_METHOD:
		result = false
		break
	case TYPE_QTY:
		result = isQtyMatched(condValue.(string), cart, fgNegate)
		break
	case TYPE_PRICE:
		result = isPriceMatched(condValue.(string), cart, fgNegate)
		break
	case TYPE_USER:
		result = isUserMatched(condValue.(string), cart)
		fg_negate, ok := fgNegate.(bool)
		if result && ok && fg_negate {
			result = !result
		}
		ruleAppliedError[TYPE_USER] = result
		break
	case TYPE_PAYMENT_METHOD:
		result = isPaymentMatched(condValue.(string), cart)
		fg_negate, ok := fgNegate.(bool)
		if result && ok && fg_negate {
			result = !result
		}
		break
	case TYPE_BIN:
		result = isBINMatched(condValue.(string), cart)
		break
	case TYPE_SPEND:
		result = isSpendMatched(condValue.(string), cart, fgNegate)
		fg_negate, ok := fgNegate.(bool)
		if result && ok && fg_negate {
			result = !result
		}
		break
	case TYPE_SOURCE:
		result = isSourceMatched(condValue.(string), cart)
		fg_negate, ok := fgNegate.(bool)
		if result && ok && fg_negate {
			result = !result
		}
		ruleAppliedError[TYPE_SOURCE] = result
		break
	case TYPE_DEALS:
		result = isDealsMatched(condValue.(string), cart)
		break
	//this part not implemented yet, since there's no o2o in hyper & there's no shipping address info in cart
	case TYPE_O2O:
		result = false
		break
	case TYPE_SELLER_SKU:
		result = isSellerSKUMatched(condValue.(string), cart, fgNegate)
		ruleAppliedError[TYPE_SELLER_SKU] = result
		break
	case TYPE_CART_TOTAL:
		result = isCartTotalMatched(condValue.(string), cart, fgNegate)
		fg_negate, ok := fgNegate.(bool)
		if result && ok && fg_negate {
			result = !result
		}
		break
	case TYPE_DELIVERY_SERVICE:
		result = isDeliveryServiceMatched(condValue.(string), cart)
		fg_negate, ok := fgNegate.(bool)
		if result && ok && fg_negate {
			result = !result
		}
		break
	default:
		result = false
		break
	}
	return result
}
func isProductSKUMatched(sku string, cart *model.Cart, fgNegate interface{}) bool {
	for _, v := range cart.Products {
		pdp, _ := v["productdetail"].(map[string]interface{})
		productSKU, ok := pdp["product_sku"].(string)
		if ok && productSKU == sku {
			fg_negate, ok := fgNegate.(bool)
			if ok && fg_negate {
				return false
			}
			return true
		}
	}
	return false
}

func isVariantSKUMatched(sku string, cart *model.Cart, fgNegate interface{}) bool {
	for _, v := range cart.Products {
		variantSKU, ok := v["variant_sku"].(string)
		if ok && variantSKU == sku {
			fg_negate, ok := fgNegate.(bool)
			if ok && fg_negate {
				return false
			}
			return true
		}
	}
	return false
}

func isCategoryMatched(catIds string, cart *model.Cart, fgNegate interface{}) bool {
	catIdsMaps := strings.Split(catIds, ",")
	var isReturn bool = false
	var total float64 = 0
	matchedCategoryCount := 0

	for _, v := range cart.Products {
		isReturn = false
		pdp, _ := v["productdetail"].(map[string]interface{})
		switch pdpCatIds := pdp["category_ids"].(type) {
		case []interface{}:
			for _, categoryId := range pdpCatIds {

				if helper.StringInSlice(categoryId.(string), catIdsMaps) {
					fg_negate, ok := fgNegate.(bool)
					if ok && fg_negate {
						isReturn = false
						break
					}
					isReturn = true
				} else {
					fg_negate, ok := fgNegate.(bool)
					if ok && fg_negate {
						isReturn = true
						break
					}
				}
			}
			//apply discount to variant items
			if isReturn == true {

				price, ok1 := v["price"].(float64)
				qty, err := strconv.ParseFloat(v["qty"].(string), 64)
				if ok1 && err == nil {
					total = total + qty*price
				}
				//count matched category to decided matched category is true or false
				matchedCategoryCount++
				isReturn = true
			}

		}

	}
	if matchedCategoryCount > 0 {
		isReturn = true
		cart.TotalSpendCategory = total
	}

	return isReturn
}

func isMerchandisingclassMatched(merchIds string, cart *model.Cart, fgNegate interface{}) bool {
	merchIdsMaps := strings.Split(merchIds, ",")
	fg_negate, ok := fgNegate.(bool)
	for _, v := range cart.Products {
		if ok && fg_negate {
			return false
		}
		variantSKU, ok := v["variant_sku"].(string)
		if ok && helper.StringInSlice(GetMerchandisingClassIdByVariantSKU(variantSKU), merchIdsMaps) {
			return true
		}
	}
	return false
}

func isBrandMatched(brandIds string, cart *model.Cart, fgNegate interface{}) bool {
	brandIdsMaps := strings.Split(brandIds, ",")
	for _, v := range cart.Products {
		pdp, _ := v["productdetail"].(map[string]interface{})
		brandId, ok := pdp["brand_id"].(string)
		if ok && helper.StringInSlice(brandId, brandIdsMaps) {
			fg_negate, ok := fgNegate.(bool)
			if ok && fg_negate {
				return false
			}
			return true
		}
	}
	return false
}

func isStoreMatched(storeIds string, cart *model.Cart, fgNegate interface{}) bool {
	storeIdsMaps := strings.Split(storeIds, ",")
	for _, v := range cart.Products {
		pdp, _ := v["productdetail"].(map[string]interface{})

		storeId, ok := pdp["store_id"].(string)
		if ok && helper.StringInSlice(storeId, storeIdsMaps) {
			fg_negate, ok := fgNegate.(bool)
			if ok && fg_negate {
				return false
			}
			return true
		}
	}
	return false
}

func isSpendMatched(spendStr string, cart *model.Cart, fgNegate interface{}) bool {
	x := strings.Split(spendStr, " ")
	if len(x) < 2 {
		return false
	}
	operator := x[0]
	spend, _ := strconv.ParseFloat(x[1], 64)
	total := countAllCartTotalSpend(cart)
	return compareNumber(operator, total, spend, fgNegate)
}

func isQtyMatched(quantityStr string, cart *model.Cart, fgNegate interface{}) bool {
	x := strings.Split(quantityStr, " ")
	if len(x) < 2 {
		return false
	}
	operator := x[0]
	quantity, _ := strconv.ParseFloat(x[1], 64)
	total := countCartTotalQty(cart)
	return compareNumber(operator, total, quantity, fgNegate)
}

func countCartTotalQty(cart *model.Cart) float64 {
	var total float64 = 0
	for _, v := range cart.Products {
		qty, err := strconv.ParseFloat(v["qty"].(string), 64)
		if err == nil {
			total = total + qty
		}
	}
	return total
}

func countCartTotalSpend(cart *model.Cart) float64 {
	var total float64 = 0
	if cart.TotalSpendCategory != 0 {
		return cart.TotalSpendCategory
	}

	for _, v := range cart.Products {
		price, ok1 := v["price"].(float64)
		qty, err := strconv.ParseFloat(v["qty"].(string), 64)
		if ok1 && err == nil {
			total = total + qty*price
		}
	}
	return total
}

func countAllCartTotalSpend(cart *model.Cart) float64 {
	var total float64 = 0
	for _, v := range cart.Products {
		price, ok1 := v["price"].(float64)
		qty, err := strconv.ParseFloat(v["qty"].(string), 64)
		if ok1 && err == nil {
			total = total + qty*price
		}
	}
	totalDisc :=  GetCartDiscount(cart)
	return total - totalDisc
}

func isPriceMatched(priceStr string, cart *model.Cart, fgNegate interface{}) bool {
	x := strings.Split(priceStr, " ")
	if len(x) < 2 {
		return false
	}
	operator := x[0]
	price, _ := strconv.ParseFloat(x[1], 64)

	for _, v := range cart.Products {
		pdp, _ := v["productdetail"].(map[string]interface{})
		pricePDP, ok := pdp["effective_price"].(float64)
		if ok && compareNumber(operator, pricePDP, price, fgNegate) {
			return true
		}
	}
	return false
}

func isDealsMatched(dealIds string, cart *model.Cart) bool {
	dealIdsMaps := strings.Split(dealIds, ",")
	for _, v := range cart.Products {
		pdp, _ := v["productdetail"].(map[string]interface{})
		pdpDealIds, ok := pdp["deal_ids"].([]int)
		if ok {
			for _, dealId := range pdpDealIds {
				if helper.StringInSlice(strconv.Itoa(dealId), dealIdsMaps) {
					return true
				}
			}
		}
	}
	return false
}

func isUserMatched(userIds string, cart *model.Cart) bool {
	userIdsMaps := strings.Split(userIds, ",")
	return helper.StringInSlice(cart.CustomerId, userIdsMaps)
}

func isPaymentMatched(paymentMethodIds string, cart *model.Cart) bool {
	paymentMethodIdsMaps := strings.Split(paymentMethodIds, ",")
	return helper.StringInSlice(cart.PaymentMethodId, paymentMethodIdsMaps)
}

func isBINMatched(BINs string, cart *model.Cart) bool {
	BINsMaps := strings.Split(BINs, ",")
	return helper.StringInSlice(cart.CardNumber[0:6], BINsMaps)
}

func isDaysMatched(days string, today int) bool {
	DAYsMaps := strings.Split(days, ",")
	todayInt := strconv.Itoa(today)
	return helper.StringInSlice(todayInt, DAYsMaps)
}

func compareNumber(operator string, a, b float64, fgNegate interface{}) bool {
	var result = false
	operator = strings.TrimSpace(operator)
	fg_negate, ok := fgNegate.(bool)
	switch operator {
	case "=":
		result = a == b
	case ">":
		result = a > b
	case ">=":
		result = a >= b
	case "<":
		result = a < b
	case "<=":
		result = a <= b
	}
	if result == true {
		if ok && fg_negate {
			return false
		} else {
			return true
		}
	}
	return result
}

func isSourceMatched(sourceStr string, cart *model.Cart) (res bool) {

	var cartSourceLower, sourceLower string
	sourceLower = strings.ToLower(sourceStr)
	cartSourceLower = strings.ToLower(cart.Source)

	sourceMaps := strings.Split(sourceLower, ",")
	for _, v := range sourceMaps {
		if v == "hyper_droid" || v == "hyper_android" {
			res = strings.Contains(cartSourceLower, "hyper") && strings.Contains(cartSourceLower, "droid")
		} else if v == "hyper_ios" {
			res = strings.Contains(cartSourceLower, "hyper") && strings.Contains(cartSourceLower, "ios")
		} else {
			res = cartSourceLower == v
		}
		if res {
			return res
		}
	}
	return false

}

func CheckoutCoupon(tx *gorm.DB, userId, userEmail, couponCode string) {

	var _sql string
	if userId == "1" {
		_sql = `UPDATE coupons SET visitor_usage_count = IFNULL(visitor_usage_count,0) + 1 WHERE code = ?  `
	} else {
		_sql = `UPDATE coupons SET customer_usage_count = IFNULL(customer_usage_count,0) + 1 WHERE code = ?  `
	}

	if err := tx.Exec(_sql, couponCode).Error; err != nil {
		helper.Log(log.ErrorLevel, err.Error(), "CheckoutCoupon", couponCode)
		// return err
	}

	mongoSession, err := component.MongoSession("")
	if err != nil {
		// return err
	}
	defer mongoSession.Close()

	mongoCollection := component.GetCollection(mongoSession, MONGO_COUPON_COLLECTION)
	filter := bson.M{"code": couponCode}

	coupon := &model.Coupon{}
	couponDocErr := mongoCollection.Find(filter).One(&coupon)
	if couponDocErr != nil && couponDocErr != mgo.ErrNotFound {
		// return couponDocErr
	} else if couponDocErr == mgo.ErrNotFound {
		// return errors.New("coupon was not found in mongo collection.")
	}

	var e error
	var update map[string]interface{}

	CustomerUsageCountInt, _ := strconv.Atoi(coupon.CustomerUsageCount)
	newCustomerUsageCount := CustomerUsageCountInt + 1
	VisitorUsageCountInt, _ := strconv.Atoi(coupon.VisitorUsageCount)
	newVisitorUsageCount := VisitorUsageCountInt + 1
	update = bson.M{
		"customer_usage_count": strconv.Itoa(newCustomerUsageCount),
		"visitor_usage_count":  strconv.Itoa(newVisitorUsageCount),
	}
	e = mongoCollection.UpdateId(coupon.IdPrimary, bson.M{"$set": update})
	if e != nil {
		// return errors.New("Updating the coupon failed")
	}

	//add count++ to discount_rules
	if len(coupon.RuleIds) > 0 {
		mongoCollectionDR := component.GetCollection(mongoSession, MYSQL_DISCOUNT_RULE_TABLE_NAME)
		for _, v := range coupon.RuleIds {
			/* old proccess, more efficient but need to fix
			change := mgo.Change{
				Update:    bson.M{
					"$inc": bson.M{
						"customer_usage_count": 1,
						"visitor_usage_count": 1,
					},
				},
				ReturnNew: true,
			}
			_, err := mongoCollectionDR.Find(bson.M{"id": v}).Apply(change, nil)
			if err != nil {
				helper.Log(log.ErrorLevel, err.Error(), "CheckoutCoupon update mongo discount_rules for customer_usage_count & visitor_usage_count", v)
			}
			//*/
			var dr model.DiscountRule
			if err := mongoCollectionDR.Find(bson.M{"id": v}).One(&dr); err == nil {
				CustomerUsageCountInt, _ := strconv.Atoi(dr.CustomerUsageCount)
				newCustomerUsageCount := CustomerUsageCountInt + 1
				VisitorUsageCountInt, _ := strconv.Atoi(dr.VisitorUsageCount)
				newVisitorUsageCount := VisitorUsageCountInt + 1
				update := bson.M{
					"customer_usage_count": strconv.Itoa(newCustomerUsageCount),
					"visitor_usage_count":  strconv.Itoa(newVisitorUsageCount),
				}
				if err := mongoCollectionDR.UpdateId(dr.IdPrimary, bson.M{"$set": update}); err != nil {

					helper.Log(helper.InfoLevelLog, err.Error(), "CheckoutCoupon update mongo discount_rules for customer_usage_count & visitor_usage_count", v)
				}
			}
			if err := tx.Exec("UPDATE discount_rules SET customer_usage_count = IFNULL(customer_usage_count,0) + 1,  visitor_usage_count = IFNULL(visitor_usage_count,0) + 1  WHERE id = ?", v).Error; err != nil {
				helper.Log(helper.InfoLevelLog, err.Error(), "CheckoutCoupon update mongo discount_rules for customer_usage_count & visitor_usage_count", v)
			}
		}
	}

	//insert into coupon_customers
	customerID, err := strconv.Atoi(userId)
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), "CheckoutCoupon cannot cast string %s to int", userId)
		customerID = 1 // force to guest?
	}
	mongoCollection2 := component.GetCollection(mongoSession, MONGO_COUPON_CUSTOMER_COLLECTION)
	couponCustomerData := &model.CouponCustomer{
		CouponCode:   couponCode,
		VisitorEmail: userEmail,
		CustomerID:   customerID,
	}
	err = mongoCollection2.Insert(couponCustomerData)
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), "could not update coupon usage", "")
		// return nil, errors.New("failed update couponcustomer data")
	}

	// discount customers
	if len(coupon.RuleIds) > 0 {
		discountCustomerCollection := component.GetCollection(mongoSession, MONGO_DISCOUNT_CUSTOMER_COLLECTION)
		for _, v := range coupon.RuleIds {
			discountRuleId, err := strconv.Atoi(v)
			if err != nil {
				helper.Log(log.ErrorLevel, err.Error(), "could not update discount rule usage", "")
				continue
			}

			d := &model.DiscountCustomer{
				DiscountRuleID: discountRuleId,
				VisitorEmail:   userEmail,
				CustomerID:     customerID,
			}
			err = discountCustomerCollection.Insert(d)
			if err != nil {
				helper.Log(log.ErrorLevel, err.Error(), "could not update discount rule usage", "")
				// return nil, errors.New("failed update discount customer data")
			}
		}
	}

}

func CheckoutDiscount(tx *gorm.DB, userId, userEmail, couponCode string, ruleID string) {

	var _sql string

	mongoSession, err := component.MongoSession("")
	if err != nil {
		// return err
	}
	defer mongoSession.Close()
	if couponCode != "" {
		if userId == "1" {
			_sql = `UPDATE coupons SET visitor_usage_count = IFNULL(visitor_usage_count,0) + 1 WHERE code = ?  `
		} else {
			_sql = `UPDATE coupons SET customer_usage_count = IFNULL(customer_usage_count,0) + 1 WHERE code = ?  `
		}

		if err := tx.Exec(_sql, couponCode).Error; err != nil {
			helper.Log(log.ErrorLevel, err.Error(), "CheckoutCoupon", couponCode)
			// return err
		}

		mongoCollection := component.GetCollection(mongoSession, MONGO_COUPON_COLLECTION)
		filter := bson.M{"code": couponCode}

		coupon := &model.Coupon{}
		couponDocErr := mongoCollection.Find(filter).One(&coupon)
		if couponDocErr != nil && couponDocErr != mgo.ErrNotFound {
			// return couponDocErr
		} else if couponDocErr == mgo.ErrNotFound {
			// return errors.New("coupon was not found in mongo collection.")
		}

		var e error
		var update map[string]interface{}

		CustomerUsageCountInt, _ := strconv.Atoi(coupon.CustomerUsageCount)
		newCustomerUsageCount := CustomerUsageCountInt + 1
		VisitorUsageCountInt, _ := strconv.Atoi(coupon.VisitorUsageCount)
		newVisitorUsageCount := VisitorUsageCountInt + 1
		update = bson.M{
			"customer_usage_count": strconv.Itoa(newCustomerUsageCount),
			"visitor_usage_count":  strconv.Itoa(newVisitorUsageCount),
		}
		e = mongoCollection.UpdateId(coupon.IdPrimary, bson.M{"$set": update})
		if e != nil {
			// return errors.New("Updating the coupon failed")
		}

		//insert into coupon_customers
		customerID, err := strconv.Atoi(userId)
		if err != nil {
			helper.Log(log.ErrorLevel, err.Error(), "CheckoutCoupon cannot cast string %s to int", userId)
			customerID = 1 // force to guest?
		}
		mongoCollection2 := component.GetCollection(mongoSession, MONGO_COUPON_CUSTOMER_COLLECTION)
		couponCustomerData := &model.CouponCustomer{
			CouponCode:   couponCode,
			VisitorEmail: userEmail,
			CustomerID:   customerID,
		}
		err = mongoCollection2.Insert(couponCustomerData)
		if err != nil {
			helper.Log(log.ErrorLevel, err.Error(), "could not update coupon usage", "")
			// return nil, errors.New("failed update couponcustomer data")
		}
	}

	//add count++ to discount_rules
	mongoCollectionDR := component.GetCollection(mongoSession, MYSQL_DISCOUNT_RULE_TABLE_NAME)

	/* old proccess, more efficient but need to fix
	change := mgo.Change{
		Update:    bson.M{
			"$inc": bson.M{
				"customer_usage_count": 1,
				"visitor_usage_count": 1,
			},
		},
		ReturnNew: true,
	}
	_, err := mongoCollectionDR.Find(bson.M{"id": v}).Apply(change, nil)
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), "CheckoutCoupon update mongo discount_rules for customer_usage_count & visitor_usage_count", v)
	}
	//*/
	var dr model.DiscountRule
	if err := mongoCollectionDR.Find(bson.M{"id": ruleID}).One(&dr); err == nil {
		CustomerUsageCountInt, _ := strconv.Atoi(dr.CustomerUsageCount)
		newCustomerUsageCount := CustomerUsageCountInt + 1
		VisitorUsageCountInt, _ := strconv.Atoi(dr.VisitorUsageCount)
		newVisitorUsageCount := VisitorUsageCountInt + 1
		update := bson.M{
			"customer_usage_count": strconv.Itoa(newCustomerUsageCount),
			"visitor_usage_count":  strconv.Itoa(newVisitorUsageCount),
		}
		if err := mongoCollectionDR.UpdateId(dr.IdPrimary, bson.M{"$set": update}); err != nil {

			helper.Log(helper.InfoLevelLog, err.Error(), "CheckoutCoupon update mongo discount_rules for customer_usage_count & visitor_usage_count", ruleID)
		}
	}
	if err := tx.Exec("UPDATE discount_rules SET customer_usage_count = IFNULL(customer_usage_count,0) + 1,  visitor_usage_count = IFNULL(visitor_usage_count,0) + 1  WHERE id = ?", ruleID).Error; err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "CheckoutCoupon update mongo discount_rules for customer_usage_count & visitor_usage_count", ruleID)
	}

	//insert into coupon_customers
	customerID, err := strconv.Atoi(userId)

	discountCustomerCollection := component.GetCollection(mongoSession, MONGO_DISCOUNT_CUSTOMER_COLLECTION)

	discountRuleId, err := strconv.Atoi(ruleID)
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), "could not update discount rule usage", "")
	}

	d := &model.DiscountCustomer{
		DiscountRuleID: discountRuleId,
		VisitorEmail:   userEmail,
		CustomerID:     customerID,
	}
	err = discountCustomerCollection.Insert(d)
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), "could not update discount rule usage", "")
		// return nil, errors.New("failed update discount customer data")
	}

}

func failResponse(errNo int, err error) map[string]interface{} {
	var msg string

	if errNo >= 0 && errorMessages[errNo] != "" {
		msg = errorMessages[errNo]
	} else if err != nil {
		msg = err.Error()
	} else {
		msg = "Failed to apply coupon."
	}

	switch errNo {
	case ERROR_COUPON_CANNOT_BE_USED_BY_SAME_VISITOR:
		msg = Translate(`checkout_request_coupon_invalid_user`, "", false)
	case ERROR_COUPON_CUSTOMER_USAGE_WAS_ZERO:
		msg = Translate(`checkout_request_coupon_over_limit`, "", false)
	case ERROR_INVALID_COUPON_EMAILS:
		msg = Translate(`checkout_request_coupon_invalid_user`, "", false)
	}

	return map[string]interface{}{
		"status": "0",
		"errno":  strconv.Itoa(errNo),
		"msg":    msg,
	}
}

func successResponse(cart *model.Cart) map[string]interface{} {

	return map[string]interface{}{
		"status": "1",
		"cart":   cart,
	}
}

func ReactiveCoupon(userId, couponCode string, cart model.Cart) error {
	if !config.IsSet("discount.enabled") || !config.GetBool("discount.enabled") {
		return nil
	}

	cancelRequestMap := MapCartToDiscountCancelRequest(cart, couponCode)

	result, err := CancelDiscount(cancelRequestMap)
	if err != nil {
		return err
	}
	if result.Data.Attributes.Status != "succees" {
		return errors.New("failed to cancel discount")
	}
	return nil
}

func ProcessBinRule(mongoSession *mgo.Session, cart *model.Cart, binCode string, paymentMethodID string) map[string]interface{} {
	if !config.IsSet("discount.enabled") || !config.GetBool("discount.enabled") {
		return successResponse(cart)
	}

	//Need to get store id to switch cart for digital store
	storeID := strconv.Itoa(cart.StoreId)

	var ruleID string
	cart.PaymentMethodId = paymentMethodID

	cartRequest := MapCartToDiscountRequest(cart, cart.Coupon)
	resultApplyDiscountService, err := ApplyDiscount(cartRequest)
	if err != nil {
		return failResponse(-1, err)
	}
	cart = MappingCartDiscountApplied(cart, resultApplyDiscountService)
	//cart = applyDiscountRule(mongoSession, rule, cart, "")
	if cart.DiscountRuleApplied == "1" {
		for _, disc := range cart.Discounts {
			diskon, ok := disc.(map[string]interface{})
			if ok {
				ruleID = diskon["discount_id"].(string)
				break
			}
		}
	}

	if cart.DiscountRuleApplied == "1" && ruleID != "" {
		//Switch cart if store is digital
		mongoCollection := component.CartsCollection(mongoSession, storeID)
		update := bson.M{"rule_id_bin": ruleID}
		err = mongoCollection.UpdateId(cart.Id, bson.M{"$set": update})
		return successResponse(cart)
	} else if cart.DiscountRuleApplied == "" && resultApplyDiscountService.Data.Attributes.Error == "false" {
		return successResponse(cart)
	} else {
		var errMsgRule string = errorMessages[ERROR_COUPON_HAVE_NO_EFFECT]
		return failResponse(-1, errors.New(errMsgRule))
	}
}

func checkBinMaxUsagePerVisitor(mongoSession *mgo.Session, rule map[string]interface{}, cart *model.Cart) bool {
	customer := &model.User{
		Email: "",
		ID:    GUEST_ID,
	}
	if cart.CustomerId != strconv.Itoa(customer.ID) {
		userIdInt, err := strconv.Atoi(cart.CustomerId)
		if err != nil {
			return false
		}
		c, err := NewDBHandler().GetCustomerById(userIdInt)
		if err != nil {
			return false
		}
		customer = c
	}

	col := component.GetCollection(mongoSession, MONGO_DISCOUNT_CUSTOMER_COLLECTION)
	ruleID := cast.ToInt(rule["id"])

	maxUsage := cast.ToInt(rule["max_usage_per_visitor"])
	usage := countDiscountVisitorUsage(col, ruleID, customer.Email, customer.ID)
	if usage >= maxUsage {
		return false
	}
	return true
}

func getBinRules(mongoSession *mgo.Session, codeBin string) (rules []map[string]interface{}, err error) {
	now := time.Now().Format("2006-01-02 03:04:05")

	mongoCollection := component.GetCollection(mongoSession, MONGO_DISCOUNT_RULE_COLLECTION)

	filter := bson.M{"$and": []bson.M{
		{"fg_deleted": false},
		{"fg_need_coupon": false},
		{"fg_active": true}},
		"start_time": bson.M{"$lte": now},
		"end_time":   bson.M{"$gte": now},
	}
	err = mongoCollection.Find(filter).All(&rules)

	if err != nil {
		return nil, errors.New(errorMessages[ERROR_DISCOUNT_RULE_NOT_FOUND])
	}
	if len(rules) < 1 {
		return nil, errors.New(errorMessages[ERROR_DISCOUNT_RULE_NOT_FOUND])
	}

	return findBinRules(rules, codeBin)
}

func findBinRules(rules []map[string]interface{}, codeBin string) ([]map[string]interface{}, error) {
	var listRules []map[string]interface{}

	for _, v := range rules {
		condition, ok := v["condition"].(map[string]interface{})
		if !ok {
			return listRules, errors.New("error casting")
		}
		if checkBinCodeRecursive(condition, codeBin) {
			listRules = append(listRules, v)
		}
	}

	return listRules, nil
}

func checkBinCodeRecursive(condition map[string]interface{}, codeBin string) bool {

	var resultRecursive bool = false

	if condition["type1"] != nil && condition["value1"] != nil && condition["type1"] == cast.ToString(TYPE_BIN) {
		BINsMaps1 := strings.Split(condition["value1"].(string), ",")
		if helper.StringInSlice(codeBin[0:6], BINsMaps1) {
			return true
		}
	}

	if condition["type2"] != nil && condition["value2"] != nil && condition["type2"] == cast.ToString(TYPE_BIN) {
		BINsMaps2 := strings.Split(condition["value2"].(string), ",")
		if helper.StringInSlice(codeBin[0:6], BINsMaps2) {
			return true
		}
	}
	child, ok := condition["child1"].(map[string]interface{})
	if child != nil && ok {

		resultRecursive = checkBinCodeRecursive(child, codeBin)
		if resultRecursive {
			return true
		}
	}

	return resultRecursive
}

func removeDiscountBinRule(mongoSession *mgo.Session, cart *model.Cart, removeCoupon bool) *model.Cart {
	newcart := cart
	for variantId, v := range cart.Products {
		//v["discounts"] = nil
		//newcart.Products[variantId] = v
		if v["discounts"] != nil {
			discounts := v["discounts"].(map[string]interface{})
			for kd := range discounts {
				delete(discounts, kd)
				// discounts = append(discounts[:kd])
			}
			v["discounts"] = discounts
			newcart.Products[variantId] = v
		}
	}
	if removeCoupon {
		newcart.Coupon = ""
		newcart.DiscountRuleApplied = ""
	}
	newcart.CardNumber = ""

	// for kds, vds := range cart.Discounts {
	// 	vmap, ok := vds.(bson.M)
	// 	if !ok {
	// 		// var ok bool
	// 		// var vmap map[string]interface{}
	// 		vmap, ok = vds.(map[string]interface{})
	// 	}
	// 	dId, _ := vmap["discount_id"].(string)
	// 	if ruleId == dId {
	// 		cart.Discounts = append(cart.Discounts[:kds])
	// 	}
	// }
	newcart.Discounts = []interface{}{}
	return newcart
}

//check rule when applied prorate item discount_id
func isProductDetailRuleMatched(condition map[string]interface{}, pdp map[string]interface{}, cart *model.Cart) bool {
	var result, result1, result2, resultRecursive bool = true, true, true, true
	if condition["type1"] != nil && condition["value1"] != nil {
		result1 = testRuleProductDetail(condition["type1"], condition["value1"], condition["fg_negate1"], pdp, cart)
	}
	if condition["type2"] != nil && condition["value2"] != nil {
		result2 = testRuleProductDetail(condition["type2"], condition["value2"], condition["fg_negate2"], pdp, cart)
	}
	if condition["child1"] != nil {
		conditionChild, ok := condition["child1"].(map[string]interface{})
		if ok {
			resultRecursive = isProductDetailRuleMatched(conditionChild, pdp, cart)
		}
	}
	fgAnd, ok := condition["fg_and"].(bool)

	if (condition["type1"] != nil && condition["value1"] != nil) && (condition["type2"] == nil && condition["value2"] == nil) {
		result = result1 && resultRecursive
	} else if (condition["type1"] == nil && condition["value1"] == nil) && (condition["type"] != nil && condition["value2"] != nil) {
		result = result2 && resultRecursive
	} else {
		if ok && fgAnd {
			result = result1 && result2 && resultRecursive
		}
		if ok && !fgAnd {
			result = result1 || result2 || resultRecursive
		}
	}
	return result
}

func testRuleProductDetail(condType, condValue, fgNegate interface{}, pdp map[string]interface{}, cart *model.Cart) (result bool) {
	cond, _ := strconv.Atoi(condType.(string))
	switch cond {
	case TYPE_PRODUCT:
		result = isProductSKUMatchedProductDetail(condValue.(string), pdp)
		break
	case TYPE_SKU:
		result = isVariantSKUMatchedProductDetail(condValue.(string), pdp)
		break
	case TYPE_CATEGORY:
		result = isCategoryMatchedProductDetail(condValue.(string), pdp)
		break
	case TYPE_MERCHANDISING_CLASS:
		result = isMerchandisingclassMatchedProductDetail(condValue.(string), pdp)
		break
	case TYPE_BRAND:
		result = isBrandMatchedProductDetail(condValue.(string), pdp)
		break
	case TYPE_STORE:
		result = isStoreMatchedProductDetail(condValue.(string), pdp)
		break
	case TYPE_QTY:
		result = isQtyMatched(condValue.(string), cart, fgNegate)
		break
	case TYPE_PRICE:
		result = isPriceMatchedProductDetail(condValue.(string), pdp)
		break
	case TYPE_SOURCE:
		result = isSourceMatched(condValue.(string), cart)
		break
	case TYPE_USER:
		result = isUserMatched(condValue.(string), cart)
		fg_negate, ok := fgNegate.(bool)
		if result && ok && fg_negate {
			result = !result
		}
		break
	case TYPE_SPEND:
		result = isSpendMatched(condValue.(string), cart, fgNegate)
		fg_negate, ok := fgNegate.(bool)
		if result && ok && fg_negate {
			result = !result
		}
		break
	case TYPE_BIN:
		result = isBINMatched(condValue.(string), cart)
		break
	case TYPE_PAYMENT_METHOD:
		result = isPaymentMatched(condValue.(string), cart)
		break
	case TYPE_SELLER_SKU:
		result = isVariantStoreSKUMatchedProductDetail(condValue.(string), pdp)
		ruleAppliedError[TYPE_SELLER_SKU] = result
		break
	case TYPE_CART_TOTAL:
		result = isCartTotalMatched(condValue.(string), cart, fgNegate)
		fg_negate, ok := fgNegate.(bool)
		if result && ok && fg_negate {
			result = !result
		}
		break
	default:
		result = false
		break
	}
	fg_negate, ok := fgNegate.(bool)
	if ok && fg_negate {
		result = !result
	}
	return result
}

func isProductSKUMatchedProductDetail(sku string, pdp map[string]interface{}) bool {
	productSKU, ok := pdp["product_sku"].(string)
	if ok && productSKU == sku {
		return true
	}

	return false
}

func isVariantSKUMatchedProductDetail(sku string, pdp map[string]interface{}) bool {
	variantSKU, ok := pdp["variant_sku"].(string)
	if ok && variantSKU == sku {
		return true
	}

	return false
}

func isCategoryMatchedProductDetail(catIds string, pdp map[string]interface{}) bool {
	catIdsMaps := strings.Split(catIds, ",")

	switch pdpCatIds := pdp["category_ids"].(type) {
	case []interface{}:
		for _, categoryId := range pdpCatIds {
			if helper.StringInSlice(categoryId.(string), catIdsMaps) {

				return true
			}
		}
	}

	return false
}

func isBrandMatchedProductDetail(brandIds string, pdp map[string]interface{}) bool {
	brandIdsMaps := strings.Split(brandIds, ",")
	brandId, ok := pdp["brand_id"].(string)
	if ok && helper.StringInSlice(brandId, brandIdsMaps) {
		return true
	}
	return false
}

func isMerchandisingclassMatchedProductDetail(merchIds string, pdp map[string]interface{}) bool {
	merchIdsMaps := strings.Split(merchIds, ",")
	variantSKU, ok := pdp["variant_sku"].(string)
	if ok && helper.StringInSlice(GetMerchandisingClassIdByVariantSKU(variantSKU), merchIdsMaps) {
		return true
	}
	return false
}

func isStoreMatchedProductDetail(storeIds string, pdp map[string]interface{}) bool {
	storeIdsMaps := strings.Split(storeIds, ",")
	storeId, ok := pdp["store_id"].(string)
	if ok && helper.StringInSlice(storeId, storeIdsMaps) {
		return true
	}
	return false
}

func isPriceMatchedProductDetail(priceStr string, pdp map[string]interface{}) bool {
	x := strings.Split(priceStr, " ")
	if len(x) < 2 {
		return false
	}
	operator := x[0]
	price, _ := strconv.ParseFloat(x[1], 64)

	pricePDP, ok := pdp["effective_price"].(float64)
	if ok && compareNumberProductDetail(operator, pricePDP, price) {
		return true
	}

	return false
}

func compareNumberProductDetail(operator string, a, b float64) bool {
	var result = false
	operator = strings.TrimSpace(operator)
	switch operator {
	case "=":
		return a == b
	case ">":
		return a > b
	case ">=":
		return a >= b
	case "<":
		return a < b
	case "<=":
		return a <= b
	}

	return result
}

func isSellerSKUMatched(sku string, cart *model.Cart, fgNegate interface{}) bool {
	for _, v := range cart.Products {
		pdp, _ := v["productdetail"].(map[string]interface{})
		productSKU, ok := pdp["store_sku"].(string)
		if ok && productSKU == sku {
			fg_negate, ok := fgNegate.(bool)
			if ok && fg_negate {
				return false
			}
			return true
		}
	}
	return false
}

func isCartTotalMatched(spendStr string, cart *model.Cart, fgNegate interface{}) bool {
	x := strings.Split(spendStr, " ")
	if len(x) < 2 {
		return false
	}
	operator := x[0]
	spend, _ := strconv.ParseFloat(x[1], 64)
	total := countAllCartTotal(cart)
	return compareNumber(operator, total, spend, fgNegate)
}

func isVariantStoreSKUMatchedProductDetail(sku string, pdp map[string]interface{}) bool {
	storeSKU, ok := pdp["store_sku"].(string)
	if ok && storeSKU == sku {
		return true
	}

	return false
}

func countAllCartTotal(cart *model.Cart) float64 {
	var total float64 = 0
	for _, v := range cart.Products {
		price, ok1 := v["price"].(float64)
		qty, err := strconv.ParseFloat(v["qty"].(string), 64)
		if ok1 && err == nil {
			total = total + qty*price
		}
	}
	return total
}

func isDeliveryServiceMatched(serviceStr string, cart *model.Cart) (res bool) {
	deliveryService := cart.DeliveryServiceId 
	if deliveryService == `` {
		return false
	}
	serviceMap := strings.Split(serviceStr, ",")
	return helper.StringInSlice(deliveryService, serviceMap)
}