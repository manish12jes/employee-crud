package middleware

import (
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/dgrijalva/jwt-go"
	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/model"
	config "github.com/spf13/viper"
)

const Bearer = "Bearer"

func JWTAuth(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		auth := c.Request().Header.Get("Authorization")
		deliveryMode := c.Request().Header.Get("delivery_mode")
		loginMode := c.Request().Header.Get("login_flow")
		if loginMode == `` {
			loginMode = `online`
		}
		c.Set("DeliveryMode", deliveryMode)
		c.Set("LoginMode", loginMode)
		l := len(Bearer)
		if strings.HasPrefix(c.Request().URL.Path, "/auth/") &&
			!(strings.HasSuffix(c.Request().URL.Path, model.AUTH_REFRESH) ||
				strings.HasSuffix(c.Request().URL.Path, model.AUTH_FORGOTPASSWORD) ||
				strings.HasSuffix(c.Request().URL.Path, model.AUTH_CHANGEPASSWORD)) &&
			len(auth) < l+1 { //this condition to allow authorization header at endpoint auth/*, this is usefull for mergeCart purpose
			next(c)
		} else if c.Request().URL.Path == `/payment/notification/vt` {
			next(c)
		} else if c.Request().URL.Path == `/payment/notification/doku` {
			next(c)
		} else if c.Request().URL.Path == `/payment/notification/nobuqr` {
			next(c)
		} else if c.Request().URL.Path == `/payment/notification/midtrans` {
			next(c)
		} else if c.Request().URL.Path == `/payment/notification/shopeepay` {
			next(c)
		} else if c.Request().URL.Path == `/payment/callback` {
			next(c)
		} else if strings.HasPrefix(c.Request().URL.Path, `/payment/bca-va/v1.0/`) {
			return next(c)
		}else if strings.HasPrefix(c.Request().URL.Path, `/pages/`) {
			return next(c)
		} else if strings.HasPrefix(c.Request().URL.Path, `/deeplink/`) {
			return next(c)
		} else {

			// check authorization
			if len(auth) > l+1 && auth[:l] == Bearer {
				t, err := jwt.ParseWithClaims(auth[l+1:], &model.CustomClaims{}, func(token *jwt.Token) (interface{}, error) {
					// Always check the signing method
					if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
						return nil, fmt.Errorf("Unexpected signing method: %v", token.Header["alg"])
					}

					// Return the key for validation
					return []byte(config.GetString("jwt_signature")), nil
				})

				// validate the token then save the data into context
				// when not valid but refresh token the process will continue

				if (err == nil && t.Valid) || (!t.Valid && strings.HasSuffix(c.Request().URL.Path, model.AUTH_REFRESH)) {
					// Store token claims in iris.Context
					claims := t.Claims.(*model.CustomClaims)

					//@TO-DO: extra uid filter for several router/endpoint
					// validate claims, if something wrong then return error
					if config.GetString("clients."+claims.ClientID) == "" || config.GetString("clients."+claims.ClientID) != claims.ClientSecret {
						err := errors.New("client_id or client_secret in bearer token is not valid")
						component.NewAppError(422, err.Error(), c)
						return echo.NewHTTPError(http.StatusUnprocessableEntity, err.Error())

					}

					c.Set("UID", claims.UID)
					c.Set("DeviceID", claims.DeviceID)
					c.Set("ClientID", claims.ClientID)
					c.Set("ClientSecret", claims.ClientSecret)
					c.Set("ClientVersion", claims.ClientVersion)

					// set the raw of token to refreshtoken
					if strings.HasSuffix(c.Request().URL.Path, model.AUTH_REFRESH) {
						c.Set("raw_token", t.Raw)
					}

					next(c)

				} else {

					if strings.Contains(err.Error(), "expired") {
						component.NewAppError(http.StatusMethodNotAllowed, err.Error(), c)
						return echo.NewHTTPError(http.StatusMethodNotAllowed, err.Error())
					} else {
						component.NewAppError(http.StatusUnauthorized, c.Request().URL.Path+" is not authorized for you", c)
						return echo.NewHTTPError(http.StatusUnauthorized, c.Request().URL.Path+" is not authorized for you")
					}
				}
			} else {
				component.NewAppError(http.StatusBadRequest, "'Authorization' header data is not well-formatted.", c)
				return echo.NewHTTPError(http.StatusBadRequest, "'Authorization' header data is not well-formatted.")
			}
		}
		return nil
	}
}
