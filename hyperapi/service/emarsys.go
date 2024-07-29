package service

import (
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/model"
)

const (
	EMARSYS_SERVICE_FIELD_FIRST_NAME                = "1"
	EMARSYS_SERVICE_FIELD_LAST_NAME                 = "2"
	EMARSYS_SERVICE_FIELD_FULL_NAME                 = "22028"
	EMARSYS_SERVICE_FIELD_EMAIL                     = "3"
	EMARSYS_SERVICE_FIELD_GENDER                    = "5"
	EMARSYS_SERVICE_GENDER_MALE_FIELD_ID            = "1"
	EMARSYS_SERVICE_GENDER_FEMALE_FIELD_ID          = "2"
	EMARSYS_SERVICE_FIELD_CONTACT_SOURCE            = "32212"
	EMARSYS_SERVICE_FIELD_CONTACT_STATUS            = "32213"
	EMARSYS_SERVICE_CONTACT_STATUS                  = "customer"
	EMARSYS_SERVICE_CONTACT_SOURCE_BANNER_IOS       = "ios_banner"
	EMARSYS_SERVICE_CONTACT_SOURCE_BANNER_ANDROID   = "android_banner"
	EMARSYS_SERVICE_CONTACT_SOURCE_REGISTER_IOS     = "ios_register"
	EMARSYS_SERVICE_CONTACT_SOURCE_REGISTER_ANDROID = "android_register"
)

func RegisterContact(user *model.User) (err error) {
	var gender string
	prefix := "/contact/"
	queryString := "?create_if_not_exists=1"
	if user.Gender == "male" {
		gender = EMARSYS_SERVICE_GENDER_MALE_FIELD_ID
	} else {
		gender = EMARSYS_SERVICE_GENDER_FEMALE_FIELD_ID
	}
	payload := model.EmarsysRegisterContact{
		FirstName:     user.Name,
		Email:         user.Email,
		Gender:        gender,
		ContactStatus: "customer",
		ContactSource: user.Source,
	}
	err = component.NewEmarsys().Write(prefix, queryString, payload)

	if err != nil {
		return err
	}

	return nil
}
