package service

import (
	ovo "github.com/mataharimall/hyperapi/component/ovopos"

    "time"
	config "github.com/spf13/viper"
)

var (
	//OvoLocaleID :  Set from controller
	OvoLocaleID string
)

//GetOvoTxnID : returns the txn id in the format expected from OVO
func GetOvoTxnID(soNumber string) string {
	return config.GetString("ovopos.mid") + soNumber
}

func getOvoSDK() *ovo.Client {
	return ovo.New(config.GetString("ovopos.base_url"),
			config.GetString("ovopos.api_key"),
			config.GetString("ovopos.app_id"),
			config.GetString("ovopos.mid"),
			config.GetString("ovopos.tid"),
			config.GetString("ovopos.merc_id"),
			config.GetString("ovopos.store_code"))
}

func autoReversal(ovoID, soNumber string, attempt int) {
	if attempt > 3 {
		return
	}

	if !config.GetBool("ovopos.enabled") {
		return
	}
	sdk := getOvoSDK()
	_, err := sdk.ReverseTransaction(ovoID, soNumber, config.GetInt("ovopos.reverse_timeout"))

	if err == nil {
		return
	}

	autoReversal(ovoID, soNumber, attempt + 1)
}

//OvoPayCharge : Trigger ovo payment
func OvoPayCharge(ovoID, soNumber string, amount int64) (*ovo.Response, error) {
	if !config.GetBool("ovopos.enabled") {
		return nil, ovo.TErr("unavailable_service", "en")
	}
	sdk := getOvoSDK()
	res, err := sdk.CreateTransaction(ovoID, soNumber, amount)
	if res == nil || res.Type != "0210" || res.ProcessingCode != "040000" {
		// trigger reversal
		delay := config.GetInt("ovopos.reverse_delay")
		if delay <= 0 {
			go func() { autoReversal(ovoID, soNumber, 1) }()
		} else {
			time.AfterFunc(time.Duration(delay) * time.Second, func() { autoReversal(ovoID, soNumber, 1) })
		}
	}

	return res, err
}

//UpdateOvoPoints : Call loyalty-back's point calculation API (aka api#2)
func UpdateOvoPoints(p2pResponse *ovo.Response) (error) {
	if !config.GetBool("ovopos.enabled") {
		return ovo.TErr("unavailable_service", "en")
	}
	sdk := getOvoSDK()
    return sdk.CalculatePoints(p2pResponse)
}
