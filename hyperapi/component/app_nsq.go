package component

import (
	"encoding/json"
	"fmt"

	nsq "github.com/bitly/go-nsq"
	"github.com/mataharimall/hyperapi/helper"
	log "github.com/sirupsen/logrus"
	config "github.com/spf13/viper"
)

var nsqConn *nsq.Producer

func NsqConnect() {
	if nsqConn == nil {
		configNSQ := nsq.NewConfig()
		conn, err := nsq.NewProducer(config.GetString("nsq.servers"), configNSQ)
		if err == nil {
			nsqConn = conn
		}
	}
}

func NsqPublish(topic string, payload []byte) error {

	err := nsqConn.Publish(topic, []byte(payload))
	if err != nil {
		return err
	}
	//@TODO: move this line to end of process for garbage connection cleaner, currently we remark this to temporary resolve issue when we need to publish more than 1 payload in 1 single process
	// nsqConn.Stop()
	return nil
}

func NsqClose() {
	if nsqConn != nil {
        nsqConn.Stop()
	}
}

type PublisherType func(topic string, payload interface{})

var Publisher PublisherType = NSQPublisher

func NSQPublisher(topic string, payload interface{}) {
	NsqConnect()
	payloadJSON, _ := json.Marshal(payload)

	err := NsqPublish(topic, []byte(payloadJSON))
	if err != nil {
		helper.Log(log.WarnLevel, err.Error()+": "+string(payloadJSON), "NSQPublisher", "failed to publish")
	}
	helper.Log(log.InfoLevel, string(payloadJSON), "NSQPublisher", "published payload")
}

func pubAsync(topic string, payload interface{}) {
	go Publisher(topic, payload)
}

func TriggerUpdateProduct(id string) {
	payload := map[string]string{
		"source":   "HYPER",
		"type":     "generateSingleProductVariant",
		"id":       id,
		"uniqueid": helper.GenUniqueTimeString(),
	}
	pubAsync("products", payload)
}

func TriggerESOrder(id string) {
	payload := map[string]string{
		"source":   "HYPER",
		"type":     "loadOrderToES",
		"id":       id,
		"uniqueid": helper.GenUniqueTimeString(),
	}
	pubAsync("nsq", payload)
}

func TriggerAWBtoJNE(soStoreNumber, awb string) {
	payload := map[string]interface{}{
		"source": "HYPER",
		"type":   "insertCNote",
		"data": map[string]string{
			"awb":             awb,
			"so_store_number": soStoreNumber,
		},
		"uniqueid": helper.GenUniqueTimeString(),
	}
	pubAsync("nsq", payload)
}

func TriggerSendEmailOrderCreated(orderID string) {
	payload := map[string]interface{}{
		"source":   "HYPER",
		"type":     "sendEmailOrderCreated",
		"id":       orderID,
		"uniqueid": helper.GenUniqueTimeString(),
	}

	pubAsync("hyper", payload)
}

func TriggerGenerateInvoice(salesOrderId string) {
	payload := map[string]interface{}{
		"source":     "HYPER",
		"type":       "generateInvoice",
		"id":         salesOrderId,
		"send_email": 1,
		"uniqueid":   helper.GenUniqueTimeString(),
	}

	pubAsync("nsq", payload)
}

func TriggerSendEmailPaymentCreated(orderID string) {
	payload := map[string]interface{}{
		"source":     "HYPER",
		"type":       "generateInvoice",
		"id":         orderID,
		"send_email": 1,
		"uniqueid":   helper.GenUniqueTimeString(),
	}

	pubAsync("hyper", payload)
}

func TriggerSalesOrderJob(salesOrderID, salesOrderNumber string) {
	fmt.Printf("\napp_nsq:TriggerSalesOrderJob\n")
	fmt.Printf("soID: %s, soNumber: %s\n", salesOrderID, salesOrderNumber)
	payload := map[string]interface{}{
		"source": "HYPER",
		"type":   "scOrderCreation",
		"data": map[string]interface{}{
			"sales_order_id":     salesOrderID,
			"sales_order_number": salesOrderNumber,
		},
		"uniqueid": helper.GenUniqueTimeString(),
	}

	pubAsync("nsq", payload)
}

func TriggerSendEmailFromTemplate(templateName string, data map[string]string) {
	if _, ok := data[`to`]; !ok || data[`to`] == `` {
		helper.Log(helper.InfoLevelLog, templateName+` : `+fmt.Sprint(data), "TriggerSendEmailFromTemplate", "no recipient")
		return
	}
	payload := map[string]interface{}{
		"source":   "HYPER",
		"type":     "sendEmailFromTemplate",
		"template": "hyper_" + templateName,
		"data":     data,
		"uniqueid": helper.GenUniqueTimeString(),
	}

	pubAsync("hyper", payload)
}

func TriggerSendSmsFromTemplate(templateName string, data map[string]string) {
	fmt.Printf("\napp_nsq:TriggerSendSmsFromTemplate\n")
	fmt.Printf("TemplateName: %s, data: %#v\n\n", templateName, data)
	if _, ok := data[`to`]; !ok || data[`to`] == `` {
		helper.Log(helper.InfoLevelLog, templateName+` : `+fmt.Sprint(data), "TriggerSendSmsFromTemplate", "no recipient")
		return
	}
	payload := map[string]interface{}{
		"source":   "HYPER",
		"type":     "sendSmsFromTemplate",
		"template": templateName,
		"data":     data,
		"uniqueid": helper.GenUniqueTimeString(),
	}

	pubAsync("hyper", payload)
}

func TriggerSendWhatsAppFromTemplate(templateName string, data map[string]string) {
	fmt.Printf("\napp_nsq:TriggerSendWhatsAppFromTemplate\n")
	fmt.Printf("TemplateName: %s, data: %#v\n\n", templateName, data)

	if _, ok := data[`to`]; !ok || data[`to`] == `` {
		helper.Log(helper.InfoLevelLog, templateName+` : `+fmt.Sprint(data), "TriggerSendWhatsAppFromTemplate", "no recipient")
		return
	}
	
	payload := map[string]interface{}{
		"source":   "HYPER",
		"type":     "sendWhatsAppMsgFromTemplate",
		"template": templateName,
		"data":     data,
		"uniqueid": helper.GenUniqueTimeString(),
	}

	pubAsync("hyper", payload)
}