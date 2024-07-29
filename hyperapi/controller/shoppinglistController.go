package controller

import (
	"net/http"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/repository"
)

func ShoppinglistCreate(c echo.Context) error {
	opt := repository.ShoppinglistParams{}

	if err := c.Bind(&opt); err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	suid, _ := c.Get("UID").(string)
	hosturl := helper.GetHostUrl(c)
	response, err := opt.ShoppinglistCreate(hosturl, suid)

	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	response.Links.Self = c.Request().URL.String()
	c.JSON(http.StatusOK, response)
	return nil
}

func ShoppinglistDelete(c echo.Context) error {
	shoppinglist_id := c.Param("shoppinglist_id")
	suid, _ := c.Get("UID").(string)
	response, err := repository.ShoppinglistDelete(suid, shoppinglist_id)

	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	c.JSON(http.StatusOK, response)
	return nil
}

func ShoppinglistUpdate(c echo.Context) error {
	opt := repository.ShoppinglistParams{}
	if err := c.Bind(&opt); err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	shoppinglist_id := c.Param("shoppinglist_id")
	suid, _ := c.Get("UID").(string)
	response, err := opt.ShoppinglistUpdate(suid, shoppinglist_id)

	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	c.JSON(http.StatusOK, response)
	return nil
}

func ShoppinglistGet(c echo.Context) error {
	storeID := c.Param("store_id")
	suid, _ := c.Get("UID").(string)
	hosturl := helper.GetHostUrl(c)
	response, err := repository.ShoppinglistGet(hosturl, suid, storeID)

	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	response.Links.Self = c.Request().URL.String()
	c.JSON(http.StatusOK, response)
	return nil
}

func ShoppinglistGetDetail(c echo.Context) error {
	ShoppinglistID := c.Param("shoppinglist_id")
	suid, _ := c.Get("UID").(string)
	hosturl := helper.GetHostUrl(c)
	response, err := repository.ShoppinglistGetDetail(hosturl, suid, ShoppinglistID)

	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	response.Links.Self = c.Request().URL.String()
	c.JSON(http.StatusOK, response)
	return nil
}

func ShoppinglistAddProduct(c echo.Context) error {
	opt := repository.ShoppinglistProductParams{}

	if err := c.Bind(&opt); err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	suid, _ := c.Get("UID").(string)
	response, err := opt.ShoppinglistAddProduct(suid)

	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	c.JSON(http.StatusOK, response)
	return nil
}

func ShoppinglistDeleteProduct(c echo.Context) error {
	opt := repository.ShoppinglistProductParams{}
	opt.Data.Attributes.ShoppinglistID = c.Param("shoppinglist_id")
	opt.Data.Attributes.ProductID = c.Param("product_id")

	suid, _ := c.Get("UID").(string)
	response, err := opt.ShoppinglistDeleteProduct(suid)

	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	c.JSON(http.StatusOK, response)
	return nil
}
