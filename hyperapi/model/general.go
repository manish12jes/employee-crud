// all struct is following jsonapi.org
package model

const (
	DATE_LAYOUT = "2006-01-02 15:04:05"
)

const (
	MINIMUM_VERSION_CHECKOUT_REVIEW_PICKUP         = "2.1"
	MINIMUM_VERSION_PAYMENT_METHODS_INSTALLMENT    = "2.2.28"
	MINIMUM_VERSION_PAYMENT_METHODS_BCA_VA_ANDROID = "2.3.30"
	MINIMUM_VERSION_PAYMENT_METHODS_BCA_VA_IOS     = "2.3.0"
	MINIMUM_VERSION_PAYMENT_METHODS_OVO            = "2.5.0"
	MINIMUM_VERSION_EXPRESS_STORE                  = "2.7.0"
	MINIMUM_VERSION_PAYMENT_METHODS_NOBU_QRIS      = "2.8.9"
	MINIMUM_VERSION_PAYMENT_METHODS_MIDTRANS       = "3.0.7"
	MINIMUM_VERSION_PAYMENT_METHODS_SHOPEEPAY      = "3.1.0"
	//@TODO:UPDATE ACTUAL FLASH SALE VERSION
	ONLINE_REVAMP_VERSION 		                   = "4.0.0"
)

type SuccessResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Status  string `json:"status"`
			Title   string `json:"title"`
			Message string `json:"message"`
			OtpResendTimer string `json:"resend_otp_timer,omitempty"`
		} `json:"attributes"`
	} `json:"data"`
}

// data structure for general item data
type ItemData struct {
	Type string `json:"type"`
	ID   string `json:"id"`
}

type UniqStore struct {
	ID string `json:"id"`
}

type InitResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title           string      `json:"title"`
			GlossaryVersion string      `json:"glossary_version"`
			UniqStore       			[]UniqStore `json:"uniq_store,omitempty"`
			PrivacyPolicyVersion 		string `json:"privacy_policy_version,omitempty"`
			WhatsappOtp 				string `json:"whatsapp_otp,omitempty"`
			HicardLink 					string `json:"hicard_link,omitempty"`
			Environment 				string `json:"environment,omitempty"`
			GoogleLogin 				string `json:"google_login_enabled,omitempty"`
			FbLogin 					string `json:"fb_login_enabled,omitempty"`
			AppleLogin 					string `json:"apple_login_enabled,omitempty"`
		} `json:"attributes"`
		Relationships struct {
			AppVersion struct {
				Data []ItemData `json:"data,omitempty"`
			} `json:"app_version,omitempty"`
			StaticImages struct {
				Data []ItemData `json:"data,omitempty"`
			} `json:"static_images,omitempty"`
			LocalizationList struct {
				Data []ItemData `json:"data,omitempty"`
			} `json:"localization_list,omitempty"`
			LocalizationGlossary struct {
				Data []ItemData `json:"data,omitempty"`
			} `json:"localization_glossary,omitempty"`
			SurveyList struct {
				Data []ItemData `json:"data,omitempty"`
			} `json:"survey_list,omitempty"`
			StaticPageEn struct {
				Data []ItemData `json:"data,omitempty"`
			} `json:"static_page_en,omitempty"`
			StaticPageId struct {
				Data []ItemData `json:"data,omitempty"`
			} `json:"static_page_id,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []DataInitIncluded `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type DataInitIncluded struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		Platform    string            `json:"platform,omitempty"`
		Version     string            `json:"version,omitempty"`
		ForceUpdate string            `json:"force_update,omitempty"`
		NeedUpdate  string            `json:"need_update,omitempty"`
		Title       string            `json:"title,omitempty"`
		Message     string            `json:"message,omitempty"`
		Small       string            `json:"small,omitempty"`
		Medium      string            `json:"medium,omitempty"`
		High        string            `json:"high,omitempty"`
		Url 		string 			  `json:"url,omitempty"`
		Image 		string 			  `json:"image,omitempty"`
		Data        map[string]string `json:"data,omitempty"`
	} `json:"attributes"`
}

type GlossaryResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			GlossaryVersion string            `json:"glossary_version"`
			Data            map[string]string `json:"data"`
		} `json:"attributes"`
	} `json:"data"`
	Links struct {
		Self string `json:"self"`
	} `json:"links"`
}

type AddressResponse struct {
	Links HistoryLinks `json:"links"`
	Data  struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title string `json:"title"`
		} `json:"attributes"`
		Relationships struct {
			ShippingAddress struct {
				Data []ItemData `json:"data"`
			} `json:"shipping_addresses,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []DataIncludedAddress `json:"included"`
}

type DataIncludedAddress struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		Type        string `json:"address_type"`
		Label       string `json:"address_label"`
		Fullname    string `json:"fullname"`
		Address     string `json:"address"`
		Number      string `json:"address_number"`
		Note        string `json:"address_note"`
		Latitude    string `json:"latitude"`
		Longitude   string `json:"longitude"`
		Phone       string `json:"phone"`
		IsNearStore string `json:"fg_reachable,omitempty"`
	} `json:"attributes"`
}

type Links struct {
	Self string `json:"self,omitempty"`
}

type Pricing struct {
	Currency       string `json:"currency,omitempty"`
	BasePrice      string `json:"base_price,omitempty"`
	Discount       string `json:"discount,omitempty"`
	EffectivePrice string `json:"effective_price,omitempty"`
	SubTotal       string `json:"sub_total,omitempty"`
	ShippingCost   string `json:"shipping_cost,omitempty"`
	ConvenienceFee string `json:"convenience_fee,omitempty"`
	TotalPrice     string `json:"total_price,omitempty"`
	ServiceFee 	   string `json:"service_fee,omitempty"`
	Tax            string `json:"tax,omitempty"`
	PriceTag       string `json:"price_tag,omitempty"`
	PulsaValue     string `json:"pulsa_value,omitempty"`
	PulsaVoucher   string `json:"pulsa_voucher,omitempty"`
}

type FreeShipping struct {
	Minimal string `json:"minimal"`
	Text    string `json:"text"`
}

type HistoryLinks struct {
	Self  *string `json:"self"`
	Next  *string `json:"next"`
	Prev  *string `json:"prev"`
	First *string `json:"first"`
	Last  *string `json:"last"`
}

type UpdateAddressResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Type        string `json:"address_type"`
			Label       string `json:"address_label"`
			Fullname    string `json:"fullname"`
			Address     string `json:"address"`
			Number      string `json:"address_number"`
			Note        string `json:"address_note"`
			Latitude    string `json:"latitude"`
			Longitude   string `json:"longitude"`
			Phone       string `json:"phone"`
			IsNearStore string `json:"fg_reachable,omitempty"`
		} `json:"attributes"`
	} `json:"data"`
	Links Links `json:"links"`
}
