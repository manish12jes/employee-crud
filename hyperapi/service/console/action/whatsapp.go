package action

import (
	"bytes"
	"encoding/json"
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

func (payload *Payload) sendWhatsAppMsgFromTemplate() {
	template, err := ioutil.ReadFile(config.GetString(`directory.whatsapp_notification_templates`) + payload.Template + `.txt`)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, `payload :` + fmt.Sprint(payload), `sendWhatsAppMsgFromTemplate`, err.Error())
		log.Println("sendWhatsAppMsgFromTemplate file err: " + err.Error())
		return
	}

	message := string(template)
	replacement := []string{}
	for k, v := range payload.Data {
		if k[0:1] == `[` && k[len(k) -1:] == `]` {
			replacement = append(replacement, k)
			replacement = append(replacement, v)
		}
	}

	if len(replacement) > 0 {
		rep := strings.NewReplacer(replacement...)
		message = rep.Replace(message)
	}

	resposne, err := sendWhatsappMessage(payload.Data[`to`], message)
	if err != nil {
		fmt.Println("WhatsApp error response for " + payload.Data[`to`], err.Error())
		helper.Log(helper.ErrorLevelLog, `payload : `+fmt.Sprint(payload)+` response: `+fmt.Sprint(resposne), "sendWhatsAppMsgFromTemplate", err.Error())
	}else{
		fmt.Println("WhatsApp message sent id for " + payload.Data[`to`] , resposne)
	}
}

func sendWhatsappMessage(to, message string) (string, error){
	if len(message) == 0 {
		return "", errors.New(`message parameter should not be empty`)
	}

	to = strings.TrimSpace(to)
	if len(to) == 0 {
		return "", errors.New("recipient parameter should no be empty")
	}else if len(to) < 10 {
		return "", errors.New(`initial number check: recipient length is less than 10 digits.`)
	}else if _, err := strconv.ParseInt(to, 10, 64); err != nil {
		return "", errors.New(`recipient parameter is not numeric.`)
	}

	if to[0:1] == `0` && len(to) > 1 {
		to = to[1:]
	}
	if len(to) < 9 {
		return "", errors.New(`secondary number check: recipient length is less than 9 digits.`)
	}

	countryCode := config.GetString(`modules.whatsapp.country_code`)

	if to[0:2] != countryCode {
		to = countryCode + to
	}

	requestBody := map[string]string {
		"chatId": "",
		"phone" : to,
		"body"	: message,
	}

	jsonRequest, err := json.Marshal(&requestBody)
	if err != nil {
		return "", err
	}

	whatsappURL, err  := url.Parse(config.GetString(`modules.whatsapp.url`))
	if err != nil {
		return "", err
	}

	queryParameters := url.Values{}
	queryParameters.Add(`token`, config.GetString(`modules.whatsapp.token`))
	
	whatsappURL.RawQuery = queryParameters.Encode() 

	response, err := http.Post(whatsappURL.String(), "application/json", bytes.NewBuffer(jsonRequest))
	if err != nil {
		return "", err
	}

	defer response.Body.Close()

	if response.StatusCode != 200 {
		r, _ := ioutil.ReadAll(response.Body)
		return "", errors.New(string(r))
	}else{
		var result map[string]interface{}
		json.NewDecoder(response.Body).Decode(&result)
		fmt.Println("WhatsApp suceess response : ", result)
		return result[`id`].(string), nil
	}
}
