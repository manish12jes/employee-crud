package component

import (
	"fmt"
	"os"
	"time"

	"github.com/evalphobia/logrus_sentry"
	"github.com/getsentry/raven-go"
	"github.com/labstack/gommon/color"
	log "github.com/sirupsen/logrus"
	config "github.com/spf13/viper"
)

const (
	DefaultConfigFilename = "config.yaml"
)

func InitConfig() error {
	config.SetConfigFile(DefaultConfigFilename)
	err := config.ReadInConfig()
	if err != nil {
		return fmt.Errorf("%s: %s", color.Red("ERROR"), color.Yellow(err.Error()))
	}

	// init DB
	InitDB()
	NsqConnect()
	return nil
}

func InitLogger() error {
	// storage for anything needed in one place
	storage_dir := config.GetString("save_path")

	fmode := os.FileMode(0775)

	// configure logs file
	log_dir := fmt.Sprintf("%s", storage_dir)
	if _, err := os.Stat(log_dir); os.IsNotExist(err) {
		if err := os.Mkdir(log_dir, fmode); err != nil {
			return err
		}
	}
	lf := fmt.Sprintf("%s/%s.log", log_dir, time.Now().Format("20060102"))
	f, err := os.OpenFile(lf, os.O_WRONLY|os.O_CREATE|os.O_APPEND, fmode)
	if err != nil {
		return fmt.Errorf("%s: %s", color.Red("ERROR"), color.Yellow(err.Error()))
	}
	log.SetOutput(f)

	// generic log configuration
	log.SetFormatter(&log.JSONFormatter{})
	logLevel := log.WarnLevel
	if config.GetBool("debug") {
		logLevel = log.DebugLevel
	}
	log.SetLevel(logLevel)

	if config.GetBool("sentry.enabled") {
		dsn := config.GetString("sentry.dsn")
		if len(dsn) == 0 {
			fmt.Println("missing sentry dsn config")
			os.Exit(1)
		}
		raven.SetDSN(dsn)
		hook, err := logrus_sentry.NewSentryHook(dsn, []log.Level{
			log.PanicLevel,
			log.FatalLevel,
			log.ErrorLevel,
		})
		if err == nil {
			log.AddHook(hook)
		}
	}

	return nil
}
