package controller

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/repository"
	config "github.com/spf13/viper"
)

// function for adding new address of any user
func Address(c echo.Context) error {
	var (
		capt string
	)

	params := model.Address{}

	suid, _ := c.Get("UID").(string)
	if suid == "0" {
		failedResponse := "Please Login First"
		helper.Log(helper.InfoLevelLog, failedResponse, "Address", "zero cust_id")
		component.NewAppError(422, failedResponse, c)
		return nil
	}
	// for deleting the address
	if c.Request().Method == "DELETE" {
		capt = "delete"
		if e := repository.DeleteAddress(suid, c.Param("address_id")); e != nil {
			failedResponse := "Failed to delete the address - " + e.Error()
			helper.Log(helper.InfoLevelLog, failedResponse, "Address", params.Data.Attributes.Label)
			component.NewAppError(422, failedResponse, c)
			return nil
		}
		c.JSON(http.StatusOK, component.NewAppSuccess(http.StatusOK, "Succeed to "+capt+" the address."))
	} else {
		var address_id string

		if c.Request().Method == "PUT" {
			address_id = c.Param("address_id")
		}

		if err := c.Bind(&params); err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "ReadJSON", params.Data.Attributes.Label)
			component.NewAppError(422, err.Error(), c)
			return nil
		}

		//set insert or update
		if address_id == "" {
			capt = "insert"
		} else {
			capt = "update"
		}

		if response, e := repository.ProcessAddress(params, suid, address_id); e != nil {
			failedResponse := "Failed to " + capt + " the address - " + e.Error()
			helper.Log(helper.InfoLevelLog, failedResponse, "Address", params.Data.Attributes.Label)
			component.NewAppError(422, failedResponse, c)
		} else {
			response.Links.Self = helper.GetSelfLink(c)
			c.JSON(http.StatusOK, response)
		}
	}
	return nil
}

// function for getting list of address of any user
func GetAllAddresses(c echo.Context) error {
	suid, _ := c.Get("UID").(string)
	page := 1
	perPage := config.GetInt("pagination.default_per_page")

	if c.QueryParam("page") != "" {
		page, _ = strconv.Atoi(c.QueryParam("page"))
	}

	if c.QueryParam("per_page") != "" {
		perPage, _ = strconv.Atoi(c.QueryParam("per_page"))
	}
	storeID := ""
	if c.QueryParam("store_id") != "" {
		storeID = c.QueryParam("store_id")
	}
	response, total, err := repository.GetAllAddresses(suid, page, perPage, storeID)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	// response.Links.Self = helper.GetSelfLink(c)
	response.Links = helper.GetPaginationLink(c, total)
	c.JSON(http.StatusOK, response)
	return nil
}

func DeleteCard(c echo.Context) error {
	cardId := c.Param(`card_id`)
	if cardId == `` {
		failedResponse := "Please Login First"
		helper.Log(helper.InfoLevelLog, failedResponse, "cards", "zero cardId")
		component.NewAppError(422, failedResponse, c)
		return nil
	}

	uid, _ := c.Get("UID").(string)
	if uid == "0" {
		failedResponse := "Please Login First"
		helper.Log(helper.InfoLevelLog, failedResponse, "cards", "zero cust_id")
		component.NewAppError(422, failedResponse, c)
		return nil
	}
	err := repository.DeleteCard(uid, cardId)
	if err != nil {
		component.NewAppError(422, `Error while deleting card`, c)
	}
	response := component.NewAppSuccess(http.StatusOK, `Card deleted successfully`)
	c.JSON(http.StatusOK, response)
	return nil
}