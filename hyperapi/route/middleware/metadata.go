package middleware

import (
	"github.com/labstack/echo"

	"strconv"
	"time"
)

// to be able to alter respond we need to delay json serialization in handler and do it here instead
// for now lets have it like this, candidates: { meta: { api_version: , node: , time: , latency:  }
func MetadataMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		c.Set("request_time", time.Now())
		next(c)

		incl_meta := c.QueryParam("meta")
		if len(incl_meta) > 0 {
			b, err := strconv.ParseBool(incl_meta)
			if err == nil && b {
				request_time := c.Get("request_time").(time.Time)
				respond_latency := time.Since(request_time)
				c.Request().Header.Set("X-Request-Time", request_time.Format("2006-01-02 15:04:05"))
				c.Request().Header.Set("X-Request-Latency", respond_latency.String())
			} // we just ignore the opposite and info nothing
		}
		return nil
	}
}
