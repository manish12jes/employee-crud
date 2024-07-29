package service

import (
	"strconv"
	"time"

	"github.com/mataharimall/hyperapi/component"
	ovo "github.com/mataharimall/hyperapi/component/ovopos"
	ovowallet "github.com/mataharimall/hyperapi/component/ovowallet"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"

	config "github.com/spf13/viper"
)

const InitiatePaymentCall = "initiatePayment"

func GetOvoWalletSDK(deviceId, accessToken string) *ovowallet.Client {

	client := ovowallet.NewClient(config.GetString("ovowallet.base_url"),
		config.GetString("ovowallet.api_key"),
		config.GetString("ovowallet.app_id"),
		config.GetString("ovowallet.mid"),
		config.GetString("ovowallet.tid"),
		config.GetString("ovowallet.merc_id"),
		config.GetString("ovowallet.store_code"),
		config.GetString("ovowallet.client_id"),
		config.GetString("ovowallet.client_secret"),
		config.GetString("ovowallet.partner_id"),
		strconv.FormatInt(time.Now().Unix(), 10) + helper.RandomNumber(5),
		deviceId, accessToken)

	return client
}

// OvoWalletPayCharge : Trigger ovo wallet payment
func OvoWalletPayCharge(uniqueId, authCode, accessToken string, debitRequest model.OvoDebitRequest) (*model.OvoDebitResponse, error) {
	if !config.GetBool("ovowallet.enabled") {
		return nil, ovo.TErr("unavailable_service", "en")
	}
	sdk := GetOvoWalletSDK(uniqueId, accessToken)

	return sdk.CompleteDirectDebitPayment(authCode, debitRequest)
}

// OvoWalletPayCharge : Trigger ovo wallet payment
func OvoWalletInitPayment(uniqueId, ovoPhoneNumber, ovoPointUsed, soNum, accessToken string, total int64) (*model.OvoDebitResponse, error) {
	if !config.GetBool("ovowallet.enabled") {
		return nil, ovo.TErr("unavailable_service", "en")
	}
	sdk := GetOvoWalletSDK(uniqueId, accessToken)
	res, pointUse, cashUse, err := sdk.InitiatePayment(soNum, ovoPhoneNumber, ovoPointUsed, total)
	if err != nil {
		return res, err
	}
	pointStr := strconv.FormatInt(pointUse, 10)
	cashStr := strconv.FormatInt(cashUse, 10)
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return res, err
	}
	defer mongoSession.Close()
	ovoDetailsCollection := component.OvoDetailsCollection(mongoSession)
	details := &model.OvoPaymentDetails{
		SoNumber:     soNum,
		ApprovalCode: "",
		OvoID:        ovoPhoneNumber,
		CashUsed:     cashStr,
		PointsUsed:   pointStr,
		Time: time.Now().Format(`20060102150405`),
	}
	err = ovoDetailsCollection.Insert(details)
	if err != nil {
		return res, err
	}
	return res, nil
}


// OvoWalletGetAccessToken ...
func OvoWalletGetAccessToken(ovoID, uniqueId string, req model.OvoWalletAccessTokenRequest) (*model.OvoAccessTokenResponse, error) {
	if !config.GetBool("ovowallet.enabled") {
		return nil, ovo.TErr("unavailable_service", "en")
	}
	sdk := GetOvoWalletSDK(uniqueId, "")
	if len(req.RefreshToken) != 0 {
		// refresh token request
		accessTokenRequest := model.OvoAccessTokenRequest{
			GrantType:    string(ovowallet.GrantTypeRefreshToken),
			RefreshToken: req.RefreshToken,
		}
		return sdk.GetAccessToken("", accessTokenRequest)
	}

	accessTokenRequest := model.OvoAccessTokenRequest{
		GrantType: string(ovowallet.GrantTypeAuthCode),
		AuthCode:  req.AuthCode,
	}
	return sdk.GetAccessToken(req.LinkageToken, accessTokenRequest)
}

// OvoWalletAccountActivation ...
func OvoWalletAccountActivation(ovoAccountPhone, uniqueId string) (*model.OvoAccountBindingResponse, error) {
	if !config.GetBool("ovowallet.enabled") {
		return nil, ovo.TErr("unavailable_service", "en")
	}
	sdk := GetOvoWalletSDK(uniqueId, "")

	req := &model.OvoAccountBindingRequest{PhoneNo: ovoAccountPhone}
	resp, err := sdk.AccountBinding(req)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "[OvoWalletAccountActivation]", "OVO")
		return nil, err
	}

	return resp, err
}

// OvoWalletLookupNumber ...
func OvoWalletLookupNumber(ovoAccountPhone, uniqueId, accessToken string) (*model.OvoLookUpPhoneNoResponse, error) {
	if !config.GetBool("ovowallet.enabled") {
		return nil, ovo.TErr("unavailable_service", "en")
	}
	sdk := GetOvoWalletSDK(uniqueId, accessToken)

	return sdk.LookUpPhoneNumber(ovoAccountPhone)
}

// OvoWalletBalanceEnquiry ...
func OvoWalletBalanceEnquiry(ovoAccountPhone, uniqueId, accessToken string) (*model.OvoBalanceInquiryResponse, error) {
	if !config.GetBool("ovowallet.enabled") {
		return nil, ovo.TErr("unavailable_service", "en")
	}
	sdk := GetOvoWalletSDK(uniqueId, accessToken)
	req := model.OvoBalanceInquiryRequest{AccountNo: ovoAccountPhone}
	return sdk.BalanceInquiry(req)
}

// OvoWalletDebitStatus ...
func OvoWalletDebitStatus(referenceNo, uniqueId, accessToken string) (*model.OvoDebitStatusResponse, error) {
	if !config.GetBool("ovowallet.enabled") {
		return nil, ovo.TErr("unavailable_service", "en")
	}
	sdk := GetOvoWalletSDK(uniqueId, accessToken)

	req := model.OvoDebitStatusRequest{OriginalPartnerReferenceNo: referenceNo, ServiceCode: "55"}
	return sdk.DebitStatus(req)
}

// OvoWalletAccountDeactivate ...
func OvoWalletAccountDeactivate(ovoAccountPhone, accessToken, authCode, uniqueId string) (*model.OvoAccountUnBindingResponse, error) {
	if !config.GetBool("ovowallet.enabled") {
		return nil, ovo.TErr("unavailable_service", "en")
	}
	sdk := GetOvoWalletSDK(uniqueId, accessToken)
	req := &model.OvoAccountUnBindingRequest{
		PartnerReferenceNo: ovoAccountPhone,
	}
	if len(authCode) != 0 {
		req.AuthCode = authCode
	}
	return sdk.AccountUnBinding(req)
}
