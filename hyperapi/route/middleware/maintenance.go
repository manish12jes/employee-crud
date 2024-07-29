package middleware

import (

	// "encoding/json"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/spf13/viper"
)

func CheckMaintenanceMode(next echo.HandlerFunc) echo.HandlerFunc { 
	return func(c echo.Context) error {
		if c.Request().URL.Path == `/auth/refreshtoken` {
			return next(c)
		}
		clientVersion, _ := c.Get("ClientVersion").(string)
		isLower, _ := helper.IsVersionLower(clientVersion, model.ONLINE_REVAMP_VERSION)
		
		if viper.GetString(`under_maintenance`) == `1` && isLower {
			lang := c.Request().Header.Get("Accept-Language")
			msg := `Application is under maintenance, please try again later`
			if lang == `` {
				lang = `id`
				msg = `Aplikasi sedang dalam pengembangan, mohon coba lagi secara berkala.`
			}
			component.NewAppError(503, msg, c)
			return nil
		}
		return next(c)
	}
}