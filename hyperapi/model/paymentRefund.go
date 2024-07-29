package model

import (
	"database/sql"
	"time"
)

const(
	Partial = `partial`
	Complete = `complete`
)

type PaymentRefund struct {
	Id 					string 					`json:"id"`
	SoNumber 			string 					`json:"so_number"`
	TotalAmount			float64 				`json:"total_amount"`
	Reason 				sql.NullString 			`json:"reason"`
	Status 				string 					`json:"status"`
	ProductVariants 	sql.NullString 			`json:"product_variant_ids"`
	PaymentMethod 		string 					`json:"payment_method_id"`
	OrderStatus 		string 					`json:"master_payment_status_id"`
	RefundType			string					`json:"refund_type"`
	BankName 			sql.NullString 			`json:"bank_name"`
	VendorPaymentCode 	sql.NullString 			`json:"vendor_payment_code"`
	TransactionId 		sql.NullString 			`json:"transaction_id"`
	OvoCashUsed 		sql.NullString 			`json:"ovo_cash_used"`
	OvoPointUsed 		sql.NullString 			`json:"ovo_points_used"`
	CustomerId 			string 					`json:"customer_id"`
	CreatedTime 		*time.Time  			`json:"created_time"`
}

type MidtranGpayRefundRequest struct {
	RefundKey 	string 		`json:"id"`
	Amount 		int64 		`json:"amount"`
	Reason 		string 		`json:"reason"`
}

type PaymentRefundResponse struct {
	ID        			int64
	Response 			string
	PaymentRefundId 	int64
	CreatedTime 		time.Time
}