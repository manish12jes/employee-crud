package controller

import (
	"net/http"
	"regexp"
	"strconv"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	repo "github.com/mataharimall/hyperapi/repository"
)

func GetCategoryByStoreID(c echo.Context) error {
	match, _ := regexp.MatchString("^[0-9]+", c.Param("store_id"))
	store_id, err := strconv.Atoi(c.Param("store_id"))
	clientVersion, _ := c.Get("ClientVersion").(string)
	if err != nil || !match || store_id < 1 {
		component.NewAppError(http.StatusBadRequest, "invalid parameter Store ID", c)
		return nil
	}

	r, err := repo.GetCategory(component.RedisClient("master"), store_id, c.Request().Host, clientVersion, c.IsTLS())
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	r.Links.Self = helper.GetSelfLink(c)

	c.JSON(http.StatusOK, r)
	return nil
}
