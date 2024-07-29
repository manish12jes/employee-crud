package bca

import (
	"bytes"
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io/ioutil"
	"strconv"
	"strings"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	config "github.com/spf13/viper"
)

type Client struct {
	BaseURL    						string
	PaymetStatusUri    				string
	AccessTokenUri    				string
	PrivateKeyPath      			string
	PublicKeyPath      				string
	BcaPublicKeyPath				string
	AccessToken         			string
	TimeStamp           			string
	PrivateKey          			string
	PublicKey 						string
	ClientId            			string
	ClientSecret        			string
	HPMClientId            			string
	HPMClientSecret        			string
	ChannelId						string
	ChannelCode 					string
	ExternalId          			string
	PartnerServiceId    			string
	Origin              			string
	SignatureService  				string // Use Symmetric for other request
	SignatureOauth 					string // Use Asymmetric for Token request
}

// NewClient : Creates new BCA client
func NewClient() *Client {
	c := &Client{
		BaseURL: 				config.GetString(`payment.bca.base_url`),
		PaymetStatusUri: 		config.GetString(`payment.bca.payment_status_uri`),
		AccessTokenUri: 		config.GetString(`payment.bca.access_token_uri`),
		TimeStamp:      		getCurrentTimeString(),
		ClientSecret:   		config.GetString(`payment.bca.client_secret`),
		ClientId:       		config.GetString(`payment.bca.client_id`),
		HPMClientSecret:   		config.GetString(`payment.bca.hpm_client_secret`),
		HPMClientId:       		config.GetString(`payment.bca.hpm_client_id`),
		ChannelId:       		config.GetString(`payment.bca.channel_id`),
		ChannelCode:       		config.GetString(`payment.bca.channel_code`),
		PartnerServiceId:      	config.GetString(`payment.bca.partner_service_id`),
		ExternalId:     		strconv.FormatInt(time.Now().Unix(), 10) + helper.RandomNumber(10),
		PrivateKeyPath: 		config.GetString(`payment.bca.private_key_path`),
		PublicKeyPath: 			config.GetString(`payment.bca.public_key_path`),
		PublicKey: 				config.GetString(`payment.bca.public_key`),
		BcaPublicKeyPath: 		config.GetString(`payment.bca.bca_public_key_path`),
		PrivateKey: 			config.GetString(`payment.bca.private_key`),
	}
	return c
}

func (client *Client) GenerateAndSetOauthSignature() (error) {
	stringToSign := []byte(client.ClientId + "|" + client.TimeStamp)

	key, err := ioutil.ReadFile(client.PrivateKeyPath)
	if err != nil {
		return err
	}

	privateKey, err := loadPrivateKey(string(key))
	if err != nil {
		return err
	}
	h := sha256.New()
	h.Write(stringToSign)
	d := h.Sum(nil)

	signature, err := rsa.SignPKCS1v15(rand.Reader, privateKey, crypto.SHA256, d)
	if err != nil {
		return err
	}
	encodedSig := base64.StdEncoding.EncodeToString(signature)
	client.SignatureOauth = encodedSig
	return nil
}

func (client *Client) GenerateServiceSignature(method, uri, accessToken, requestTime, secret string, body []byte) (string, error ){
	h := sha256.New()
	if _, err := h.Write(body); err != nil {
		return "", err
	}
	if requestTime == "" {
		requestTime = client.TimeStamp
	}
	reqBodySHA := strings.ToLower(hex.EncodeToString(h.Sum(nil)))
	stringToSign := fmt.Sprintf("%s:%s:%s:%s:%s", method, uri, accessToken, reqBodySHA, requestTime)
	mac := hmac.New(sha512.New, []byte(secret))
	if _, err := mac.Write([]byte(stringToSign)); err != nil {
		return "", err
	}
	signatureService := base64.StdEncoding.EncodeToString(mac.Sum(nil))
	
	return signatureService, nil
}

func getCurrentTimeString() string {
	return time.Now().Format("2006-01-02T15:04:05+07:00")
}

func getAuthorizationHeaderByAccessToken(token string) string {
	return "Bearer " + token
}

// A Signer is can create signatures that verify against a public key.
type Signer interface {
	// Sign returns raw signature for the given data. This method
	// will apply the hash specified for the keytype to the data.
	Sign(data []byte) ([]byte, error)
}

func (client *Client ) GenerateAccessToken() (string, error){
	now := time.Now()
	exp := now.Add(time.Second * time.Duration(900))
	claims := &model.BCAAccessTokenClaims{
		config.GetString(`payment.bca.client_id`),
		jwt.StandardClaims{
			ExpiresAt: exp.Unix(),
			Issuer:    "hyperapi",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	t, err := token.SignedString([]byte(config.GetString("jwt_signature")))
	if err != nil {
		return "", nil
	}
	return t, nil
}

func (client *Client) ValidBCAAccessToken(token string) bool{
	l := len("Bearer")
	if len(token) > l+1 && token[:l] == "Bearer" {
		t, err := jwt.ParseWithClaims(token[l+1:], &model.BCAAccessTokenClaims{}, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return []byte(config.GetString("jwt_signature")), nil
		})
		if err != nil || !t.Valid {
			helper.Log(helper.InfoLevelLog, err.Error(), "validBCAAccessToken", "token not valid")
			return false
		}
	
		claims := t.Claims.(*model.BCAAccessTokenClaims)
		if claims.ClientID == `` || claims.ClientID != config.GetString(`payment.bca.client_id`) {
			return false
		}
		return true
	}
	return false
}

func (client *Client) ValidateBcaServiceSignature(method, signature, requestTime, uri, bearerAccessToken string, body []byte) bool{
	l := len("Bearer")
	accessToken := bearerAccessToken[l+1:]
	generatedSignature, err := client.GenerateServiceSignature(method, uri, accessToken, requestTime, client.HPMClientSecret, body)
	if err != nil {
		return false
	}
	return generatedSignature == signature
}

func (client *Client) ValidateOauthSignature(clientId, requestTime string, signature string) bool {
	key, err := ioutil.ReadFile(client.BcaPublicKeyPath)
	if err != nil {
		return false
	}
	publicKey, err := loadPublicKey(string(key))
	if err != nil {
		return false
	}
	h := sha256.New()
	h.Write([]byte(clientId + "|" + requestTime))
	d := h.Sum(nil)
	decodeSig, err2 := base64.StdEncoding.DecodeString(signature)
	if err2 != nil {
		return false
	}
	err = rsa.VerifyPKCS1v15(publicKey, crypto.SHA256, d, decodeSig)
	if err != nil {
		return false
	} else {
		return true
	}
}

func insertCarignReturnNth(s string, n int) string {
	var buffer bytes.Buffer
	var n_1 = n - 1
	var l_1 = len(s) - 1
	for i, rune := range s {
		buffer.WriteRune(rune)
		if i%n == n_1 && i != l_1 {
			buffer.WriteRune('\n')
		}
	}
	return buffer.String()
}

func loadPrivateKey(privateKeyStr string) (*rsa.PrivateKey, error) {
	var formatedPrivKey string
	if strings.Contains(privateKeyStr, "\n") {
		formatedPrivKey = privateKeyStr
	} else {
		formatedPrivKey = insertCarignReturnNth(privateKeyStr, 64)
	}

	var priv []byte
	if strings.HasPrefix(formatedPrivKey, "-----") {
		priv = []byte(formatedPrivKey)
	} else {
		priv = []byte("-----BEGIN RSA PRIVATE KEY-----\n" + formatedPrivKey + "\n-----END RSA PRIVATE KEY-----")
	}

	privPem, _ := pem.Decode(priv)
	if privPem == nil {
		err1 := errors.New("RSA private key can't read")
		return nil, err1
	}
	key, err2 := x509.ParsePKCS8PrivateKey(privPem.Bytes)
	if err2 != nil {
		return nil, err2
	}
	parsedKey, _ := key.(*rsa.PrivateKey)
	return parsedKey, nil
}

func loadPublicKey(publicKeyStr string) (*rsa.PublicKey, error) {
	var formatedPubKey string
	if strings.Contains(publicKeyStr, "\n") {
		formatedPubKey = publicKeyStr
	} else {
		formatedPubKey = insertCarignReturnNth(publicKeyStr, 64)
	}

	var pub []byte
	if strings.HasPrefix(formatedPubKey, "-----") {
		pub = []byte(formatedPubKey)
	} else {
		pub = []byte("-----BEGIN PUBLIC KEY-----\n" + formatedPubKey + "\n-----END PUBLIC KEY-----")
	}

	pubPem, _ := pem.Decode(pub)
	if pubPem == nil {
		err1 := errors.New("RSA public key can't read")
		return nil, err1
	}
	key, err2 := x509.ParsePKIXPublicKey(pubPem.Bytes)
	if err2 != nil {
		return nil, err2
	}
	parsedKey, _ := key.(*rsa.PublicKey)
	return parsedKey, nil
}

func (client *Client) ValidateInquiryMandatoryFields(payload model.BCABillInquiryRequest, storeID, userID string) (bool, string, string) {
	if payload.PartnerServiceId == `` {
		return false, `4002402`, `Missing Mandatory Field partnerServiceId`
	}else if payload.CustomerNo == `` {
		return false, `4002402`, `Missing Mandatory Field customerNo`
	}else if payload.VirtualAccountNo == `` {
		return false, `4002402`, `Missing Mandatory Field virtualAccountNo`
	}else if payload.InquiryRequestId == `` {
		return false, `4002402`, `Missing Mandatory Field inquiryRequestId`
	}

	if payload.CustomerNo != fmt.Sprintf("%s%s", userID, storeID) {
		return false, `4002401`, `Invalid Field Format customerNo`
	}
	return true, "", ""
}

func (client *Client) ValidatePaymentMandatoryFields(payload model.BCAPaymentFlagRequest, storeID, userID string) (bool, string, string) {
	if payload.PartnerServiceId == `` {
		return false, `4002502`, `Missing Mandatory Field partnerServiceId`
	}else if payload.CustomerNo == `` {
		return false, `4002502`, `Missing Mandatory Field customerNo`
	}else if payload.VirtualAccountNo == `` {
		return false, `4002502`, `Missing Mandatory Field virtualAccountNo`
	}else if payload.PaymentRequestId == `` {
		return false, `4002502`, `Missing Mandatory Field paymentRequestId`
	}

	if payload.CustomerNo != fmt.Sprintf("%s%s", userID, storeID) {
		return false, `4002501`, `Invalid Field Format customerNo`
	}
	return true, "", ""
}

func (client *Client) ValidPartnerServiceId(partnerServiceId string) (bool){
	return client.PartnerServiceId == partnerServiceId 
}