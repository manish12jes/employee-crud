package action

import (
	"crypto/tls"
	"errors"
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/mataharimall/hyperapi/helper"
	config "github.com/spf13/viper"
)

func (payload *Payload) sendSmsFromTemplate() {
	log.Printf("\nsendSmsFromTemplate\n")
	log.Printf("data: %#v\n\n", payload)

	messageByte, err := ioutil.ReadFile(config.GetString(`directory.sms_notification_templates`) + payload.Template + `.txt`)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, `payload : `+fmt.Sprint(payload), "sendSmsFromTemplate", err.Error())
		log.Println("sendSmsByJatis file err: " + err.Error())
		return // Early exit
	}
	message := string(messageByte)

	replacements := []string{}
	for k, v := range payload.Data {
		if k[0:1] == `[` && k[len(k)-1:] == `]` {
			replacements = append(replacements, k)
			replacements = append(replacements, v)
		}
	}

	if len(replacements) > 0 {
		r := strings.NewReplacer(replacements...)
		message = r.Replace(message)
	}

	// if payload.Data[`provider`] == `jatis` {
	resposne, err := sendSmsByJatis(payload.Data[`to`], message, payload.Template)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, `payload : `+fmt.Sprint(payload)+` response: `+fmt.Sprint(resposne), "sendSmsFromTemplate:sendSmsByJatis", err.Error())
		fmt.Println("sendSmsByJatis err: " + err.Error())
	} else {
		fmt.Println("sendSmsByJatis res: " + resposne)
	}
	// }

}

func sendSmsByJatis(to, message, template string) (string, error) {
	response := ``
	if len(message) == 0 {
		return response, errors.New(`message parameter should not be empty.`)
	}

	to = strings.TrimSpace(to)
	if len(to) == 0 {
		return response, errors.New(`recipient parameter should no be empty.`)
	} else if len(to) < 10 {
		return response, errors.New(`initial number check: recipient length is less than 10 digits.`)
	} else if _, err := strconv.ParseInt(to, 10, 64); err != nil {
		return response, errors.New(`recipient parameter is not numeric.`)
	}

	for to[0:1] == `0` && len(to) > 1 {
		to = to[1:]
	}
	if len(to) < 9 {
		return response, errors.New(`secondary number check: recipient length is less than 9 digits.`)
	}

	if to[0:2] != `62` {
		to = `62` + to
	}

	queryParameters := url.Values{}
	queryParameters.Set(`sender`, config.GetString(`modules.jatis.gateway_from`))
	queryParameters.Set(`Batchname`, config.GetString(`modules.jatis.batchname`))
	queryParameters.Set(`Uploadby`, config.GetString(`modules.jatis.uploaded_by`))
	queryParameters.Set(`msisdn`, to)
	queryParameters.Set(`message`, message)
	if template == `commerce_customer_otp` {
		queryParameters.Set(`userid`, config.GetString(`modules.jatis.otp.gateway_username`))
		queryParameters.Set(`password`, config.GetString(`modules.jatis.otp.gateway_password`))
		queryParameters.Set(`division`, config.GetString(`modules.jatis.otp.division_of`))
		queryParameters.Set(`Channel`, config.GetString(`modules.jatis.otp.channel`))
	} else {
		queryParameters.Set(`userid`, config.GetString(`modules.jatis.gateway_username`))
		queryParameters.Set(`password`, config.GetString(`modules.jatis.gateway_password`))
		queryParameters.Set(`division`, config.GetString(`modules.jatis.division_of`))
		queryParameters.Set(`Channel`, config.GetString(`modules.jatis.channel`))
	}

	tr := &http.Transport{
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
	}
	client := &http.Client{Transport: tr}

	gatewayURL := config.GetString(`modules.jatis.gateway_url`) + queryParameters.Encode()
	resp, err := client.Get(gatewayURL)

	// fmt.Printf("\nsendSmsByJatis\n")
	// log.Printf("gatewayUrl: %s\n", gatewayURL)

	if err != nil {
		return response, err
	}
	defer resp.Body.Close()
	body, err := ioutil.ReadAll(resp.Body)

	fmt.Printf("sendSmsByJatis res body: %#v\n\n", string(body))

	if err != nil {
		return response, err
	}

	values, err := url.ParseQuery(string(body))
	if err != nil {
		return response, err
	}

	responseCode := map[string]string{
		`2`:  `Missing Parameter`,
		`3`:  `Invalid User Id or Password`,
		`4`:  `Invalid Message`,
		`5`:  `Invalid MSISDN`,
		`6`:  `Invalid Sender`,
		`7`:  `Client’s IP Address is not allowed`,
		`8`:  `Internal Server Error`,
		`20`: `Invalid Channel`,
		`21`: `Token Not Enough`,
		`22`: `Token Not Available`,
	}

	status := values.Get(`Status`)
	if status == `1` {
		return values.Get(`MessageId`), nil
	} else {
		val, found := responseCode[status]
		if !found {
			val = status
		}
		
		// if status != `5` {
		// 	lastTimeStr := service.NewRedisHandler(component.RedisClient("master")).GetSmsErrorEmailTime()
		// 	if lastTimeStr == "" {
		// 		to := `alfian.goemulya@hypermart.co.id`
		// 		subject := `SMS service throwing error`
		// 		content := "Hi\n SMS are not delivering. Error thrown is :  " + val
		// 		service.SendEmail(``, to, []string{}, []string{}, subject, content, "", "", "") // First parameter empty string to use default sender
		// 		service.NewRedisHandler(component.RedisClient("master")).SetSmsErrorEmailTime()
		// 	}
		// }
		// // Add failed sms to DB
		// sql := `INSERT into sms_errors (status_code, error, receiver, created_time) VALUES (?,?,?,?) `
		// service.NewDBHandler().DB(true).Exec(sql, status, val, to, time.Now().Format("2006-01-02 15:04:05"))
		return response, errors.New(val)
	}
}

