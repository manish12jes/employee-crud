package controller

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	repo "github.com/mataharimall/hyperapi/repository"
)

func CartAddProduct(c echo.Context) error {
	userId := c.Get("UID").(string)
	deviceId := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")
	source := c.Get("ClientID").(string) + `_` + c.Get("ClientVersion").(string)
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid header Accept-Language").Error(), c)
		return nil
	}

	var params model.AddProductToCartRequest
	if err := c.Bind(&params); err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "ReadJSON", c.Param("store_id"))
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	dailySlot := params.Data.Attributes.DailySlotId
	deliveryService := params.Data.Attributes.DeliveryServiceId
	if deliveryService == `` {
		deliveryService = helper.GetDefaultDeliveryServiceIdConfig()
	}
	productId := params.Data.Attributes.ProductId
	quantity := params.Data.Attributes.Quantity

	param := make(map[string]string, 10)
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	param["host"] = c.Request().Host
	param["tls"] = tls
	param["clientVersion"] = c.Get("ClientVersion").(string)


	response, err := repo.AddProductToCart(source, storeId, productId, quantity, userId, deviceId, glossaryId, deliveryService, dailySlot, param)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func CartAddShoppingList(c echo.Context) error {
	userId := c.Get("UID").(string)
	deviceId := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")
	hosturl := helper.GetHostUrl(c)
	source := c.Get("ClientID").(string) + `_` + c.Get("ClientVersion").(string)
	var params model.AddShoppingListToCartRequest
	if err := c.Bind(&params); err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "ReadJSON", c.Param("store_id"))
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	shoppingListId := params.Data.Attributes.ShoppingListId
	_, err := strconv.Atoi(shoppingListId)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, "shoppinglist_id is not numeric", c)
		return nil
	}

	quantity := params.Data.Attributes.Quantity
	_, err = strconv.Atoi(quantity)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, "quantity is not numeric", c)
		return nil
	}

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid header Accept-Language").Error(), c)
		return nil
	}
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	response, err := repo.AddShoppingListToCart(source, hosturl, storeId, shoppingListId, quantity, userId, deviceId, glossaryId, tls)
	if err != nil {
		component.NewAppError(http.StatusNotFound, "couldn't add the product to the cart", c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func CartDeleteProduct(c echo.Context) error {
	userId := c.Get("UID").(string)
	deviceId := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")
	productId := c.Param("product_id")

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid header Accept-Language").Error(), c)
		return nil
	}
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params := make(map[string]string, 10)
	params["host"] = c.Request().Host
	params["tls"] = tls
	response, err := repo.DeleteProduct(storeId, productId, userId, deviceId, glossaryId, params)
	if err != nil {
		component.NewAppError(http.StatusNotFound, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func CartActiveStore(c echo.Context) error {
	userId := c.Get("UID").(string)
	deviceId := c.Get("DeviceID").(string)
	response, err := repo.CartStoreActive(userId, deviceId)
	if err != nil {
		component.NewAppError(http.StatusNotFound, err.Error(), c)
		return nil
	}
	response.Links.Self = helper.GetSelfLink(c)
	c.JSON(http.StatusOK, response)
	return nil
}

func CartGetDetailByStoreID(c echo.Context) error {
	userId := c.Get("UID").(string)
	deviceId := c.Get("DeviceID").(string)
	glossaryId := c.Request().Header.Get("Accept-Language")
	clientVersion, _ := c.Get("ClientVersion").(string)
	if glossaryId != "en" && glossaryId != "id" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid header Accept-Language").Error(), c)
		return nil
	}

	params := make(map[string]string, 10)
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params["host"] = c.Request().Host
	params["tls"] = tls
	params["clientVersion"] = clientVersion
	res, err := repo.CartGetDetailByStoreID(c.Param("store_id"), userId, deviceId, glossaryId, params, true)
	if err != nil {
		component.NewAppError(http.StatusNotFound, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, res)
	return nil
}

func CartDeleteByStoreID(c echo.Context) error {
	userId := c.Get("UID").(string)
	deviceId := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")

	response, err := repo.CartDeleteByStoreID(storeId, userId, deviceId)
	if err != nil {
		component.NewAppError(http.StatusNotFound, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func CartAddBySoNumber(c echo.Context) error {
	userId := c.Get("UID").(string)
	deviceId := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")
	hosturl := helper.GetHostUrl(c)
	source := c.Get("ClientID").(string) + `_` + c.Get("ClientVersion").(string)
	var params model.AddOrderDetailToCartRequest
	if err := c.Bind(&params); err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "ReadJSON", c.Param("store_id"))
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	SoNumber := params.Data.Attributes.SoNumber
	if SoNumber == "" {
		component.NewAppError(http.StatusBadRequest, errors.New("So Number cannot be empty").Error(), c)
		return nil
	}

	quantity := params.Data.Attributes.Quantity
	_, err := strconv.Atoi(quantity)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, "quantity is not numeric", c)
		return nil
	}

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid header Accept-Language").Error(), c)
		return nil
	}
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	response, err := repo.AddToCartBySoNumber(source, hosturl, storeId, SoNumber, quantity, userId, deviceId, glossaryId, tls)
	if err != nil {
		component.NewAppError(http.StatusNotFound, "couldn't add the product to the cart", c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func CartUpdateCheckout(c echo.Context) error {
	userId := c.Get("UID").(string)
	deviceId := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")
	// hosturl := helper.GetHostUrl(c)
	source := c.Get("ClientID").(string) + `_` + c.Get("ClientVersion").(string)
	var params model.CartCheckoutUpdateRequest
	if err := c.Bind(&params); err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "ReadJSON", c.Param("store_id"))
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid header Accept-Language").Error(), c)
		return nil
	}
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	deliveryServiceId := params.Data.Attributes.DeliveryServiceId
	dailySlotId := params.Data.Attributes.DailySlotId
	packageId := params.Data.Attributes.PackageId
	response, err := repo.CartUpdateCheckout(source, c.Request().Host, tls, userId, deviceId, storeId, glossaryId, packageId, deliveryServiceId, dailySlotId)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}