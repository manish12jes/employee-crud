package component

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
)

type AppError struct {
	Errors []DetailErrors `json:"errors"`
}

type DetailErrors struct {
	ID     string `json:"id"`
	Status int    `json:"status"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

func NewAppSuccess(status int, message string) *model.SuccessResponse {
	res := &model.SuccessResponse{}
	res.Data.Type = "success"
	res.Data.ID = helper.RandomString(10)
	res.Data.Attributes.Status = strconv.Itoa(status)
	res.Data.Attributes.Title = "Success"
	res.Data.Attributes.Message = message

	return res
}

func NewAppError(status int, message string, c echo.Context) {
	var tmpX []DetailErrors
	var title string
	// title := http.StatusText(status)
	// if title == "" {
	// 	title = message
	// }
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId == "en" {
		title = "Error"
	} else {
		title = "Terjadi Kesalahan"
	}

	errX := DetailErrors{
		ID:     helper.RandomString(10),
		Status: status,
		Title:  title,
		Detail: message,
	}

	tmpX = append(tmpX, errX)
	err := AppError{
		tmpX,
	}

	c.JSON(status, err)
}

func NewAppErrorCreateRequestOrder(status int, title, message string, c echo.Context) {
	var tmpX []DetailErrors

	if title == `` {
		title = http.StatusText(status)
	}

	errX := DetailErrors{
		ID:     helper.RandomString(10),
		Status: status,
		Title:  title,
		Detail: message,
	}

	tmpX = append(tmpX, errX)
	err := AppError{
		tmpX,
	}

	c.JSON(status, err)
}

func AppErrorOvoWallet(status int, field, lang string, c echo.Context) {
	var tmpX []DetailErrors
	redisClient := RedisClient("master")
	if lang == "" {
		lang = "id"
	}
	key := `hyper_glossaries_err_` + lang
	title, _ := redisClient.HGet(key, field).Result()
	message, _ := redisClient.HGet(key, field + "_msg").Result()
	

	errX := DetailErrors{
		ID:     helper.RandomString(10),
		Status: status,
		Title:  title,
		Detail: message,
	}

	tmpX = append(tmpX, errX)
	err := AppError{
		tmpX,
	}

	c.JSON(status, err)
}
