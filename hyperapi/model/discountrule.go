package model

import (
	"gopkg.in/mgo.v2/bson"
)

type DiscountRule struct {
	IdPrimary          bson.ObjectId `bson:"_id,omitempty"`
	Id                 string        `bson:"id"`
	CustomerUsageCount string        `bson:"customer_usage_count"`
	VisitorUsageCount  string        `bson:"visitor_usage_count"`
}

type Coupon struct {
	IdPrimary          bson.ObjectId `bson:"_id,omitempty"`
	Id                 string        `bson:"id"`
	Code               string        `bson:"code"`
	Emails             []string      `bson:"emails"`
	StartTime          string        `bson:"start_time"`
	EndTime            string        `bson:"end_time"`
	CustomerId         string        `bson:"customer_id"`
	MaxCustomerUsage   string        `bson:"max_customer_usage"`
	MaxVisitorUsage    string        `bson:"max_visitor_usage"`
	CustomerUsageCount string        `bson:"customer_usage_count"`
	VisitorUsageCount  string        `bson:"visitor_usage_count"`
	FgActive           bool          `bson:"fg_active"`
	ForfeitOn          string        `bson:"forfeit_on"`
	Fgforfeited        bool          `bson:"fg_forfeited"`
	MaxUsagePerVisitor string        `bson:"max_usage_per_visitor"`
	FgDeleted          bool          `bson:"fg_deleted"`
	RuleIds            []string      `bson:"rule_ids"`
}

type CouponCustomer struct {
	IdPrimary    bson.ObjectId `bson:"_id,omitempty"`
	CouponCode   string        `bson:"coupon_code"`
	VisitorEmail string        `bson:"visitor_email"`
	CustomerID   int           `bson:"customer_id"`
}

type DiscountCustomer struct {
	IdPrimary      bson.ObjectId `bson:"_id,omitempty"`
	DiscountRuleID int           `bson:"discount_rule_id"`
	VisitorEmail   string        `bson:"visitor_email"`
	CustomerID     int           `bson:"customer_id"`
}
