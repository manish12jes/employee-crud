package action

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/nsqio/go-nsq"
	"github.com/spf13/viper"
)

var start = time.Now()
var ops uint64 = 0
var numbPtr = flag.Int("msg", 10000, "number of messages (default: 10000)")

func NSQListen() {
	done := make(chan bool)
	go forever()
	<-done // Block forever
}

func logging() {
	f, err := os.OpenFile(viper.GetString("save_path") + "/nsqlistener-hyper.log", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0666)
	if err != nil {
		log.Panicf("error opening file: %v", err)
	}
	// defer f.Close()
	log.SetOutput(f)
	log.Println("wohoo, seems everything is ok.. listener started and ready to serve.")
}

type Payload struct {
	UniqueId       string
	Type           string
	Path           string
	StoreUserToken string            `json:"previous_token"`
	Data           map[string]string `json:"data"`
	Template       string            `json:"template"`
}

func forever() {

	logging()
	flag.Parse()

	wg := &sync.WaitGroup{}

	config := nsq.NewConfig()
	q, errr := nsq.NewConsumer("hyper", "hyper", config)
	if errr != nil {
		fmt.Println(errr.Error())
	}

	q.AddHandler(nsq.HandlerFunc(func(msg *nsq.Message) error {
		wg.Add(1)

		atomic.AddUint64(&ops, 1)
		if ops == uint64(*numbPtr) {
			elapsed := time.Since(start)
			log.Printf("Time took %s", elapsed)
		}
		fmt.Println("received payload: " + string(msg.Body))

		var payload Payload
		err := json.Unmarshal(msg.Body, &payload)
		if err != nil {
			log.Println(err.Error())
		} else {

			switch payload.Type {
			case "sendEmailOrderCreated":
				//SendEmail(payaload)
				break
			case "sendEmailFromTemplate":
				payload.sendEmailFromTemplate()
			case "sendSmsFromTemplate":
				payload.sendSmsFromTemplate()
			case "updateShippingStatus":
				payload.updateShippingStatus()
			//case "calculateHyperOvoPoint":
				//payload.CalculateOvoPoint()
			case "sendWhatsAppMsgFromTemplate":
				payload.sendWhatsAppMsgFromTemplate()
			}
		}

		wg.Done()
		return nil
	}))

	err := q.ConnectToNSQLookupds(viper.GetStringSlice("nsq.lookups"))
	if err != nil {
		log.Panic("Could not connect")
	}
	wg.Wait()
}
