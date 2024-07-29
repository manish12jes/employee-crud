package model

import (
	"time"

	"github.com/dgrijalva/jwt-go"
	"gopkg.in/mgo.v2/bson"
)

const (
	ANONYMOUS_USER_ID = "1"

	AUTH_REGISTER       = "register"
	AUTH_ANONYMOUS      = "anonymouslogin"
	AUTH_LOGIN          = "login"
	AUTH_LOGOUT         = "logout"
	AUTH_FACEBOOK       = "fb"
	AUTH_GOOGLE         = "google"
	AUTH_APPLE          = "apple"
	AUTH_REFRESH        = "refreshtoken"
	AUTH_FORGOTPASSWORD = "forgotpassword"
	AUTH_CHANGEPASSWORD = "changepassword"
	AUTH_SET_OTP        = "setotp"
	AUTH_SEND_OTP       = "sendotp"
	AUTH_LOGINOTP       = "loginotp"
	AUTH_VERIFYLOGINOTP = "verifyloginotp"

	STATUS_OTP_REGISTER = "register"
	STATUS_OTP_FORGOT   = "changepass"
	STATUS_OTP_CHANGE   = "changephone"
	STATUS_OTP_ADD      = "addphone"

	AUTH_URL_FB     = "https://graph.facebook.com/me?fields=id,name,email,birthday,gender&access_token=%s"
	AUTH_URL_GOOGLE = "https://www.googleapis.com/oauth2/v3/tokeninfo?id_token=%s"

	ADDR_TYPE_HYPER = 5
)

type User struct {
	ID                        int    `json:"id,omitempty"`
	Name                      string `json:"name"`
	Email                     string `json:"email"`
	Gender                    string `json:"gender"`
	Birthday                  string `json:"birthday"`
	Password                  string `json:"passwd,omitempty"`
	Status                    int    `json:"status,omitempty"`
	News                      int    `json:"newsletter,omitempty"`
	CreatedTime               string `json:"created_time,omitempty"`
	Source                    string `json:"source,omitempty"`
	Phone                     string `json:"phone,omitempty"`
	Fg_status                 int    `json:"fg_status,omitempty"`
	OldPassword               string `json:"old_password,omitempty"`
	NewPassword               string `json:"new_password,omitempty"`
	Survey                    string `json:"survey,omitempty"`
	RegisterViaPhone          string `json:"register_via_phone,omitempty"`
	OldEmail                  string `json:"old_email,omitempty"`
	OldPhone                  string `json:"old_phone,omitempty"`
	OvoID                     string `json:"ovo_id"` // ovo wallet account phone number
	OvoVerified               string `json:"ovo_verified"`
	NationalId                string `json:"national_id,omitempty"`
	MemberShipLocationId      int64  `json:"membership_location_id,omitempty"`
	Ranking                   int64  `json:"ranking"`
	PrivacyPolicyVersion      string `json:"privacy_policy_version,omitempty"`
	PrivacyPolicyTime         string `json:"privacy_policy_accept_time,omitempty"`
	OvoWalletBindStatus       string `json:"ovo_wallet_bind_status,omitempty"` // ovo wallet account bind status
	OvoWalletAccessToken      string `json:"ovo_wallet_access_token,omitempty"`
	OvoWalletRefreshToken     string `json:"ovo_wallet_refresh_token,omitempty"`
	OvoWalletLinkageToken     string `json:"ovo_wallet_linkage_token,omitempty"`
	OvoWalletTokenUpdatedTime string `json:"ovo_wallet_token_updated_time,omitempty"`
	OvoWalletIlp			  string `json:"ovo_wallet_ilp,omitempty"`
	LastLogin				  time.Time	`json:"last_login,omitempty"`
}

type DataToken struct {
	UID           string `json:"uid"`
	DeviceID      string `json:"device_id"`
	ClientID      string `json:"client_id"`
	ClientSecret  string `json:"client_secret"`
	ClientVersion string `json:"client_version"`
}

type SurveyList struct {
	ID   int    `json:"id"`
	Text string `json:"text"`
}

type CustomClaims struct {
	UID           string `json:"uid"`
	DeviceID      string `json:"device_id"`
	ClientID      string `json:"client_id"`
	ClientSecret  string `json:"client_secret"`
	ClientVersion string `json:"client_version"`
	jwt.StandardClaims
}

type Address struct {
	Data struct {
		Attributes AddressAttributes `json:"attributes"`
	} `json:"data"`
}

type AddressAttributes struct {
	Label       string `json:"address_label"`
	Type        string `json:"address_type"`
	Fullname    string `json:"fullname"`
	Address     string `json:"address"`
	Number      string `json:"address_number"`
	Note        string `json:"address_note,omitempty"`
	Latitude    string `json:"latitude"`
	Longitude   string `json:"longitude"`
	Phone       string `json:"phone"`
	Zip         string `json:"zip"`
	Id          string `json:"id,omitempty"`
	Country     string `json:"country,omitempty"`
	Province    string `json:"province,omitempty"`
	City        string `json:"city,omitempty"`
	District    string `json:"district,omitempty"`
	IsNearStore string `json:"fg_reachable,omitempty"`
}

type CustomerAddresses struct {
	Id            int    `gorm:"primary_key" json:"id"`
	CustomerId    int    `json:"customer_id"`
	FgType        int    `json:"fg_type"`
	FgDefault     int    `json:"fg_default"`
	AddressLabel  string `json:"address_label"`
	Fullname      string `json:"fullname"`
	Address       string `json:"address"`
	AddressNumber string `json:"address_number"`
	AddressNote   string `json:"address_note"`
	Latitude      string `json:"latitude"`
	Longitude     string `json:"longitude"`
	MobileNumber  string `json:"phone"`
	Zipcode       string `json:"zip,omitempty"`
	CreatedTime   string `json:"created_time,omitempty"`
	ModifiedTime  string `json:"modified_time,omitempty"`
	CountryId     string `json:"country,omitempty"`
	ProvinceId    string `json:"province,omitempty"`
	CityId        string `json:"city,omitempty"`
	DistrictId    string `json:"district,omitempty"`
}

type AuthResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Email                string `json:"email"`
			Phone                string `json:"phone"`
			Name                 string `json:"name"`
			Gender               string `json:"gender"`
			Birthday             string `json:"birthday"`
			DeviceID             string `json:"device_id,omitempty"`
			UID                  string `json:"uid,omitempty"`
			ClientID             string `json:"client_id,omitempty"`
			ClientSecret         string `json:"client_secret,omitempty"`
			ClientVersion        string `json:"client_version,omitempty"`
			ExpiredIn            int    `json:"expired_in,omitempty"`
			ExpiredTime          string `json:"expired_time,omitempty"`
			Token                string `json:"token,omitempty"`
			RefreshToken         string `json:"refresh_token,omitempty"`
			NationalId           string `json:"national_id"`
			MemberShipLocationId string `json:"membership_location_id"`
			PrivacyPolicyVersion string `json:"privacy_policy_version"`
			Ranking              string `json:"ranking"`
			IsAuthenticated      string `json:"is_authenticated"`
			OvoID      			 string `json:"ovo_id,omitempty"`
			OvoWalletBindStatus  string `json:"ovo_wallet_bind_status,omitempty"`
		} `json:"attributes"`
	} `json:"data"`
	Links struct {
		Self string `json:"self,omitempty"`
	} `json:"links,omitempty"`
}

type ForgotPasswordResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			TempToken string `json:"temp_token"`
			Status    string `json:"status"`
			Title     string `json:"title"`
			Message   string `json:"message"`
		} `json:"attributes"`
	} `json:"data"`
}

type ProfileResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Name                 string                       `json:"name" db:"name"`
			Email                string                       `json:"email" db:"email"`
			Gender               string                       `json:"gender" db:"fg_gender"`
			Birthday             string                       `json:"birthday" db:"birthday"`
			Phone                string                       `json:"phone" db:"phone"`
			OvoID                string                       `json:"ovo_id" db:"ovo_phone"`
			OvoVerified          string                       `json:"ovo_verified"`
			NationalId           string                       `json:"national_id"`
			Ranking              string                       `json:"ranking"`
			MemberShipLocationId string                       `json:"membership_location_id"`
			PrivacyPolicyVersion string                       `json:"privacy_policy_version"`
			OvoWalletBindStatus  string 					  `json:"ovo_wallet_bind_status"`
		} `json:"attributes"`
	} `json:"data"`
	Links struct {
		Self string `json:"self"`
	} `json:"links"`
}

type ProfileUpdateResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Status               string                       `json:"status"`
			Title                string                       `json:"title"`
			Message              string                       `json:"message"`
			Name                 string                       `json:"name" db:"name"`
			Email                string                       `json:"email" db:"email"`
			Gender               string                       `json:"gender" db:"fg_gender"`
			Birthday             string                       `json:"birthday" db:"birthday"`
			Phone                string                       `json:"phone" db:"phone"`
			OvoID                string                       `json:"ovo_id" db:"ovo_phone"`
			OvoVerified          string                       `json:"ovo_verified"`
			NationalId           string                       `json:"national_id"`
			Ranking              string                       `json:"ranking"`
			MemberShipLocationId string                       `json:"membership_location_id"`
			PrivacyPolicyVersion string                       `json:"privacy_policy_version"`
			OvoWalletBindStatus  string 					  `json:"ovo_wallet_bind_status"`
		} `json:"attributes"`
	} `json:"data"`
}

type FBResponse struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Birthday string `json:"birthday"`
	Gender   string `json:"gender"`
}

type GoogleResponse struct {
	ISS      int    `json:"iss"`
	AtHash   string `json:"at_hash"`
	Name     string `json:"name"`
	Email    string `json:"email"`
	Birthday string `json:"birthday"`
	Gender   string `json:"gender"`
}

type AuthOTP struct {
	Phone    string `json:"phone"`
	Type     string `json:"type"`
	Ttl      string `json:"ttl"`
	Token    string `json:"token"`
	CreateAt string `json:"createAt"`
}

type DeliveryAddress struct {
	Type       string             `json:"type"`
	Id         string             `json:"id"`
	Attributes *AddressAttributes `json:"attributes"`
}

type UserNotification struct {
	Id 				bson.ObjectId   `json:"id" bson:"_id,omitempty"`
	Title   		string 			`json:"title" bson:"title"`
	Message 		string 			`json:"message" bson:"message"`
	UserId 			string 			`json:"user_id" bson:"user_id"`
	Event 			string 			`json:"event" bson:"event"`
	CreatedTime 	time.Time 		`json:"created_time" bson:"created_time"`
}

type UserNotificationIncl struct {
	Type 		string 	`json:"type"`
	Id 			string  `json:"id"`
	Attributes 	*UserNotification		`json:"attributes"`
}

type UserNotificationResponse struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title        string                  `json:"title"`
		} `json:"attributes"`
		Relationships struct {
			Notifications struct {
				Data []ItemData `json:"data"`
			} `json:"notifications,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []UserNotificationIncl `json:"included,omitempty"`
	Links HistoryLinks `json:"links"`
}