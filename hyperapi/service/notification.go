package service

import (
	"strings"
	"time"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/model"
)

func InsertNotification(event, noti, userId string) error {
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return err
	}
	defer mongoSession.Close()
	notification := model.UserNotification{}
	notification.Event = event
	notification.Title = strings.Join(strings.Split(event, "_"), " ")
	notification.Message = noti
	notification.UserId = userId
	notification.CreatedTime = time.Now()
	mongoCollection := component.GetCollection(mongoSession, `user_notifications`)
	mongoCollection.Insert(notification)
	return nil
}