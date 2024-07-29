package controller

import (
	"errors"
	"io/ioutil"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/repository"
	config "github.com/spf13/viper"
)

func StaticPages(c echo.Context) error {

	pages_type := c.Param("pages_type")
	template_page := ""

	if model.PAGE_SHOPPINGGUIDE == pages_type {
		template_page = model.TMPL_SHOPPINGGUIDE

	} else if model.PAGE_FAQ == pages_type {
		template_page = model.TMPL_FAQ

	} else if model.PAGE_ABOUTUS == pages_type {
		template_page = model.TMPL_ABOUTUS

	} else if model.PAGE_TERMSCONDITION == pages_type {
		template_page = model.TMPL_TERMSCONDITION

	} else if model.PAGE_PRIVACYPOLICY == pages_type {
		template_page = model.TMPL_PRIVACYPOLICY

	} else if model.PAGE_BCAPAYMENT_GUIDE == pages_type {
		template_page = model.TMPL_PAYMENT_INSTRUCTION_BCA_VA
	} else if model.PAGE_OVOPAYMENT_GUIDE == pages_type {
		template_page = model.TMPL_OVOPAYMENT_GUIDE
	} else if model.PROMO_NEW_MEMBER_DISCLAIMER == pages_type {
		template_page = model.TMPL_NEW_MEMBER_PROMO_DISCLAIMER
	} else if model.PAGE_SIGNUP_TERM_CONDITION == pages_type {
		template_page = model.TMPL_SIGNUP_TERM_CONDITION
	} else if model.PAGE_DELETEDATAREQUEST == pages_type {
		template_page = model.TMPL_DELETEDATAREQUEST
	}

	content := GetContentPage(c, template_page)
	content = strings.Replace(content, model.VAR_CDN_URL, config.GetString("urls.cdn_url"), -1)

	return c.HTML(http.StatusOK, content)
}

func GetInstructionPages(c echo.Context) error {

	so_number := c.Param("so_number")

	if !helper.IsAlNum(so_number) {
		component.NewAppError(422, errors.New("Invalid So Number").Error(), c)
		return nil
	}

	template_page, va_number, biller_code, err := repository.GetInstructionPage(so_number)
	if err != nil {
		component.NewAppError(404, err.Error(), c)
		return nil
	}

	content := GetContentPage(c, template_page)

	content = strings.Replace(content, model.VAR_VA_NUMBER, va_number, -1)
	content = strings.Replace(content, model.VAR_BILLER_CODE, biller_code, -1)
	content = strings.Replace(content, model.VAR_CDN_URL, config.GetString("urls.cdn_url"), -1)
	content = strings.Replace(content, model.VAR_VA_COMPANY_CODE, model.VA_COMPANY_CODE, -1)

	return c.HTML(http.StatusOK, content)
}

func GetThankyouPages(c echo.Context) error {

	so_number := c.Param("so_number")

	if !helper.IsAlNum(so_number) {
		component.NewAppError(422, errors.New("Invalid So Number").Error(), c)
		return nil
	}

	template_page, params, err := repository.GetThankyouPage(so_number)
	if err != nil {
		component.NewAppError(404, err.Error(), c)
		return nil
	}

	content := GetContentPage(c, template_page)
	headerText := getHeaderText(c, params)
	FloatPrice, _ := strconv.ParseInt(params["total"], 10, 64)
	content = strings.Replace(content, model.VAR_HEADER_TEXT, headerText, -1)
	content = strings.Replace(content, model.VAR_VA_NUMBER, params["va_number"], -1)
	content = strings.Replace(content, model.VAR_BILLER_CODE, params["mandiri_biller_code"], -1)
	content = strings.Replace(content, model.VAR_TOTAL_PAYMENT, helper.PriceFormatWithPrefix(FloatPrice), -1)
	content = strings.Replace(content, model.VAR_SO_NUMBER, so_number, -1)
	content = strings.Replace(content, model.VAR_PAYMENT_METHOD, params["payment_method"], -1)
	content = strings.Replace(content, model.VAR_PAYMENT_STATUS, params["payment_status"], -1)
	content = strings.Replace(content, model.VAR_EXPIRED_DATE, params["expiration_date"], -1)
	content = strings.Replace(content, model.VAR_CDN_URL, config.GetString("urls.cdn_url"), -1)
	content = strings.Replace(content, model.VAR_TENOR, params["tenor"], -1)
	content = strings.Replace(content, model.VAR_BANK_NAME, params["bank_name"], -1)
	content = strings.Replace(content, model.VAR_VA_COMPANY_CODE, model.VA_COMPANY_CODE, -1)

	//SET DIGITAL CONTENT
	content = strings.Replace(content, model.VAR_DIGITAL_NUMBER, params["digital_number"], -1)
	content = strings.Replace(content, model.VAR_DIGITAL_TITLE, params["digital_title"], -1)
	content = strings.Replace(content, model.VAR_DIGITAL_NOMINAL, params["digital_nominal"], -1)

	return c.HTML(http.StatusOK, content)
}

func getHeaderText(c echo.Context, params map[string]string) string {
	lang := "id"
	if c.Request().Header.Get("Accept-Language") == "en" {
                lang = "en"
        }
	storeType := params["store_type"]
	pickup := params["fg_cnc"]
	out := "Mohon menunggu, kami akan mengirim pesanan Anda sesuai waktu dan tempat yang Anda pilih."
	if lang == "en" {
		if pickup == "1" {
			switch storeType {
				case model.STORE_TYPE_EXPRESS, model.STORE_TYPE_PRIMO:
					out = "Your order will be ready for pick up in 1 hour, please make a pick at the store you choose"
				case model.STORE_TYPE_NEXTDAY:
					out = "Your order is being processed, please do pick up tomorrow at the store you choose starting at 10:00 to 21:00"
			}
		} else {
			switch storeType {
				case model.STORE_TYPE_EXPRESS, model.STORE_TYPE_PRIMO:
					out = "Please wait, we will immediately send your order to the address you entered"
				case model.STORE_TYPE_NEXTDAY:
					out = "Your order is being processed and we will send it tomorrow at 14.00 - 20.00"
			}
		}
	} else {
		if pickup == "1" {
			switch storeType {
				case model.STORE_TYPE_EXPRESS, model.STORE_TYPE_PRIMO:
					out = "Pesanan anda akan siap di ambil 1 jam lagi, silahkan lakukan pengambilan di toko yang anda pilih"
				case model.STORE_TYPE_NEXTDAY:
					out = "Pesanan anda sedang kami proses, silahkan lakukan pengambilan besok di toko yang anda pilih mulai pukul 10.00 – 21.00"
			}
		} else {
			switch storeType {
				case model.STORE_TYPE_EXPRESS, model.STORE_TYPE_PRIMO:
					out = "Mohon menunggu, kami akan segera mengirim orderan anda ke alamat yang anda masukkan"
				case model.STORE_TYPE_NEXTDAY:
					out = "Pesanan anda sedang kami proses dan akan kami kirim besok pukul 14.00 – 20.00"
			}
		}
	}
	return out
}

func GetContentPage(c echo.Context, template_page string) string {

	langPath := "id"
	if c.Request().Header.Get("Accept-Language") == "en" {
		langPath = "en"
	}

	//get html file
	out, err := readFile(template_page, langPath)
	if err != nil {
		if langPath != "id" {
			// force attempt bahasa
			out2, err2 := readFile(template_page, "id")
			if err2 == nil {
				return out2
			}
		}
		component.NewAppError(422, err.Error(), c)
		return ""
	}

	return out
}

func readFile(template, locale string) (string, error) {
	var path string
	templatePath := config.GetString("directory.static_pages")
	if locale != ``{
		path, _ = filepath.Abs(templatePath + template + "_" + locale + ".html")
	}else{
		path, _ = filepath.Abs(templatePath + template + ".html")
	}
	
	f, err := ioutil.ReadFile(path)
	return string(f), err
}

func StaticPageV2(c echo.Context) error {
	id := c.Param("id")
	template_page := model.TMPL_STATIC_PAGES
	page, err := repository.GetStaticPage(id)
	if err != nil {
		component.NewAppError(404, err.Error(), c)
	}
	templateContent, err := readFile(template_page, ``)
	if err != nil {
		component.NewAppError(422, err.Error(), c)
	}
	content := strings.Replace(templateContent, model.VAR_STATIC_CONTENT, page.Content, -1)
	return c.HTML(http.StatusOK, content)
}