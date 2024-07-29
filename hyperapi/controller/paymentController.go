package controller

import (
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/component/bca"
	"github.com/mataharimall/hyperapi/component/nobu"
	"github.com/mataharimall/hyperapi/component/shopeepay"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/repository"
	config "github.com/spf13/viper"
)

func VeritransCharge(c echo.Context) error {

	var params model.VeritransChargeRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	if params.Data.Attributes.SoNumber == `` {
		component.NewAppError(http.StatusBadRequest, "'so_number' parameter is not provided.", c)
		return nil
	}
	if params.Data.Attributes.Payment.TokenID == `` {
		component.NewAppError(http.StatusBadRequest, "'token_id' parameter is not provided.", c)
		return nil
	}
	if params.Data.Attributes.Payment.Bank == `` {
		component.NewAppError(http.StatusBadRequest, "'bank' parameter is not provided.", c)
		return nil
	}

	paymentMethodIDInt := strconv.Itoa(model.PAYMENT_BY_VERITRANS_CC)
	paymentMethodIDInsInt := strconv.Itoa(model.PAYMENT_BY_VT_INSTALLMENT)
	if params.Data.Attributes.Payment.PaymentMethodID != paymentMethodIDInt &&
		params.Data.Attributes.Payment.PaymentMethodID != paymentMethodIDInsInt {
		component.NewAppError(http.StatusBadRequest, "Value of 'payment_method_id' parameter is wrong", c)
		return nil
	}
	var storeID string
	storeID = c.Param("store_id")
	userID, _ := c.Get("UID").(string)
	deviceID, _ := c.Get("DeviceID").(string)

	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params.Host = c.Request().Host
	params.TLS = tls

	res, err := repository.VeritransCharge(storeID, userID, deviceID, params)
	if err != nil {
		component.NewAppErrorCreateRequestOrder(http.StatusBadRequest, err.Error(), err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, res)
	return nil
}

func VeritransNotification(c echo.Context) error {

	var opt model.VtNotification

	if err := c.Bind(&opt); err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "veritransNotification", "unmarshal error")
		c.String(http.StatusBadRequest, `NOK: Error Processing Request.`)
		return nil
	}

	jslog, _ := json.Marshal(opt)
	helper.Log(helper.InfoLevelLog, string(jslog), "veritransNotification", "Raw Request")

	sha512 := sha512.New()
	io.WriteString(sha512, opt.SoNumber+opt.StatusCode+opt.GrossAmount+config.GetString(`payment.veritrans.server_id`))
	hash := hex.EncodeToString(sha512.Sum(nil))
	if hash != opt.SignatureKey {
		helper.Log(helper.InfoLevelLog, hash+`!=`+opt.SignatureKey, "veritransNotification", "signature check")
		c.String(http.StatusBadRequest, `NOK: Validation failed: Signature mismatch detected.`)
		return nil
	}

	success, err := repository.VeritransNotification(opt)

	var (
		statusCode      int
		responseMessage string
	)

	// First check the success then the err because in case the new and current payment status is same then the success is true but the err is not nil
	if success {
		statusCode = http.StatusOK
		responseMessage = `OK`

	} else if err != nil {
		statusCode = http.StatusBadRequest
		responseMessage = err.Error()
	}

	helper.Log(helper.InfoLevelLog, time.Now().Format(time.RFC3339)+` `+strconv.Itoa(statusCode)+` `+responseMessage, "veritransNotification", "response")

	c.String(statusCode, responseMessage)
	return nil
}

func DokuNotification(c echo.Context) error {
	c.String(http.StatusOK, `CONTINUE`)
	return nil
}

func NobuQRNotification(c echo.Context) error {
	var params nobu.NobuRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	response, err := repository.NobuQRNotification(params)
	if err != nil {
		c.JSON(http.StatusUnprocessableEntity, err.Error())
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}
func NobuQRInit(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceId, _ := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")
	clientId, _ := c.Get("ClientID").(string)
	clientVersion, _ := c.Get("ClientVersion").(string)
	source := clientId + `_` + clientVersion
	var params model.NobuSDKRequest
	
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	response, err := repository.CreateNobuSDKRequest(storeId, userId, deviceId, source, params)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func DokuInit(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceId, _ := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")
	var params model.DokuSDKRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	response, err := repository.CreateDokuSDKRequest(storeId, userId, deviceId, params)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func DokuCharge(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceId, _ := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")

	var params model.DokuChargeRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	dokuParams := params.Data.Attributes.Payment
	if dokuParams.StatusCode != `0000` || dokuParams.TokenCode != `0000` {
		component.NewAppError(http.StatusBadRequest, "Transaction failed from Bank", c)
		return nil
	}
	if dokuParams.SoNumber == `` {
		component.NewAppError(http.StatusBadRequest, "'so_number' parameter is not provided.", c)
		return nil
	}
	if dokuParams.TokenId == `` {
		component.NewAppError(http.StatusBadRequest, "'token_id' parameter is not provided.", c)
		return nil
	}
	if dokuParams.PairingCode == `` {
		component.NewAppError(http.StatusBadRequest, "'pairing_code' parameter is not provided.", c)
		return nil
	}

	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params.Host = c.Request().Host
	params.TLS = tls

	res, err := repository.DokuChargeSO(storeId, userId, deviceId, params)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	c.JSON(http.StatusOK, res)
	return nil
}

func ApplyOvo(c echo.Context) error {

	var params model.ApplyOvoRequest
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
	dailySlotId := params.Data.Attributes.DailySlotId
	response, err := repository.AddOvoPayment(source, userId, deviceId, storeId, glossaryId, deliveryServiceId, dailySlotId)

	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	helpURL := helper.GetHelpPageURL(model.PAGE_OVOPAYMENT_GUIDE, c.Request().Host, c.IsTLS())
	response.Data.Attributes.FaqURL = helpURL

	c.JSON(http.StatusOK, response)
	return nil
}

/*
func ApplyOvoWallet(c echo.Context) error {

	var params model.ApplyOvoRequest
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

	deliveryMode := c.Get("DeliveryMode").(string)
	response, err := repository.AddOvoWalletPayment(source, userId, deviceId, storeId, glossaryId, deliveryMode)

	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	helpURL := helper.GetHelpPageURL(model.PAGE_OVOPAYMENT_GUIDE, c.Request().Host, c.IsTLS())
	response.Data.Attributes.FaqURL = helpURL

	c.JSON(http.StatusOK, response)
	return nil
}
*/
func OvoCharge(c echo.Context) error {

	var params model.OvoChargeRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}

	if params.Data.Attributes.SoNumber == `` {
		component.NewAppError(http.StatusBadRequest, "'so_number' parameter is not provided.", c)
		return nil
	}
	if params.Data.Attributes.Payment.OvoID == `` {
		component.NewAppError(http.StatusBadRequest, "'ovo_id' parameter is not provided.", c)
		return nil
	}

	paymentMethodIDInt := strconv.Itoa(model.PAYMENT_BY_OVO)
	if params.Data.Attributes.Payment.PaymentMethodID != paymentMethodIDInt {
		component.NewAppError(http.StatusBadRequest, "Value of 'payment_method_id' parameter is wrong", c)
		return nil
	}

	var storeID string
	storeID = c.Param("store_id")
	userID, _ := c.Get("UID").(string)
	deviceID, _ := c.Get("DeviceID").(string)

	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params.Host = c.Request().Host
	params.TLS = tls

	res, err := repository.OvoCharge(storeID, userID, deviceID, params, glossaryId)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	/* Commented out because loyalty-back has been replaced with POS payment
	if strings.ToUpper(params.Data.Attributes.Payment.IsLinkage) == "Y" {
		fmt.Printf("ASYNC LINKAGE: %#v\n", params.Data.Attributes)
		repository.OvoLinkageAsync(userID, params.Data.Attributes.Payment.OvoID)
	}*/

	c.JSON(http.StatusOK, res)
	return nil
}

func OvoWalletCharge(c echo.Context) error {
	var params model.OvoWalletChargeRequest
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}

	if err := c.Bind(&params); err != nil {
		component.AppErrorOvoWallet(http.StatusBadRequest, `something_wrong`, glossaryId, c)
		return nil
	}
	if params.Data.Attributes.SoNumber == `` {
		component.AppErrorOvoWallet(http.StatusBadRequest, `parameters_not_empty`, glossaryId, c)
		return nil
	}

	paymentMethodIDInt := strconv.Itoa(model.PAYMENT_BY_OVO_WALLET)
	if params.Data.Attributes.Payment.PaymentMethodID != paymentMethodIDInt {
		component.AppErrorOvoWallet(http.StatusBadRequest, `parameters_not_empty`, glossaryId, c)
		return nil
	}

	storeID := c.Param("store_id")
	userID, _ := c.Get("UID").(string)
	deviceID, _ := c.Get("DeviceID").(string)

	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params.Host = c.Request().Host
	params.TLS = tls

	res, err := repository.OvoWalletCharge(storeID, userID, deviceID, params, glossaryId)
	if err != nil {
		component.AppErrorOvoWallet(http.StatusBadRequest, err.Error(), glossaryId, c)
		return nil
	}

	c.JSON(http.StatusOK, res)
	return nil
}

func AccountActivation(c echo.Context) error {
	var p model.OvoAccountActivationRequest
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "id"
	}
	if err := c.Bind(&p); err != nil {
		component.AppErrorOvoWallet(http.StatusBadRequest, `something_wrong`, glossaryId, c)
		return nil
	}

	userId, _ := c.Get("UID").(string)
	deviceID, _ := c.Get("DeviceID").(string)

	res, err := repository.OvoWalletActivation(userId, deviceID, p.Data.Attributes.PhoneNumber, glossaryId)
	if err != nil {
		component.AppErrorOvoWallet(http.StatusBadRequest, err.Error(), glossaryId, c)
		return nil
	}
	c.JSON(http.StatusOK, res)
	return nil
}

func LookUpNumber(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceID, _ := c.Get("DeviceID").(string)

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}
	ovoPhone := c.QueryParam(`ovo_number`)
	ovoPhone = strings.ReplaceAll(ovoPhone, " ", "")
	res, err := repository.OvoWalletLookupNumber(ovoPhone, userId, deviceID, glossaryId)
	if err != nil {
		component.AppErrorOvoWallet(http.StatusBadRequest, err.Error(), glossaryId, c)
		return nil
	}

	c.JSON(http.StatusOK, res)
	return nil
}

func BalanceInquiry(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceID, _ := c.Get("DeviceID").(string)

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}

	res, err := repository.OvoWalletGetBalance(userId, deviceID, glossaryId)
	if err != nil {
		component.AppErrorOvoWallet(http.StatusBadRequest, err.Error(), glossaryId, c)
		return nil
	}
	c.JSON(http.StatusOK, res)
	return nil
}

// GetDebitStatus: not being used
func GetOVODebitStatus(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceID, _ := c.Get("DeviceID").(string)
	soNumber := c.Param("so_number")

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}

	res, err := repository.OvoWalletGetDebitStatus(userId, deviceID, glossaryId, soNumber)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	c.JSON(http.StatusOK, res)
	return nil
}

func OvoWalletActivationStatus(c echo.Context) error {
	var p model.OvoWalletTokenRequest
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}

	if err := c.Bind(&p); err != nil {
		component.AppErrorOvoWallet(http.StatusBadRequest, `something_wrong`, glossaryId, c)
		return nil
	}
	if p.Data.Attributes.AuthCode == `` {
		component.AppErrorOvoWallet(http.StatusBadRequest, `auth_code_err`, glossaryId, c)
		return nil
	}

	userId, _ := c.Get("UID").(string)
	deviceID, _ := c.Get("DeviceID").(string)
	res, err := repository.OvoWalletActivationStatus(userId, deviceID, glossaryId, p)
	if err != nil {
		component.AppErrorOvoWallet(http.StatusBadRequest, err.Error(), glossaryId, c)
		return nil
	}
	c.JSON(http.StatusOK, res)
	return nil
}

func OvoWalletInit(c echo.Context) error {
	var params model.OvoWalletInitRequest
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}
	if err := c.Bind(&params); err != nil {
		component.AppErrorOvoWallet(http.StatusBadRequest, `something_wrong`, glossaryId, c)
		return nil
	}
	paymentMethodIDInt := strconv.Itoa(model.PAYMENT_BY_OVO_WALLET)
	if params.Data.Attributes.Payment.PaymentMethodID != paymentMethodIDInt {
		component.AppErrorOvoWallet(http.StatusBadRequest, `something_wrong`, glossaryId, c)
		return nil
	}

	storeID := c.Param("store_id")
	userID, _ := c.Get("UID").(string)
	deviceID, _ := c.Get("DeviceID").(string)
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params.Host = c.Request().Host
	params.TLS = tls

	res, err := repository.OvoWalletInitDebit(storeID, userID, deviceID, params, glossaryId)
	if err != nil {
		component.AppErrorOvoWallet(http.StatusBadRequest, err.Error(), glossaryId, c)
		return nil
	}

	c.JSON(http.StatusOK, res)
	return nil
}

func AccountDeActivate(c echo.Context) error {
	var p model.OvoAccountDeactivateRequest
	
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}
	if err := c.Bind(&p); err != nil {
		component.AppErrorOvoWallet(http.StatusBadRequest, `something_wrong`, glossaryId, c)
		return nil
	}
	userId, _ := c.Get("UID").(string)
	deviceID, _ := c.Get("DeviceID").(string)
	res, err := repository.OvoWalletDeactivate(userId, deviceID, p.Data.Attributes.PhoneNumber, p.Data.Attributes.AuthCode, glossaryId)
	if err != nil {
		component.AppErrorOvoWallet(http.StatusBadRequest, err.Error(), glossaryId, c)
		return nil
	}
	c.JSON(http.StatusOK, res)
	return nil
}

func OvoWalletSummary(c echo.Context) error {
	var params model.OvoWalletSummaryRequest
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId == "" {
		glossaryId = `en`
	}
	if err := c.Bind(&params); err != nil {
		component.AppErrorOvoWallet(http.StatusBadRequest, `something_wrong`, glossaryId, c)
		return nil
	}

	if params.Data.Attributes.PaymentMethodID == `` {
		component.AppErrorOvoWallet(http.StatusBadRequest, `something_wrong`, glossaryId, c)
		return nil
	}
	userId := c.Get("UID").(string)
	deviceId := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")
	source := c.Get("ClientID").(string) + `_` + c.Get("ClientVersion").(string)

	deliveryServiceId := params.Data.Attributes.DeliveryServiceId
	if deliveryServiceId == `` {
		component.AppErrorOvoWallet(http.StatusBadRequest, `something_wrong`, glossaryId, c)
		return nil
	}
	dailySlotId := params.Data.Attributes.DailySlotId
	response, err := repository.OvoWalletOrderSummary(source, userId, deviceId, storeId, glossaryId, deliveryServiceId, dailySlotId, params.Data.Attributes.AccountNumber)
	if err != nil {
		component.AppErrorOvoWallet(http.StatusBadRequest, err.Error(), glossaryId, c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

/* Commented out because loyalty-back has been replaced with POS payment
func PaymentCallback(c echo.Context) error {
	var params model.PaymentCallbackRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	fmt.Printf("Payment Request: %#v\n", params)

	b, _ := ioutil.ReadAll(c.Request().Body)

	host, _ := os.Hostname()
	logdata := map[string]interface{}{
		"so_number":  params.OrderID,
		"time":       time.Now().Format("2006/01/02 15:04:05"),
		"host":       host,
		"credential": "payment_callback",
		"request":    string(b),
	}
	service.SaveLog(logdata)

	fmt.Printf("Log Payment Callback: %#v\n", logdata)

	if params.OrderID == "" {
		component.NewAppError(http.StatusBadRequest, "Invalid OrderID", c)
		return nil
	}

	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params.Host = c.Request().Host
	params.TLS = tls

	repository.PaymentCallback(params)

	c.JSON(http.StatusOK, nil)
	return nil
}*/

func NobuQRCharge(c echo.Context) error {

	var params model.NobuQRChargeRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}

	if params.Data.Attributes.SoNumber == `` {
		component.NewAppError(http.StatusBadRequest, "'so_number' parameter is not provided.", c)
		return nil
	}

	paymentMethodIDInt := strconv.Itoa(model.PAYMENT_BY_NOBU_QR)
	if params.Data.Attributes.Payment.PaymentMethodID != paymentMethodIDInt {
		component.NewAppError(http.StatusBadRequest, "Value of 'payment_method_id' parameter is wrong", c)
		return nil
	}

	var storeID string
	storeID = c.Param("store_id")
	userID, _ := c.Get("UID").(string)
	deviceID, _ := c.Get("DeviceID").(string)

	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params.Host = c.Request().Host
	params.TLS = tls

	res, err := repository.NobuQRCharge(storeID, userID, deviceID, params, glossaryId)
	if err != nil {
		fmt.Println("Error NobuQRCharge ", err.Error(), params.Data.Attributes.SoNumber)
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, res)
	return nil
}

func GetPaymentStatus(c echo.Context) error {
	soNumber := c.Param("so_number")

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}

	res, err := repository.GetPaymentStatus(model.PAYMENT_BY_OVO, soNumber, glossaryId)
	if err != nil {
		fmt.Println("Error GetPaymentStatus ", err, soNumber)
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, res)
	return nil
}

func GetNobuPaymentStatus(c echo.Context) error {
	soNumber := c.Param("so_number")

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}

	res, err := repository.GetPaymentStatus(model.PAYMENT_BY_NOBU_QR, soNumber, glossaryId)
	if err != nil {
		fmt.Println("Error GetNobuPaymentStatus ", err, soNumber)
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, res)
	return nil
}

func PaymentCancellation(c echo.Context) error {
	var params model.PaymentCancellationRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid header Accept-Language").Error(), c)
		return nil
	}

	if params.Data.Attributes.OrderID == "" {
		component.NewAppError(http.StatusBadRequest, "Invalid OrderID", c)
		return nil
	}

	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params.Host = c.Request().Host
	params.TLS = tls

	response, err := repository.PaymentCancellation(params, glossaryId)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func NobuQRCancellation(c echo.Context) error {
	var params model.QRCancellationRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		component.NewAppError(http.StatusBadRequest, errors.New("invalid header Accept-Language").Error(), c)
		return nil
	}

	if params.Data.Attributes.OrderID == "" {
		component.NewAppError(http.StatusBadRequest, "Invalid OrderID", c)
		return nil
	}

	paymentMethodIDInt := strconv.Itoa(model.PAYMENT_BY_NOBU_QR)
	if params.Data.Attributes.PaymentMethodID != paymentMethodIDInt {
		component.NewAppError(http.StatusBadRequest, "Value of 'payment_method_id' parameter is wrong", c)
		return nil
	}

	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params.Host = c.Request().Host
	params.TLS = tls

	soNumber := params.Data.Attributes.OrderID
	response, err := repository.NobuQRCancellation(soNumber, true)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func MidtransInit(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceId, _ := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")

	var params model.MidtransInitRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	response, err := repository.MidtransInit(storeId, userId, deviceId, params)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func MidtransCharge(c echo.Context) error {
	var params model.MidtransChargeRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}

	if params.Data.Attributes.SoNumber == `` {
		component.NewAppError(http.StatusBadRequest, "'so_number' parameter is not provided.", c)
		return nil
	}
	paymentMethodIDInt := strconv.Itoa(model.PAYMENT_BY_MIDTRANS)
	if params.Data.Attributes.Payment.PaymentMethodID != paymentMethodIDInt {
		component.NewAppError(http.StatusBadRequest, "Value of 'payment_method_id' parameter is wrong", c)
		return nil
	}

	var storeID string
	storeID = c.Param("store_id")
	userID, _ := c.Get("UID").(string)
	deviceID, _ := c.Get("DeviceID").(string)

	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params.Host = c.Request().Host
	params.TLS = tls

	response, err := repository.MidtransCharge(storeID, userID, deviceID, glossaryId, params)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	c.JSON(http.StatusOK, response)
	return nil
}

func GetMidtransPaymentStatus(c echo.Context) error {
	soNumber := c.Param("so_number")

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}

	res, err := repository.GetPaymentStatus(model.PAYMENT_BY_MIDTRANS, soNumber, glossaryId)
	if err != nil {
		fmt.Println("Error GetPaymentStatus : ", err, soNumber)
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, res)
	return nil
}

func MidtransNotification(c echo.Context) error {
	var notificationPayload map[string]interface{}
	if err := json.NewDecoder(c.Request().Body).Decode(&notificationPayload); err != nil {
		fmt.Println("Error MidtransNotification : ", err, notificationPayload)
		c.JSON(http.StatusInternalServerError, err)
		return nil
	}
	defer c.Request().Body.Close()
	err := repository.MidtransNotification(notificationPayload)
	if err != nil {
		fmt.Println("Error MidtransNotification : ", err)
		c.JSON(http.StatusInternalServerError, err)
	}
	c.JSON(http.StatusOK, nil)
	return nil
}

func ShopeePayInit(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceId, _ := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")
	var params model.ShopeepayInitRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	response, err := repository.ShopeepayInit(storeId, userId, deviceId, params)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func ShopeePayCharge(c echo.Context) error {
	var params model.ShopeepayChargeRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}

	if params.Data.Attributes.SoNumber == `` {
		component.NewAppError(http.StatusBadRequest, "'so_number' parameter is not provided.", c)
		return nil
	}
	paymentMethodIDInt := strconv.Itoa(model.PAYMENT_BY_SHOPEEPAY)
	if params.Data.Attributes.Payment.PaymentMethodID != paymentMethodIDInt {
		component.NewAppError(http.StatusBadRequest, "Value of 'payment_method_id' parameter is wrong", c)
		return nil
	}

	var storeID string
	storeID = c.Param("store_id")
	userID, _ := c.Get("UID").(string)
	deviceID, _ := c.Get("DeviceID").(string)
	clientId := c.Get("ClientID").(string)
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params.Host = c.Request().Host
	params.TLS = tls

	response, err := repository.ShopeepayCharge(storeID, userID, deviceID, glossaryId, clientId, params)
	if err != nil {
		fmt.Println("Error ShopeepayCharge: ", err, params.Data.Attributes.SoNumber)
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	c.JSON(http.StatusOK, response)
	return nil
}

func GetShopeePayPaymentStatus(c echo.Context) error {
	soNumber := c.Param("so_number")
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}

	res, err := repository.GetPaymentStatus(model.PAYMENT_BY_SHOPEEPAY, soNumber, glossaryId)
	if err != nil {
		fmt.Println("Error GetShopeePayPaymentStatus: ", err, soNumber)
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, res)
	return nil
}

func ShopeepayNotification(c echo.Context) error {
	headers := c.Request().Header
	signature := headers.Get(`signature`)
	clientId := headers.Get(`Client-Id`)
	requestId := headers.Get(`Request-Id`)
	responseTime := headers.Get(`Request-Timestamp`)
	body, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	defer c.Request().Body.Close()
	err = shopeepay.New().ValidateNotification(signature, clientId, requestId, responseTime, body)
	if err != nil {
		fmt.Println("Error shopeepayNotification validation: ", err)
		c.JSON(http.StatusInternalServerError, err)
		return nil
	}

	notificationPayload := model.ShopeePayNotification{}
	err = json.Unmarshal(body, &notificationPayload)
	if err != nil {
		c.JSON(http.StatusInternalServerError, err)
		return nil
	}
	err = repository.ShopeepayNotification(notificationPayload)
	if err != nil {
		fmt.Println("Error shopeepayNotification update: ", err, notificationPayload.Order.InvoiceNumber)
		c.JSON(http.StatusInternalServerError, err)
		return nil
	}
	c.JSON(http.StatusOK, nil)
	return nil
}

func BCAAccessToken(c echo.Context) error {
	headers := c.Request().Header
	signature := headers.Get(`X-SIGNATURE`)
	requestTime := headers.Get(`X-TIMESTAMP`)
	clientId := headers.Get("X-CLIENT-KEY")
	var (
		tokenRequest model.BCAAccessTokenRequest
		err error
	)
	
	client := bca.NewClient()
	if client.HPMClientId != clientId {
		var resp model.BCAFailedHeaderValidationResponse
		resp.ResponseCode = `4017300`
		resp.ResponseMessage = "Unauthorized. [Unknown client]"
		c.JSON(http.StatusOK, resp)
		return nil
	}

	// Validate asymetric signature for access token api
	if !client.ValidateOauthSignature(clientId, requestTime, signature) {
		var resp model.BCAFailedHeaderValidationResponse
		resp.ResponseCode = `4017300`
		resp.ResponseMessage = "Unauthorized. [Signature]"
		c.JSON(http.StatusOK, resp)
		return nil
	}
	
	if err := c.Bind(&tokenRequest); err != nil {
		var resp model.BCAFailedHeaderValidationResponse
		resp.ResponseCode = `4007300`
		resp.ResponseMessage = `Invalid field format`
		c.JSON(http.StatusUnauthorized, resp)
		return nil
	}
	
	res, err := repository.GenerateBCAAccessToken(tokenRequest)
	if err != nil {
		var resp model.BCAFailedHeaderValidationResponse
		resp.ResponseCode = `4007300`
		resp.ResponseMessage = `Invalid field format`
		c.JSON(http.StatusUnauthorized, resp)
		return nil
	}

	c.JSON(http.StatusOK, res)
	return nil
}

func BCANotification(c echo.Context) error {
	headers := c.Request().Header
	signature := headers.Get(`X-SIGNATURE`)
	requestTime := headers.Get(`X-TIMESTAMP`)
	url := c.Request().URL.Path
	response := model.BCAPaymentFlagResponse{}
	body, err := ioutil.ReadAll(c.Request().Body)
	defer c.Request().Body.Close()
	if err != nil {
		response.ResponseCode = `4002500`
		response.ResponseMessage = "Parsing Error"
		response.VirtualAccountData.PaymentFlagStatus = `01`
		c.JSON(http.StatusBadRequest, response)
		return nil
	}

	client := bca.NewClient()
	client.ExternalId = headers.Get(`X-EXTERNAL-ID`)
	if !client.ValidBCAAccessToken(headers.Get(`Authorization`)) {
		var resp model.BCAFailedHeaderValidationResponse
		resp.ResponseCode = `4012501`
		resp.ResponseMessage = "Access Token Invalid"
		c.JSON(http.StatusOK, resp)
		return nil
	}

	if !client.ValidateBcaServiceSignature(`POST`, signature, requestTime, url, headers.Get(`Authorization`), body){
		var resp model.BCAFailedHeaderValidationResponse
		resp.ResponseCode = `4012500`
		resp.ResponseMessage = "Unauthorized. [Signature]"
		c.JSON(http.StatusOK, resp)
		return nil
	}
	
	notificationPayload := model.BCAPaymentFlagRequest{}
	err = json.Unmarshal(body, &notificationPayload)
	if err != nil {
		response.ResponseCode = `4002500`
		response.ResponseMessage = "Parsing Error"
		response.VirtualAccountData.PaymentFlagStatus = `01`
		c.JSON(http.StatusBadRequest, response)
		return nil
	}

	if !client.ValidPartnerServiceId(notificationPayload.PartnerServiceId) {
		response.ResponseCode = `4002501`
		response.ResponseMessage = fmt.Sprintf("Invalid Field Format %s", `partnerServiceId`) 
		response.VirtualAccountData.InquiryStatus = `01`
		c.JSON(http.StatusBadRequest, response)
		return nil
	}
	notificationPayload.ExternalId = client.ExternalId
	response = repository.BCANotification(notificationPayload)
	if err != nil {
		fmt.Println("Error BCANotification update: ", err, notificationPayload.ReferenceNo)
		c.JSON(http.StatusInternalServerError, err)
		return nil
	}
	c.JSON(http.StatusOK, response)
	return nil
}

func GetBCAPaymentStatus(c echo.Context) error {
	va := c.Param("virtual_account")
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}

	res, err := repository.GetPaymentStatusBCA(va, glossaryId)
	if err != nil {
		component.NewAppErrorCreateRequestOrder(http.StatusBadRequest, err.Error(), err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, res)
	return nil
}

func BCAPaymentInquiry(c echo.Context) error {
	headers := c.Request().Header
	signature := headers.Get(`X-SIGNATURE`)
	requestTime := headers.Get(`X-TIMESTAMP`)
	url := c.Request().URL.Path
	response := model.BCABillInquiryResponse{}
	body, err := ioutil.ReadAll(c.Request().Body)
	if err != nil {
		response.ResponseCode = `4002400`
		response.ResponseMessage = "Parsing Error"
		response.VirtualAccountData.InquiryStatus = `01`
		c.JSON(http.StatusBadRequest, response)
		return nil
	}
	defer c.Request().Body.Close()

	client := bca.NewClient()
	client.ExternalId = headers.Get(`X-EXTERNAL-ID`)
	if !client.ValidBCAAccessToken(headers.Get(`Authorization`)) {
		var resp model.BCAFailedHeaderValidationResponse
		resp.ResponseCode = `4012401`
		resp.ResponseMessage = "Access Token Invalid"
		c.JSON(http.StatusOK, resp)
		return nil
	}
	
	if !client.ValidateBcaServiceSignature(`POST`, signature, requestTime, url, headers.Get(`Authorization`), body){
		var resp model.BCAFailedHeaderValidationResponse
		resp.ResponseCode = `4012400`
		resp.ResponseMessage = "Unauthorized. [Signature]"
		c.JSON(http.StatusOK, resp)
		return nil
	}	
	
	payload := model.BCABillInquiryRequest{}
	err = json.Unmarshal(body, &payload)
	if err != nil {
		response.ResponseCode = `4002400`
		response.ResponseMessage = "Parsing Error"
		response.VirtualAccountData.InquiryStatus = `01`
		c.JSON(http.StatusBadRequest, response)
		return nil
	}

	if !client.ValidPartnerServiceId(payload.PartnerServiceId) {
		response.ResponseCode = `4002401`
		response.ResponseMessage = fmt.Sprintf("Invalid Field Format %s", `partnerServiceId`) 
		response.VirtualAccountData.InquiryStatus = `01`
		c.JSON(http.StatusBadRequest, response)
		return nil
	}
	payload.ExternalId = client.ExternalId
	response = repository.BCAPaymentInquiry(payload)
	c.JSON(http.StatusOK, response)
	return nil
}

func BCAVAInit(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceId, _ := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")

	var params model.BCAVaInitRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params.Host = c.Request().Host
	params.Tls = tls
	response, err := repository.BCAVAInit(storeId, userId, deviceId, params)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func BCAVACharge(c echo.Context) error {
	userId, _ := c.Get("UID").(string)
	deviceId, _ := c.Get("DeviceID").(string)
	storeId := c.Param("store_id")

	var params model.BCAChargeRequest
	if err := c.Bind(&params); err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	tls := "0"
	if c.IsTLS() {
		tls = "1"
	}
	params.Host = c.Request().Host
	params.TLS = tls
	
	response, err := repository.BCAVACharge(storeId, userId, deviceId, params)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func OvoWalletTransactionHistory(c echo.Context) error {
	page := "1"
	per_page := "10"
	if c.QueryParam("page") != "" {
		page = c.QueryParam("page")
	}
	if c.QueryParam("per_page") != "" {
		per_page = c.QueryParam("per_page")
	}

	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId != "en" && glossaryId != "id" {
		glossaryId = "en"
	}
	userID, ok := c.Get("UID").(string)
	if !ok  {
		component.AppErrorOvoWallet(http.StatusBadRequest, "customer_not_found", glossaryId, c)
		return nil
	}
	
	deviceID, _ := c.Get("DeviceID").(string)
	response, total, err := repository.OvoWalletTransactionHistory(userID, deviceID, glossaryId, page, per_page)
	if err != nil {
		component.AppErrorOvoWallet(http.StatusBadRequest, "customer_not_found", glossaryId, c)
		return nil
	}
	response.Links = helper.GetPaginationLink(c, total)
	c.JSON(http.StatusOK, response)
	return nil
}
