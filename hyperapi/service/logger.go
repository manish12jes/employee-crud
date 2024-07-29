package service

import (
	"encoding/json"
	"os"
	"time"

	"github.com/mataharimall/hyperapi/component"
	"github.com/sirupsen/logrus"
	config "github.com/spf13/viper"
	"gopkg.in/sohlich/elogrus.v3"
)

var hook *elogrus.ElasticHook

func InitLogger() error {

	es, err := component.NewElastic(config.GetString("logger.server"))
	if err != nil {
		return err
	}
	hostname, _ := os.Hostname()

	ft := time.Now().Format("2006.01.02")
	hook, _ = elogrus.NewElasticHook(es, hostname, logrus.DebugLevel, "payment-hyper-"+ft)

	return nil
}

func SaveLog(data map[string]interface{}) error {
	dataJson, _ := json.Marshal(data)

	InitLogger()
	if config.GetBool("logger.active") {
		log := logrus.New()
		log.Hooks.Add(hook)

		log.WithFields(logrus.Fields{
			"data": string(dataJson),
		}).Info("info")
	}

	return nil
}
