package model

import (
	"database/sql"
	"time"
)

// html templates name for static page and email templates
const (
	PAGE_SHOPPINGGUIDE    = "shoppingguide"
	PAGE_FAQ              = "faq"
	PAGE_ABOUTUS          = "aboutus"
	PAGE_TERMSCONDITION   = "terms"
	PAGE_PRIVACYPOLICY    = "privacypolicy"
	PAGE_OVOPAYMENT_GUIDE = "ovoguide"
	PAGE_SIGNUP_TERM_CONDITION = "signuptermcondition"
	PAGE_DELETEDATAREQUEST = "deletedatarequest"
	PAGE_BCAPAYMENT_GUIDE  = "bcaguide"

	TMPL_SHOPPINGGUIDE  = "help_shopping_guide"
	TMPL_FAQ            = "help_faq"
	TMPL_ABOUTUS        = "help_about_us"
	TMPL_TERMSCONDITION = "help_terms"
	TMPL_PRIVACYPOLICY  = "help_privacy_policy"
	TMPL_DELETEDATAREQUEST  = "delete_data_request"

	TMPL_PAYMENT_INSTRUCTION_BCA_VA     = "payment_instruction_bca_va"
	TMPL_PAYMENT_INSTRUCTION_MANDIRI_VA = "payment_instruction_mandiri_va"
	TMPL_PAYMENT_INSTRUCTION_PERMATA_VA = "payment_instruction_permata_va"

	TMPL_THANKYOU_BCA_VA     = "thank_you_page_bca_va"
	TMPL_THANKYOU_MANDIRI_VA = "thank_you_page_mandiri_bill_payment"
	TMPL_THANKYOU_PERMATA_VA = "thank_you_page_permata_va"
	TMPL_THANKYOU_CC         = "thank_you_page_cc"
	TMPL_THANKYOU_CC_INS     = "thank_you_page_cc_ins"
	TMPL_THANKYOU_COD        = "thank_you_page_cod"
	TMPL_THANKYOU_GRATIS     = "thank_you_page_gratis"

	TMPL_THANKYOU_BCA_VA_PULSA     = "thank_you_page_bca_va_pulsa"
	TMPL_THANKYOU_MANDIRI_VA_PULSA = "thank_you_page_mandiri_bill_payment_pulsa"
	TMPL_THANKYOU_PERMATA_VA_PULSA = "thank_you_page_permata_va_pulsa"
	TMPL_THANKYOU_CC_PULSA         = "thank_you_page_cc_pulsa"

	TMPL_EMAIL_HEADER                = "hyper_header"
	TMPL_EMAIL_FOOTER                = "hyper_footer"
	TMPL_EMAIL_FORGOT_PASSWORD       = "hyper_forgot_password"
	TMPL_EMAIL_NOTIFICATION_REGISTER = "hyper_notification_register"

	TMPL_OVOPAYMENT_GUIDE     = "payment_instruction_ovo"
	TMPL_THANKYOU_OVO_PAYMENT = "thank_you_page_ovo"
	TMPL_NEW_MEMBER_PROMO_DISCLAIMER = "promo_new_member_disclaimer"
	TMPL_SIGNUP_TERM_CONDITION = "signup_term_condition"
	TMPL_THANKYOU_MIDTRANS_PAYMENT = "thank_you_page_midtrans"
	TMPL_THANKYOU_SHOPEEPAY_PAYMENT = "thank_you_page_shopeepay"
	TMPL_STATIC_PAGES = "static_page"
)

// variable tenplate content
const (
	VAR_HEADER_TEXT     = "[HEADER_TEXT]"
	VAR_VA_NUMBER       = "[VA_NUMBER]"
	VAR_BILLER_CODE     = "[BILLER_CODE]"
	VAR_TOTAL_PAYMENT   = "[TOTAL_PAYMENT]"
	VAR_SO_NUMBER       = "[SO_NUMBER]"
	VAR_PAYMENT_METHOD  = "[PAYMENT_METHOD]"
	VAR_PAYMENT_STATUS  = "[PAYMENT_STATUS]"
	VAR_EXPIRED_DATE    = "[EXPIRED_DATE]"
	VAR_TENOR           = "[TENOR]"
	VAR_BANK_NAME       = "[BANK_NAME]"
	VAR_VA_COMPANY_CODE = "[VA_COMPANY_CODE]"

	VAR_LINK_RESET = "[LINK]"
	VAR_USERNAME   = "[USERNAME]"

	VAR_CDN_URL = "[CDN_URL]"

	VAR_DIGITAL_NUMBER  = "[DIGITAL_NUMBER]"
	VAR_DIGITAL_TITLE   = "[DIGITAL_TITLE]"
	VAR_DIGITAL_NOMINAL = "[DIGITAL_NOMINAL]"
	VAR_STATIC_CONTENT = "[STATIC_CONTENT]"
)

type StaticPage struct {
	Id 					string 					`json:"id"`
	Title 				string 					`json:"title"`
	Content 			string 					`json:"content"`
	Path 				string 					`json:"path"`
	Language			string					`json:"language"`
	Sequence			sql.NullString			`json:"sequence"`
	Image				sql.NullString			`json:"image"`
	CreatedTime 		*time.Time  			`json:"created_time"`
}