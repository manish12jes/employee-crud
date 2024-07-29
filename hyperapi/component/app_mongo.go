package component

import (
	"os"
	"fmt"
	"log"
	logrus "github.com/sirupsen/logrus"
	"github.com/mataharimall/hyperapi/helper"
	config "github.com/spf13/viper"
	"gopkg.in/mgo.v2"
)

var mongoSessions *mgo.Session
var mgoLogger *log.Logger

func MongoSession(server string) (*mgo.Session, error) {
	isDebug := config.GetBool("debug")
	if isDebug {
		if mgoLogger == nil {
			log_dir := config.GetString("save_path")
			if _, err := os.Stat(log_dir); os.IsNotExist(err) {
				if err := os.Mkdir(log_dir, os.FileMode(0775)); err != nil {
					panic(err)
				}
			}
			lf := fmt.Sprintf("%smongo.log", log_dir)
			f, err := os.OpenFile(lf, os.O_WRONLY|os.O_CREATE|os.O_APPEND, 0666)
			if err != nil {
				panic(err)
			}
			mgoLogger = log.New(f, "", log.LstdFlags)
		}
		mgo.SetDebug(true)
		mgo.SetLogger(mgoLogger)
	}
	if mongoSessions == nil {
		var err error
		if server == "" {
			server = "master"
		}
		url := config.GetString("mongodb." + server)
		helper.Log(logrus.InfoLevel, "Dialing Mongo", "app_mongo", url)
		mongoSessions, err = mgo.Dial(url)
		if err != nil {
			helper.Log(logrus.ErrorLevel, err.Error(), "app_mongo", url)
			return nil, err
		}
	}
	return mongoSessions.Clone(), nil
}

func CartsCollection(session *mgo.Session, storeID ...string) *mgo.Collection {

	if len(storeID) > 0 && helper.IsDigitalStore(storeID[0]) {
		return session.DB("").C("hyper_carts_digital")
	}

	return session.DB("").C("hyper_carts")
}

func OrdersCollection(session *mgo.Session) *mgo.Collection {
	return session.DB("").C("hyper_orders")
}

func OvoDetailsCollection(session *mgo.Session) *mgo.Collection {
	return session.DB("").C("hyper_ovo_payment_details")
}

func GetCollection(session *mgo.Session, collection string) *mgo.Collection {
	return session.DB("").C(collection)
}

func CloseMongo() {
	if mongoSessions != nil {
		mongoSessions.Close()
	}
}
