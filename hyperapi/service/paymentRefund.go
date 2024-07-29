package service

import (
	"fmt"

	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
)

func (dbHandler *DBHandler) GetRefundTransactions() ([]*model.PaymentRefund, error) {

	paymentRefunds := []*model.PaymentRefund{}

	rows, err := dbHandler.DB(false).Table(`payment_refunds`).
	Select(`payment_refunds.id, payment_refunds.so_number, payment_refunds.total_amount, payment_refunds.reason, 
	payment_refunds.status, payment_refunds.product_variant_ids, payment_refunds.type, orders.payment_method_id, orders.master_payment_status_id, 
	op.bank_name, op.vendor_payment_code, op.transaction_id, op.ovo_cash_used, op.ovo_points_used, orders.customer_id, payment_refunds.created_time`).
	Joins("JOIN orders on orders.so_number = payment_refunds.so_number").
	Joins("JOIN order_payments op on op.order_id = orders.id").
	Where(`payment_refunds.status = ?`, `pending`).Rows()
	if err != nil {
		fmt.Println("Error in fetch : ", err)
		return paymentRefunds, err
	}
	defer rows.Close()
	for rows.Next() {
		pr := model.PaymentRefund{}
		if err := rows.Scan(&pr.Id, &pr.SoNumber, &pr.TotalAmount, &pr.Reason, &pr.Status, &pr.ProductVariants, &pr.RefundType, &pr.PaymentMethod, 
			&pr.OrderStatus, &pr.BankName, &pr.VendorPaymentCode, &pr.TransactionId, &pr.OvoCashUsed, &pr.OvoPointUsed, &pr.CustomerId ,&pr.CreatedTime); err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "ctx", "scan")
			continue
		}
		paymentRefunds = append(paymentRefunds, &pr)
	}
	return paymentRefunds, nil
}

func (db *DBHandler) UpdateRefundStatus(id, status string) {
	db.DB(true).Table(`payment_refunds`).Where(`id = ?`, id).Update("status", status)
}

func (db *DBHandler) SaveRefundResponse(status, id string) {
	db.DB(true).Model(&model.PaymentRefundResponse{})
}
