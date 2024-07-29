package controller

import (
	"net/http"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/repository"
)

func ProfileMe(c echo.Context) error {
	suid, _ := c.Get("UID").(string)
	response, err := repository.ProfileMe(suid)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	response.Links.Self = c.Request().URL.String()
	c.JSON(http.StatusOK, response)
	return nil
}

func ProfileUpdate(c echo.Context) error {
	opt := repository.Profile{}
	if err := c.Bind(&opt); err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	suid, _ := c.Get("UID").(string)
	response, err := opt.ProfileUpdate(suid)

	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	c.JSON(http.StatusOK, response)
	return nil
}

func UserNotifications(c echo.Context) error {
	uid, _ := c.Get("UID").(string)
	page := "1"
	if c.QueryParam("page") != "" {
		page = c.QueryParam("page")
	}
	response, total, err := repository.UserNotifications(uid, page)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	response.Links = helper.GetPaginationLink(c, total)
	c.JSON(http.StatusOK, response)
	return nil
}
