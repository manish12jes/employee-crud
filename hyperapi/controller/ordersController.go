package controller

import (
	"net/http"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/repository"
)

func GetOrdersHistory(c echo.Context) error {
	page := "1"
	per_page := "10"

	if c.QueryParam("page") != "" {
		page = c.QueryParam("page")
	}

	if c.QueryParam("per_page") != "" {
		per_page = c.QueryParam("per_page")
	}

	suid, _ := c.Get("UID").(string)

	params := make(map[string]string)
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params["host"] = c.Request().Host
	params["tls"] = tls

	response, total, err := repository.GetOrderHistory(suid, page, per_page, c.Request().Header.Get("Accept-Language"), params)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	response.Links = helper.GetPaginationLink(c, total)
	c.JSON(http.StatusOK, response)
	return nil
}

func GetOrderDetail(c echo.Context) error {
	so_number := c.Param("so_number")

	suid, _ := c.Get("UID").(string)

	params := make(map[string]string)
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params["host"] = c.Request().Host
	params["tls"] = tls

	response, err := repository.GetDetailOrder(suid, so_number, c.Request().Header.Get("Accept-Language"), params)
	if err != nil {
		component.NewAppError(404, err.Error(), c)
		return nil
	}

	response.Links.Self = c.Request().URL.String()
	c.JSON(http.StatusOK, response)
	return nil
}
