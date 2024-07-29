package middleware

import (

	// "encoding/json"
	"net/http"
	"strings"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
)

const (
	APP_VND_JSON_HEADER       = "application/vnd.api+json"
	APP_FORM_HEADER           = "application/x-www-form-urlencoded"
	APP_FORM_MULTIPART_HEADER = "multipart/form-data"
)

func Bind(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		c.Request().URL.Scheme = c.Scheme()
		c.Request().URL.Host = c.Request().Host

		ct := c.Request().Header.Get("Content-Type")
		if c.Request().URL.Path == `/payment/notification/vt` {
			c.Request().Header.Set("Content-Type", "application/json")
			return next(c)
		}

		if c.Request().URL.Path == `/payment/notification/nobuqr` {
			c.Request().Header.Set("Content-Type", "application/json")
			return next(c)
		}
		if c.Request().URL.Path == `/payment/notification/midtrans` || c.Request().URL.Path == `/payment/notification/shopeepay` {
			c.Request().Header.Set("Content-Type", "application/json")
			return next(c)
		}

		if c.Request().URL.Path == `/payment/notification/doku` {
			c.Request().Header.Set("Content-Type", "application/x-www-form-urlencoded")
			return next(c)
		}

		if c.Request().URL.Path == `/payment/callback` {
			return next(c)
		}
		if c.Request().URL.Path == `/auth/deeplink/forget_password` {
			return next(c)
		}
		
		if strings.HasPrefix(c.Request().URL.Path, `/deeplink/`) {
			return next(c)
		}

		if c.Request().URL.Path == `/payment/ovowallet` {
			c.Request().Header.Set("Content-Type", "application/json")
			return next(c)
		}
		if strings.HasPrefix(c.Request().URL.Path, `/payment/bca-va/v1.0/`) {
			c.Request().Header.Set("Content-Type", "application/json")
			return next(c)
		}
		if strings.HasPrefix(c.Request().URL.Path, `/pages/`) {
			return next(c)
		}

		if strings.HasPrefix(ct, APP_VND_JSON_HEADER) {
			c.Request().Header.Set("Content-Type", "application/json")
			return next(c)
		}

		if strings.HasPrefix(ct, APP_FORM_HEADER) || strings.HasPrefix(ct, APP_FORM_MULTIPART_HEADER) {
			return next(c)
		}

		// set json response in iris map
		status := http.StatusUnsupportedMediaType
		component.NewAppError(status, http.StatusText(status), c)
		return nil
	}
}
