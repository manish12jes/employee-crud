package controller

import (
	"time"

	gocron "github.com/go-co-op/gocron"
	repo "github.com/mataharimall/hyperapi/repository"
	config "github.com/spf13/viper"
)

func InitializeCron() error {
	if !config.GetBool(`scheduler.enable_payment_refund_cron`) {
		return nil
	}
	frequency := config.GetInt(`scheduler.payment_refund_cron_frequency`)
	s := gocron.NewScheduler(time.UTC)
	s.Every(frequency).Minute().Tag(`payment_refund`).
		SingletonMode().
		Do(repo.RefundPayments)
	s.StartAsync()
	return nil
}