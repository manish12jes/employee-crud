package repository

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
	"gopkg.in/mgo.v2/bson"
)

type Profile struct {
	Data struct {
		Attributes struct {
			Name        string `json:"name"`
			Gender      string `json:"gender"`
			Birthday    string `json:"birthday"`
			Phone       string `json:"phone"`
			OldPassword string `json:"old_password"`
			NewPassword string `json:"new_password"`
			Survey      string `json:"survey_answer"`
			Email       string `json:"email"`
			NationalId  string `json:"national_id"`
			MemberShipLocationId  string `json:"membership_location_id"`
			PrivacyPolicyVersion string `json:"privacy_policy_version"`
		} `json:"attributes"`
	} `json:"data"`
}

func ProfileMe(suid string) (*model.ProfileResponse, error) {
	uid, _ := strconv.Atoi(suid)
	if uid == 1 {
		return nil, errors.New("please login to continue")
	}

	user, err := service.NewDBHandler().GetCustomerById(uid)
	if err != nil {
		return nil, errors.New("customer is not found")
	}
	response := &model.ProfileResponse{}
	response.Data.Type = "profile"
	response.Data.ID = suid
	response.Data.Attributes.Name = user.Name
	response.Data.Attributes.Email = user.Email
	response.Data.Attributes.Gender = user.Gender
	response.Data.Attributes.Birthday = user.Birthday
	response.Data.Attributes.Phone = user.Phone
	response.Data.Attributes.OvoID = user.OvoID
	response.Data.Attributes.OvoVerified = user.OvoVerified
	response.Data.Attributes.NationalId = user.NationalId
	if user.MemberShipLocationId != 0 {
		response.Data.Attributes.MemberShipLocationId = strconv.FormatInt(user.MemberShipLocationId, 10)
	}
	if user.Ranking != 0 {
		response.Data.Attributes.Ranking = strconv.FormatInt(user.Ranking, 10)
	}
	response.Data.Attributes.PrivacyPolicyVersion = user.PrivacyPolicyVersion
	response.Data.Attributes.OvoWalletBindStatus = user.OvoWalletBindStatus
	return response, nil
}

func (params Profile) ProfileUpdate(suid string) (*model.ProfileUpdateResponse, error) {
	uid, _ := strconv.Atoi(suid)
	if uid == 1 || uid == 0{
		return nil, errors.New("please login to continue")
	}
	user, err := service.NewDBHandler().GetCustomerById(uid)
	if err != nil {
		return nil, errors.New("customer is not found")
	}

	// check all data
	failed_response := "Uncomplete parameters."

	if strings.TrimSpace(params.Data.Attributes.Name) == "" {
		return nil, errors.New(failed_response + " - name is invalid.")
	}

	if strings.TrimSpace(params.Data.Attributes.Email) == "" && strings.TrimSpace(params.Data.Attributes.Phone) == "" {
		return nil, errors.New(failed_response + " - email or phone is invalid.")
	}
	// parse gender
	fg_gender := params.Data.Attributes.Gender
	if fg_gender == "" || (fg_gender != "male" && fg_gender != "female") {
		return nil, errors.New(failed_response + " - gender is wrong.")
	}

	// parse birthday
	_, err = time.Parse("2006-01-02", params.Data.Attributes.Birthday)
	if (params.Data.Attributes.Birthday != "" && err != nil) {
		return nil, errors.New(failed_response + " - birthday format is wrong.")
	}

	// parse Email
	if params.Data.Attributes.Email != "" && !helper.ValidateEmail(params.Data.Attributes.Email) {
		return nil, errors.New(failed_response + " - email is invalid.")
	}

	// parse password
	// if params.Data.Attributes.OldPassword != "" && params.Data.Attributes.NewPassword == "" {
	// 	return nil, errors.New(failed_response + " - new_password cannot be empty.")
	// }

	MemberShipLocationIdInt, _ := strconv.Atoi(params.Data.Attributes.MemberShipLocationId)
	/*if MemberShipLocationIdInt > 0 {
		return nil, errors.New("Profile update is temporary disabled")
	}*/
	// update profile
	
	paramUser := &model.User{
		ID:          user.ID,
		Name:        helper.ReplaceStrings(params.Data.Attributes.Name),
		Password:    user.Password,
		OldPassword: params.Data.Attributes.OldPassword,
		NewPassword: params.Data.Attributes.NewPassword,
		Gender:      fg_gender,
		Birthday:    params.Data.Attributes.Birthday,
		Survey:      params.Data.Attributes.Survey,
		Email:       strings.ToLower(strings.TrimSpace(params.Data.Attributes.Email)),
		Phone:       strings.TrimSpace(params.Data.Attributes.Phone),
		OldEmail:    user.Email,
		OldPhone:    user.Phone,
		NationalId:  params.Data.Attributes.NationalId,
		MemberShipLocationId:  int64(MemberShipLocationIdInt),
		PrivacyPolicyVersion: params.Data.Attributes.PrivacyPolicyVersion,
		PrivacyPolicyTime: time.Now().Format(`2006-01-02 15:04:05`),
	}
	previousTime, err := helper.MysqlDateTimeToTime(user.PrivacyPolicyTime)
	if err != nil {
		previousTime = time.Now()
	}
	if params.Data.Attributes.PrivacyPolicyVersion == user.PrivacyPolicyVersion || params.Data.Attributes.PrivacyPolicyVersion == ""{
		paramUser.PrivacyPolicyVersion = user.PrivacyPolicyVersion
		paramUser.PrivacyPolicyTime = previousTime.Format(`2006-01-02 15:04:05`)
	}

	updatedUser, e := service.NewDBHandler().UpdateProfile(paramUser)

	if e != nil {
		return nil, errors.New(e.Error())
	}
	response := &model.ProfileUpdateResponse{}
	response.Data.Type = "profile_edit"
	response.Data.ID = strconv.Itoa(updatedUser.ID)
	response.Data.Attributes.Name = updatedUser.Name
	response.Data.Attributes.Email = updatedUser.Email
	response.Data.Attributes.Gender = updatedUser.Gender
	response.Data.Attributes.Birthday = updatedUser.Birthday
	response.Data.Attributes.Phone = updatedUser.Phone
	response.Data.Attributes.OvoID = updatedUser.OvoID
	response.Data.Attributes.OvoVerified = updatedUser.OvoVerified
	response.Data.Attributes.NationalId = updatedUser.NationalId
	if updatedUser.Ranking != 0 {
		response.Data.Attributes.Ranking = strconv.FormatInt(updatedUser.Ranking, 10)
	}
	if updatedUser.MemberShipLocationId != 0 {
		response.Data.Attributes.MemberShipLocationId = strconv.FormatInt(updatedUser.MemberShipLocationId, 10)
	}
	response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
	response.Data.Attributes.Title = "Success"
	response.Data.Attributes.Message = "Profile updated."
	response.Data.Attributes.PrivacyPolicyVersion = updatedUser.PrivacyPolicyVersion
	response.Data.Attributes.OvoWalletBindStatus = user.OvoWalletBindStatus
	return response, nil
}


func UserNotifications(userId, page string) (model.UserNotificationResponse, int, error){
	response := model.UserNotificationResponse{}
	response.Data.ID = helper.RandomNumber(6)
	response.Data.Type = `notification_response`
	response.Data.Attributes.Title = `Inbox`

	itemData := []model.ItemData{}
	included := []model.UserNotificationIncl{}
	limit := 10
	pageInt, _ := strconv.Atoi(page)
	skip := (pageInt-1) * limit
	mongoSession, err := component.MongoSession("")
	if err != nil {
		return response, 0, err
	}
	defer mongoSession.Close()
	filter := bson.M{
		"user_id": userId,
	}
	mongoCollection := component.GetCollection(mongoSession, `user_notifications`)
	total, err := mongoCollection.Find(filter).Count()
	if err != nil {
		return response, total, err
	}
	if total == 0 {
		return response, total, nil
	}
	notifications := []*model.UserNotification{}
	err = mongoCollection.Find(filter).Sort("-created_time").Skip(skip).Limit(limit).All(&notifications)
	if err != nil {
		return response, total, err
	}
	for _, notification := range notifications {
		itemData = append(itemData, model.ItemData {
			Type: `notification`,
			ID: notification.Id.Hex(),
		})
		included = append(included, model.UserNotificationIncl {
			Type: `notification`,
			Id: notification.Id.Hex(),
			Attributes: notification,
		})
	}
	
	response.Data.Relationships.Notifications.Data = itemData
	response.Included = included
	return response, total, nil
}