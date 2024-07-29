package repository

import (
	"crypto/md5"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
	log "github.com/sirupsen/logrus"
	config "github.com/spf13/viper"
)

type AuthUser struct {
	Data struct {
		Attributes struct {
			Fullname      string `json:"fullname,omitempty"`
			Email         string `json:"email,omitempty"`
			Pass          string `json:"pass,omitempty"`
			ConfPass      string `json:"conf_pass,omitempty"`
			Gender        string `json:"gender,omitempty"`
			Birthday      string `json:"birthday,omitempty"`
			FBToken       string `json:"facebook_token,omitempty"`
			GToken        string `json:"google_token,omitempty"`
			AppleToken    string `json:"apple_token,omitempty"`
			RefreshToken  string `json:"refresh_token,omitempty"`
			PassCode      string `json:"temp_token,omitempty"`
			DeviceID      string `json:"device_id"`
			ClientID      string `json:"client_id"`
			ClientSecret  string `json:"client_secret"`
			ClientVersion string `json:"client_version"`
			Survey        string `json:"survey_answer"`
			Action        string `json:"action,omitempty"`
			Phone         string `json:"phone,omitempty"`
			Token         string `json:"token,omitempty"`
			OldPhone      string `json:"old_phone,omitempty"`
			OtpMode       string `json:"otp_mode,omitempty"`
			Source     string `json:"source,omitempty"`
			PrivacyPolicyVersion       string `json:"privacy_policy_version"`
		} `json:"attributes"`
	} `json:"data"`
}

const (
	AUTH_ACTION_SOCIAL_LOGIN 	= 	`social_login`
	AUTH_ACTION_MOBILE_LOGIN 	= 	`phone_login`
	AUTH_ACTION_UPDATE_PHONE 	= 	`update_phone`
	AUTH_SOURCE_FACEBOOK 		=	`hyper-fb`
	AUTH_SOURCE_GOOGLE 			=	`hyper-google`
	AUTH_SOURCE_APPLE 			=	`hyper-apple`
	AUTH_SOURCE_PHONE 			=	`hyper-phone`
)
/*
func (params AuthUser) Auth(c echo.Context) (*model.AuthResponse, *model.SuccessResponse, *model.ForgotPasswordResponse, error) {
	var (
		data *model.DataToken
		err  error
	)
	// get type of authentication
	auth_type := c.Param("auth_type")

	// declare auth user to anonymous first
	failed_response := "Incomplete parameters."
	is_auth := false
	user := &model.User{}
	lang := c.Request().Header.Get("Accept-Language")

	// get client_id
	device_id := params.Data.Attributes.DeviceID
	client_id := params.Data.Attributes.ClientID
	client_secret := params.Data.Attributes.ClientSecret
	client_version := params.Data.Attributes.ClientVersion

	if auth_type == model.AUTH_FORGOTPASSWORD || auth_type == model.AUTH_CHANGEPASSWORD {
		device_id, _ = c.Get("DeviceID").(string)
		client_id, _ = c.Get("ClientID").(string)
		client_secret, _ = c.Get("ClientSecret").(string)
		client_version, _ = c.Get("ClientVersion").(string)
	}
	// check whether client_id and client_secret match each other or not
	if client_secret == "" || client_version == "" || device_id == "" {
		return nil, nil, nil, errors.New(failed_response)
	}
	loginFlow := c.Request().Header.Get("login_flow")
	source := client_id + `_` + client_version
	// select authentication based on auth_type
	if auth_type == model.AUTH_REGISTER {
		data, user, is_auth, err = params.Register(lang, loginFlow)
		if err != nil {
			return nil, nil, nil, errors.New(err.Error())
		}

		//MergeCart
		uniqueId, _ := c.Get("DeviceID").(string)
		userId := strconv.Itoa(user.ID)
		if uniqueId != "" && userId != "1" {
			service.MergeCart(source, userId, uniqueId)
		}

	} else if auth_type == model.AUTH_ANONYMOUS || auth_type == model.AUTH_LOGOUT {
		// for anonymous-user
		data = &model.DataToken{
			UID:           model.ANONYMOUS_USER_ID,
			DeviceID:      params.Data.Attributes.DeviceID,
			ClientID:      client_id,
			ClientSecret:  client_secret,
			ClientVersion: client_version,
		}

	} else if auth_type == model.AUTH_LOGIN {
		// for registered-user
		email := params.Data.Attributes.Email
		pass := params.Data.Attributes.Pass

		if email == "" || pass == "" {
			return nil, nil, nil, errors.New(AuthRespons(`PARAMETERS_INCOMPLETE`, lang, true))
		}

		parsed_user, err := service.NewDBHandler().GetCustomerByEmailPass(email, pass)

		if err != nil {
			return nil, nil, nil, errors.New(AuthRespons(`AUTH_USER_NOT_FOUND`, lang, true))
		}

		data = &model.DataToken{
			UID:           strconv.Itoa(parsed_user.ID),
			DeviceID:      params.Data.Attributes.DeviceID,
			ClientID:      client_id,
			ClientSecret:  client_secret,
			ClientVersion: client_version,
		}
		user = parsed_user
		is_auth = true

		//MergeCart
		uniqueId, _ := c.Get("DeviceID").(string)
		userId := strconv.Itoa(parsed_user.ID)
		if uniqueId != "" && userId != "1" {
			service.MergeCart(source, userId, uniqueId)
		}

	} else if auth_type == model.AUTH_FACEBOOK {
		token := params.Data.Attributes.FBToken

		// check parameters
		if token == "" || client_id == "" || device_id == "" || client_version == "" {
			return nil, nil, nil, errors.New(AuthRespons(`PARAMETERS_INCOMPLETE`, lang, true))
		}
		// get detail of users or even add new user
		parsed_user, err := service.NewDBHandler().GetCustomerByFBToken(token)
		if err != nil {
			return nil, nil, nil, errors.New(AuthRespons(`AUTH_FAILED_FACEBOOK`, lang, true))
		}

		data = &model.DataToken{
			UID:           strconv.Itoa(parsed_user.ID),
			DeviceID:      params.Data.Attributes.DeviceID,
			ClientID:      client_id,
			ClientSecret:  client_secret,
			ClientVersion: client_version,
		}
		user = parsed_user
		is_auth = true

		//MergeCart
		uniqueId, _ := c.Get("DeviceID").(string)
		userId := strconv.Itoa(parsed_user.ID)
		if uniqueId != "" && userId != "1" {
			service.MergeCart(source, userId, uniqueId)
		}

	} else if auth_type == model.AUTH_REFRESH {
		// for refreshing token
		// get claimed data from jwt context
		raw_token := c.Get("raw_token").(string)

		// get data refresh_token from body json
		refresh_token := params.Data.Attributes.RefreshToken

		// check parameters
		if raw_token == "" || refresh_token == "" || client_id == "" || device_id == "" || client_version == "" {
			return nil, nil, nil, errors.New(failed_response)
		}

		// parsed_user won't be empty when uid is not 1
		suid, _ := c.Get("UID").(string)
		parsed_data, parsed_user, err := RefreshToken(suid, raw_token, params)
		if err != nil {
			return nil, nil, nil, errors.New(AuthRespons(`AUTH_FAILED_GET_CUSTOMER_DATA`, lang, true))
		}

		data = parsed_data
		user = parsed_user

		uid, _ := strconv.Atoi(data.UID)
		// for authenticated user
		if uid != 1 {
			is_auth = true
		}

	} else if auth_type == model.AUTH_GOOGLE {
		token := params.Data.Attributes.GToken

		// check parameters
		if token == "" || client_id == "" || device_id == "" || client_version == "" {
			return nil, nil, nil, errors.New(failed_response)
		}
		// get detail of users or even add new user
		parsed_user, err := service.NewDBHandler().GetCustomerByGoogleToken(token)
		if err != nil {
			return nil, nil, nil, errors.New(AuthRespons(`AUTH_FAILED_GOOGLE`, lang, true))
		}

		data = &model.DataToken{
			UID:           strconv.Itoa(parsed_user.ID),
			DeviceID:      params.Data.Attributes.DeviceID,
			ClientID:      client_id,
			ClientSecret:  client_secret,
			ClientVersion: client_version,
		}
		user = parsed_user
		is_auth = true

		//MergeCart
		uniqueId, _ := c.Get("DeviceID").(string)
		userId := strconv.Itoa(parsed_user.ID)
		if uniqueId != "" && userId != "1" {
			service.MergeCart(source, userId, uniqueId)
		}

	} else if auth_type == model.AUTH_FORGOTPASSWORD {
		email := params.Data.Attributes.Email
		// check parameters
		if email == "" || client_id == "" || device_id == "" || client_version == "" {
			return nil, nil, nil, errors.New(failed_response)
		}

		// check email user exist
		parsed_user, err := service.NewDBHandler().GetCustomerByEmail(email)
		if err != nil {
			return nil, nil, nil, errors.New(AuthRespons(`AUTH_EMAIL_NOT_FOUND`, lang, true))
		}

		// check user fg status
		if parsed_user.Fg_status == 2 {
			return nil, nil, nil, errors.New(AuthRespons(`AUTH_ACCOUNT_NOT_VERIFIED`, lang, true))
		}

		subject := "Reset Password "

		pass_code := ""
		// Try 3 times to generate and set the random pass code
		for i := 0; i < 3; i++ {
			pass_code = helper.RandomString(32)

			if err = service.NewDBHandler().UpdateResetPassword(parsed_user.ID, pass_code); err == nil {
				break
			}

		}
		if pass_code == "" {
			return nil, nil, nil, errors.New(AuthRespons(`AUTH_USER_NOT_FOUND`, lang, true))
		}

		lang := c.Request().Header.Get("Accept-Language")
		content := helper.GenerateEmailContent(model.TMPL_EMAIL_FORGOT_PASSWORD, lang)
		content = strings.Replace(content, model.VAR_LINK_RESET, helper.GetHostUrl(c)+"/auth/deeplink/forget_password?temp_token="+pass_code, -1)
		content = strings.Replace(content, model.VAR_USERNAME, parsed_user.Name, -1)
		var cc, bcc []string
		if err = service.SendEmail(`sendgrid`, email, cc, bcc, subject, content, "", "", ""); err != nil {
			fmt.Println(err)
		}

		// res := component.NewAppSuccess(http.StatusOK, "Success reset password, please check your email.")

		// return nil, res, nil, nil

		response := &model.ForgotPasswordResponse{}
		response.Data.Type = "success"
		response.Data.ID = helper.RandomString(10)
		response.Data.Attributes.TempToken = pass_code
		response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
		response.Data.Attributes.Title = "Success"
		response.Data.Attributes.Message = AuthRespons(`AUTH_RESET_PASSWORD_SUCCESS`, lang, false)

		return nil, nil, response, nil

	} else if auth_type == model.AUTH_CHANGEPASSWORD {
		newPassword := params.Data.Attributes.Pass

		if params.Data.Attributes.Pass == "" {
			return nil, nil, nil, errors.New(AuthRespons(`AUTH_USER_NOT_FOUND`, lang, true))
		}

		// check parameters
		if newPassword == "" || client_id == "" || device_id == "" || client_version == "" {
			return nil, nil, nil, errors.New(failed_response)
		}
		// check email user exist
		parsed_user, err := service.NewDBHandler().GetCustomerByPassCode(params.Data.Attributes.PassCode)
		if err != nil {
			return nil, nil, nil, errors.New(AuthRespons(`AUTH_TEMP_TOKEN_NOT_VALID`, lang, true))
		}

		// check user fg status
		if parsed_user.Fg_status == 2 {
			return nil, nil, nil, errors.New(AuthRespons(`AUTH_ACCOUNT_NOT_VERIFIED`, lang, true))
		}

		// check email user exist
		err = service.NewDBHandler().ChangePassword(parsed_user.ID, newPassword)
		if err != nil {
			return nil, nil, nil, errors.New("Something went wrong.")
		}

		res := component.NewAppSuccess(http.StatusOK, AuthRespons(`AUTH_CHANGE_PASSWORD_SUCCESS`, lang, false))

		return nil, res, nil, nil

	} else if auth_type == model.AUTH_APPLE {
		token := params.Data.Attributes.AppleToken

		// check parameters
		if token == "" || client_id == "" || device_id == "" || client_version == "" {
			return nil, nil, nil, errors.New(failed_response)
		}
		if strings.TrimSpace(params.Data.Attributes.Fullname) == "" {
			params.Data.Attributes.Fullname = "Apple User"
		}
		parsed_user, err := service.NewDBHandler().GetCustomerByAppleToken(token, params.Data.Attributes.Fullname)
		if err != nil {
			return nil, nil, nil, errors.New(AuthRespons(`AUTH_FAILED_APPLE`, lang, true))
		}

		data = &model.DataToken{
			UID:           strconv.Itoa(parsed_user.ID),
			DeviceID:      params.Data.Attributes.DeviceID,
			ClientID:      client_id,
			ClientSecret:  client_secret,
			ClientVersion: client_version,
		}
		user = parsed_user
		is_auth = true

		//MergeCart
		uniqueId, _ := c.Get("DeviceID").(string)
		userId := strconv.Itoa(parsed_user.ID)
		if uniqueId != "" && userId != "1" {
			service.MergeCart(source, userId, uniqueId)
		}
	} else {
		// to prevent panic
		return nil, nil, nil, errors.New(c.Request().URL.Path + " is Not Found.")
	}
	
	response, err := getAuthResponse(data, user, is_auth)
	if err != nil {
		return nil, nil, nil, errors.New("Token cannot be generated")
	}
	return response, nil, nil, nil
}
*/
func (params AuthUser) Register(lang, loginFlow string) (data *model.DataToken, user *model.User, is_auth bool, err error) {
	failed_response := "Uncomplete parameters."
	// for registering new user
	RegisterVia := "0"
	if params.Data.Attributes.Source == AUTH_SOURCE_PHONE {
		RegisterVia = "1"
	}
	// keeping Action check for backward compatibility
	
	if params.Data.Attributes.Phone == "" && params.Data.Attributes.Email == "" {
		return nil, nil, false, errors.New(AuthRespons(`PARAMETERS_INCOMPLETE`, lang, true))
	}
	if params.Data.Attributes.Email != "" && !helper.ValidateEmail(params.Data.Attributes.Email) {
		return nil, nil, false, errors.New(AuthRespons(`PARAMETERS_INCOMPLETE`, lang, true))
	}
	
	// when full name is empty
	if params.Data.Attributes.Fullname == "" {
		return nil, nil, false, errors.New("Fullname " + AuthRespons(`PARAMETERS_NOT_EMPTY`, lang, true))
	}

	// parse birthday
	_, err = time.Parse("2006-01-02", params.Data.Attributes.Birthday)
	if params.Data.Attributes.Birthday != "" && err != nil {
		return nil, nil, false, errors.New(failed_response + " - Birthday " + AuthRespons(`PARAMETER_FORMAT_INVALID`, lang, true))
	}

	// set gender and check gender
	fg_gender := params.Data.Attributes.Gender
	if fg_gender != "" && fg_gender != "male" && fg_gender != "female" {
		return nil, nil, false, errors.New(failed_response + " - Gender " + AuthRespons(`PARAMETER_FORMAT_INVALID`, lang, true))
	}
	// set default gender
	if params.Data.Attributes.Gender == "" {
		fg_gender = "male"
	}

	// parse survey
	if params.Data.Attributes.Survey != "" {
		match, _ := regexp.MatchString("^[0-9]{0,1}$", params.Data.Attributes.Survey)
		if !match {
			return nil, nil, false, errors.New(failed_response + " - Survey " + AuthRespons(`PARAMETER_FORMAT_INVALID`, lang, true))
		}
	}
	ppVersion := config.GetString(`privacy_policy_version`)
	param_user := &model.User{
		Name:             helper.ReplaceStrings(params.Data.Attributes.Fullname),
		Email:            strings.ToLower(params.Data.Attributes.Email),
		Phone:            params.Data.Attributes.Phone,
		Password:         params.Data.Attributes.Pass,
		Gender:           fg_gender,
		Birthday:         params.Data.Attributes.Birthday,
		Survey:           params.Data.Attributes.Survey,
		RegisterViaPhone: RegisterVia,
		Source:           params.Data.Attributes.Source,
		PrivacyPolicyVersion: ppVersion,
	}

	parsed_user, err := service.NewDBHandler().InsertNewCustomer(param_user)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "Register", params.Data.Attributes.Email)
		return nil, nil, false, errors.New(AuthRespons(`AUTH_FAILED_REGISTER_USER`, lang, true) + " " + err.Error())
	}

	if params.Data.Attributes.Email != "" {
		subject := "Registrasi Sukses"
		//create email content
		content := helper.GenerateEmailContent(model.TMPL_EMAIL_NOTIFICATION_REGISTER, lang)
		//send email
		var cc, bcc []string
		if err = service.SendEmail(`sendgrid`, params.Data.Attributes.Email, cc, bcc, subject, content, "", "", ""); err != nil {
			helper.Log(log.ErrorLevel, err.Error(), "SendEmailRegister", params.Data.Attributes.Email)
		}

		//after register success, send user data to emarsys
		go func(param_user *model.User) {
			if err = service.RegisterContact(param_user); err != nil {
				helper.Log(log.ErrorLevel, err.Error(), "SendEmarsysRegister", param_user.Email)
			}
		}(param_user)

	}

	data = &model.DataToken{
		UID:           strconv.Itoa(parsed_user.ID),
		DeviceID:      params.Data.Attributes.DeviceID,
		ClientID:      params.Data.Attributes.ClientID,
		ClientSecret:  params.Data.Attributes.ClientSecret,
		ClientVersion: params.Data.Attributes.ClientVersion,
	}
	user = parsed_user
	is_auth = true
	return data, user, is_auth, nil
}

//RefreshToken function for regenerating token
func RefreshToken(suid string, token string, params AuthUser) (*model.DataToken, *model.User, error) {
	ctx := "RefreshToken"
	dt_token := &model.DataToken{}
	user := &model.User{}

	// hash the raw token
	h := md5.New()
	io.WriteString(h, token)
	md5jwt_token := fmt.Sprintf("%x", h.Sum(nil))

	// assertion for claimed data from jwt
	device_id := params.Data.Attributes.DeviceID
	client_id := params.Data.Attributes.ClientID
	client_secret := params.Data.Attributes.ClientSecret
	refresh_token := params.Data.Attributes.RefreshToken
	client_version := params.Data.Attributes.ClientVersion

	// convert map into string and int
	uid, _ := strconv.Atoi(suid)

	// check refresh token
	if refresh_token == md5jwt_token {
		// getting detail user for authenticated user
		// uid = 1 is for anonymous
		if uid != 1 && uid != 0 {
			// get detail user
			parsed_user, err := service.NewDBHandler().GetCustomerById(uid)
			if err != nil {
				return dt_token, user, err
			}
			user = parsed_user
		}
	} else {
		err := errors.New("Hash refesh_token is invalid.")
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, refresh_token)

		return dt_token, user, err
	}

	// set into interface data
	dttoken := &model.DataToken{
		UID:           suid,
		DeviceID:      device_id,
		ClientID:      client_id,
		ClientSecret:  client_secret,
		ClientVersion: client_version,
	}

	return dttoken, user, nil
}

// function for generating JWT
func GenerateToken(data *model.DataToken) (string, int, string, error) {
	ctx := "GenerateToken"
	now := time.Now()
	hours := time.Duration(config.GetInt("expired_token_hours"))
	exp := time.Now().Add(time.Hour * hours)
	exp_in := int(exp.Unix()) - int(now.Unix())
	exp_time := exp.Format("2006-01-02 03:04:05")
	claims := &model.CustomClaims{
		data.UID,
		data.DeviceID,
		data.ClientID,
		data.ClientSecret,
		data.ClientVersion,
		jwt.StandardClaims{
			ExpiresAt: exp.Unix(),
			Issuer:    "hyperapi",
		},
	}

	// set data as claim variable on jwt
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	token.Header["typ"] = "MMM"

	t, err := token.SignedString([]byte(config.GetString("jwt_signature")))
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, config.GetString("jwt_signature"))
		return "", 0, "", err
	}

	return t, exp_in, exp_time, nil
}

func AuthRespons(key, lg string, isError bool) string {
	key = strings.ToLower(key)
	redisHandler := service.NewRedisHandler(component.RedisClient("master"))
	return redisHandler.Translate(key, isError, lg)
}

func sendSMSOtp(phone, token string) {
	smsTemplateName := `commerce_customer_otp`
	data := map[string]string{
		"to":           phone,
		"provider":     "jatis",
		"[otp_number]": token,
	}
	component.TriggerSendSmsFromTemplate(smsTemplateName, data)
}

// Not in use
func (params AuthUser) Verify(c echo.Context) (*model.AuthResponse, *model.SuccessResponse, *model.ForgotPasswordResponse, error) {

	var (
		data *model.DataToken
		err  error
		id   int
	)

	id, _ = strconv.Atoi(c.Get("UID").(string))
	time_id := int(time.Now().Unix())
	is_auth := false
	user := &model.User{}
	action := params.Data.Attributes.Action
	token := params.Data.Attributes.Token
	phone := params.Data.Attributes.Phone

	if id == 1 {
		parsed_user, err := service.NewDBHandler().GetCustomerByEmailOrPhone(phone, true)
		if err == nil {
			id = parsed_user.ID
		}
	}

	failed_response := "Incomplete parameters."
	lang := c.Request().Header.Get("Accept-Language")

	if phone == "" || action == "" || token == "" {
		return nil, nil, nil, errors.New(failed_response)
	}
	client_id := params.Data.Attributes.ClientID
	device_id := params.Data.Attributes.DeviceID
	client_version := params.Data.Attributes.ClientVersion
	client_secret := config.GetString("clients." + client_id)

	if action == model.STATUS_OTP_FORGOT || action == model.STATUS_OTP_CHANGE {
		device_id, _ = c.Get("DeviceID").(string)
		client_id, _ = c.Get("ClientID").(string)
		client_version, _ = c.Get("ClientVersion").(string)
		client_secret = config.GetString("clients." + client_id)
	}
	// check whether client_id and client_secret match each other or not
	if client_secret == "" || client_version == "" || device_id == "" {
		return nil, nil, nil, errors.New(failed_response)
	}

	source := client_id + `_` + client_version
	err = checkVerifyOTP(phone, token)
	if err != nil {
		return nil, nil, nil, errors.New(AuthRespons(`AUTH_OTP_FAILED`, lang, true))
	}
	loginFlow := c.Request().Header.Get("login_flow")
	if action == model.STATUS_OTP_REGISTER {
		data, user, is_auth, err = params.Register(lang, loginFlow)
		if err != nil {
			return nil, nil, nil, errors.New(err.Error())
		}

		//MergeCart
		uniqueId, _ := c.Get("DeviceID").(string)
		userId := strconv.Itoa(user.ID)
		if uniqueId != "" && userId != "1" {
			service.MergeCart(source, userId, uniqueId)
		}

	} else if action == model.STATUS_OTP_FORGOT {

		pass_code := helper.RandomString(32)
		if err = service.NewDBHandler().UpdateResetPassword(id, pass_code); err != nil {
			return nil, nil, nil, errors.New(AuthRespons(`AUTH_PHONE_NUMBER_EXIST`, lang, true))
		}

		response := &model.ForgotPasswordResponse{}
		response.Data.Type = "success"
		response.Data.ID = helper.RandomString(10)
		response.Data.Attributes.TempToken = pass_code
		response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
		response.Data.Attributes.Title = "Success"
		response.Data.Attributes.Message = AuthRespons(`AUTH_CHANGE_PASSWORD_SUCCESS`, lang, false)

		return nil, nil, response, nil

	} else if action == model.STATUS_OTP_CHANGE {

		err = service.NewDBHandler().ChangeAddPhone(id, phone)
		if err != nil {
			return nil, nil, nil, errors.New("Something went wrong.")
		}

		res := component.NewAppSuccess(http.StatusOK, AuthRespons(`AUTH_CHANGE_PHONE_SUCCESS`, lang, false))

		return nil, res, nil, nil

	} else if action == model.STATUS_OTP_ADD {

		err = service.NewDBHandler().ChangeAddPhone(id, phone)
		if err != nil {
			return nil, nil, nil, errors.New("Something went wrong.")
		}

		res := component.NewAppSuccess(http.StatusOK, AuthRespons(`AUTH_ADD_PHONE_SUCCESS`, lang, false))

		return nil, res, nil, nil

	} else {
		// to prevent panic
		return nil, nil, nil, errors.New(c.Request().URL.Path + " is Not Found.")
	}

	// generate token then check the error
	t, exp_in, exp_time, err := GenerateToken(data)
	if err != nil {
		return nil, nil, nil, errors.New("Token cannot be generated")
	} else {
		// get md5 token
		h := md5.New()
		io.WriteString(h, t)
		md5token := fmt.Sprintf("%x", h.Sum(nil))
		response := &model.AuthResponse{}
		// set response
		response.Data.ID = strconv.Itoa(time_id)
		response.Data.Type = "authenticated_user"
		// set response attributes
		response.Data.Attributes.DeviceID = data.DeviceID
		response.Data.Attributes.UID = data.UID
		response.Data.Attributes.ClientID = data.ClientID
		response.Data.Attributes.ClientSecret = data.ClientSecret
		response.Data.Attributes.ClientVersion = data.ClientVersion
		response.Data.Attributes.ExpiredIn = exp_in
		response.Data.Attributes.ExpiredTime = exp_time
		response.Data.Attributes.Token = t
		response.Data.Attributes.RefreshToken = md5token

		// for authenticated user
		if is_auth {
			response.Data.ID = strconv.Itoa(user.ID)

			response.Data.Attributes.Email = user.Email
			response.Data.Attributes.Birthday = user.Birthday
			response.Data.Attributes.Name = user.Name
			response.Data.Attributes.Gender = user.Gender
			response.Data.Attributes.Phone = user.Phone
			response.Data.Attributes.NationalId = user.NationalId
			if user.MemberShipLocationId != 0 {
				response.Data.Attributes.MemberShipLocationId = strconv.FormatInt(user.MemberShipLocationId, 10)
			}
			if user.Ranking != 0 {
				response.Data.Attributes.Ranking = strconv.FormatInt(user.Ranking, 10)
			}
		}
		return response, nil, nil, nil
	}
}

func checkVerifyOTP(phone, token string) error {
	if config.GetBool("uat_development.status") {
		if token != config.GetString("uat_development.otp_code") {
			return errors.New(`invalid otp code`)
		}
		return nil
	}
	redisHandler := service.NewRedisHandler(component.RedisClient("master"))
	StringJson, err := redisHandler.GetOTP(phone)
	if err == nil {
		AuthOTP := model.AuthOTP{}
		json.Unmarshal([]byte(StringJson), &AuthOTP)
		if token == AuthOTP.Token {
			redisHandler.RemoveOTP(phone)
			return nil
		} else {
			return errors.New("invalid otp code")
		}
	}
	return err
}

func getAuthResponse(data *model.DataToken, user *model.User, is_auth bool) (*model.AuthResponse, error) {
	t, exp_in, exp_time, err := GenerateToken(data)
	if err != nil {
		return nil, err
	}
	h := md5.New()
	io.WriteString(h, t)
	md5token := fmt.Sprintf("%x", h.Sum(nil))
	response := &model.AuthResponse{}
	// set response
	response.Data.ID = data.UID
	response.Data.Type = "authenticated_user"
	// set response attributes
	response.Data.Attributes.DeviceID = data.DeviceID
	response.Data.Attributes.UID = data.UID
	response.Data.Attributes.ClientID = data.ClientID
	response.Data.Attributes.ClientSecret = data.ClientSecret
	response.Data.Attributes.ClientVersion = data.ClientVersion
	response.Data.Attributes.ExpiredIn = exp_in
	response.Data.Attributes.ExpiredTime = exp_time
	response.Data.Attributes.Token = t
	response.Data.Attributes.RefreshToken = md5token
	response.Data.Attributes.OvoWalletBindStatus = `0`

	// for authenticated user
	if is_auth {
		response.Data.ID = strconv.Itoa(user.ID)
		response.Data.Attributes.Email = user.Email
		response.Data.Attributes.Birthday = user.Birthday
		response.Data.Attributes.Name = user.Name
		response.Data.Attributes.Gender = user.Gender
		response.Data.Attributes.NationalId = user.NationalId
		response.Data.Attributes.Phone = user.Phone
		if user.Ranking != 0 {
			response.Data.Attributes.Ranking = strconv.FormatInt(user.Ranking, 10)
		}
		if user.MemberShipLocationId != 0 {
			response.Data.Attributes.MemberShipLocationId = strconv.FormatInt(user.MemberShipLocationId, 10)
		}
		response.Data.Attributes.OvoID = user.OvoID
		response.Data.Attributes.OvoWalletBindStatus = user.OvoWalletBindStatus
		response.Data.Attributes.PrivacyPolicyVersion = user.PrivacyPolicyVersion
	}
	return response, nil
}

func SendLoginOtp(params AuthUser, lang string) (*model.SuccessResponse, error){
	phone := params.Data.Attributes.Phone
	mode := params.Data.Attributes.OtpMode
	//email := params.Data.Attributes.Email
	action := params.Data.Attributes.Action
	time_id := int(time.Now().Unix())
	if phone == `` || mode == ``{
		return nil, errors.New(AuthRespons(`PARAMETERS_INCOMPLETE`, lang, true))
	}
	// if customer is login using social login check phone number already exists
	if (action == AUTH_ACTION_SOCIAL_LOGIN || action == AUTH_ACTION_UPDATE_PHONE) && service.NewDBHandler().GetCustomerIDByPhone(phone) > 0{
		return nil, errors.New(AuthRespons(`auth_phone_number_exist`, lang, true))
	}
	otpExp := config.GetString("scheduler.otp_expired")
	uatStatus := config.GetBool("uat_development.status")

	var otp string
	if uatStatus {
		otp = config.GetString("uat_development.otp_code")
	} else {
		otp = helper.RandomNumber(4)
	}

	AuthOTP := model.AuthOTP {
		Phone:    phone,
		Type:     "fds",
		Ttl:      otpExp,
		Token:    otp,
		CreateAt: strconv.Itoa(time_id),
	}

	Json, _ := json.Marshal(AuthOTP)
	redisHandler := service.NewRedisHandler(component.RedisClient("master"))
	otpExpInt, _ := strconv.Atoi(otpExp)
	err := redisHandler.SetOTP(phone, Json, otpExpInt)
	if err == nil {
		if mode == "sms" {
			sendSMSOtp(phone, otp)
		}else {
			sendWhatsappOtp(phone, otp, lang)
		}
	}

	res := component.NewAppSuccess(http.StatusOK, AuthRespons(`AUTH_CREATE_OTP_SUCCESS`, lang, false))
	res.Data.Attributes.OtpResendTimer = config.GetString("scheduler.resend_otp_timer")
	return res, nil
}

func sendWhatsappOtp(phone, otp, lang string) {
	smsTemplateName := `commerce_customer_otp_id`
	if lang == "en" {
		smsTemplateName = `commerce_customer_otp_en`
	}
	data := map[string]string{
		"to":           phone,
		"provider":     "whatsapp",
		"[otp_number]": otp,
	}
	component.TriggerSendWhatsAppFromTemplate(smsTemplateName, data)
}

func VerifyLoginOtp(params AuthUser, lang string) (*model.User, bool, error) {
	phone  := params.Data.Attributes.Phone
	otp    := params.Data.Attributes.Token
	email  := params.Data.Attributes.Email
	action := params.Data.Attributes.Action
	if phone == `` || otp == ``{
		return nil, false, errors.New(AuthRespons(`PARAMETERS_INCOMPLETE`, lang, true))
	}
	err := checkVerifyOTP(phone, otp)
	if err != nil {
		return nil, false, errors.New(AuthRespons(`AUTH_OTP_FAILED`, lang, true))
	}
	if (action == AUTH_ACTION_SOCIAL_LOGIN || action == AUTH_ACTION_UPDATE_PHONE) && email != `` {
		phone = email
	}
	dbHandle := service.NewDBHandler()
	user, err := dbHandle.GetCustomerByEmailOrPhone(phone, true)
	if err != nil {
		return &model.User{}, false,  nil
	}

	if user.Fg_status == 0 {
		return nil, false, errors.New(AuthRespons(`AUTH_USER_ACCOUNT_NOT_ACTIVE`, lang, true))
	}
	dbHandle.UpdateLastLogin(user.ID)
	return user, true, nil
}

func (params AuthUser) AuthV2(c echo.Context) (*model.AuthResponse, *model.SuccessResponse, *model.ForgotPasswordResponse, error) {
	var err  error
	auth_type := c.Param("auth_type")
	is_auth := false
	user := &model.User{}
	lang := c.Request().Header.Get("Accept-Language")
	loginFlow := c.Request().Header.Get("login_flow")
	device_id, client_id, client_secret, client_version := params.Data.Attributes.DeviceID, params.Data.Attributes.ClientID, params.Data.Attributes.ClientSecret, params.Data.Attributes.ClientVersion
	if auth_type == model.AUTH_FORGOTPASSWORD || auth_type == model.AUTH_CHANGEPASSWORD {
		device_id, _ = c.Get("DeviceID").(string)
		client_id, _ = c.Get("ClientID").(string)
		client_secret, _ = c.Get("ClientSecret").(string)
		client_version, _ = c.Get("ClientVersion").(string)
	}
	if client_secret == "" || client_version == "" || device_id == "" {
		return nil, nil, nil, errors.New("incomplete parameters")
	}
	
	suid, _ := c.Get("UID").(string)
	url := helper.GetHostUrl(c)
	switch auth_type {
	case model.AUTH_REGISTER:
		user, is_auth, err = registerUser(params, lang, loginFlow)
		if err != nil {
			return nil, nil, nil, errors.New(err.Error())
		}
	case model.AUTH_LOGIN:
		user, is_auth, err = loginUser(params, lang, loginFlow)
	case model.AUTH_FACEBOOK:
		user, is_auth, err = facebookLogin(params, lang, loginFlow)
	case model.AUTH_REFRESH:
		raw_token := c.Get("raw_token").(string)
		user, is_auth, err = refreshUserToken(params, suid, raw_token, lang)
	case model.AUTH_GOOGLE:
		user, is_auth, err = googleLogin(params, lang, loginFlow)
	case model.AUTH_APPLE:
		user, is_auth, err = appleLogin(params, lang, loginFlow)
	case model.AUTH_VERIFYLOGINOTP:
		user, is_auth, err = VerifyLoginOtp(params, lang)
	case model.AUTH_LOGOUT, model.AUTH_ANONYMOUS:
		is_auth = false
	case model.AUTH_FORGOTPASSWORD:
		res, err := forgotPassword(params, lang, url, loginFlow)
		if err != nil {
			return nil, nil, nil, err
		}
		return nil, nil, res, nil
	case model.AUTH_CHANGEPASSWORD:
		res, err := changePassword(params, lang, loginFlow)
		if err != nil {
			return nil, nil, nil, err
		}
		return nil, res, nil, nil
	case model.AUTH_LOGINOTP:
		res, err := SendLoginOtp(params, lang);
		if err != nil {
			return nil, nil, nil, err
		}
		return nil, res, nil, nil
	default:
		return nil, nil, nil, errors.New(c.Request().URL.Path + " is Not Found.")
	}

	if err != nil {
		return nil, nil, nil, errors.New(err.Error())
	}
	if user.ID == 0 {
		// set ANONYMOUS user
		user.ID = 1
	}
	data := &model.DataToken{
		UID:           strconv.Itoa(user.ID),
		DeviceID:      params.Data.Attributes.DeviceID,
		ClientID:      client_id,
		ClientSecret:  client_secret,
		ClientVersion: client_version,
	}
	response, err := getAuthResponse(data, user, is_auth)
	if err != nil {
		return nil, nil, nil, err
	}
	isRegistered := "0"
	if is_auth && user.ID > 1{
		isRegistered = "1"
	} 
	response.Data.Attributes.IsAuthenticated = isRegistered
	return response, nil, nil, nil
}

func registerUser(params AuthUser, lang, loginFlow string) (*model.User, bool, error){
	_, user, is_auth, err := params.Register(lang, loginFlow)
	if err != nil {
		return user, false, err
	}
	msg := `Welcome %s, Thank you for registering with us.`
	userId := strconv.Itoa(user.ID)
	service.InsertNotification(`user_register`, fmt.Sprintf(msg, user.Name), userId)
	return user, is_auth, nil
}

func loginUser(params AuthUser, lang, loginFlow string) (*model.User, bool, error){
	email := params.Data.Attributes.Email
	pass := params.Data.Attributes.Pass
	if email == "" || pass == "" {
		return nil, false, errors.New(AuthRespons(`PARAMETERS_INCOMPLETE`, lang, true))
	}
	user, err := service.NewDBHandler().GetCustomerByEmailPass(email, pass)
	if err != nil {
		return nil, false, errors.New(AuthRespons(`AUTH_USER_NOT_FOUND`, lang, true))
	}
	if user.Fg_status == 0 {
		return nil, false, errors.New(AuthRespons(`AUTH_USER_ACCOUNT_NOT_ACTIVE`, lang, true))
	}
	return user, true, nil
}

func facebookLogin(params AuthUser, lang, loginFlow string) (*model.User, bool, error){
	token := params.Data.Attributes.FBToken
	if token == "" {
		return nil, false, errors.New(AuthRespons(`PARAMETERS_INCOMPLETE`, lang, true))
	}
	// get detail of user
	dbHandle := service.NewDBHandler()
	user, err := dbHandle.GetCustomerByFBToken(token, params.Data.Attributes.ClientVersion)
	if err != nil {
		return nil, false, errors.New(AuthRespons(`AUTH_FAILED_FACEBOOK`, lang, true))
	}
	if user.Fg_status == 0 {
		return nil, false, errors.New(AuthRespons(`AUTH_USER_ACCOUNT_NOT_ACTIVE`, lang, true))
	}
	if user.Phone == ``{
		user.ID = 0
		return user, true, nil
	}
	dbHandle.UpdateLastLogin(user.ID)
	return user, true, nil
}

func refreshUserToken(params AuthUser, suid, rawToken, lang string ) (*model.User, bool, error){
	refresh_token := params.Data.Attributes.RefreshToken
	// check parameters
	if rawToken == "" || refresh_token == "" {
		return nil, false, errors.New("incomplete parameters")
	}
	_, user, err := RefreshToken(suid, rawToken, params)
	if err != nil {
		return nil, false, errors.New(AuthRespons(`AUTH_FAILED_GET_CUSTOMER_DATA`, lang, true))
	}
	if suid != "1" && suid != "0" {
		if user.Fg_status == 0 {
			return user, false, errors.New(AuthRespons(`AUTH_USER_ACCOUNT_NOT_ACTIVE`, lang, true))
		}
		return user, true, nil
	}
	return user, false, nil
}

func googleLogin(params AuthUser, lang, loginFlow string)(*model.User, bool, error) {
	token := params.Data.Attributes.GToken
	
	if token == "" {
		return nil, false, errors.New("incomplete parameters")
	}
	dbHandle := service.NewDBHandler()
	user, err := dbHandle.GetCustomerByGoogleToken(token, params.Data.Attributes.ClientVersion)
	if err != nil {
		return nil, false, errors.New(AuthRespons(`AUTH_FAILED_GOOGLE`, lang, true))
	}
	if user.Fg_status != 1 {
		return nil, false, errors.New(AuthRespons(`AUTH_USER_ACCOUNT_NOT_ACTIVE`, lang, true))
	}
	// If phone is empty reset user id
	if user.Phone == ``{
		user.ID = 0
		return user, true, nil
	}
	dbHandle.UpdateLastLogin(user.ID)
	return user, true, nil
}

func appleLogin(params AuthUser, lang, loginFlow string)(*model.User, bool, error){
	token := params.Data.Attributes.AppleToken
	// check parameters
	if token == "" {
		return nil, false, errors.New("Incomplete parameters")
	}
	if strings.TrimSpace(params.Data.Attributes.Fullname) == "" {
		params.Data.Attributes.Fullname = "Apple User"
	}
	dbHandle := service.NewDBHandler()
	user, err := dbHandle.GetCustomerByAppleToken(token, params.Data.Attributes.Fullname)
	if err != nil {
		return nil,  false, errors.New(AuthRespons(`AUTH_FAILED_APPLE`, lang, true))
	}
	if user.Fg_status != 1 {
		return nil, false, errors.New(AuthRespons(`AUTH_USER_ACCOUNT_NOT_ACTIVE`, lang, true))
	}
	// If phone is empty 
	if user.Phone == ``{
		user.ID = 0
		return user, true, nil
	}
	dbHandle.UpdateLastLogin(user.ID)
	return user, true, nil
}

func forgotPassword(params AuthUser, lang, url, loginFlow string) (*model.ForgotPasswordResponse,  error){
	email := params.Data.Attributes.Email
	if email == "" {
		return nil, errors.New("Incomplete parameters")
	}
	user, err := service.NewDBHandler().GetCustomerByEmail(email)
	if err != nil {
		return nil, errors.New(AuthRespons(`AUTH_EMAIL_NOT_FOUND`, lang, true))
	}
	if user.Fg_status == 2 {
		return nil, errors.New(AuthRespons(`AUTH_ACCOUNT_NOT_VERIFIED`, lang, true))
	}
	if user.Fg_status == 0 {
		return nil, errors.New(AuthRespons(`AUTH_USER_ACCOUNT_NOT_ACTIVE`, lang, true))
	}
	subject := "Reset Password "
	pass_code := ""
	// Try 3 times to generate and set the random pass code
	for i := 0; i < 3; i++ {
		pass_code = helper.RandomString(32)
		if err = service.NewDBHandler().UpdateResetPassword(user.ID, pass_code); err == nil {
			break
		}
	}
	if pass_code == "" {
		return nil, errors.New(AuthRespons(`AUTH_USER_NOT_FOUND`, lang, true))
	}
	content := helper.GenerateEmailContent(model.TMPL_EMAIL_FORGOT_PASSWORD, lang)
	content = strings.Replace(content, model.VAR_LINK_RESET, url+"/auth/deeplink/forget_password?temp_token="+pass_code, -1)
	content = strings.Replace(content, model.VAR_USERNAME, user.Name, -1)
	var cc, bcc []string
	if err = service.SendEmail(`sendgrid`, email, cc, bcc, subject, content, "", "", ""); err != nil {
		fmt.Println(err)
	}
	response := &model.ForgotPasswordResponse{}
	response.Data.Type = "success"
	response.Data.ID = helper.RandomString(10)
	response.Data.Attributes.TempToken = pass_code
	response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
	response.Data.Attributes.Title = "Success"
	response.Data.Attributes.Message = AuthRespons(`AUTH_RESET_PASSWORD_SUCCESS`, lang, false)
	return response, nil
}

func changePassword(params AuthUser, lang, loginFlow string) (*model.SuccessResponse, error){
	newPassword := params.Data.Attributes.Pass
	if params.Data.Attributes.Pass == "" {
		return nil, errors.New(AuthRespons(`AUTH_USER_NOT_FOUND`, lang, true))
	}

	// check parameters
	if newPassword == "" {
		return nil, errors.New("Incomplete parameters")
	}
	// check email user exist
	user, err := service.NewDBHandler().GetCustomerByPassCode(params.Data.Attributes.PassCode)
	if err != nil {
		return nil, errors.New(AuthRespons(`AUTH_TEMP_TOKEN_NOT_VALID`, lang, true))
	}
	// check user fg status
	if user.Fg_status == 2 {
		return nil, errors.New(AuthRespons(`AUTH_ACCOUNT_NOT_VERIFIED`, lang, true))
	}
	if user.Fg_status == 0 {
		return nil, errors.New(AuthRespons(`AUTH_USER_ACCOUNT_NOT_ACTIVE`, lang, true))
	}
	// check email user exist
	err = service.NewDBHandler().ChangePassword(user.ID, newPassword)
	if err != nil {
		return nil, errors.New("Something went wrong.")
	}
	res := component.NewAppSuccess(http.StatusOK, AuthRespons(`AUTH_CHANGE_PASSWORD_SUCCESS`, lang, false))
	return res, nil
}
