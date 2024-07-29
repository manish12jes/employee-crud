package main

import (
	"net/http"
	"crypto/tls"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/route"
)

func main() {
	if err := component.InitConfig(); err != nil {
		panic(err)
	}
	defer component.CloseResources()

	// Disable HTTP/2 support- see the package overview in net/http docs
	tr, _ := http.DefaultTransport.(*http.Transport)
	tr.TLSNextProto = make(map[string]func(authority string, c *tls.Conn) http.RoundTripper)

	route.Init()
}
