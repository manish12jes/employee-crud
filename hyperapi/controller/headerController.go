package controller

import (
	"net/http"

	"github.com/labstack/echo"
)

type SeeThis struct {
	Scheme string `json:"scheme"`
	TLS    bool   `json:"tls"`
}

// function for see Headers
func SeeHeaders(c echo.Context) error {

	res := SeeThis{
		Scheme: c.Scheme(),
		TLS:    c.IsTLS(),
	}
	c.JSON(http.StatusOK, res)
	return nil
}
