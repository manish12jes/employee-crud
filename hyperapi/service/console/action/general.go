package action

import (
	"log"
	"strconv"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/service"
)

// @todo: check with @yeka about orderHistory parameter
func (payload *Payload) updateShippingStatus() {
	dbw := component.GetWriteDB()
	shippingStatusIDInt, err := strconv.Atoi(payload.Data[`shippingStatusId`])
	if err != nil {
		log.Println("updateShippingStatus -> shippingStatusId: ", err.Error())
		return
	}
	enableNotificationBool, err := strconv.ParseBool(payload.Data[`enableNotification`])
	if err != nil {
		log.Println("updateShippingStatus -> enableNotification: ", err.Error())
		return
	}

	statusUpdateStockBool := false
	if payload.Data[`statusUpdateStock`] != "" {
		statusUpdateStockBool, err = strconv.ParseBool(payload.Data[`statusUpdateStock`])
		if err != nil {
			log.Println("updateShippingStatus -> statusUpdateStock: ", err.Error())
			return
		}
	}

	err = service.NewDBHandler().UpdateShippingStatus(dbw, payload.Data[`salesOrderId`], shippingStatusIDInt, payload.Data[`updatedBy`], payload.Data[`updateNotification`], enableNotificationBool, statusUpdateStockBool)
	if err != nil {
		log.Println("updateShippingStatus: ", err.Error())
	}
}
