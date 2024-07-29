package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/go-gomail/gomail"
	"crypto/tls"
	config "github.com/spf13/viper"
)

/**
 * SendEmail function to send email without attachment, the simplest way to play with email function
 * @param {string} to               email destination, ex: aziz@mataharimall.com
 * @param {string} subject          email subject, ex: Upload Notification SC
 * @param {string} content          email's body content
 * @param {string} from_address     email's sender address
 * @param {string} from_name        email's sender name
 * @param {string} reply_address    email's reply address
 * @param {string} attachment       attachment type, ex: text/csv
 * @return {err} error message
 */
func SendEmail(provider, to string, cc, bcc []string, subject, content string, from_address, from_name, reply_address string, attachments ...string) (err error) {

	/* FIXME G10 this is the only service we have
	if provider == `` {
		provider = `sendgrid`
	}*/
	provider = `smtp`

	if config.GetString("environment") != "production" {
		subject = "[Sandbox] " + subject
	}

	if from_address == `` {
		from_address = config.GetString("modules." + provider + ".from_address")
		if from_address == `` {
			return errors.New("no 'from' address")
		}
	}

	if from_name == `` {
		from_name = config.GetString("modules." + provider + ".from_name")
	}

	from := from_address
	if from_name != `` {
		from = from_name + " <" + from_address + ">"
	}

	m := gomail.NewMessage()
	m.SetHeader("From", from)
	m.SetHeader("To", to)
	if len(cc) > 0 {
		m.SetHeader("Cc", cc...)
	}
	if len(bcc) > 0 {
		m.SetHeader("Bcc", bcc...)
	}

	if reply_address != "" {
		m.SetHeader("Reply-To", reply_address)
	}

	m.SetHeader("Subject", subject)
	m.SetBody("text/html", content)

	// check attachment then check whether the file exists or not
	if len(attachments) > 0 {
		for _, attachment := range attachments {
			if _, err := os.Stat(attachment); err == nil {
				m.Attach(attachment)
			}
		}
	}
	a := config.GetString("modules." + provider + ".smtp_username")
	fmt.Println("DialAndSend", a)
	d := gomail.NewPlainDialer(config.GetString("modules."+provider+".smtp_host"), config.GetInt("modules."+provider+".smtp_port"), config.GetString("modules."+provider+".smtp_username"), config.GetString("modules."+provider+".smtp_password"))
	if provider == "smtp" {
		d.Auth = nil
		d.TLSConfig = &tls.Config{InsecureSkipVerify: true}
	}
	js, _ := json.Marshal(d)
	fmt.Println("DialAndSend", string(js))
	// Send the email
	if err := d.DialAndSend(m); err != nil {
		fmt.Println("DialAndSend", err.Error())
		log.Println(err)
		// panic(err)
	}
	fmt.Println("DialAndSend", "send it")

	return err
}
