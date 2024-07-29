package service

import (
	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/coreapi"
	"github.com/midtrans/midtrans-go/snap"
	config "github.com/spf13/viper"
)

func InitSnap() (snap.Client){
	s := snap.Client{}
	serverKey := config.GetString("payment.midtrans.server_id")
	if config.GetString("payment.midtrans.mode") == `production`{
		s.New(serverKey, midtrans.Production)
	}else{
		s.New(serverKey, midtrans.Sandbox)
	}
	initMidtransLog()
	return s
}

func InitMidtransCore() (coreapi.Client){
	c := coreapi.Client{}
	serverKey := config.GetString("payment.midtrans.server_id")
	if config.GetString("payment.midtrans.mode") == `production`{
		c.New(serverKey, midtrans.Production)
	}else{
		c.New(serverKey, midtrans.Sandbox)
	}
	initMidtransLog()
	return c
}

// Enable or disable midtrans logs
func initMidtransLog(){
	if config.GetInt(`payment.midtrans.enable_debug_logs`) == 1 {
		midtrans.DefaultLoggerLevel = &midtrans.LoggerImplementation{LogLevel: midtrans.LogDebug}
	}
}