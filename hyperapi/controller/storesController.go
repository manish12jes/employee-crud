package controller

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	repo "github.com/mataharimall/hyperapi/repository"
)

// function for displaying homepage of any store
func GetStoreHomePage(c echo.Context) error {
	store_id := c.QueryParam("store_id")
	userId := c.Get("UID").(string)
	deviceId := c.Get("DeviceID").(string)
	int_store_id, _ := strconv.Atoi(store_id)
	clientVersion, _ := c.Get("ClientVersion").(string)
	glossaryId := c.Request().Header.Get("Accept-Language")
	params := make(map[string]string)
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params["host"] = c.Request().Host
	params["tls"] = tls
	params["userId "] = userId
	params["deviceId"] = deviceId
	params["clientVersion"] = clientVersion
	params["lat"] = c.QueryParam("lat")
	params["long"] = c.QueryParam("long")
	params["lang"] = glossaryId
	params["skip_coordinates"] = c.QueryParam("skip_coordinates")
	params["clientId"] = c.Get("ClientID").(string)
	limit := 6 // set the limit data per category of store
	res, err := repo.GetStoreHomepage(int_store_id, limit, params)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "GetStoreHomePage", store_id)
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	res.Links.Self = c.Request().URL.String()

	c.JSON(http.StatusOK, res)
	return nil
}

func GetAddressLocation(c echo.Context) error {
	opt := &repo.LocationAddressParams{
		Terms: c.QueryParam("terms"),
	}

	response, err := opt.GetAddressLocation()
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "GetAddressLocation", c.QueryParam("terms"))
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	response.Links.Self = c.Request().URL.String()
	c.JSON(http.StatusOK, response)
	return nil
}

func GetAllStores(c echo.Context) error {
	opt := &repo.SearchNearByStoresParams{
		Latitude:  c.QueryParam("latitude"),
		Longitude: c.QueryParam("longitude"),
	}
	clientVersion, _ := c.Get("ClientVersion").(string)
	memberLocationId := c.QueryParam("membership_location_id")
	if memberLocationId != `` {
		opt.MemberLocationId = memberLocationId
		response, err := opt.GetAllMemberStores(clientVersion)
		if err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "GetAllMemberStores", c.QueryParam("membership_location_id"))
			component.NewAppError(422, err.Error(), c)
			return nil
		}
		response.Links.Self = c.Request().URL.String()
		c.JSON(http.StatusOK, response)
		return nil
	}else{
		response, err := opt.GetAllStores(clientVersion)
		if err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "GetAllOnlineStores", c.QueryParam("latitude")+", "+c.QueryParam("longitude"))
			component.NewAppError(422, `Something went wrong`, c)
			return nil
		}
		response.Links.Self = c.Request().URL.String()
		c.JSON(http.StatusOK, response)
		return nil
	}
}

func GetServiceAreas(c echo.Context) error {

	clientVersion, _ := c.Get("ClientVersion").(string)
	deliveryType := c.Param("delivery_type")
        if deliveryType != `shipping` && deliveryType != `pickup` {
                component.NewAppError(http.StatusBadRequest, "delivery type parameter is invalid or not provided.", c)
                return nil
        }

	opt := &repo.ServiceAreaParams{
		DeliveryType:  deliveryType,
	}

	response, err := opt.GetServiceAreas(clientVersion)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "GetSearchNearByStores", c.QueryParam("latitude")+", "+c.QueryParam("longitude"))
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	response.Links.Self = c.Request().URL.String()
	c.JSON(http.StatusOK, response)
	return nil
}

//GetListStores get all store list from solr
func GetListStores(c echo.Context) error {
	opt := &repo.GetListStoresParams{
		Hash: c.QueryParam("hash"),
	}
	response, err := opt.GetListStores()
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "GetListStores", c.QueryParam("hash"))
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	response.Links.Self = c.Request().URL.String()
	c.JSON(http.StatusOK, response)
	return nil
}
