package controller

import (
	"errors"
	"net/http"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	repo "github.com/mataharimall/hyperapi/repository"
)

func AddCoupon(c echo.Context) error {
	userId := c.Get("UID").(string)
	deviceId := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")
	source := c.Get("ClientID").(string) + `_` + c.Get("ClientVersion").(string)

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid header Accept-Language").Error(), c)
		return nil
	}
	// responseProfile, err := repo.ProfileMe(userId)
	// if err != nil {
	// 	component.NewAppError(422, err.Error(), c)
	// 	return nil
	// }
	// if responseProfile.Data.Attributes.Phone == "" {
	// 	component.NewAppError(http.StatusForbidden, "User Phone Number is required", c)
	// 	return nil
	// }

	var params model.AddCouponRequest
	if err := c.Bind(&params); err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "ReadJSON CouponAdd", c.Param("store_id"))
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	if params.Data.Attributes.DeliveryServiceId == ``{
		component.NewAppError(http.StatusBadRequest, `invalid delivery service`, c)
	}
	code := params.Data.Attributes.CouponCode
	deliveryServiceId := params.Data.Attributes.DeliveryServiceId
	dailySlotId := params.Data.Attributes.DailySlotId
	packageId := params.Data.Attributes.PackageId
	paymentMethodId := params.Data.Attributes.PaymentMethodID
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	host := c.Request().Host

	response, err := repo.AddCoupon(source, host, tls, userId, deviceId, storeId, code, paymentMethodId, glossaryId, deliveryServiceId, dailySlotId, packageId)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func RemoveCoupon(c echo.Context) error {
	userId := c.Get("UID").(string)
	deviceId := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")
	source := c.Get("ClientID").(string) + `_` + c.Get("ClientVersion").(string)

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid header Accept-Language").Error(), c)
		return nil
	}
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	host := c.Request().Host
	response, err := repo.RemoveCoupon(source, host, tls, userId, deviceId, storeId, "", glossaryId)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func ApplyBin(c echo.Context) error {

	var params model.ApplyBinRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	if params.Data.Attributes.PaymentMethodID == `` {
		component.NewAppError(http.StatusBadRequest, "'payment_id' parameter is not provided.", c)
		return nil
	}

	userId := c.Get("UID").(string)
	deviceId := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")
	source := c.Get("ClientID").(string) + `_` + c.Get("ClientVersion").(string)
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid header Accept-Language").Error(), c)
		return nil
	}

	deliveryServiceId := params.Data.Attributes.DeliveryServiceId
	if deliveryServiceId == `` {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid delivery service").Error(), c)
		return nil
	}
	dailySlotId := params.Data.Attributes.DailySlotId
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	host := c.Request().Host
	response, err := repo.AddBinCode(source, host, tls, userId, deviceId, storeId, params.Data.Attributes.CardNumber, glossaryId, params.Data.Attributes.PaymentMethodID, deliveryServiceId, dailySlotId)

	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func GetCoupons(c echo.Context) error {
	userId := c.Get("UID").(string)
	storeId := c.Param("store_id")
	deviceId := c.Get("DeviceID").(string)
	response, err := repo.GetCoupons(userId, deviceId, storeId)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "GetCoupons", c.Param("store_id"))
		component.NewAppError(422, "error in fetching coupons", c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}
