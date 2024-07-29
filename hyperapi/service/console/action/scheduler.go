package action

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"

	"github.com/labstack/gommon/color"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
	log "github.com/sirupsen/logrus"
	config "github.com/spf13/viper"
)

var vaPaymentMethods []int = []int{
	model.PAYMENT_BY_BANKTRANSFER_BCA,
	model.PAYMENT_BY_MANDIRI_BILLPAYMENT,
	model.PAYMENT_BY_BANKTRANSFER_PERMATA,
}

func init() {
	InitLogger()
}

func InitLogger() error {
	// storage for anything needed in one place
	storage_dir := config.GetString("save_path")

	fmode := os.FileMode(0775)

	// configure logs file
	log_dir := fmt.Sprintf("%s/scheduler-logs", storage_dir)
	if _, err := os.Stat(log_dir); os.IsNotExist(err) {
		if err := os.Mkdir(log_dir, fmode); err != nil {
			return err
		}
	}
	lf := fmt.Sprintf("%s/%s.log", log_dir, time.Now().Format("20060102"))
	f, err := os.OpenFile(lf, os.O_WRONLY|os.O_CREATE|os.O_APPEND, fmode)
	if err != nil {
		return fmt.Errorf("%s: %s", color.Red("ERROR"), color.Yellow(err.Error()))
	}
	log.SetOutput(f)

	// generic log configuration
	log.SetFormatter(&log.JSONFormatter{})
	logLevel := log.WarnLevel
	if config.GetBool("debug") {
		logLevel = log.DebugLevel
	}
	log.SetLevel(logLevel)

	return nil
}

func OrderExpiration(hour string) error {

	ctx := "OrderExpiration"
	dbr := component.GetReadDB()
	sql := `SELECT id, so_number FROM orders
	            	WHERE source LIKE "%hyper%" AND
	                master_payment_status_id = ? AND
	                TIMESTAMPDIFF(HOUR, created_time ,?) >= ?`
	rows, err := dbr.Raw(sql, model.PAYMENT_STATUS_WAITING_PAYMENT, time.Now().Format("2006-01-02 15:04:05"), hour).Rows()
	if err != nil {
		fmt.Printf("[ABORT] Fetch error: %s\n", err.Error())
		helper.Log(log.InfoLevel, err.Error(), ctx, "fetch")
		return err
	}
	defer rows.Close()
	var soNumber, id string

	dbw := component.GetWriteDB()
	newDBHandler := service.NewDBHandler()
	for rows.Next() {
		if err := rows.Scan(&id, &soNumber); err != nil {
			fmt.Printf("[SKIP] Read error: %s\n", err.Error())
			helper.Log(log.InfoLevel, err.Error(), ctx, "scan query result")
			return err
		}
		fmt.Printf("[START] id: %s (%s)\n", id, soNumber)
		err := newDBHandler.UpdatePaymentStatus(dbw, id, model.PAYMENT_STATUS_CANCELED, "hyper-scheduler", true, model.ORDER_STATUS_CANCELED)
		if err != nil {
			fmt.Printf("[SKIP] Update error: %s\n", err.Error())
			helper.Log(log.InfoLevel, err.Error(), ctx, "scan: so_number "+soNumber+" failed in UpdatePaymentStatus ")
			return err
		}
	}

	return nil
}

func PaymentReminder(minumum, maximum, notificationType string) (err error) {
	ctx := "PaymentReminder"

	if minumum == `` || maximum == `` {
		err = errors.New(`'min' & 'max' parameters should not be empty`)
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "parameter")
		return err
	} else if notificationType == `` {
		err = errors.New(`'notification_type' parameter should not be empty`)
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "parameter")
		return err
	}

	minumumInt, err := strconv.ParseInt(minumum, 10, 32)
	if err != nil {
		err = errors.New(`'min' parameter can not be converted to number`)
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "parameter")
		return err
	}
	maximumInt, err := strconv.ParseInt(maximum, 10, 32)
	if err != nil {
		err = errors.New(`'max' parameter can not be converted to number`)
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "parameter")
		return err
	}

	if minumumInt > maximumInt {
		err = errors.New(`'min' parameter should be equal less than 'max'`)
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "parameter")
		return err
	}

	event := ``
	if notificationType == `email` {
		event = model.EVENT_CUSTOMER_PAYMENT_REMINDER
	} else if notificationType == `sms` {
		event = model.EVENT_CUSTOMER_PAYMENT_REMINDER_SMS
	} else {
		err = errors.New(`value of 'notification_type' parameter is wrong`)
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "parameter")
		return err
	}

	dbr := component.GetReadDB()

	now := time.Now().Format("2006-01-02 15:04:05")
	sql := `SELECT o.id, o.so_number FROM orders AS o
	LEFT JOIN order_state_notifications AS osn on osn.order_ref = o.id
	WHERE o.source LIKE "%hyper%" AND o.payment_method_id IN (?) AND o.master_payment_status_id = ? AND
  TIMESTAMPDIFF(MINUTE, o.created_time ,?) >= ? AND TIMESTAMPDIFF(MINUTE, o.created_time ,?) < ? AND osn.event != ?`
	rows, err := dbr.Raw(sql, vaPaymentMethods, model.PAYMENT_STATUS_WAITING_PAYMENT, now, minumum, now, maximum, event).Rows()
	if err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "fetch")
		return err
	}
	defer rows.Close()

	var soNumber string
	dbw := component.GetWriteDB()
	newDBHandler := service.NewDBHandler()
	for rows.Next() {
		if err = rows.Scan(&soNumber); err != nil {
			helper.Log(log.InfoLevel, err.Error(), ctx, "scan query result")
			return err
		}
		err = newDBHandler.SendPaymentReminder(dbw, soNumber, notificationType, event)
		if err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), ctx, "SendPaymentReminder err for so_number "+soNumber+"")
		} else {
			helper.Log(helper.InfoLevelLog, soNumber+`->`+event, ctx, `success`)
		}
	}

	return nil
}
