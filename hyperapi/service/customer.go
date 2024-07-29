package service

import (
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	siwago "github.com/pagnihotry/siwago"
	log "github.com/sirupsen/logrus"
	config "github.com/spf13/viper"
)

const (
	FG_GENDER_MALE   = 1
	FG_GENDER_FEMALE = 2
)

// function for registering new user to database
func (db *DBHandler) InsertNewCustomer(user *model.User) (*model.User, error) {
	ctx := "InsertNewCustomer"
	source := user.Source
	fg_gender := FG_GENDER_MALE
	if user.Gender == "female" {
		fg_gender = FG_GENDER_FEMALE
	}

	if db.GetCustomerIDByEmailPhone(user.Email, user.Phone) > 0 {
		err := errors.New("user already exists")
		helper.Log(log.InfoLevel, err.Error(), ctx, user.Email)
		return nil, err
	}

	passwd, err := helper.CreateHash(user.Password)
	if err != nil {
		return nil, err
	}

	tx := db.DB(true).Begin()
	_sql := `INSERT INTO customers
	               (name, email, fg_gender, fg_status, fg_newsletter, created_time, source, passwd, birthday, phone, register_via_phone, privacy_policy_version, pp_accept_time, last_login)
	           VALUES
	               (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`

	// when birthday exists then insert the data
	var e error
	if user.Birthday != "" {
		e = tx.Exec(_sql, user.Name, user.Email, fg_gender, 1, 1, time.Now().Format("2006-01-02 15:04:05"), source, passwd, user.Birthday, user.Phone, user.RegisterViaPhone, user.PrivacyPolicyVersion, time.Now().Format("2006-01-02 15:04:05"), time.Now().Format("2006-01-02 15:04:05")).Error
	} else {
		e = tx.Exec(_sql, user.Name, user.Email, fg_gender, 1, 1, time.Now().Format("2006-01-02 15:04:05"), source, passwd, nil, user.Phone, user.RegisterViaPhone, user.PrivacyPolicyVersion, time.Now().Format("2006-01-02 15:04:05"), time.Now().Format("2006-01-02 15:04:05")).Error
	}

	if e != nil {
		helper.Log(log.InfoLevel, e.Error(), ctx, user.Email)
		tx.Rollback()
		return nil, e
	}
	tx.Commit()
	return db.GetCustomerByEmailPhone(user.Email, user.Phone, true)
}

// function for getting customer detail by id
func (this *DBHandler) GetCustomerById(id int) (*model.User, error) {
	ctx := "GetCustomerById"

	_sql := `SELECT
                id,
                name,
                email,
                CASE WHEN fg_gender = ?
                    THEN 'female'
                    ELSE 'male'
                END AS gender,
                birthday,
                phone,
                passwd,
                fg_status,
                national_id,
                membership_location_id,
                ranking,
                customer_ovo.ovo_phone,
                customer_ovo.fg_verified as ovo_verified,
                customer_ovo.wallet_bind_status as ovo_wallet_bind_status,
                privacy_policy_version,
                pp_accept_time
            FROM customers 
            LEFT JOIN customer_ovo on customers.id = customer_ovo.customer_id 
            WHERE id = ?`

	// declare user structure
	user := &model.User{}

	var (
		user_id                        int64
		birthday                       sql.NullString
		email, phone, passwd, ovoPhone sql.NullString
		ovoVerified, ovoWalletBindStatus                    sql.NullString
		nationalId                     sql.NullString
		membershipLocationId, ranking  sql.NullInt64
		ppv, pp_accept_time            sql.NullString
	)

	if err := this.DB(false).Raw(_sql, FG_GENDER_FEMALE, id).Row().Scan(&user_id, &user.Name, &email, &user.Gender, &birthday, &phone, &passwd, &user.Fg_status, &nationalId, &membershipLocationId, &ranking, &ovoPhone, &ovoVerified, &ovoWalletBindStatus, &ppv, &pp_accept_time); err != nil && err != sql.ErrNoRows {
		helper.Log(log.InfoLevel, err.Error(), ctx, strconv.Itoa(id))
		fmt.Println("Error in find : ", err)
		return user, err
	}

	user.ID = int(user_id)
	user.Birthday = helper.FromNullString(birthday)
	user.Phone = helper.FromNullString(phone)
	user.Email = helper.FromNullString(email)
	user.Password = helper.FromNullString(passwd)
	user.OvoID = helper.FromNullString(ovoPhone)
	user.OvoVerified = helper.FromNullString(ovoVerified)
	user.NationalId = helper.FromNullString(nationalId)
	user.MemberShipLocationId = helper.FromNullInt(membershipLocationId)
	user.Ranking = helper.FromNullInt(ranking)
	if user.OvoVerified == "" {
		user.OvoVerified = "0"
	}
	user.OvoWalletBindStatus = helper.FromNullString(ovoWalletBindStatus)
	if user.OvoWalletBindStatus == "" {
		user.OvoWalletBindStatus = "0"
	}
	user.PrivacyPolicyVersion = helper.FromNullString(ppv)
	user.PrivacyPolicyTime = helper.FromNullString(pp_accept_time)

	return user, nil
}

// GetCustomerWithOvoDetailsById function for getting customer with OVO detail by id
func (this *DBHandler) GetCustomerWithOvoDetailsById(id int) (*model.User, error) {
	ctx := "GetCustomerWithOvoDetailsById"

	_sql := `SELECT
                id,
                name,
                email,
                CASE WHEN fg_gender = ?
                    THEN 'female'
                    ELSE 'male'
                END AS gender,
                birthday,
                phone,
                passwd,
                fg_status,
                national_id,
                membership_location_id,
                ranking,
				privacy_policy_version,
                customer_ovo.ovo_phone,
                customer_ovo.fg_verified as ovo_verified,
                customer_ovo.wallet_access_token as wallet_access_token,
                customer_ovo.wallet_refresh_token as wallet_refresh_token,
                customer_ovo.wallet_bind_status as wallet_bind_status,
				customer_ovo.wallet_linkage_token as wallet_linkage_token,
                customer_ovo.wallet_token_updated_time as wallet_token_updated_time ,
				customer_ovo.ovo_ilp as ovo_ilp 
            FROM customers 
            LEFT JOIN customer_ovo on customers.id = customer_ovo.customer_id 
            WHERE id = ?`

	// declare user structure
	user := &model.User{}

	var (
		user_id                                                int64
		birthday                                               sql.NullString
		email, phone, passwd, ovoPhone                         sql.NullString
		ovoVerified                                            sql.NullString
		nationalId, ppversion                                  sql.NullString
		accessToken, refreshToken, bindStatus, linkageToken, tokenUpdateTime, ovoilp sql.NullString
		membershipLocationId, ranking                          sql.NullInt64
	)

	if err := this.DB(false).Raw(_sql, FG_GENDER_FEMALE, id).Row().Scan(&user_id, &user.Name, &email, &user.Gender, &birthday, &phone, &passwd, &user.Fg_status, &nationalId, &membershipLocationId, &ranking, &ppversion, &ovoPhone, &ovoVerified, &accessToken, &refreshToken, &bindStatus, &linkageToken, &tokenUpdateTime, &ovoilp); err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, strconv.Itoa(id))
		return user, err
	}

	user.ID = int(user_id)
	user.Birthday = helper.FromNullString(birthday)
	user.Phone = helper.FromNullString(phone)
	user.Email = helper.FromNullString(email)
	user.Password = helper.FromNullString(passwd)
	user.OvoID = helper.FromNullString(ovoPhone)
	user.OvoVerified = helper.FromNullString(ovoVerified)
	user.NationalId = helper.FromNullString(nationalId)
	user.MemberShipLocationId = helper.FromNullInt(membershipLocationId)
	user.Ranking = helper.FromNullInt(ranking)
	if user.OvoVerified == "" {
		user.OvoVerified = "0"
	}
	user.PrivacyPolicyVersion = helper.FromNullString(ppversion)
	user.OvoWalletAccessToken = helper.FromNullString(accessToken)
	user.OvoWalletRefreshToken = helper.FromNullString(refreshToken)
	user.OvoWalletLinkageToken = helper.FromNullString(linkageToken)
	user.OvoWalletBindStatus = helper.FromNullString(bindStatus)
	if user.OvoWalletBindStatus == "" {
		user.OvoWalletBindStatus = "0"
	}
	user.OvoWalletIlp = helper.FromNullString(ovoilp)
	user.OvoWalletTokenUpdatedTime = helper.FromNullString(tokenUpdateTime)

	return user, nil
}

// GetCustomerWithOvoDetailsById function for getting customer with OVO detail by id
func (db *DBHandler) CustomerOvoByOvoPhone(ovoNumber string) (*model.User, error) {
	ctx := "GetCustomerWithOvoDetailsById"

	_sql := `SELECT
				customer_ovo.customer_id,
                customer_ovo.ovo_phone,
                customer_ovo.fg_verified as ovo_verified,
                customer_ovo.wallet_access_token as wallet_access_token,
                customer_ovo.wallet_refresh_token as wallet_refresh_token,
                customer_ovo.wallet_bind_status as wallet_bind_status,
				customer_ovo.wallet_linkage_token as wallet_linkage_token,
                customer_ovo.wallet_token_updated_time as wallet_token_updated_time ,
				customer_ovo.ovo_ilp as ovo_ilp 
            FROM customer_ovo 
            WHERE ovo_phone = ?`
	user := &model.User{}
	var (
		user_id										int64
		ovoPhone, ovoVerified, bindStatus, ovoilp           sql.NullString
		accessToken, refreshToken, linkageToken, tokenUpdateTime 	sql.NullString
	)

	if err := db.DB(false).Raw(_sql, ovoNumber).Row().Scan(&user_id, &ovoPhone, &ovoVerified, &accessToken, &refreshToken, &bindStatus, &linkageToken, &tokenUpdateTime, &ovoilp); err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, ovoNumber)
		return user, err
	}

	user.ID = int(user_id)
	user.OvoID = helper.FromNullString(ovoPhone)
	user.OvoVerified = helper.FromNullString(ovoVerified)
	if user.OvoVerified == "" {
		user.OvoVerified = "0"
	}
	user.OvoWalletAccessToken = helper.FromNullString(accessToken)
	user.OvoWalletRefreshToken = helper.FromNullString(refreshToken)
	user.OvoWalletLinkageToken = helper.FromNullString(linkageToken)
	user.OvoWalletBindStatus = helper.FromNullString(bindStatus)
	if user.OvoWalletBindStatus == "" {
		user.OvoWalletBindStatus = "0"
	}
	user.OvoWalletTokenUpdatedTime = helper.FromNullString(tokenUpdateTime)
	user.OvoWalletIlp = helper.FromNullString(ovoilp)

	return user, nil
}


func (this *DBHandler) UpdateCustomerOvoInfo(customer model.User) error {
	ctx := "UpdateCustomerOvoInfo"
	tx := this.DB(true).Begin()
	_sql := `UPDATE customer_ovo
            SET
				ovo_phone = ?, 
                wallet_access_token = ?,
                wallet_refresh_token = ?,
				wallet_linkage_token = ?,
                wallet_token_updated_time = ?,
				wallet_bind_status = ?,
				ovo_ilp = ?
            WHERE
                customer_id = ?`
	if err := tx.Exec(_sql, customer.OvoID, customer.OvoWalletAccessToken, customer.OvoWalletRefreshToken, customer.OvoWalletLinkageToken, 
		customer.OvoWalletTokenUpdatedTime, customer.OvoWalletBindStatus, customer.OvoWalletIlp ,customer.ID).Error; err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "changing")
		tx.Rollback()
		return err
	}
	tx.Commit()
	return nil
}

// function for getting detail user by email
func (this *DBHandler) GetCustomerByEmail(emailParam string) (*model.User, error) {
	ctx := "GetCustomerByEmail"

	_sql := `SELECT
                id AS user_id,
								email,
                name,
                CASE WHEN fg_gender = ?
                    THEN 'female'
                    ELSE 'male'
                END AS gender,
                birthday,
                passwd,
                phone,
                fg_status,
                national_id,
                membership_location_id,
                ranking,
				privacy_policy_version,
				customer_ovo.ovo_phone,
				customer_ovo.wallet_bind_status as ovo_wallet_bind_status
            FROM customers 
			LEFT JOIN customer_ovo on customers.id = customer_ovo.customer_id 
			WHERE email = ?`

	// declare user structure
	user := &model.User{}

	var (
		user_id, fg_status            int64
		name, gender, email           string
		passwd, ppv, ovoPhone                    sql.NullString
		phone, birthday, ovoWalletBindStatus               sql.NullString
		nationalId                    sql.NullString
		membershipLocationId, ranking sql.NullInt64
	)

	err := this.DB(false).Raw(_sql, FG_GENDER_FEMALE, emailParam).Row().Scan(&user_id, &email, &name, &gender, &birthday, &passwd, &phone, &fg_status, &nationalId, &membershipLocationId, &ranking, &ppv, &ovoPhone, &ovoWalletBindStatus)
	if err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, emailParam)
		return nil, err
	}

	user.ID = int(user_id)
	user.Name = name
	user.Email = email
	user.Gender = gender
	user.Birthday = helper.FromNullString(birthday)
	user.Password = helper.FromNullString(passwd)
	user.Phone = helper.FromNullString(phone)
	user.OvoID = helper.FromNullString(ovoPhone)
	user.Fg_status = int(fg_status)
	user.NationalId = helper.FromNullString(nationalId)
	user.MemberShipLocationId = helper.FromNullInt(membershipLocationId)
	user.Ranking = helper.FromNullInt(ranking)
	user.PrivacyPolicyVersion = helper.FromNullString(ppv)
	user.OvoWalletBindStatus = helper.FromNullString(ovoWalletBindStatus)
	if user.OvoWalletBindStatus == `` {
		user.OvoWalletBindStatus = "0"
	}
	return user, nil
}

// function for getting detail user by email or phone number
func (this *DBHandler) GetCustomerByEmailOrPhone(emailphone string, race bool) (*model.User, error) {
	ctx := "GetCustomerByEmail"
	db := this.DB(race)
	emailphone = strings.ToLower(emailphone)
	_sql := `SELECT
                id AS user_id,
                name,
                CASE WHEN fg_gender = ?
                    THEN 'female'
                    ELSE 'male'
                END AS gender,
                birthday,
                passwd,
                phone,
                fg_status,
				email,
                national_id,
                membership_location_id,
                ranking,
				privacy_policy_version,
				customer_ovo.ovo_phone,
				customer_ovo.wallet_bind_status as ovo_wallet_bind_status
            FROM customers 
			LEFT JOIN customer_ovo on customers.id = customer_ovo.customer_id 
			WHERE email = ? OR phone = ?`

	// declare user structure
	user := &model.User{}

	var (
		user_id, fg_status            int64
		name, gender                  string
		passwd, email, ppv            sql.NullString
		phone, birthday, ovoWalletBindStatus               sql.NullString
		nationalId, ovoPhone                    sql.NullString
		membershipLocationId, ranking sql.NullInt64
	)

	if err := db.Raw(_sql, FG_GENDER_FEMALE, emailphone, emailphone).Row().Scan(&user_id, &name, &gender, &birthday, &passwd, &phone, &fg_status, &email, &nationalId, &membershipLocationId, &ranking, &ppv, &ovoPhone, &ovoWalletBindStatus); err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, emailphone)
		return nil, err
	}

	user.ID = int(user_id)
	user.Name = name
	user.Email = helper.FromNullString(email)
	user.Gender = gender
	user.Birthday = helper.FromNullString(birthday)
	user.Password = helper.FromNullString(passwd)
	user.Phone = helper.FromNullString(phone)
	user.OvoID = helper.FromNullString(ovoPhone)
	user.Fg_status = int(fg_status)
	user.NationalId = helper.FromNullString(nationalId)
	user.MemberShipLocationId = helper.FromNullInt(membershipLocationId)
	user.Ranking = helper.FromNullInt(ranking)
	user.PrivacyPolicyVersion = helper.FromNullString(ppv)
	user.OvoWalletBindStatus = helper.FromNullString(ovoWalletBindStatus)
	if user.OvoWalletBindStatus == `` {
		user.OvoWalletBindStatus = "0"
	}
	return user, nil
}

func (this *DBHandler) GetCustomerByEmailPhone(email, phone string, race bool) (*model.User, error) {
	ctx := "GetCustomerByEmail"
	db := this.DB(race)
	value := email
	if email == "" {
		value = phone
	}
	_sql := `SELECT
                id AS user_id,
                name,
                CASE WHEN fg_gender = ?
                    THEN 'female'
                    ELSE 'male'
                END AS gender,
                birthday,
                passwd,
                phone,
                fg_status,
                national_id,
                membership_location_id,
                ranking,
				privacy_policy_version,
				customer_ovo.ovo_phone,
				customer_ovo.wallet_bind_status as ovo_wallet_bind_status
            FROM customers 
			LEFT JOIN customer_ovo on customers.id = customer_ovo.customer_id 
			WHERE email = ? OR phone = ?`

	// declare user structure
	user := &model.User{}

	var (
		user_id, fg_status            int64
		name, gender                  string
		passwd, ppv, ovoPhone                   sql.NullString
		sqlphone, birthday            sql.NullString
		nationalId, ovoWalletBindStatus                    sql.NullString
		membershipLocationId, ranking sql.NullInt64
	)

	if err := db.Raw(_sql, FG_GENDER_FEMALE, value, value).Row().Scan(&user_id, &name, &gender, &birthday, &passwd, &sqlphone, &fg_status, &nationalId, &membershipLocationId, &ranking, &ppv, &ovoPhone, &ovoWalletBindStatus); err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, value)
		return nil, err
	}

	user.ID = int(user_id)
	user.Name = name
	user.Email = email
	user.Gender = gender
	user.Birthday = helper.FromNullString(birthday)
	user.Password = helper.FromNullString(passwd)
	user.Phone = helper.FromNullString(sqlphone)
	user.OvoID = helper.FromNullString(ovoPhone)
	user.Fg_status = int(fg_status)
	user.NationalId = helper.FromNullString(nationalId)
	user.MemberShipLocationId = helper.FromNullInt(membershipLocationId)
	user.Ranking = helper.FromNullInt(ranking)
	user.PrivacyPolicyVersion = helper.FromNullString(ppv)
	user.OvoWalletBindStatus = helper.FromNullString(ovoWalletBindStatus)
	if user.OvoWalletBindStatus == `` {
		user.OvoWalletBindStatus = "0"
	}
	return user, nil
}

func (this *DBHandler) GetCustomerByPassCode(pass_code string) (*model.User, error) {
	ctx := "GetCustomerByPassCode"

	_sql := `SELECT id AS user_id, passwd, fg_status FROM customers WHERE resetpwd_passcode = ?`

	// declare user structure
	user := &model.User{}

	var (
		user_id, fg_status int64
		passwd             sql.NullString
	)

	if err := this.DB(false).Raw(_sql, pass_code).Row().Scan(&user_id, &passwd, &fg_status); err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, pass_code)
		return user, err
	}

	user.ID = int(user_id)
	user.Password = helper.FromNullString(passwd)
	user.Fg_status = int(fg_status)

	return user, nil
}

// function for getting detail user by email
// then validate the password
func (this *DBHandler) GetCustomerByEmailPass(email, password string) (*model.User, error) {
	ctx := "GetCustomerByEmailPass"

	// getting detail user from email
	user, err := this.GetCustomerByEmailOrPhone(email, false)

	if err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, email)
		return user, err

	}

	// valid password first before proceeding the account
	if !helper.HashChecker(user.Password, string(password)) {
		// throw new error
		err := errors.New("The password is not valid.")

		helper.Log(log.InfoLevel, err.Error(), ctx, email)
		return user, err
	}

	return user, nil
}

// function for getting customer from FB email or add new cust when it doesn't exist
func (db *DBHandler) GetCustomerByFBToken(token, clientVersion string) (*model.User, error) {
	ctx := "GetCustomerByFBToken"
	// set url
	uri := fmt.Sprintf(model.AUTH_URL_FB, token)

	FBResponse := &model.FBResponse{}
	helper.GetJson(uri, FBResponse)
	fbemail := FBResponse.Email

	if fbemail == "" {
		err := errors.New("can not get data from facebook token")
		helper.Log(log.InfoLevel, err.Error(), ctx, token)
		return nil, err
	}

	// getting detail user from email
	user, err := db.GetCustomerByEmail(fbemail)
	// assume that user exists
	if err != nil {
		if err == sql.ErrNoRows {
			fg_status := 1

			fbbday := FBResponse.Birthday
			fbname := FBResponse.Name
			fbgender := FBResponse.Gender

			// reformat the data
			// replace unicode from fbname
			fbname = helper.ReplaceStrings(fbname)
			fbbday = helper.FormatFBDate(fbbday)
			// bday := sql.NullString{}
			// if len(fbbday) > 0 {
			// 	bday = sql.NullString{String: fbbday, Valid: true}
			// }
			// fg_gender := FG_GENDER_MALE
			// if fbgender == "female" {
			// 	fg_gender = FG_GENDER_FEMALE
			// }
			// replace user
			user = &model.User{}
			user.Birthday = fbbday
			user.Email = fbemail
			user.Name = fbname
			user.Gender = fbgender
			user.Status = fg_status
			user.Fg_status = fg_status
		} else {
			helper.Log(log.InfoLevel, err.Error(), ctx, fbemail)
			return nil, err
		}
	}

	return user, nil
}

// function for getting customer from Google email or add new cust when it doesn't exist
func (db *DBHandler) GetCustomerByGoogleToken(token, clientVersion string) (*model.User, error) {
	ctx := "GetCustomerByGoogleToken"
	// set url
	uri := fmt.Sprintf(model.AUTH_URL_GOOGLE, token)

	GoogleResponse := &model.GoogleResponse{}
	helper.GetJson(uri, GoogleResponse)

	gemail := GoogleResponse.Email
	if gemail == "" {
		err := errors.New("invalid google_token value or google_token is expired")
		helper.Log(log.InfoLevel, err.Error(), ctx, token)
		return nil, err
	}

	// getting detail user from email
	user, err := db.GetCustomerByEmail(gemail)
	if err != nil {
		if err == sql.ErrNoRows {
			source := "hyper-google"
			fg_status := 1

			// insert new row to customer
			// fbid, _ := guser.GetString("id")
			gbday := GoogleResponse.Birthday
			gname := GoogleResponse.Name
			gender := GoogleResponse.Gender

			// reformat the data
			// replace unicode from gname
			gname = helper.ReplaceStrings(gname)
			gbday = helper.FormatFBDate(gbday)
			user = &model.User{
				Birthday: gbday,
				Email:    gemail,
				Name:     gname,
				Gender:   gender,
				Source:   source,
				Status:   fg_status,
				Fg_status: fg_status,
			}
		} else {
			helper.Log(log.InfoLevel, err.Error(), ctx, gemail)
			return nil, err
		}
	}
	
	return user, nil
}

func (db *DBHandler) GetCustomerByAppleToken(token, name string) (*model.User, error) {
	// Identity apple or andriod ios login and find audiance according to that
	ctx := "GetCustomerByAppleToken"
	aud := config.GetString("modules.apple.bundle_id")
	result, errToken := siwago.ValidateIdToken(aud, token)

	if !result.Valid {
		err := errors.New(errToken)
		helper.Log(log.ErrorLevel, err.Error(), "LoginWithApple", "")
		return nil, err
	}

	user, err := db.GetCustomerByEmail(result.Body.Email)

	if err != nil {
		if  err == sql.ErrNoRows {
			fg_status := 1
			source := "hyper-apple"
			user = &model.User{
				Email:  result.Body.Email,
				Name:   name,
				Source: source,
				Fg_status: fg_status,
				Status: fg_status,
			}
		}else{
			helper.Log(log.InfoLevel, err.Error(), ctx, result.Body.Email)
			return nil, err
		}
	}
	return user, nil
}

func (this *DBHandler) GetCustomerIDByEmail(email string) int {
	_sql := `SELECT id FROM customers WHERE email = ?`
	var (
		id int64
	)

	ctx := "GetCustomerIDByEmail"
	if err := this.DB(true).Raw(_sql, email).Row().Scan(&id); err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, email)
		return 0
	}

	return int(id)
}

func (this *DBHandler) UpdateProfile(user *model.User) (*model.User, error) {
	ctx := "UpdateProfile"

	if user.Email != "" && user.Email != user.OldEmail && this.GetCustomerIDByEmail(user.Email) > 0 {
		err := errors.New("email already exists")
		helper.Log(log.InfoLevel, err.Error(), ctx, user.Email)
		return user, err
	}

	if user.Email == "" {
		user.Email = user.OldEmail
	}

	if user.Phone == "" {
		user.Phone = user.OldPhone
	}

	// set gender
	fg_gender := FG_GENDER_MALE
	if user.Gender == "female" {
		fg_gender = FG_GENDER_FEMALE
	}

	tx := this.DB(true).Begin()
	if user.OldPassword != "" {
		// check old password and validate oldPassword
		if user.Password != `` {
			if !this.ValidatePassword(user.Password, user.OldPassword) {
				err := errors.New("old_password is wrong")
				helper.Log(log.InfoLevel, err.Error(), ctx, "")
				return user, err
			}
		}
		// generate new password hash
		new_password, err := this.GetPassword(user.NewPassword)

		if err != nil {
			helper.Log(log.InfoLevel, err.Error(), ctx, "")
			return user, err
		}
		_sql := `UPDATE customers
				SET
					name = ?, fg_gender = ?, birthday = ?, email = ?, passwd = ?, phone = ?, national_id = ?, membership_location_id = ?, privacy_policy_version = ?, pp_accept_time = ?
				WHERE id = ?`

		var e error 
		if user.Birthday != "" {
			e = tx.Exec(_sql, user.Name, fg_gender, user.Birthday, user.Email, new_password, user.Phone, user.NationalId, user.MemberShipLocationId, user.PrivacyPolicyVersion, user.PrivacyPolicyTime, user.ID).Error
		}else{
			e = tx.Exec(_sql, user.Name, fg_gender, nil, user.Email, new_password, user.Phone, user.NationalId, user.MemberShipLocationId, user.PrivacyPolicyVersion, user.PrivacyPolicyTime, user.ID).Error
		}
		if e != nil {
			tx.Rollback()
			helper.Log(log.InfoLevel, e.Error(), ctx, user.Name)
			return user, e
		}
	} else {
		// for updating user without password
		_sql := `UPDATE customers
				SET
					name = ?, fg_gender = ?, birthday = ?, email = ?, phone = ?, national_id = ?, membership_location_id = ?, privacy_policy_version = ?, pp_accept_time = ?
				WHERE id = ?`
		var e error
		if user.Birthday != "" {
			e = tx.Exec(_sql, user.Name, fg_gender, user.Birthday, user.Email, user.Phone, user.NationalId, user.MemberShipLocationId, user.PrivacyPolicyVersion, user.PrivacyPolicyTime, user.ID).Error
		}else{
			e = tx.Exec(_sql, user.Name, fg_gender, nil, user.Email, user.Phone, user.NationalId, user.MemberShipLocationId, user.PrivacyPolicyVersion, user.PrivacyPolicyTime, user.ID).Error
		}
		if e != nil {
			tx.Rollback()
			helper.Log(log.InfoLevel, e.Error(), ctx, user.Name)
			return user, e
		}
	}
	// when survey exists
	if user.Survey != "" {
		if !this.HasCustomerSurvey(user.ID) {
			if this.IsSurveyExist(user.Survey) {
				txs := this.DB(true).Begin()
				_sql := `INSERT INTO hyper_survey_answers (id_hyper_survey_list, customer_id) VALUES (?, ?)`
				if err := txs.Exec(_sql, user.Survey, user.ID).Error; err != nil {

					txs.Rollback()
					return user, err
				}

				txs.Commit()
			}
		}
	}

	// commit the query
	tx.Commit()

	updatedUser, err := this.GetCustomerById(user.ID)
	if err != nil {
		return user, err
	}
	return updatedUser, nil
}

/** function for getting list of address */
func (this *DBHandler) GetAddressesByCustID(uid, page, limit int, store_id string) (*model.AddressResponse, error) {
	ctx := "GetAddressesByCustID"
	minus := page - 1
	offset := minus * limit
	// declare address structure
	addresses := &model.AddressResponse{}
	data_addr := []model.DataIncludedAddress{}
	data_rel_addr := []model.ItemData{}
	range_area := config.GetFloat64("stores.range_area")

	_sql := `SELECT
                ca.id,
                CASE WHEN ca.fg_type = ?
                    THEN 'home'
                    ELSE 'office'
                    END AS address_type,
				ca.fullname,
				ca.address_label as label,
                ca.address,
                ca.address_number,
                ca.address_note,
                ca.latitude,
                ca.longitude,
                ca.mobile_number`
	if store_id != "" {
		_sql = _sql + `, st_distance_sphere(point(ca.longitude, ca.latitude), point(?, ?))/1000
		AS
		distance`
	}
	_sql = _sql + ` FROM customer_addresses ca
            INNER JOIN customers cust ON cust.id = ca.customer_id
            WHERE ca.fg_type = ?
						AND ca.customer_id = ?
          ORDER BY ca.created_time DESC
           LIMIT ?, ?`

	var (
		id                                  int64
		fullname, address, mobile_number    sql.NullString
		label, address_number, address_note sql.NullString
		latitude, longitude                 sql.NullString
		address_type                        string
		distance                            float64
	)

	var err, storeErr error
	var rows *sql.Rows
	var store *model.Store

	if store_id != "" {
		store, storeErr = this.GetStoreById(store_id)
		if storeErr != nil {
			fmt.Println(storeErr.Error())
			return addresses, storeErr
		}
		rows, err = this.DB(false).Raw(_sql, model.ADDR_TYPE_HYPER, store.Attributes.Longitude, store.Attributes.Latitude, model.ADDR_TYPE_HYPER, uid, offset, limit).Rows()
	} else {
		rows, err = this.DB(false).Raw(_sql, model.ADDR_TYPE_HYPER, model.ADDR_TYPE_HYPER, uid, offset, limit).Rows()
	}

	if err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "fetch")
		return addresses, err
	}
	defer rows.Close()

	for rows.Next() {
		if store_id != "" {
			if err := rows.Scan(&id, &address_type, &fullname, &label, &address, &address_number, &address_note, &latitude, &longitude, &mobile_number, &distance); err != nil {
				helper.Log(log.InfoLevel, err.Error(), "ctx", "scan")
				continue
			}
		} else {
			if err := rows.Scan(&id, &address_type, &fullname, &label, &address, &address_number, &address_note, &latitude, &longitude, &mobile_number); err != nil {
				helper.Log(log.InfoLevel, err.Error(), "ctx", "scan")
				continue
			}
		}

		addr := model.DataIncludedAddress{}
		addr.Type = "address"
		addr.ID = strconv.Itoa(int(id))
		addr.Attributes.Type = address_type
		addr.Attributes.Label = helper.FromNullString(label)
		addr.Attributes.Fullname = helper.FromNullString(fullname)
		addr.Attributes.Address = helper.FromNullString(address)
		addr.Attributes.Number = helper.FromNullString(address_number)
		addr.Attributes.Note = helper.FromNullString(address_note)
		addr.Attributes.Latitude = helper.FromNullString(latitude)
		addr.Attributes.Longitude = helper.FromNullString(longitude)
		addr.Attributes.Phone = helper.FromNullString(mobile_number)
		//for the sake old app
		if addr.Attributes.Label == "" {
			addr.Attributes.Label = addr.Attributes.Fullname
		}
		if store_id != "" {
			range_area = helper.GetDistanceLimit(store.Attributes.StoreType)
			addr.Attributes.IsNearStore = "0"
			if distance < range_area {
				addr.Attributes.IsNearStore = "1"
			}

		}
		rel_addr := model.ItemData{
			Type: "address",
			ID:   strconv.Itoa(int(id)),
		}

		data_addr = append(data_addr, addr)
		data_rel_addr = append(data_rel_addr, rel_addr)
	}

	addresses.Data.Type = "addresses"
	addresses.Data.ID = strconv.Itoa(uid)
	addresses.Data.Attributes.Title = "addresses"

	addresses.Data.Relationships.ShippingAddress.Data = data_rel_addr
	addresses.Included = data_addr

	return addresses, nil
}

func (this *DBHandler) GetAddressByID(addressId string, race bool) (*model.AddressAttributes, error) {
	ctx := "GetAddressByID"
	dbr := this.DB(race)

	_sql := `SELECT
			a.id,
			CASE WHEN a.fg_type = ?
			    THEN 'home'
			    ELSE 'office'
			    END AS address_type,
			a.fullname,
			a.address_label as label,
			a.address,
			a.address_number,
			a.address_note,
			a.latitude,
			a.longitude,
			a.mobile_number,
			a.zipcode,
			b.name AS country, c.province, d.city, e.district
                FROM customer_addresses a
                INNER JOIN customers cust ON cust.id = a.customer_id
                LEFT JOIN countries b ON a.country_id=b.id
                LEFT JOIN provinces c ON a.province_id=c.id
                LEFT JOIN cities d ON a.city_id=d.id
                LEFT JOIN districts e ON a.district_id=e.id
                WHERE a.id=? AND a.fg_type = ?`

	var (
		address_label, address_number, address_note, latitude, longitude, mobile_number, zip_code, country, province, city, district sql.NullString
	)

	addressAttributes := &model.AddressAttributes{}
	err := dbr.Raw(_sql, model.ADDR_TYPE_HYPER, addressId, model.ADDR_TYPE_HYPER).Row().Scan(
		&addressAttributes.Id, &addressAttributes.Type, &addressAttributes.Fullname, &address_label, &addressAttributes.Address, &address_number, &address_note,
		&latitude, &longitude, &mobile_number, &zip_code, &country,
		&province, &city, &district)
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error()+" address_id "+addressId, ctx, "fetch")
		if err == sql.ErrNoRows {
			newErr := "address_id" + addressId + " not found"
			err = errors.New(newErr)
		}

		return nil, err
	}
	//Commenting out the below call to disable Nearby Search Google API call
	//addressDetail, _ := GetDetailFromLatLng(latitude.String, longitude.String)

	if address_label.Valid {
		addressAttributes.Label = address_label.String
	} else {
		addressAttributes.Label = addressAttributes.Fullname
	}

	if address_number.Valid {
		addressAttributes.Number = address_number.String
	} else {
		addressAttributes.Number = ``
	}

	if address_note.Valid {
		addressAttributes.Note = address_note.String
	} else {
		addressAttributes.Note = ``
	}

	if latitude.Valid {
		addressAttributes.Latitude = latitude.String
	} else {
		addressAttributes.Latitude = ``
	}

	if longitude.Valid {
		addressAttributes.Longitude = longitude.String
	} else {
		addressAttributes.Longitude = ``
	}

	if mobile_number.Valid {
		addressAttributes.Phone = mobile_number.String
	} else {
		addressAttributes.Phone = ``
	}

	if zip_code.Valid {
		addressAttributes.Zip = zip_code.String
	} else {
		//	addressAttributes.Zip = addressDetail.Zip
	}

	if country.Valid {
		addressAttributes.Country = country.String
	} else {
		//	addressAttributes.Country = addressDetail.Country
	}

	if province.Valid {
		addressAttributes.Province = province.String
	} else {
		//	addressAttributes.Province = addressDetail.Province
	}

	if city.Valid {
		addressAttributes.City = city.String
	} else {
		//	addressAttributes.City = addressDetail.City
	}

	if district.Valid {
		addressAttributes.District = district.String
	} else {
		//	addressAttributes.District = addressDetail.District
	}

	return addressAttributes, nil
}

// function for adding new address
func (this *DBHandler) InsertNewAddress(pr model.Address, uid int) (string, error) {
	ctx := "InsertNewAddress"

	//for the sake old app
	if pr.Data.Attributes.Fullname == "" {
		pr.Data.Attributes.Fullname = pr.Data.Attributes.Label
	}

	//result := this.DB(true).Save(&custAddresses)
	_sql := `INSERT INTO customer_addresses
                (customer_id, fg_type, fullname, address, country_id, mobile_number, latitude, longitude, address_label, address_number, address_note, created_time)
            VALUES (?, ?, ?, ?, 104,?, ?, ?, ?, ?, ?, now())`

	result, err := this.DB(true).DB().Exec(_sql, uid, model.ADDR_TYPE_HYPER, pr.Data.Attributes.Fullname, pr.Data.Attributes.Address, pr.Data.Attributes.Phone, pr.Data.Attributes.Latitude, pr.Data.Attributes.Longitude, pr.Data.Attributes.Label, pr.Data.Attributes.Number, pr.Data.Attributes.Note)

	if err != nil {
		fmt.Println(err.Error())
		helper.Log(log.ErrorLevel, err.Error(), ctx, "inserting")
		return "", err
	}
	int_id, err := result.LastInsertId()
	return strconv.Itoa(int(int_id)), nil
}

// function for editting address
func (this *DBHandler) EditAddress(pr model.Address, uid, address_id int) error {
	ctx := "EditAddress"
	// check the existance data first
	if !this.IsAddressExist(uid, address_id) {
		err := errors.New("Cannot find address.")
		helper.Log(log.InfoLevel, err.Error(), ctx, "updating")
		return err
	}

	//for the sake old app
	if pr.Data.Attributes.Fullname == "" {
		pr.Data.Attributes.Fullname = pr.Data.Attributes.Label
	}

	tx := this.DB(true).Begin()
	_sql := `UPDATE customer_addresses
            SET
                fg_type = ?, fullname = ?,
                address = ?, mobile_number = ?,
                latitude = ?, longitude = ?,
                address_label = ?, address_number = ?, address_note = ?
            WHERE
            	customer_id = ? AND id = ? AND
				fg_type = ?`
	if err := tx.Exec(_sql, model.ADDR_TYPE_HYPER, pr.Data.Attributes.Fullname, pr.Data.Attributes.Address, pr.Data.Attributes.Phone, pr.Data.Attributes.Latitude, pr.Data.Attributes.Longitude, pr.Data.Attributes.Label, pr.Data.Attributes.Number, pr.Data.Attributes.Note, uid, address_id, model.ADDR_TYPE_HYPER).Error; err != nil {

		helper.Log(log.InfoLevel, err.Error(), ctx, "updating")
		tx.Rollback()
		return err
	}

	tx.Commit()

	return nil
}

// function for deleting address
func (this *DBHandler) DeleteAddress(uid, address_id int) error {
	ctx := "DeleteAddress"
	// check the existance data first
	if !this.IsAddressExist(uid, address_id) {
		err := errors.New("Cannot find address.")
		helper.Log(log.InfoLevel, err.Error(), ctx, "updating")
		return err
	}

	tx := this.DB(true).Begin()
	_sql := `DELETE FROM customer_addresses
			WHERE
				customer_id = ? AND
				id = ? AND
				fg_type = ?`
	if err := tx.Exec(_sql, uid, address_id, model.ADDR_TYPE_HYPER).Error; err != nil {
		tx.Rollback()

		helper.Log(log.InfoLevel, err.Error(), ctx, "deleting")
		return err
	}

	tx.Commit()
	return nil
}

// function to check existance the address
func (this *DBHandler) IsAddressExist(uid, address_id int) bool {
	ctx := "IsAddressExist"
	var id int

	_sql := `SELECT id
			FROM customer_addresses
			WHERE
				customer_id = ? AND id = ? AND
				fg_type = ?`
	if err := this.DB(false).Raw(_sql, uid, address_id, model.ADDR_TYPE_HYPER).Row().Scan(&id); err != nil {
		err := errors.New("Failed to get address data.")
		helper.Log(log.InfoLevel, err.Error(), ctx, strconv.Itoa(uid)+":"+strconv.Itoa(address_id))

		return false
	}

	return true
}

// function for change password
func (this *DBHandler) UpdateResetPassword(uid int, passCode string) error {
	ctx := "UpdateResetPassword"

	tx := this.DB(true).Begin()
	_sql := `UPDATE customers
            SET
                resetpwd_passcode = ?
            WHERE
                id = ?`
	if err := tx.Exec(_sql, passCode, uid).Error; err != nil {

		helper.Log(log.InfoLevel, err.Error(), ctx, "updating")
		tx.Rollback()
		return err
	}

	tx.Commit()

	return nil
}

// function for change password
func (this *DBHandler) ChangePassword(uid int, newPassword string) error {
	ctx := "ChangePassword"

	passwd, err := this.GetPassword(newPassword)

	if err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "changing")
		return err
	}

	tx := this.DB(true).Begin()
	_sql := `UPDATE customers
            SET
                passwd = ?, resetpwd_passcode = NULL
            WHERE
                id = ?`
	if err := tx.Exec(_sql, passwd, uid).Error; err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "changing")
		tx.Rollback()
		return err
	}

	tx.Commit()

	return nil
}

func (this *DBHandler) HasCustomerSurvey(uid int) bool {
	ctx := "GetCustomerSurvey"

	var total int

	_sql := `SELECT COUNT(id) total FROM hyper_survey_answers WHERE customer_id = ?`
	if err := this.DB(false).Raw(_sql, uid).Row().Scan(&total); err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, strconv.Itoa(uid))
		return false
	}

	// when total is greater than 0 it means cust has survey
	if total > 0 {
		return true
	}

	return false
}

// function for  password generation

func (this *DBHandler) GetPassword(passwd string) (string, error) {
	ctx := "GetPassword"
	password, err := helper.CreateHash(passwd)
	if err != nil {
		helper.Log(log.InfoLevel, "Failed to generate password.", ctx, passwd)
		return "", err
	}

	return password, nil
}

// function for bridging password validation
//
func (this *DBHandler) ValidatePassword(passwd, parsed_passwd string) bool {
	ctx := "ValidatePassword"

	if !helper.HashChecker(passwd, parsed_passwd) {
		helper.Log(log.InfoLevel, "Failed to validate password", ctx, "")
		return false
	}

	// log the result
	helper.Log(log.InfoLevel, "Succeeded to validate password", ctx, "")
	return true
}

func (this *DBHandler) IsSurveyExist(id string) bool {
	ctx := "IsSurveyExist"

	var total int

	_sql := `SELECT COUNT(id) total FROM hyper_survey_lists WHERE id = ?`
	if err := this.DB(false).Raw(_sql, id).Row().Scan(&total); err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, id)
		return false
	}

	// when total is greater than 0 it means cust has survey
	if total > 0 {
		return true
	}

	return false
}

func (this *DBHandler) GetTotalAddressesByCustID(id int) (int, error) {

	var total int
	_sql := `SELECT
                count(ca.id) total
            FROM customer_addresses ca
            LEFT JOIN customers cust ON cust.id = ca.customer_id
            WHERE ca.fg_type = ?
                AND ca.customer_id = ?`

	if err := this.DB(false).Raw(_sql, model.ADDR_TYPE_HYPER, id).Row().Scan(&total); err != nil {
		return 0, err
	}

	return total, nil
}

func (this *DBHandler) GetCustomerIDByPhone(phone string) int {
	_sql := `SELECT id FROM customers WHERE phone = ? OR phone = ?`
	var (
		id int64
		phone1 string
	)
	phone = helper.FormatPhoneNumber(phone)
	phone1 = `0`+phone
	ctx := "GetCustomerIDByEmail"
	if err := this.DB(false).Raw(_sql, phone, phone1).Row().Scan(&id); err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, phone)
		return 0
	}

	return int(id)
}

func (this *DBHandler) GetCustomerIDByEmailPhone(email, phone string) int {

	value := email
	if email == "" {
		value = phone
	}

	_sql := `SELECT id FROM customers WHERE email = ? OR phone =  ?`
	var (
		id int64
	)

	ctx := "GetCustomerIDByEmailPhone"
	if err := this.DB(false).Raw(_sql, value, value).Row().Scan(&id); err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, value)
		return 0
	}

	return int(id)
}

// function for change phone number
func (this *DBHandler) ChangeAddPhone(uid int, newPhone string) error {
	ctx := "ChangeAddPhone"

	tx := this.DB(true).Begin()
	_sql := `UPDATE customers
            SET
                phone = ?
            WHERE
                id = ?`
	if err := tx.Exec(_sql, newPhone, uid).Error; err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "changing")
		tx.Rollback()
		return err
	}

	tx.Commit()

	return nil
}

// function for registering new  to database
func (this *DBHandler) InsertNewCustomerOvo(user *model.User) (*model.User, error) {
	ctx := "InsertNewCustomerOvo"
	// Check if user ovo customer already exist
	_ovoCustomerSql := `SELECT count(*) FROM customer_ovo where customer_id = ?`
	var count int
	if err := this.DB(false).Raw(_ovoCustomerSql, user.ID).Row().Scan(&count); err != nil {
		helper.Log(log.InfoLevel, err.Error(), `InsertNewCustomerOvo`, `Existing customer check`)
		return user, err
	}
	if count > 0 {
		helper.Log(log.InfoLevel, `customer already exist`, `InsertNewCustomerOvo`, `Existing customer check`)
		return nil, errors.New(`customer already exist`)
	}


	tx := this.DB(true).Begin()
	_sql := `INSERT INTO customer_ovo
	               (customer_id, ovo_phone, wallet_bind_status, wallet_access_token, wallet_linkage_token, wallet_token_updated_time)
	           VALUES
	               (?, ?, ?, ?, ?, ?)`
	var e error
	e = tx.Exec(_sql, user.ID, user.OvoID, user.OvoWalletBindStatus, user.OvoWalletAccessToken, user.OvoWalletLinkageToken, time.Now()).Error

	if e != nil {
		helper.Log(log.InfoLevel, e.Error(), ctx, user.Email)
		tx.Rollback()
		return nil, e
	}
	tx.Commit()
	p_user, err := this.GetCustomerWithOvoDetailsById(user.ID)
	return p_user, err
}

func (this *DBHandler) UpdateLastLogin(uid int) error {
	ctx := "UpdateLastLogin"
	tx := this.DB(true).Begin()
	_sql := `UPDATE customers
            SET
                last_login = ?
            WHERE
                id = ?`
	if err := tx.Exec(_sql, time.Now().Format("2006-01-02 15:04:05"), uid).Error; err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "updating last login")
		tx.Rollback()
		return err
	}
	tx.Commit()
	return nil
}