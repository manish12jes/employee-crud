package main

import (
	"log"
	"os"

	"github.com/codegangsta/cli"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/service/console/action"
	config "github.com/spf13/viper"
)

func main() {
	if err := component.InitConfig(); err != nil {
		log.Println(err.Error())
		os.Exit(1)
	}
	defer component.CloseResources()

	app := cli.NewApp()
	app.Name = "HYPER CONSOLE"
	app.Usage = "Hyper Jobs Handlers."
	app.Commands = commands()
	app.Run(os.Args)
}

/**
 * available commands:
 * 	hyper-cli nsq  : for running nsq listener
 * 	hyper-cli -t order_expiration : to expire order with payment method virtual accounts
 */
func commands() []cli.Command {
	return []cli.Command{
		{
			Name:  "nsq",
			Usage: "Start NSQ listener",
			Action: func(c *cli.Context) {
				action.NSQListen()
			},
		},
		{
			Name:  "scheduler",
			Usage: "running scheduler process",
			Flags: []cli.Flag{
				cli.StringFlag{
					Name:  "type, t",
					Usage: "Selected function",
				}, cli.StringFlag{
					Name:  "min",
					Usage: "minimum minutes after the order is created to send the notification",
				}, cli.StringFlag{
					Name:  "max",
					Usage: "maximum minutes after the order is created to send the notification",
				},
				cli.StringFlag{
					Name:  "notification_type",
					Usage: "Can be `sms` or `email`",
				},
			},
			Action: func(c *cli.Context) {
				if len(c.String("type")) < 1 {
					log.Fatal("type is required. option:\n - order_expiration: for order expiration \n - payment_reminder: for sending payment reminder \n.")
					return
				}
				switch c.String("type") {
				case "order_expiration":
					action.OrderExpiration(config.GetString("scheduler.hour_order_expired"))
				case "payment_reminder":
					action.PaymentReminder(c.String("min"), c.String("max"), c.String("notification_type"))
				}
			},
		},
		{
			Name:  "ovopoint",
			Usage: "Start calculate point",
			Flags: []cli.Flag{
				cli.StringFlag{
					Name:  "oid",
					Usage: "Order ID",
				},
				cli.StringFlag{
					Name:  "cid",
					Usage: "Customer ID",
				},
				cli.StringFlag{
					Name:  "type",
					Usage: "Type calc|recalc",
				},
			},
		},
	}
}
