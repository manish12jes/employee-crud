package repository

import (
	"errors"
	"strconv"

	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
)

func GetOrderHistory(suid, page, per_page, glossary_id string, params map[string]string) (*model.OrderHistoryResponse, int, error) {
	total := 0
	// validate parameters
	uid, err := strconv.Atoi(suid)
	if err != nil {
		return nil, total, errors.New("UID parameter is invalid")
	}

	if uid == 1 {
		return nil, total, errors.New("you don't have rights to access the endpoint")
	}

	ipage, err := strconv.Atoi(page)
	if err != nil {
		return nil, total, errors.New("page parameter is invalid")
	}

	iper_page, err := strconv.Atoi(per_page)
	if err != nil {
		return nil, total, errors.New("per_page parameter is invalid")
	}

	if glossary_id == "" || (glossary_id != "en" && glossary_id != "id") {
		return nil, total, errors.New("glossary_id parameter is invalid")
	}

	// set offset data
	offset := (ipage - 1) * iper_page

	orders, total, err := service.NewDBHandler().GetOrderHistory(uid, offset, iper_page, glossary_id, params)
	if err != nil {
		return nil, total, err
	}

	return orders, total, nil
}

func GetDetailOrder(suid, so_number, glossary_id string, params map[string]string) (*model.OrderDetailResponse, error) {
	// validate parameters
	uid, err := strconv.Atoi(suid)
	if err != nil {
		return nil, errors.New("UID parameter is invalid")
	}

	if glossary_id == "" || (glossary_id != "en" && glossary_id != "id") {
		return nil, errors.New("glossary_id parameter is invalid")
	}

	orders, err := service.NewDBHandler().GetDetailOrder(uid, so_number, glossary_id, params)
	if err != nil {
		return nil, err
	}

	return orders, nil
}

func GetInstructionPage(so_number string) (string, string, string, error) {

	payment_method_id, params, err := service.NewDBHandler().GetOrderData(so_number)

	if err != nil {
		return "", "", "", err
	}

	va_number := params["va_number"]
	biller_code := params["mandiri_biller_code"]
	template_page := ""

	if model.PAYMENT_BY_BANKTRANSFER_BCA == payment_method_id {
		template_page = model.TMPL_PAYMENT_INSTRUCTION_BCA_VA

	} else if model.PAYMENT_BY_MANDIRI_BILLPAYMENT == payment_method_id {
		template_page = model.TMPL_PAYMENT_INSTRUCTION_MANDIRI_VA

	} else if model.PAYMENT_BY_BANKTRANSFER_PERMATA == payment_method_id {
		template_page = model.TMPL_PAYMENT_INSTRUCTION_PERMATA_VA
	}

	return template_page, va_number, biller_code, nil
}

func GetThankyouPage(so_number string) (string, map[string]string, error) {

	payment_method_id, params, err := service.NewDBHandler().GetOrderData(so_number)

	if err != nil {
		return "", nil, err
	}

	template_page := ""

	if params["digital_type"] != "" {
		return getDigitalThankyouPage(payment_method_id, params["digital_type"]), params, nil
	}

	if model.PAYMENT_BY_BANKTRANSFER_BCA == payment_method_id {
		template_page = model.TMPL_THANKYOU_BCA_VA

	} else if model.PAYMENT_BY_MANDIRI_BILLPAYMENT == payment_method_id {
		template_page = model.TMPL_THANKYOU_MANDIRI_VA

	} else if model.PAYMENT_BY_BANKTRANSFER_PERMATA == payment_method_id {
		template_page = model.TMPL_THANKYOU_PERMATA_VA

	} else if model.PAYMENT_BY_DOKU_CC == payment_method_id || model.PAYMENT_BY_VERITRANS_CC == payment_method_id {
		template_page = model.TMPL_THANKYOU_CC

	} else if model.PAYMENT_BY_COD == payment_method_id {
		template_page = model.TMPL_THANKYOU_COD

	} else if model.PAYMENT_BY_GRATIS == payment_method_id {
		template_page = model.TMPL_THANKYOU_GRATIS

	} else if model.PAYMENT_BY_VT_INSTALLMENT == payment_method_id {
		template_page = model.TMPL_THANKYOU_CC_INS

	} else if model.PAYMENT_BY_NOBU_QR == payment_method_id || model.PAYMENT_BY_OVO == payment_method_id {
		template_page = model.TMPL_THANKYOU_OVO_PAYMENT
	} else if  model.PAYMENT_BY_MIDTRANS == payment_method_id{
		template_page = model.TMPL_THANKYOU_MIDTRANS_PAYMENT
	} else if  model.PAYMENT_BY_SHOPEEPAY == payment_method_id{
		template_page = model.TMPL_THANKYOU_SHOPEEPAY_PAYMENT
	}

	return template_page, params, nil
}

func getDigitalThankyouPage(paymentMethodID int, digitalType string) string {
	if digitalType == model.DIGITAL_PRODUCT_TYPE_PULSA {
		switch paymentMethodID {
		case model.PAYMENT_BY_BANKTRANSFER_BCA:
			return model.TMPL_THANKYOU_BCA_VA_PULSA
		case model.PAYMENT_BY_MANDIRI_BILLPAYMENT:
			return model.TMPL_THANKYOU_MANDIRI_VA_PULSA
		case model.PAYMENT_BY_BANKTRANSFER_PERMATA:
			return model.TMPL_THANKYOU_PERMATA_VA_PULSA
		case model.PAYMENT_BY_VERITRANS_CC:
		case model.PAYMENT_BY_DOKU_CC:
			return model.TMPL_THANKYOU_CC_PULSA
		}
	}

	return ""
}
