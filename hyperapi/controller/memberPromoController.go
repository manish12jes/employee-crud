package controller

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	repo "github.com/mataharimall/hyperapi/repository"
	"github.com/spf13/viper"
)

func GetMemberPromoPage(c echo.Context) error {
	memberLocationId := c.Param("membership_location_id")
	if memberLocationId == `0` {
		component.NewAppError(http.StatusBadRequest, "membership_location_id parameter is invalid or not provided.", c)
        return nil
	}
	params := make(map[string]string)
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params["host"] = c.Request().Host
	params["tls"] = tls
	params["userId "] = c.Get("UID").(string)
	params["deviceId"] = c.Get("DeviceID").(string)
	params["deliveryMode"] = c.Get("DeliveryMode").(string)
	memberLocationIdInt, _ := strconv.Atoi(memberLocationId)
	fetcher, err := getProdAttrFetcher()
	if err != nil {
		fetcher = nil
	}
	esServer, _ := component.NewElastic(viper.GetString("elasticserver.server"))
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	response, err := repo.GetMemberPromoPage(memberLocationIdInt, params, esServer, fetcher)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "GetMemberPromoPage", memberLocationId)
		return nil
	}
	response.Links.Self = c.Request().URL.String()
	c.JSON(http.StatusOK, response)
	return nil
}

func GetMemberPromoFindUsPage(c echo.Context) error {
	params := make(map[string]string)
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params["host"] = c.Request().Host
	params["tls"] = tls
	params["userId "] = c.Get("UID").(string)
	params["deviceId"] = c.Get("DeviceID").(string)
	params["deliveryMode"] = c.Get("DeliveryMode").(string)

	response, err := repo.GetMemberPromoFindUsPage(params)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "GetMemberPromoFindUsPage", "")
		return nil
	}
	response.Links.Self = c.Request().URL.String()
	c.JSON(http.StatusOK, response)
	return nil
}

func GetNewMemberOfferPage(c echo.Context) error {
	params := make(map[string]string)
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params["host"] = c.Request().Host
	params["tls"] = tls
	params["userId "] = c.Get("UID").(string)
	params["deviceId"] = c.Get("DeviceID").(string)
	params["deliveryMode"] = c.Get("DeliveryMode").(string)

	response, err := repo.GetNewMemberOfferPage(params, c.IsTLS())
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "GetNewMemberOfferPage", "")
		return nil
	}
	response.Links.Self = c.Request().URL.String()
	c.JSON(http.StatusOK, response)
	return nil
}

func GetMembershipLocations(c echo.Context) error {
	response, err := repo.GetMembershipLocations()
	if err != nil {
		component.NewAppError(422, "Locations not found.", c)
		return nil
	}
	response.Links.Self = c.Request().URL.String()
	c.JSON(http.StatusOK, response)
	return nil
}

