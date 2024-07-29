package service

import (
	"database/sql"
	"strconv"
	"strings"
	"time"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	config "github.com/spf13/viper"
)

func (db *DBHandler) GetAllActiveCoupons(cart *model.Cart) ([]model.ItemData, []model.ItemData, []model.ItemData, []model.VouchersIncluded, error){
	couponData := []model.ItemData{}
	freeShipData := []model.ItemData{}
	cashBackData := []model.ItemData{}
	included := []model.VouchersIncluded{}

	query := `SELECT dr.id, dr.name, dr.description, dr.note, dr.image, c.code, c.image, da.discount2_percentage, da.discount2_amount FROM discount_rules dr
	JOIN discount_actions da on da.id = dr.discount_action_id 
	JOIN discount_rules_has_coupons drhc on drhc.discount_rule_id = dr.id
	JOIN coupons c on c.code = drhc.coupon_code 
	WHERE dr.start_time < ? AND dr.end_time > ? AND c.start_time < ? AND c.end_time > ? 
	AND dr.fg_active = 1 AND dr.fg_deleted = 0 AND c.fg_deleted = 0 AND c.fg_active = 1 AND c.fg_visible = 1 AND dr.fg_need_coupon = 1 AND dr.max_customer_usage > 0`
	
	var (
		id, name, code, couponType 					string
		description, note, image, drImage 			sql.NullString
		shippingPercentage, shippingAmount			sql.NullFloat64
	)
	
	t := time.Now()
	curTime := t.Format("2006-01-02 15:04:05")

	rows, err := db.DB(false).Raw(query, curTime, curTime, curTime, curTime).Rows()
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "GetAllActiveCoupons", "query")
		return nil, nil, nil, nil, err
	}
	defer rows.Close()
	// TODO : Add some logic for cashback. Currently we do not have cashback
	for rows.Next() {
		if err := rows.Scan(&id, &name, &description, &note, &drImage, &code, &image, &shippingPercentage, &shippingAmount); err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "GetAllActiveCoupons", "scan")
			continue
		}
		
		tag := `Usable`
		if !validUsableCoupon(cart, code) {
			tag = `Unusable`
		}
		couponImage := helper.FromNullString(image)
		if couponImage == "" {
			if helper.FromNullString(image) == `` {
				couponImage = config.GetString("default_images.voucher")
			}else{
				couponImage = helper.FromNullString(image)
			}
		}
		// if shippingPercentage or shippingAmount will have value in case of shipping discount
		if helper.FromNullFloat(shippingPercentage) > 0 || helper.FromNullFloat(shippingAmount) > 0{
			freeShipData = append(freeShipData, model.ItemData{ID: id, Type: `free_shipping`})
			couponType = `free_shipping`
		}else{
			couponType = `coupon`
			couponData = append(couponData, model.ItemData{ID: id, Type: `coupon`})
		}
		included = append(included, model.VouchersIncluded{
			Type: couponType,
			ID: id,
			Attributes: model.VoucherAttributes{
				Title: name,
				Code: code,
				Description: helper.FromNullString(description),
				Name: name,
				Tag: tag,
				Term: helper.FromNullString(note),
				Image: couponImage,
			},
		})

	}
	return couponData, freeShipData, cashBackData, included, nil
}

func validUsableCoupon(cart *model.Cart, couponCode string) (bool){
	if couponCode == "" {
		return false
	}
	customer := &model.User{
		Email: "",
		ID:    GUEST_ID,
	}
	if cart.CustomerId != strconv.Itoa(customer.ID) {
		userIdInt, err := strconv.Atoi(cart.CustomerId)
		if err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "invalid customer identifier", "validUsableCoupon")
			return false
		}
		c, err := NewDBHandler().GetCustomerById(userIdInt)
		if err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "customer with given identifier is not found", "validUsableCoupon")
			return false
		}
		customer = c
	}
	mongoSession, err := component.MongoSession("")
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "", "validUsableCoupon")
		return false
	}
	defer mongoSession.Close()

	couponCode = strings.ToUpper(couponCode)
	coupon, err := processCoupon(mongoSession, cart, couponCode)

	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "", "validUsableCoupon")
		return false
	}
	rules, err := getCouponRules(mongoSession, coupon)

	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "", "validUsableCoupon")
		return false
	}
	if !isValidEmail(coupon, customer) {
		helper.Log(helper.InfoLevelLog, `invalid email`, "invalid email", "validUsableCoupon")
		return false
	}
	if !isCouponValid(coupon) || !canCustomerUseThisCoupon(customer, coupon) {
		helper.Log(helper.InfoLevelLog, `invalid coupon`, "invalid email", "validUsableCoupon")
		return false
	}
	if !checkDiscountMaxUsagePerVisitor(mongoSession, rules, customer) {
		helper.Log(helper.InfoLevelLog, `invalid checkDiscountMaxUsagePerVisitor`, "checkDiscountMaxUsagePerVisitor", "validUsableCoupon")
		return false
	}
	if !checkCouponMaxUsagePerVisitor(mongoSession, coupon, customer) {
		helper.Log(helper.InfoLevelLog, `invalid checkCouponMaxUsagePerVisitor`, "checkCouponMaxUsagePerVisitor", "validUsableCoupon")
		return false
	}
	if !checkCouponMaxUsage(coupon) {
		helper.Log(helper.InfoLevelLog, `invalid checkCouponMaxUsage`, "checkCouponMaxUsage", "validUsableCoupon")
		return false
	}
	rules = filterValidRules(rules)
	valid := false
	for _, rule := range rules {
		valid = isRulesApplied(rule, cart)
	}
	return valid
}