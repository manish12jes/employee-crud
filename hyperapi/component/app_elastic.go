package component

import (
	"context"
	"errors"
	"log"
	"os"

	"github.com/olivere/elastic"
	config "github.com/spf13/viper"
)

func NewElastic(host string) (*elastic.Client, error) {
	var (
		eLogger *log.Logger = nil
		c *elastic.Client
		err error
	)
	isDebug := config.GetBool("debug_elastic")
	if isDebug {
		eLogger = log.New(os.Stderr, "[[ELASTIC]]", 0)
		c, err = elastic.NewSimpleClient(elastic.SetURL(host),
					elastic.SetTraceLog(eLogger), elastic.SetInfoLog(eLogger))
	}else{
		c, err = elastic.NewSimpleClient(elastic.SetURL(host))
	}
	
	if err != nil {
		log.Println(err.Error())
		err = errors.New("Internal Server Error.")
		return nil, err
	}
	bg := context.Background()
	_, code, err := c.Ping(host).Do(bg)
	if err != nil {
		log.Println("elastic Error(", code, "):", err.Error())
		err = errors.New("Internal Server Error.")
		return nil, err
	}
	return c, nil
}
