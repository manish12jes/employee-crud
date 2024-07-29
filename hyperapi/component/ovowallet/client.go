package ovo

import (
	"crypto"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"io/ioutil"
	mathRand "math/rand"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	config "github.com/spf13/viper"

	"github.com/mataharimall/hyperapi/helper"
)

// NewClient : Creates new Ovo client
func NewClient(baseURL, apiKey, appID, mid, tid, merchantID, storeCode, clientId, clientSecret, partnerId, externalId, deviceId, accessToken string) *Client {
	//random := strconv.FormatInt(time.Now().Unix(), 10)

	c := &Client{
		BaseURL:      baseURL,
		APIKey:       apiKey,
		AppID:        appID,
		MID:          mid,
		TID:          tid,
		MerchantID:   merchantID,
		StoreCode:    storeCode,
		LocaleID:     "en",
		TimeStamp:    getCurrentTimeString(), // mandatory in all APIs
		ClientSecret: clientSecret,
		ClientId:     clientId,   // mandatory in [B2B2C Access Token, B2B Access Token]
		PartnerId:    partnerId,  // mandatory in [Account Binding, Account Unbinding, Direct Debit, Refund, Direct Debit Status]
		ExternalId:   externalId, // mandatory in all APIs
		DeviceId:     deviceId,   // mandatory in all APIs
		AccessToken:  accessToken,
		//PrivateKey:   ClientPrivateKey,
		Version: "v1.0",
	}
	return c
}

func (client *Client) SetLocale(localeID string) {
	client.LocaleID = localeID
}

func (client *Client) setErrMessage(data map[string]map[string]string) {
	ErrMessage = data
}

func (client *Client) setAsymmetricSignature() {
	stringToSign := client.ClientId + "|" + client.TimeStamp

	//privateKeyFilePath := "/root/.ssh/ovo_wallet/id_rsa_ovo", "/home/localadmin/.ssh/ovo_dian/private.pem"
	privateKeyFilePath := config.GetString(`ovowallet.private_key_path`)
	privateKey, err := ioutil.ReadFile(privateKeyFilePath)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `setAsymmetricSignature`, "setAsymmetricSignature.Client")
		return
	}

	sigByte := GenerateSignature(privateKey, stringToSign)

	client.SignatureAsymmetric = hex.EncodeToString(sigByte)

	publicKey, err := ioutil.ReadFile(config.GetString(`ovowallet.public_key_path`))
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `setAsymmetricSignature`, "setAsymmetricSignature.Client")
		return
	}

	specs := Specs{
		ClientID:   client.ClientId,
		PrivateKey: string(privateKey),
		PublicKey:  string(publicKey),
		Timestamp:  client.TimeStamp,
	}
	err = Validate(client.SignatureAsymmetric, AccessToken, specs)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `setAsymmetricSignature`, "setAsymmetricSignature.Client")
	}
}

func (client *Client) setSymmetricSignature(method, url, accessToken string, requestBody interface{}) {
	key := client.ClientSecret

	b, err := json.Marshal(requestBody)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `setSymmetricSignature`, "setSymmetricSignature.Client")
		return
	}

	reqBody := ""
	if method != http.MethodGet && string(b) != "{}" {
		reqBody = string(b)
	}

	//reqBody = encodeString(reqBody)
	reqBodySHA, _ := transformRequestBody(b)

	s := fmt.Sprintf("%s:%s:%s:%s:%s", method, url, accessToken, reqBodySHA, client.TimeStamp)
	stringToSign := []byte(s)

	mac := hmac.New(sha512.New, []byte(key))
	mac.Write(stringToSign)
	expectedMAC := mac.Sum(nil)

	client.SignatureSymmetric = hex.EncodeToString(expectedMAC)

	privateKeyFilePath := config.GetString(`ovowallet.private_key_path`)
	privateKey, err := ioutil.ReadFile(privateKeyFilePath)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `setSymmetricSignature`, "setSymmetricSignature.Client")
		return
	}

	publicKey, err := ioutil.ReadFile(config.GetString(`ovowallet.public_key_path`))
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `setSymmetricSignature`, "setSymmetricSignature.Client")
		return
	}

	specs := Specs{
		ClientID:     client.ClientId,
		PrivateKey:   string(privateKey),
		PublicKey:    string(publicKey),
		ClientSecret: key,
		HTTPMethod:   method,
		URI:          url,
		RawBody:      []byte(reqBody),
		Timestamp:    client.TimeStamp,
		AccessToken:  accessToken,
	}
	err = Validate(client.SignatureSymmetric, Symmetric, specs)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `setSymmetricSignature`, "setSymmetricSignature.Client")
	}
}

func (client *Client) signature(method, url, timeStamp string) {

	key := client.ClientSecret
	shaKey := sha256.Sum256([]byte(key))
	stringKey := hex.EncodeToString(shaKey[:])

	s := fmt.Sprintf("%s%s%s %s", client.ClientId, timeStamp, method, url)
	stringToSign := []byte(s)

	mac := hmac.New(sha256.New, []byte(stringKey))
	mac.Write(stringToSign)
	expectedMAC := mac.Sum(nil)
	sig := hex.EncodeToString(expectedMAC)

	//fmt.Println(fmt.Sprintf("[setSymmetricSignature] reqBody: %s, stringToSign: %s, signature: %s", reqBody, stringToSign, sig))

	client.Signature = sig
}

func rangeIn(low, hi int) int {
	return low + mathRand.Intn(hi-low)
}

func (client *Client) signatureForAccountBinding(method, url string, requestBody interface{}) {

	b, err := json.Marshal(requestBody)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `signatureForAccountBinding`, "signatureForAccountBinding.Client")
		return
	}

	reqBody := ""
	if method != http.MethodGet && string(b) != "{}" {
		reqBody = string(b)
	}

	reqBodySHA, _ := transformRequestBody([]byte(reqBody))
	s := fmt.Sprintf("%s:%s:%s:%s", method, url, reqBodySHA, client.TimeStamp)
	stringToSign := []byte(s)
	privateKeyFilePath := config.GetString(`ovowallet.private_key_path`)
	privateKey, err := ioutil.ReadFile(privateKeyFilePath)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `signatureForAccountBinding`, "signatureForAccountBinding.Client")
		return
	}

	signer, err := parsePrivateKey(privateKey)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `signatureForAccountBinding`, "signatureForAccountBinding.Client")
	}
	signed, err := signer.Sign(stringToSign)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `signatureForAccountBinding`, "signatureForAccountBinding.Client")
	}
	sig := hex.EncodeToString(signed)

	client.SignatureAsymmetric = sig

	publicKey, err := ioutil.ReadFile(config.GetString(`ovowallet.public_key_path`))
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `signatureForAccountBinding`, "signatureForAccountBinding.Client")
		return
	}

	specs := Specs{
		PrivateKey: string(privateKey),
		PublicKey:  string(publicKey),
		HTTPMethod: method,
		URI:        url,
		RawBody:    []byte(reqBody),
		Timestamp:  client.TimeStamp,
	}
	err = Validate(client.SignatureAsymmetric, Asymmetric, specs)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), `signatureForAccountBinding`, "signatureForAccountBinding.Client")
	}
}

func (client *Client) setAccessToken(token string) {
	client.AccessToken = token
}

func getCurrentTimeString() string {
	return fmt.Sprintf(time.Now().Format("2006-01-02T15:04:05.000-07:00"))
}

func getEpochCurrentTime() string {
	/// timestamp in Epoch format
	nanos := time.Now().UnixNano()

	millis := nanos / 1000000

	return strconv.Itoa(int(millis))
}

func getBearerAuthHeaderByToken(token string) string {

	return "Bearer " + token // not required in [B2B Access Token API, Refresh B2B2C Access Token API, Account Binding API]
}

func transformRequestBody(body []byte) (string, error) {
	sha256Body := sha256.Sum256(body)
	hexBody := hex.EncodeToString(sha256Body[:])
	finalBody := strings.ToLower(hexBody)
	return finalBody, nil
}

// A Signer is can create signatures that verify against a public key.
type Signer interface {
	// Sign returns raw signature for the given data. This method
	// will apply the hash specified for the keytype to the data.
	Sign(data []byte) ([]byte, error)
}

func newSignerFromKey(k interface{}) (Signer, error) {

	var sshKey Signer
	switch t := k.(type) {
	case *rsa.PrivateKey:
		sshKey = &rsaPrivateKey{t}
	default:
		fmt.Println(fmt.Sprintf("ssh: unsupported key type: %v", k))
		return nil, fmt.Errorf("ssh: unsupported key type %T", k)
	}
	//fmt.Println(fmt.Sprintf("newsigner: %v", sshKey))
	return sshKey, nil
}

type rsaPrivateKey struct {
	*rsa.PrivateKey
}

// Sign signs data with rsa-sha256
func (r *rsaPrivateKey) Sign(data []byte) ([]byte, error) {
	h := sha256.New()
	h.Write(data)
	d := h.Sum(nil)
	return rsa.SignPKCS1v15(rand.Reader, r.PrivateKey, crypto.SHA256, d)
}

// parsePublicKey parses a PEM encoded private key.
func parsePrivateKey(pemBytes []byte) (Signer, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		fmt.Println("ssh: no key found")
		return nil, errors.New("ssh: no key found")
	}

	//fmt.Println(fmt.Sprintf("block type: %v; block: %v", reflect.TypeOf(block), block.Type))
	var rawkey interface{}
	switch block.Type {
	case "RSA PRIVATE KEY":
		rsa, err := x509.ParsePKCS1PrivateKey(block.Bytes)
		if err != nil {
			fmt.Println(fmt.Sprintf("Error parsing ParsePKCS1PrivateKey: %v", err))
			return nil, err
		}
		rawkey = rsa
	default:
		fmt.Println(fmt.Sprintf("unsupported key type"))
		return nil, fmt.Errorf("ssh: unsupported key type %q", block.Type)
	}
	return newSignerFromKey(rawkey)
}

func encodeString(str string) string {
	//str = strings.ReplaceAll(str, "+", "-")
	//str = strings.ReplaceAll(str, "/", "_")
	//str = strings.ReplaceAll(str, "=+$", "")
	m := regexp.MustCompile("/\\+/g")
	str = m.ReplaceAllString(str, "-")
	m = regexp.MustCompile("/\\//g")
	str = m.ReplaceAllString(str, "_")
	m = regexp.MustCompile("/\\=+$/")
	str = m.ReplaceAllString(str, "")

	//return str.replace(/\+/g, '-').replace(/\//g, '_').replace(/\=+$/, '');

	return str
}

func GenerateSignature(prvKeyPem []byte, stringToSign string) []byte {
	block, _ := pem.Decode(prvKeyPem)
	if block == nil {
		panic("failed to parse root certificate PEM")
	}
	privKey, err := x509.ParsePKCS1PrivateKey(block.Bytes) //x509.ParseCertificate(block.Bytes)
	if err != nil {
		panic("failed to parse certificate: " + err.Error())
	}
	h := sha256.Sum256([]byte(stringToSign))

	s, err := rsa.SignPKCS1v15(rand.Reader, privKey, crypto.SHA256, h[:])
	if err != nil {
		panic("failed to sign:" + err.Error())
	}

	return s
}

func contains(list []string, element string) bool {
	for _, e := range list {
		if e == element {
			return true
		}
	}
	return true
}
