package controller

import (
	"net/http"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/repository"
)

// function for displaying needed data on initialization app
// it will display so many data
func AppInit(c echo.Context) error {
	opt := &repository.AppInitParams{
		Platform:        c.QueryParam("platform"),
		ClientVersion:   c.QueryParam("client_version"),
		GlossaryVersion: c.QueryParam("glossary_version"),
		Lang:            c.Request().Header.Get("Accept-Language"),
	}
	host := c.Request().Host
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	response, err := opt.AppInit(host, tls)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "AppInit", c.QueryParam("client_version"))
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	response.Links.Self = helper.GetSelfLink(c)
	c.JSON(http.StatusOK, response)
	return nil
}

// function for displaying glossary
// based on localization_id
func AppGlossary(c echo.Context) error {
	opt := &repository.AppGlossaryParams{
		GlossaryVersion: c.QueryParam("glossary_version"),
		LocalizationId:  c.QueryParam("localization_id"),
	}

	response, err := opt.AppGlossary()
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "AppGlossary", c.QueryParam("localization_id"))
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	response.Links.Self = helper.GetSelfLink(c)
	c.JSON(http.StatusOK, response)
	return nil
}

func GetDeepLink(c echo.Context) error {
	link := c.Param("link_type")
	redirectParams := c.QueryParam(`response`)
	return c.HTML(http.StatusOK, helper.GenerateDeepLink("hyper://"+link+"?params="+redirectParams))
}