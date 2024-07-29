package action

import (
	"encoding/json"
	"io/ioutil"
	"strings"

	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/service"
	log "github.com/sirupsen/logrus"
	config "github.com/spf13/viper"
)

func (payload *Payload) sendEmailFromTemplate() {

	// if payload.Data[`provider`] == `amazon` {
	err := sendEmailGeneric(payload)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "sendEmailFromTemplate", "sendEmailGeneric err")
	}
	// }

}

func sendEmailGeneric(payload *Payload) error {
	templateDirectory := config.GetString(`directory.email_notification_templates`)

	contentByte, err := ioutil.ReadFile(templateDirectory + payload.Template + `.html`)
	if err != nil {
		log.Println("sendEmailGeneric file err: " + err.Error())
		return err // Early exit
	}
	content := string(contentByte)

	header, found := payload.Data[`header`]
	if !found {
		if temp, err := ioutil.ReadFile(templateDirectory + `hyper_header.html`); err == nil {
			header = string(temp)
		}
	}

	footer, found := payload.Data[`footer`]
	if !found {
		if payload.Template[0:3] == `sc_` {
			if temp, err := ioutil.ReadFile(templateDirectory + `hyper_sc_footer.html`); err == nil {
				footer = string(temp)
			}
		} else {
			if temp, err := ioutil.ReadFile(templateDirectory + `hyper_footer.html`); err == nil {
				footer = string(temp)
			}
		}
	}

	to := payload.Data[`to`]
	subject := payload.Data[`subject`]
	reply_address := payload.Data[`reply-to`]

	subjectFileContent, err := ioutil.ReadFile(config.GetString(`directory.notification_email_subject_file`))
	if err == nil {
		type subjectsStruct struct {
			Subject map[string]string `json:"subject"`
		}
		var subjects subjectsStruct
		err := json.Unmarshal(subjectFileContent, &subjects)
		if err == nil {
			if val, ok := subjects.Subject[payload.Template]; ok {
				subject = val
			}
		}
	}

	// FIXME G10 only one provider availabler a.t.m.
	/*provider := payload.Data[`provider`]
	if provider == `` {
		provider = `sendgrid`
	}*/
	provider := `smtp`
	for _, v := range []string{`header`, `footer`, `template`, `to`, `subject`, `reply-to`, `provider`} {
		delete(payload.Data, v)
	}

	replacements := []string{}
	for k, v := range payload.Data {
		if k[0:1] == `[` && k[len(k)-1:] == `]` {
			if k == `[order_created]` {
				r := strings.NewReplacer(
					`Saturday`, `Sabtu`,
					`Sunday`, `Minggu`,
					`Monday`, `Senin`,
					`Tuesday`, `Selasa`,
					`Wednesday`, `Rabu`,
					`Thursday`, `Kamis`,
					`Friday`, `Jumat`,
				)
				v = r.Replace(v)
			}

			replacements = append(replacements, k)
			replacements = append(replacements, v)
		}
	}

	if len(replacements) > 0 {
		r := strings.NewReplacer(replacements...)
		content = r.Replace(content)
		subject = r.Replace(subject)
	}

	from_address := config.GetString(`modules.` + provider + `.from_address`)
	from_name := config.GetString(`modules.` + provider + `.from_name`)
	if strings.Contains(payload.Template, `order`) {
		from_address = config.GetString(`modules.` + provider + `.order_from_address`)
		from_name = config.GetString(`modules.` + provider + `.order_from_name`)
		if payload.Template == `commerce_order_order_cancelled2_customer` || payload.Template == `commerce_order_order_cancelled2_seller` || payload.Template == `commerce_order_order_refund_internal_pulsa` {
			reply_address = config.GetString(`modules.` + provider + `.order_reply_address`)
		}
	}

	content = header + content + footer
	var cc, bcc []string
	if emailcsv,ok := payload.Data[`cc`]; ok && emailcsv != ``{
		cc = strings.Split(emailcsv,`,`)
	}

	if payload.Template == `hyper_sc_commerce_order_order_pending_shipment` { 
			if cc == nil{
				cc = make([]string, 0, 2)
			}
			cc = append(cc, `cs@hypermart.co.id`)
	}
	if payload.Template == `hyper_commerce_order_payment_challenge_vt` {
		bcc = []string{
			`juni.ramadhiani+hypermart@mataharimall.com`,
			`parmi+hypermart@mataharimall.com`,
			`elica.nurdini+hypermart@mataharimall.com`,
			`bobi.hartanto+hypermart@mataharimall.com`,
		}
	}

	err = service.SendEmail(``, to, cc, bcc, subject, content, from_address, from_name, reply_address) // First parameter empty string to use default sender
	if err != nil {
		return err
	}

	return nil
}
