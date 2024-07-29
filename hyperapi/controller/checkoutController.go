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

func GetAvailablePaymentMethods(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceId, _ := c.Get("DeviceID").(string)
	clientId, _ := c.Get("ClientID").(string)
	clientVersion, _ := c.Get("ClientVersion").(string)
	params := make(map[string]string)
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params["host"] = c.Request().Host
	params["tls"] = tls

	deliveryTimeID := c.Param("delivery_time_id")
	if _, err := strconv.Atoi(deliveryTimeID); err != nil {
		component.NewAppError(http.StatusBadRequest, "delivery time parameter is not numeric or not provided.", c)
		return nil
	}

	deliveryType := c.Param("delivery_type")
	if deliveryType != `shipping` && deliveryType != `pickup` {
		component.NewAppError(http.StatusBadRequest, "delivery type parameter is invalid or not provided.", c)
		return nil
	}

	res, err := repo.GetAvailablePaymentMethods(c.Param("store_id"), deliveryTimeID, deliveryType, userId, deviceId, clientId, clientVersion, params)
	
if err != nil {
		component.NewAppError(http.StatusNotFound, err.Error(), c)
		return nil
	}

	res.Links.Self = c.Request().URL.String()

	c.JSON(http.StatusOK, res)
	return nil
}

func GetDigitalPaymentMethods(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceId, _ := c.Get("DeviceID").(string)
	clientId, _ := c.Get("ClientID").(string)
	clientVersion, _ := c.Get("ClientVersion").(string)

	params := make(map[string]string)
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params["host"] = c.Request().Host
	params["tls"] = tls

	res, err := repo.GetAvailablePaymentMethods(c.Param("store_id"), "", model.DIGITAL_DELIVERY_TYPE, userId, deviceId, clientId, clientVersion, params)
	if err != nil {
		component.NewAppError(http.StatusNotFound, err.Error(), c)
		return nil
	}

	res.Links.Self = c.Request().URL.String()

	c.JSON(http.StatusOK, res)
	return nil
}

func GetReview(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceId, _ := c.Get("DeviceID").(string)
	clientVersion, _ := c.Get("ClientVersion").(string)
	distance := c.QueryParam("distance")
	addressId := c.QueryParam("address_id")
	dError := "Unable to calculate delivery distance"
	if distance == "" {
		component.NewAppError(http.StatusBadRequest, errors.New(dError).Error(), c)
		return nil
	}
	distMeters, err := strconv.Atoi(distance)
    if err != nil {
		component.NewAppError(http.StatusBadRequest, errors.New(dError).Error(), c)
		return nil
	}
	if distMeters < 0 {
		component.NewAppError(http.StatusBadRequest, errors.New(dError).Error(), c)
		return nil
	} else if distMeters == 0 {
		distMeters = 1 // 0 would coz issue on mongo's marshalling due to omitempty
	}
	if addressId == "" {
		component.NewAppError(http.StatusBadRequest, errors.New(`address is required`).Error(), c)
		return nil
	}
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid header Accept-Language").Error(), c)
		return nil
	}

	params := make(map[string]string)
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params["host"] = c.Request().Host
	params["tls"] = tls
	params["address_id"] = addressId
	res, err := repo.GetReview(c.Param("store_id"), userId, deviceId, glossaryId, clientVersion, distMeters, params)
	if err != nil {
		component.NewAppError(http.StatusNotFound, err.Error(), c)
		return nil
	}

	res.Links.Self = c.Request().URL.String()

	c.JSON(http.StatusOK, res)
	return nil
}

func CreateRequestOrder(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceId, _ := c.Get("DeviceID").(string)
	clientId, _ := c.Get("ClientID").(string)
	clientVersion, _ := c.Get("ClientVersion").(string)
	source := clientId + `_` + clientVersion
	storeId := c.Param("store_id")

	var params model.CreateFinalOrderRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	if params.Data.Attributes.DeliveryId == `` {
		params.Data.Attributes.DeliveryId = `0`
	}
	if params.Data.Attributes.ReturningType == `` {
		params.Data.Attributes.ReturningType = `0`
	}
	if params.Data.Attributes.DeliveryServiceId == `` && params.Data.Attributes.DailySlotId == `` {
		component.NewAppError(http.StatusBadRequest, "'delivery_service' or daily_slot parameter are not provided or has wrong value.", c)
		return nil
	}
	if params.Data.Attributes.Payment.PaymentMethodId == `` {
		component.NewAppError(http.StatusBadRequest, "'payment_method_id' parameter is not provided.", c)
		return nil
	}
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params.Host = c.Request().Host
	params.Tls = tls

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid header Accept-Language").Error(), c)
		return nil
	} else {
		params.GlossaryId = glossaryId
	}
	res, err := repo.CreateRequestOrder(source, storeId, userId, deviceId, clientId, clientVersion, params)
	if err != nil {
		if res != nil {
			component.NewAppErrorCreateRequestOrder(http.StatusBadRequest, res.Data.Attributes.Title, res.Data.Attributes.Message, c)
		} else {
			component.NewAppErrorCreateRequestOrder(http.StatusBadRequest, err.Error(), err.Error(), c)
		}
		return nil
	}

	/* Commented out because loyalty-back has been replaced with POS payment
	fmt.Printf("OVO ID from checkout : %s", params.Data.Attributes.OvoID)
	if params.Data.Attributes.OvoID != "" {
		fmt.Println("Ovo ID exist")
		repo.OvoLinkageAsync(userId, params.Data.Attributes.OvoID)
	}*/

	c.JSON(http.StatusOK, res)
	return nil
}

func AddDigitalCheckout(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceId, _ := c.Get("DeviceID").(string)
	clientVersion, _ := c.Get("ClientVersion").(string)
	source := c.Get("ClientID").(string) + `_` + c.Get("ClientVersion").(string)

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid header Accept-Language").Error(), c)
		return nil
	}

	var paramCartRequest model.AddProductToCartRequest
	if err := c.Bind(&paramCartRequest); err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "ReadJSON", c.Param("store_id"))
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	params := make(map[string]string)
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params["host"] = c.Request().Host
	params["tls"] = tls

	productId := paramCartRequest.Data.Attributes.ProductId
	quantity := paramCartRequest.Data.Attributes.Quantity

	var digitalNumber string
	var digitalType string

	if paramCartRequest.Data.Attributes.Cellphone != "" {
		digitalNumber = paramCartRequest.Data.Attributes.Cellphone
		digitalType = model.DIGITAL_PRODUCT_TYPE_PULSA
	}

	if digitalNumber == "" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid customer number(cellphone)").Error(), c)
		return nil
	}

	if err := repo.AddDigitalProductToCart(source, c.Param("store_id"), productId, quantity, digitalNumber, digitalType, userId, deviceId, glossaryId); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	res, err := repo.AddDigitalCheckout(c.Param("store_id"), userId, deviceId, glossaryId, clientVersion, params)
	if err != nil {
		component.NewAppError(http.StatusNotFound, err.Error(), c)
		return nil
	}

	res.Links.Self = c.Request().URL.String()

	c.JSON(http.StatusOK, res)
	return nil
}

func CheckTimeCheckout(c echo.Context) error {
	glossaryID := c.Request().Header.Get("Accept-Language")
	if glossaryID != "en" && glossaryID != "id" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid header Accept-Language").Error(), c)
		return nil
	}

	res, err := repo.CheckTimeCheckout(c.Param("store_id"), glossaryID)
	if err != nil {
		component.NewAppError(http.StatusNotFound, err.Error(), c)
		return nil
	}

	res.Links.Self = c.Request().URL.String()

	c.JSON(http.StatusOK, res)
	return nil
}

// GetPaymentMethods : For online flow revamp
func GetPaymentMethods(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceId, _ := c.Get("DeviceID").(string)
	clientId, _ := c.Get("ClientID").(string)
	clientVersion, _ := c.Get("ClientVersion").(string)
	params := make(map[string]string)
	deliveryServiceId := c.Param("delivery_service_id")
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	if deliveryServiceId == `` {
		component.NewAppError(http.StatusNotFound, `delivery_service_id is required`, c)
		return nil
	}
	params["host"] = c.Request().Host
	params["tls"] = tls

	res, err := repo.GetPaymentMethods(c.Param("store_id"), deliveryServiceId, userId, deviceId, clientId, clientVersion, params)
	if err != nil {
		component.NewAppError(http.StatusNotFound, err.Error(), c)
		return nil
	}

	res.Links.Self = c.Request().URL.String()

	c.JSON(http.StatusOK, res)
	return nil
}
