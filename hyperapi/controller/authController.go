package controller

import (
	"net/http"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/repository"
)

// function for getting token based on type
func Auth(c echo.Context) error {
	opt := repository.AuthUser{}

	if err := c.Bind(&opt); err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	response, responseSuccess, responsePass, err := opt.AuthV2(c)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	if response != nil {
		response.Links.Self = c.Request().URL.String()
		return c.JSON(http.StatusOK, response)
	}
	if responseSuccess != nil {
		return c.JSON(http.StatusOK, responseSuccess)
	}
	if responsePass != nil {
		return c.JSON(http.StatusOK, responsePass)
	}
	return nil
}

func Verify(c echo.Context) error {
	opt := repository.AuthUser{}

	if err := c.Bind(&opt); err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	response, responseSuccess, responsePass, err := opt.Verify(c)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	if response != nil {
		response.Links.Self = c.Request().URL.String()
		return c.JSON(http.StatusOK, response)
	}
	if responseSuccess != nil {
		return c.JSON(http.StatusOK, responseSuccess)
	}
	if responsePass != nil {
		return c.JSON(http.StatusOK, responsePass)
	}
	return nil
}

func DeepLinkForgetPassword(c echo.Context) error {
	temp_token := c.QueryParam("temp_token")
	return c.HTML(http.StatusOK, helper.GenerateDeepLink("hyper://change_password?temp_token="+temp_token))
}

/*
func SendLoginOtp(c echo.Context) error {
	reqParams := model.SendOtpReq{}
	if err := c.Bind(reqParams); err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	lang := c.Request().Header.Get("Accept-Language")
	res, err := repository.SendLoginOtp(reqParams, lang)	
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	return c.JSON(http.StatusOK, res)
}

func VerifyOtp(c echo.Context) error {
	authParams := repository.AuthUser{}
	if err := c.Bind(authParams); err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	lang := c.Request().Header.Get(``)
	repository.VerifyLoginOtp(authParams, lang)
	return nil
}*/
