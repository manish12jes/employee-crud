package ovo

import (
	config "github.com/spf13/viper"
)

type (
	BalanceType string
	GrantType   string
	CallbackUrl string
)

const (
	accessTokenURI       = "/OVOSNAP/%s/access-token/b2b2c"
	systemTokenURI       = "/OVOSNAP/%s/access-token/b2b"
	balanceInquiryURI    = "/OVOSNAP/%s/balance-inquiry"
	singleUseTokenURI    = "/user/v1/oauth/token"
	debitHostToHostURI   = "/OVOSNAP/%s/debit/payment-host-to-host"
	debitStatusURI       = "/OVOSNAP/%s/debit/status"
	debitRefundURI       = "/OVOSNAP/%s/debit/refund"
	lookUpPhoneNumberURI = "/user/v2/account/lookup"
	accountBindingURI    = "/OVOSNAP/%s/oauth/account/registration-account-binding"
	accountUnBindingURI  = "/OVOSNAP/%s/oauth/account/registration-account-unbinding"

	DefaultChargeToken             = "OVO"
	BalanceTypeCash    BalanceType = "CASH"
	BalanceTypePoints  BalanceType = "POINTS"

	GrantTypeAuthCode     GrantType = "authorization_code"
	GrantTypeRefreshToken GrantType = "refresh_token"
	GrantTypeClientCred   GrantType = "client_credentials"
)

var (
	domainMap = map[string]string{
		"pos":          "/pos",                                             //POST
		"authenticate": "/loyalty-back/authentications",                    //POST
		"auth_status":  "/loyalty-back/authentications/:authentication_id", //GET
		"calc_points":  "/loyalty-back/customers/:customer_id/points",      //PUT
	}

	//ErrMessage : Ovo related error message
	ErrMessage = map[string]map[string]string{
		"ovo_unavailable_service": {
			"id": "Maaf, layanan OVO sedang tidak aktif, mohon mencoba beberapa saat lagi",
			"en": "Sorry, OVO Service currently not available, please try again in a moment",
		},
		"ovo_invalid_response": {
			"id": "Terjadi kesalahan pada layanan OVO",
			"en": "Cannot read OVO response",
		},
		"14": {"en": "Invalid Mobile Number / OVO ID"},
		"17": {"en": "InitiatePayment has been declined by user"},
		"25": {"en": "Ovo Request Not Found"},
		"26": {"en": "OVO Push to Pay Failed"},
		"40": {"en": "Transaction Failed"},
		"54": {"en": "Ovo Request Expired"},
		"56": {"en": "Card is blocked, unable to process card transaction"},
		"58": {"en": "Transaction Not Allowed"},
		"61": {"en": "Amount / count exceed limit set by Ovo"},
		"63": {"en": "Authentication Failed"},
		"64": {"en": "Ovo Account is blocked, unable to process transaction"},
		"65": {"en": "Transaction Failed, limit exceeded"},
		"67": {"en": "Transaction amount is less than the minimum limit set in Ovo"},
		"68": {"en": "Ovo Request timeout"},
		"73": {"en": "Transaction has been reversed"},
		"96": {"en": "Invalid Processing Code"},
		"ER": {"en": "Ovo System Failure"},
		"EB": {"en": "Ovo Request rejected"},
	}

	OVOAccountBindingCallbackURL = config.GetString(`ovowallet.binding_rediret_url`)
	OVOAccountUnBindingCallbackURL = config.GetString(`ovowallet.unbinding_rediret_url`)
	OVOAccountPaymentCallbackURL = config.GetString(`ovowallet.payment_rediret_url`)
)
