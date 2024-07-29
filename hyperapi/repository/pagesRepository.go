package repository

import (
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
)


func GetStaticPage(id string) (model.StaticPage, error) {
	return service.NewDBHandler().StaticPage(id)
}