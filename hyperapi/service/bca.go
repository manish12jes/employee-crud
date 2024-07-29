package service

import (
	"github.com/mataharimall/hyperapi/component/bca"
)

func GetBCAClient() *bca.Client {
	return bca.NewClient()
}