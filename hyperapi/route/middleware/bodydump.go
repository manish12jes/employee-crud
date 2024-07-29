package middleware

import (
	"fmt"
	"strings"

	"github.com/labstack/echo"
)

func BodyDumpSkipper(c echo.Context) bool {
	restrictredPath := []string{"pages/help", "/categories/", "/addresses", "/localization", "/products/", "pages/", "/init", "/members/"}
	path := c.Request().URL.Path
	for _, p := range restrictredPath {
		if strings.Contains(path, p) {
			return true
		}
	}
	return false
}

func BodyDumpHandler(c echo.Context, req, res []byte) {
	fmt.Println("{Request:[Path: ", c.Request().URL.Path, " payload : ", string(req), "]}")
	fmt.Println("{Response:[Path: ", c.Request().URL.Path, " payload : ", string(res), "]}")
}
