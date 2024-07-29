package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/olivere/elastic"

	"github.com/jinzhu/gorm"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/model"
	config "github.com/spf13/viper"
	"github.com/vanng822/go-solr/solr"
	"gopkg.in/redis.v5"
)

const BLOCK_ID_BANKS = "281"

var languageSource string

func SetLanguageSource(langID string) {
	if langID != "" {
		languageSource = langID
	}
}

func GetLanguageSource() string {
	if languageSource == "" {
		return "id"
	}
	return languageSource
}

// database handler
type DBHandler struct{}

func NewDBHandler() *DBHandler {
	return new(DBHandler)
}

// DB returns database connection.
// master parameter define if it should return master connection or slave connection.
func (dbh *DBHandler) DB(master bool) *gorm.DB {
	if master {
		return component.GetWriteDB()
	}
	return component.GetReadDB()
}

// solr handler
type ESHandler struct {
	client *elastic.Client
}

func NewESHandler(client *elastic.Client) *ESHandler {
	return &ESHandler{client: client}
}

// solr handler
type SolrHandler struct {
	client *solr.SolrInterface
}

func NewSolrHandler(client *solr.SolrInterface) *SolrHandler {
	return &SolrHandler{client: client}
}

// redis handler
type RedisHandler struct {
	attrNames   map[int]string
	queryFacets model.ProdFacets

	client *redis.Client
}

func NewRedisHandler(c *redis.Client) *RedisHandler {
	return &RedisHandler{
		client: c,
	}
}

func GetProdSrcAdapter() (model.ProdSrcAdapter, error) {
	var (
		adapter_type string      = config.GetString("product.source")
		adapter_con  interface{} = nil
	)

	if len(adapter_type) == 0 {
		adapter_type = model.PROD_SRC_DEFAULT
	}

	if adapter_type == model.PROD_SRC_SOLR {
		adapter_con = component.SolrClient(`products`)
	}

	if adapter_type == model.PROD_SRC_ES {
		adapter_con, _ = component.NewElastic(config.GetString("elasticserver.server"))
	}

	return NewProdSrcAdapter(adapter_type, adapter_con)
}

// Product Source
// ------------------------------------->
func NewProdSrcAdapter(name string, con interface{}) (model.ProdSrcAdapter, error) {
	if name == model.PROD_SRC_SOLR {
		return NewSolrHandler(con.(*solr.SolrInterface)), nil
	}

	if name == model.PROD_SRC_ES {
		return NewESHandler(con.(*elastic.Client)), nil
	}
	return nil, fmt.Errorf("unrecognized source type [%s]", name)
}

/**
@param: string keyword: the string to be translated
@param: bool isError: if the keyword string is error or not
@param: string lang: language key, either 'en' or 'id'
@param: []interface{} params: values to pass to fmt.Sprintf function to replace in the translated text
*/
func (redisHandler RedisHandler) Translate(keyword string, isError bool, lang string, params ...interface{}) string {
	var key string

	SetLanguageSource(lang)

	if isError {
		key = `hyper_glossaries_err_` + GetLanguageSource()
	} else {
		key = `hyper_glossaries_` + GetLanguageSource()
	}

	value, _ := redisHandler.client.HGet(key, keyword).Result()
	if value == `` {
		return strings.ToLower(keyword)
	} else {
		return fmt.Sprintf(value, params...)
	}
}

/**
@param: string keyword: the string to be translated
@param: bool isError: if the keyword string is error or not
@param: string lang: language key, either 'en' or 'id'
@param: []interface{} params: values to pass to fmt.Sprintf function to replace in the translated text
*/
func (redisHandler RedisHandler) SetOTP(phone string, value interface{}, expiration int) error {

	_, err := redisHandler.client.Set("otp-"+phone, value, time.Duration(expiration)*time.Second).Result()
	return err
}

func (redisHandler RedisHandler) GetOTP(phone string) (string, error) {

	val, err := redisHandler.client.Get("otp-" + phone).Result()
	return val, err
}

func (redisHandler RedisHandler) RemoveOTP(phone string) error {

	_, err := redisHandler.client.Del("otp-" + phone).Result()
	return err
}

func (redisHandler RedisHandler) GetBanks() (string, error) {

	return redisHandler.client.HGet("blocks", BLOCK_ID_BANKS).Result()

}

func (redisHandler RedisHandler) GetStoreImage(storeID_Mode string) (string, error) {

	return redisHandler.client.HGet("hyper_store_images", storeID_Mode).Result()
}

func (redisHandler RedisHandler) GetStoreBackgroundColor(storeID string) (string, error) {

	return redisHandler.client.HGet("hyper_store_background", storeID).Result()
}

func (redisHandler RedisHandler) AddOvoPointHistory(value interface{}) error {

	jsonVal, err := json.Marshal(value)
	if err != nil {
		return err
	}

	_, errL := redisHandler.client.RPush("hyper_ovopoint_histories", jsonVal).Result()
	if errL != nil {
		return errL
	}

	return nil
}

func (redisHandler RedisHandler) getLatestOvoPointHistory() (string, error) {

	val, err := redisHandler.client.LPop("hyper_ovopoint_histories").Result()
	if err != nil {
		return "", err
	}

	return val, nil

}

func (redisHandler RedisHandler) IsRedisErrNil(err error) bool {
	if err.Error() == redis.Nil.Error() {
		return true
	}
	return false
}

func (redisHandler RedisHandler) SetPaymentStatus(orderID, soNumber, paymentStatusID, message string, paymentMethod int) error {
	var redisVal, redisKey string
	var expiration int
	if paymentMethod == model.PAYMENT_BY_OVO {
		if config.GetBool("ovopos.cache.redis.enabled") {
			redisVal = fmt.Sprintf("%s|%s|%s", orderID, paymentStatusID, message)
			redisKey = config.GetString("ovopos.cache.redis.prefix") + soNumber
			expiration = config.GetInt("ovopos.cache.redis.expiration")
		}else {
			return errors.New("Payment Cache is disabled")
		}
	}else if paymentMethod == model.PAYMENT_BY_MIDTRANS {
		if config.GetBool("payment.midtrans.cache.redis.enabled") {
			redisVal = fmt.Sprintf("%s|%s|%s", orderID, paymentStatusID, message)
			redisKey = config.GetString("payment.midtrans.cache.redis.prefix") + soNumber
			expiration = config.GetInt("payment.midtrans.cache.redis.expiration")
		}else {
			return errors.New("Payment Cache is disabled")
		}
	}else if paymentMethod == model.PAYMENT_BY_SHOPEEPAY {
		if config.GetBool("payment.shopeepay.cache.redis.enabled") {
			redisVal = fmt.Sprintf("%s|%s|%s", orderID, paymentStatusID, message)
			redisKey = config.GetString("payment.shopeepay.cache.redis.prefix") + soNumber
			expiration = config.GetInt("payment.shopeepay.cache.redis.expiration")
		}else {
			return errors.New("Payment Cache is disabled")
		}
	}else if paymentMethod == model.PAYMENT_BY_BCA {
		if config.GetBool("payment.bca.cache.redis.enabled") {
			redisVal = fmt.Sprintf("%s|%s|%s", orderID, paymentStatusID, message)
			redisKey = config.GetString("payment.bca.cache.redis.prefix") + soNumber
			expiration = config.GetInt("payment.bca.cache.redis.expiration")
		}else {
			return errors.New("Payment Cache is disabled")
		}
	}
	_, err := redisHandler.client.Set(redisKey, redisVal, time.Duration(expiration)*time.Second).Result()
	return err
}

func (redisHandler RedisHandler) setTokenDiscount(token string) error {
	redisKey := "hyper_discount_token"
	expiration := config.GetInt("discount.cache.redis.expiration")
	_, err := redisHandler.client.Set(redisKey, token, time.Duration(expiration)*time.Second).Result()
	return err
}

func (redisHandler RedisHandler) GetPaymentStatus(soNumber string, paymentMethod int) (string, error) {
	if paymentMethod == model.PAYMENT_BY_OVO {
		if config.GetBool("ovopos.cache.redis.enabled") {
			redisKey := config.GetString("ovopos.cache.redis.prefix") + soNumber
			val, err := redisHandler.client.Get(redisKey).Result()
			return val, err
		}
	}else if paymentMethod == model.PAYMENT_BY_MIDTRANS {
		if config.GetBool("payment.midtrans.cache.redis.enabled") {
			redisKey := config.GetString("payment.midtrans.cache.redis.prefix") + soNumber
			val, err := redisHandler.client.Get(redisKey).Result()
			return val, err
		}
	}else if paymentMethod == model.PAYMENT_BY_SHOPEEPAY {
		if config.GetBool("payment.shopeepay.cache.redis.enabled") {
			redisKey := config.GetString("payment.shopeepay.cache.redis.prefix") + soNumber
			val, err := redisHandler.client.Get(redisKey).Result()
			return val, err
		}
	}else if paymentMethod == model.PAYMENT_BY_BCA {
		if config.GetBool("payment.bca.cache.redis.enabled") {
			redisKey := config.GetString("payment.bca.cache.redis.prefix") + soNumber
			val, err := redisHandler.client.Get(redisKey).Result()
			return val, err
		}
	}
	return "", errors.New("Payment Cache is disabled")
}

func (redisHandler RedisHandler) RemovePaymentStatus(soNumber string) error {
	if config.GetBool("ovopos.cache.redis.enabled") {
		redisKey := config.GetString("ovopos.cache.redis.prefix") + soNumber
		_, err := redisHandler.client.Del(redisKey).Result()
		return err
	}
	return errors.New("Payment Cache is disabled")
}

func (redisHandler RedisHandler) GetPulsaInfo() ([]model.PulsaSKUInfo, error) {
	var info []model.PulsaSKUInfo
	skuRedisKey := config.GetString("digital.pulsa.redis.key.skus")
	storeID := config.GetString("digital.pulsa.store_id")

	val, err := redisHandler.client.Get(skuRedisKey).Result()
	if err != nil {
		return nil, err
	}

	var temp map[string]map[string]model.PulsaSKUInfo
	if err := json.Unmarshal([]byte(val), &temp); err != nil {
		return nil, err
	}

	byStore, ok := temp[storeID]
	if !ok {
		return nil, errors.New("Store not found")
	}
	for _, v := range byStore {
		info = append(info, v)
	}

	return info, nil

}

func (redisHandler RedisHandler) GetPulsaInfoByVariant(variantID string) (model.PulsaSKUInfo, model.PulsaVariantInfo, error) {
	info, _ := redisHandler.GetPulsaInfo()

	if len(info) > 0 {
		for _, v := range info {
			vs, ok := v.ProductVariants[variantID]
			if ok {
				return v, vs, nil
			}
		}
	}
	return model.PulsaSKUInfo{}, model.PulsaVariantInfo{}, nil
}

func (redisHandler RedisHandler) SetOVOWalletUse(data map[string]string) error {
	jsonStr, err := json.Marshal(data)
	
	if err != nil {
		return err
	}
	redisHandler.client.HSet("ovo_walllet_cash_points_used", data[`so_number`], jsonStr)
	return nil
}

func (redisHandler RedisHandler) GetOVOWalletUse(soNumber string) (map[string]string, error) {
	var data map[string]string
	value, err := redisHandler.client.HGet("ovo_walllet_cash_points_used", soNumber).Result()
	if err != nil {
		return data, err
	}
	err = json.Unmarshal([]byte(value), &data)
	if err != nil {
		return data, err
	}
	return data, nil
}

func (redisHandler RedisHandler) DeleteOVOWalletUse(field string) error {
	redisHandler.client.HDel("ovo_walllet_cash_points_used", field).Result()
	return nil
}

func (redisHandler RedisHandler) GetStaticImageV2(key string) (string, error) {
	return redisHandler.client.HGet("hyper_static_images_v2", key).Result()
}

func (redisHandler RedisHandler) RemoveBCAVirtualAccount(va string) error {
	if config.GetBool("payment.bca.cache.redis.enabled") {
		redisKey := config.GetString("payment.bca.cache.redis.key")
		redisKey = redisKey + va
		_, err := redisHandler.client.Del(redisKey).Result()
		return err
	}
	return errors.New("Payment Cache is disabled")
}

func (redisHandler RedisHandler) SetBCAVirtualAccountData(data map[string]string) error {
	jsonStr, err := json.Marshal(data)
	if err != nil {
		return err
	}
	err = redisHandler.RemoveBCAVirtualAccount(data[`accountNo`])
	if err != nil {
		return err
	}
	expiration := config.GetInt("payment.bca.countdown_timer") + config.GetInt("payment.bca.buffer_time")
	redisKey := config.GetString("payment.bca.cache.redis.key")
	redisKey = redisKey + data[`accountNo`]
	_, err = redisHandler.client.Set(redisKey, jsonStr, time.Duration(expiration)*time.Second).Result()
	return err
}

func (redisHandler RedisHandler) GetBCAVirtualAccountData(va string) (map[string]string, error) {
	var data map[string]string
	redisKey := config.GetString("payment.bca.cache.redis.key")
	redisKey = redisKey + va
	value, err := redisHandler.client.Get(redisKey).Result()
	if err != nil {
		return data, err
	}
	err = json.Unmarshal([]byte(value), &data)
	if err != nil {
		return data, err
	}
	return data, nil
}

func (redisHandler RedisHandler) GetCreditCardImage(cardType string) string {
	if cardType == `` {
		return config.GetString(`default_images.credit_card`)
	}
	res, err := redisHandler.client.HGet("hyper_static_images", cardType).Result()
	if err !=nil {
		return config.GetString(`default_images.credit_card`)
	}
	return res
}

func (redisHandler RedisHandler) GetSmsErrorEmailTime() string {
	value, err := redisHandler.client.Get(`sms_error_last_email`).Result()
	if err != nil {
		return ""
	}
	return value
}

func (redisHandler RedisHandler) SetSmsErrorEmailTime() {
	redisHandler.client.Set("sms_error_last_email", time.Now().Format("20060102"), time.Duration(15)*time.Minute).Result()
}