package service

import (
	"fmt"

	"github.com/mataharimall/hyperapi/component"
)

//@TO-DO: use proper event driven process
func TriggerEvent(eventtype string, data map[string]string) error {
	switch eventtype {
	case "orderCreated":
		fmt.Println(data)
		orderId := data["order_id"]
		//component.TriggerESOrder(orderId)               // Load order to ElasticSearch
		component.TriggerSendEmailOrderCreated(orderId) // Send email
		break
	case "paymentCreated":
		fmt.Println(data)
		orderId := data["order_id"]
		component.TriggerSendEmailPaymentCreated(orderId) // Send email
		break
	}
	return nil
}
