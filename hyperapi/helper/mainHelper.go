package helper

import (
	"bytes"
	"crypto/md5"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"math"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/model"
	log "github.com/sirupsen/logrus"
	"github.com/spf13/cast"
	"github.com/spf13/viper"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
)

const (
	InfoLevelLog  = log.InfoLevel
	ErrorLevelLog = log.ErrorLevel
	FatalLevelLog = log.FatalLevel
	PanicLevelLog = log.PanicLevel
)

// StringSliceContains returns true if a string is contained in a string-slice
func StringSliceContains(s []string, e string) bool {
	for _, a := range s {
		if a == e {
			return true
		}
	}
	return false
}

func RandomString(strlen int) string {
	rand.Seed(time.Now().UTC().UnixNano())
	const chars = "abcdefghijklmnopqrstuvwxyz0123456789"
	chars_length := len(chars)
	result := make([]byte, strlen)
	for i := 0; i < strlen; i++ {
		result[i] = chars[rand.Intn(chars_length)]
	}
	return string(result)
}
func FromNullByte(s sql.NullString) (map[string]string, error) {
	if s.Valid {
		var m map[string]string
		err := json.Unmarshal([]byte(s.String), &m)
		return m, err
	}
	res := make(map[string]string)
	return res, nil
}

func FromNullString(s sql.NullString) string {
	if s.Valid {
		return s.String
	}
	return ""
}

func ConcatIfNotNull(args ...sql.NullString) string {
        csvString := make([]string,0)
        for _, v := range args {
                s := FromNullString(v)
                if s != "" {
                        csvString = append(csvString, s)
                }
        }
        return strings.Join(csvString, `,`)
}

func FromNullFloat(s sql.NullFloat64) float64 {
	if s.Valid {
		return s.Float64
	}
	return 0.00
}

func FromNullInt(i sql.NullInt64) int64 {
	if i.Valid {
		return i.Int64
	}

	return 0
}

func FloatToString(fl float64, decimal ...int) string {
	// to convert a float number to a string
	num_dec := 0
	if len(decimal) > 0 {
		num_dec = decimal[0]
	}
	return strconv.FormatFloat(fl, 'f', num_dec, 64)
}

func Log(level log.Level, message string, context string, scope string) {
	entry := log.WithFields(log.Fields{
		"topic":   "hyperapi",
		"context": context,
		"scope":   scope,
	})
	switch level {
	case log.DebugLevel:
		entry.Debug(message)
	case log.InfoLevel:
		entry.Info(message)
	case log.WarnLevel:
		entry.Warn(message)
	case log.ErrorLevel:
		entry.Error(message)
	case log.FatalLevel:
		entry.Fatal(message)
	case log.PanicLevel:
		entry.Panic(message)
	}
}

// function for formating FB date into sql date
func FormatFBDate(str string) string {
	layout := "01/02/2006"
	t, err := time.Parse(layout, str)

	if err != nil {
		return ""
	}

	return t.Format("2006/01/02")
}

/**
 * getjson from url & assign it to struct
 */
func GetJson(url string, target interface{}) error {
	url = strings.Replace(url, " ", "+", -1)
	r, err := http.Get(url)
	if err != nil {
		return err
	}
	defer r.Body.Close()

	return json.NewDecoder(r.Body).Decode(target)
}

// function for validating email address
func ValidateEmail(email string) bool {
	Re := regexp.MustCompile(`^[a-z0-9._%+\-]+@[a-z0-9.\-]+\.[a-z]{2,4}$`)

	return Re.MatchString(strings.ToLower(email))
}

func PostContent(uri string, form *bytes.Buffer) (string, error) {
	ctx := "PostContent"

	req, err := http.NewRequest("POST", uri, form)
	if err != nil {
		Log(log.ErrorLevel, err.Error(), ctx, uri)
		return "", err
	}
	req.Header.Add("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Add("Content-Length", strconv.Itoa(form.Len()))

	resp, err := new(http.Client).Do(req)
	if err != nil {
		Log(log.ErrorLevel, err.Error(), ctx, uri)
		return "", err
	}
	defer resp.Body.Close()
	content, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		Log(log.ErrorLevel, err.Error(), ctx, uri)
		return "", err
	}

	return string(content), nil
}

func IsVersionLower(current_version, global_version string) (bool, error) {
	gv := strings.Split(global_version, ".")
	cv := strings.Split(current_version, ".")

	// check length version then append the rest
	if len(gv) == 1 {
		gv = append(gv, "0")
		gv = append(gv, "0")
	} else if len(gv) == 2 {
		gv = append(gv, "0")
	}

	if len(cv) == 1 {
		cv = append(cv, "0")
		cv = append(cv, "0")
	} else if len(cv) == 2 {
		cv = append(cv, "0")
	}

	gv_major, err := strconv.Atoi(gv[0])
	if err != nil {
		return false, err
	}
	gv_minor, err := strconv.Atoi(gv[1])
	if err != nil {
		return false, err
	}
	gv_build, err := strconv.Atoi(gv[2])
	if err != nil {
		return false, err
	}

	cv_major, err := strconv.Atoi(cv[0])
	if err != nil {
		return false, err
	}
	cv_minor, err := strconv.Atoi(cv[1])
	if err != nil {
		return false, err
	}
	cv_build, err := strconv.Atoi(cv[2])
	if err != nil {
		return false, err
	}

	// do calculation
	if (cv_major < gv_major) || (cv_major == gv_major && cv_minor < gv_minor) || (cv_major == gv_major && cv_minor == gv_minor && cv_build < gv_build) {
		return true, nil
	}

	return false, nil
}

// function for replacing multiple strings
func ReplaceStrings(text string) string {
	// transform from unicode first
	text = StripCtlAndExtFromUnicode(text)

	r := strings.NewReplacer(
		"\"", " ",
		"'", " ",
		"\t", "",
		"\r\n", ", ",
		"\n", ", ",
		"\u2013", "-",
		"\u2014", "-",
		"\u00A0", "\u0020", // &nbsp; to space
		"\u00B1", "+/-", // plus-min sign to manual sign
		"\u2019", "'", // Right single quotation mark
		"\u00EC", "i", // Latin Small Letter I with grave
	)

	// Replace all pairs.
	return r.Replace(text)
}

// function for transforming unicode
func StripCtlAndExtFromUnicode(str string) string {
	isOk := func(r rune) bool {
		return r < 32 || r >= 127
	}
	// The isOk filter is such that there is no need to chain to norm.NFC
	t := transform.Chain(norm.NFKD, transform.RemoveFunc(isOk))
	// This Transformer could also trivially be applied as an io.Reader
	// or io.Writer filter to automatically do such filtering when reading
	// or writing data anywhere.
	str, _, _ = transform.String(t, str)
	return str
}

// fucntion for generate email content
// @param {string} fileContent 		template file name
func GenerateEmailContent(fileContent, lang string) string {
	ctx := "GenerateEmailContent"

	// Set email path email template
	templatePath := viper.GetString("directory.email_notification_templates")
	// Set header file
	headerPath, _ := filepath.Abs(templatePath + model.TMPL_EMAIL_HEADER + ".html")
	h, err := ioutil.ReadFile(headerPath)
	if err != nil {
		Log(log.ErrorLevel, err.Error(), ctx, fileContent)
	}
	// Set Content file
	contentPath, _ := filepath.Abs(templatePath + fileContent + "_" + lang + ".html")
	r, err := ioutil.ReadFile(contentPath)
	if err != nil {
		Log(log.ErrorLevel, err.Error(), ctx, fileContent)
	}
	// Set Footer File
	footerPath, _ := filepath.Abs(templatePath + model.TMPL_EMAIL_FOOTER + ".html")
	f, err := ioutil.ReadFile(footerPath)
	if err != nil {
		Log(log.ErrorLevel, err.Error(), ctx, fileContent)
	}

	content := string(h) + string(r) + string(f)

	return content
}

func GetProtocol(isTLS bool) string {
	// check tls first to get protocol
	if isTLS {
		return "https://"
	} else {
		return "http://"
	}
}

func GetProtocolInternal(isClientTLS bool) string {
	forceSSL := viper.IsSet("ssl_only") && viper.GetBool("ssl_only")
	return GetProtocol(isClientTLS || forceSSL)
}

// GetSelfLink function to get self link
// Deprecated: use c.Request().URL.String()
func GetSelfLink(c echo.Context) string {
	return c.Request().URL.String()
}

func GetHostUrl(c echo.Context) string {
	return GetProtocolInternal(c.IsTLS() || c.Scheme() == "https") + c.Request().Host
}

func GetPaginationLink(c echo.Context, total int) model.HistoryLinks {
	page := "1"
	per_page := "10"

	if c.QueryParam("page") != "" {
		page = c.QueryParam("page")
	}

	if c.QueryParam("per_page") != "" {
		per_page = c.QueryParam("per_page")
	}

	intpage, _ := strconv.Atoi(page)
	intper_page, _ := strconv.Atoi(per_page)

	uri := GetHostUrl(c) + c.Request().URL.Path

	total_page := math.Ceil(float64(total) / float64(intper_page))

	var (
		self, next, prev, first, last, params string
		intnext, intprev, intfirst, intlast   int
		param                                 []string
	)

	if int(total_page) >= 1 {
		for k, v := range c.Request().URL.Query() {
			if k == "page" {
				if intpage >= 1 && intpage < int(total_page) {
					intnext = intpage + 1
				}

				if intpage > 1 && intpage <= int(total_page) {
					intprev = intpage - 1
				}

			} else {
				param = append(param, k+"="+v[0])
			}
		}

		intfirst = 1
		intlast = int(total_page)

		params = strings.Join(param, "&")
	}

	link := model.HistoryLinks{}

	// set page querystring based on total page and data
	if len(params) > 0 {
		params = "?" + params

		first = uri + params + "&page=" + strconv.Itoa(intfirst)
		last = uri + params + "&page=" + strconv.Itoa(intlast)
		link.First = &first
		link.Last = &last

		if intprev == 0 {
			link.Prev = nil
		} else {
			prev = uri + params + "&page=" + strconv.Itoa(intprev)
			link.Prev = &prev
		}

		if intnext == 0 {
			link.Next = nil
		} else {
			next = uri + params + "&page=" + strconv.Itoa(intnext)
			link.Next = &next
		}
	} else {
		first = uri + "?page=" + strconv.Itoa(intfirst)
		last = uri + "?page=" + strconv.Itoa(intlast)
		link.First = &first
		link.Last = &last

		if intprev == 0 {
			link.Prev = nil
		} else {
			prev = uri + "?page=" + strconv.Itoa(intprev)
			link.Prev = &prev
		}

		if intnext == 0 {
			link.Next = nil
		} else {
			next = uri + "?page=" + strconv.Itoa(intnext)
			link.Next = &next
		}
	}

	self = c.Request().URL.String()
	link.Self = &self

	return link
}

func IsFloat(f string) bool {
	_, err := strconv.ParseFloat(f, 64)
	if err != nil {
		return false
	}
	return true
}

func GetBannerURL(store_id int, id, host string, isTLS bool) string {
	return fmt.Sprintf("%s%s/categories/stores/%s/banner/%s", GetProtocolInternal(isTLS), host, strconv.Itoa(store_id), id)
}

func GetPCPURL(store_id int, id, host string, isTLS bool) string {
	return fmt.Sprintf("%s%s/categories/store/%s/product/%s", GetProtocolInternal(isTLS), host, strconv.Itoa(store_id), id)
}

func GetProductURL(id, host string, isTLS bool) string {
	return fmt.Sprintf("%s%s/products/id/%s", GetProtocolInternal(isTLS), host, id)
}

func GetDetailOrderURL(id, host string, isTLS bool) string {
	return fmt.Sprintf("%s%s/orders/detail/%s", GetProtocolInternal(isTLS), host, id)
}

func GetThankYouPageURL(soNumber, host string, isTLS bool) string {
	return fmt.Sprintf("%s%s/pages/payment/thankyou/%s", GetProtocolInternal(isTLS), host, soNumber)
}

func GetInstructionURL(soNumber, host string, isTLS bool) string {
	return fmt.Sprintf("%s%s/pages/payment/instruction/%s", GetProtocolInternal(isTLS), host, soNumber)
}

func GetHelpPageURL(pageType string, host string, isTLS bool) string {
	return fmt.Sprintf("%s%s/pages/help/%s", GetProtocolInternal(isTLS), host, pageType)
}

func GetPaymentCheckURL(paymentMethod int, soNumber string, host string, isTLS bool) string {
	if paymentMethod == model.PAYMENT_BY_NOBU_QR {
		return fmt.Sprintf("%s%s/payment/nobuqr/status/%s", GetProtocolInternal(isTLS), host, soNumber)
	}else if paymentMethod == model.PAYMENT_BY_MIDTRANS {
		return fmt.Sprintf("%s%s/payment/midtrans/status/%s", GetProtocolInternal(isTLS), host, soNumber)
	}else if paymentMethod == model.PAYMENT_BY_SHOPEEPAY {
		return fmt.Sprintf("%s%s/payment/shopeepay/status/%s", GetProtocolInternal(isTLS), host, soNumber)
	}else if paymentMethod == model.PAYMENT_BY_BCA {
		// for bca payment status is checked using virtua; account
		// here soNumber is virtual account
		return fmt.Sprintf("%s%s/payment/bca-va/status/%s", GetProtocolInternal(isTLS), host, soNumber)
	}
	return fmt.Sprintf("%s%s/payment/status/%s", GetProtocolInternal(isTLS), host, soNumber)
}
func GetVendorProductURL(store_id , id, host string, isTLS bool) string {
	return fmt.Sprintf("%s%s/products/vendor/%s/store/%s", GetProtocolInternal(isTLS), host, id, store_id)
}

func GetTopSaleURL(store_id, host string, isTLS bool) string {
	return fmt.Sprintf("%s%s/products/topsale/store/%s", GetProtocolInternal(isTLS), host, store_id)
}

func GetFlashSaleURL(id, store_id, host string, isTLS bool) string {
	return fmt.Sprintf("%s%s/products/flashsale/%s/store/%s", GetProtocolInternal(isTLS), host, id ,store_id)
}

func GetDailyRecommendationURL(store_id, host string, isTLS bool) string {
	return fmt.Sprintf("%s%s/products/dailyrecommendation/store/%s", GetProtocolInternal(isTLS), host, store_id)
}

func GetHyperCategoryCode(cat string) string {
	codes := strings.Split(cat, "-")
	if len(codes) > 1 {
		return codes[1]
	}

	return "-"
}

func _getFixIndexByModulus(sourceLength int, currentIdx int) (idx int) {
	if currentIdx >= sourceLength {
		newIdx := math.Mod(float64(currentIdx), float64(sourceLength))
		return _getFixIndexByModulus(sourceLength, int(newIdx))
	}

	return currentIdx
}

func GetHyperFanBgColorAndTextColor(k int) (bgColor string, textColor string) {
	backgroundColors := []string{
		"#0288D1",
		"#039BE5",
		"#03A9F4",
		"#29B6F6",
		"#59BCE9",
		"#76CFF7",
		"#89DBFF",
		"#9FE1FE",
		"#FFA000",
		"#FFB300",
		"#FFC107",
		"#FFCA28",
		"#FDD835",
		"#FFEB3B",
		"#FFEE58",
		"#FFEE58",
		"#0277BD",
		"#0288D1",
		"#039BE5",
		"#15A4EA",
		"#18B1FC",
		"#39BDFE",
		"#54C7FF",
		"#7DD4FE",
		"#FFD54F",
		"#FFE082",
		"#FDD835",
		"#FFFF00",
		"#FFF176",
		"#FFF59D",
		"#FFF9C4",
	}

	k = _getFixIndexByModulus(len(backgroundColors), k)
	bgColor = backgroundColors[0]
	textColor = "#FFFFFF"

	if len(backgroundColors) > k {
		bgColor = backgroundColors[k]
		if (k >= 5 && k <= 7) || (k >= 12 && k <= 15) || (k >= 20) {
			textColor = "#0288D1"
		}
	}

	return bgColor, textColor
}

func GenerateDeepLink(url string) string {
	return fmt.Sprintf("<script> window.location.href ='%s';</script>", url)
}

func IsBannerDisplayed(start, end string) bool {
	today := time.Now()
	start_time, _ := time.ParseInLocation("2006-01-02 15:04:05", start, today.Location())
	end_time, _ := time.ParseInLocation("2006-01-02 15:04:05", end, today.Location())

	return today.After(start_time) && today.Before(end_time)
}

func GetDiscount(base, effective float64) float64 {
	return 100 - math.Floor(((effective / base) * 100))
}

func GetRemainingTime(endtime string) string {
	endts, err := MysqlDateTimeToTime(endtime)
	if err != nil {
		fmt.Println(endtime, "error")
		return "0"
	}
	return strconv.Itoa(int((endts.Unix() * 1000) - (time.Now().Add(time.Hour*7).Unix() * 1000)))
}

func Translate(key string) string {
	return key
}

func GetGlossaryKeyword(keyword string) string {
	return strings.Replace(strings.ToLower(keyword), " ", "_", -1)
}

func GenUniqueTimeString() string {
	t := time.Now()
	return t.Format("20060102_15:04:05.99999999")
}

func _generateOrderNumber(prefix string) string {
	now := time.Now()
	seconds := now.Unix()
	nanoSeconds := now.Nanosecond()
	t := time.Now().UnixNano()
	x := rand.Int63()

	s1 := rand.NewSource((t >> 1) + x)
	r1 := rand.New(s1)
	random := r1.Intn(99) + 1

	return prefix + strconv.FormatInt(seconds, 10) + strconv.FormatInt(int64(math.Ceil(float64(nanoSeconds)/float64(10000000))), 10) + strconv.Itoa(random)
}

func GenerateSoNumber() string {
	return _generateOrderNumber(`H`)
}

func GenerateSoStoreNumber() string {
	return _generateOrderNumber(`S`)
}

func SetTimeHour(hm string) string {
	t, err := time.Parse("15:04:05", hm)
	if err != nil {
		return ""
	}

	return t.Format("15:04")
}

func GetDeliveryDate(so_date string, dayofweek int64) string {
	ret_layout := "2006-01-02"
	dayofweekInt := int(dayofweek)

	st, err := MysqlDateTimeToTime(so_date)
	if err != nil {
		return ""
	}

	so_dayofweek := int(st.Weekday())
	if so_dayofweek == 0 {
		so_dayofweek = 7
	}

	var difference int
	if dayofweekInt >= so_dayofweek {
		difference = dayofweekInt - so_dayofweek
	} else {
		difference = 7 - so_dayofweek + dayofweekInt
	}

	return st.AddDate(0, 0, difference).Format(ret_layout)
}

func MysqlDateTimeToTime(timeStr string) (time.Time, error) {
	t, err := time.Parse("2006-01-02 15:04:05", timeStr)
	if err != nil {
		t, err = time.Parse("2006-01-02T15:04:05+07:00", timeStr)
		if err != nil {
			return t, err
		}
	}

	return t, nil
}

func PriceFormat(price int64) string {
	return Comma(price)
}

func PriceFormatWithPrefix(price int64) string {
	//$product_total = 'Rp ' . number_format($product_total, 0, '.', ',');
	return `Rp ` + Comma(price)
}

/*
Comma
from https://github.com/dustin/go-humanize
 Comma produces a string form of the given number in base 10 with
 commas after every three orders of magnitude.
 e.g. Comma(834142) -> 834,142
*/
func Comma(v int64) string {
	sign := ""
	if v < 0 {
		sign = "-"
		v = 0 - v
	}

	parts := []string{"", "", "", "", "", "", ""}
	j := len(parts) - 1

	for v > 999 {
		parts[j] = strconv.FormatInt(v%1000, 10)
		switch len(parts[j]) {
		case 2:
			parts[j] = "0" + parts[j]
		case 1:
			parts[j] = "00" + parts[j]
		}
		v = v / 1000
		j--
	}
	parts[j] = strconv.Itoa(int(v))

	return sign + strings.Join(parts[j:], ",")
}

func Dot(v int64) string {
	sign := ""
	if v < 0 {
		sign = "-"
		v = 0 - v
	}

	parts := []string{"", "", "", "", "", "", ""}
	j := len(parts) - 1

	for v > 999 {
		parts[j] = strconv.FormatInt(v%1000, 10)
		switch len(parts[j]) {
		case 2:
			parts[j] = "0" + parts[j]
		case 1:
			parts[j] = "00" + parts[j]
		}
		v = v / 1000
		j--
	}
	parts[j] = strconv.Itoa(int(v))

	return sign + strings.Join(parts[j:], ".")
}

func GetMaxOrderAmountConfig(storeType, deliveryType string) (maxAmount float64, applicable bool) {
       key := "checkout.review.max_order_amount"
       switch storeType {
       case model.STORE_TYPE_NEXTDAY:
               key = key + ".nextday"
       case model.STORE_TYPE_EXPRESS, model.STORE_TYPE_PRIMO:
               key = key + ".express"
       default :
               key = key + ".default"
       }

       if deliveryType == `shipping` {
	       key = key + ".shipping"
       } else {
	       key = key + ".pickup"
       }
       if viper.IsSet(key) && viper.GetInt(key) > 0 {
               maxAmount = float64(viper.GetInt(key))
               applicable = true
       }
       return
}


// CalculateConvenienceFee applies a total factored convenience fee based on store-id
func CalculateConvenienceFee(total int64, storeID string) (int64) {
	free := int64(0)
	//factor := int64(0)
	cost := free
	// minCost := free
	/*var specificStores = viper.GetStringSlice("checkout.review.packaging.specific_stores")
	if len(specificStores) > 0 && !StringSliceContains(specificStores, storeID) {
		// config has specific stores - DONT CHARGE if store isn't specified
		return free
	}
	var excludeStores = viper.GetStringSlice("checkout.review.packaging.exclude_stores")
	if len(excludeStores) > 0 && StringSliceContains(excludeStores, storeID) {
		// config has excluded stores - DONT CHARGE if store is excluded
		return free
	}
	if viper.IsSet("checkout.review.packaging.min_charge") && int64(viper.GetInt("checkout.review.packaging.min_charge")) > free {
		minCost = int64(viper.GetInt("checkout.review.packaging.min_charge"))
	}
	if !viper.IsSet("checkout.review.packaging.charges") || int64(viper.GetInt("checkout.review.packaging.charges")) <= free ||
		!viper.IsSet("checkout.review.packaging.per_amount") || int64(viper.GetInt("checkout.review.packaging.per_amount")) <= free {
		return minCost
	}
	factor = int64(math.Floor(float64(total) / float64(viper.GetInt("checkout.review.packaging.per_amount"))))
	cost = factor * int64(viper.GetInt("checkout.review.packaging.charges"))
	if cost < minCost {
		return minCost
	}
	if viper.IsSet("checkout.review.packaging.max_charge") && int64(viper.GetInt("checkout.review.packaging.max_charge")) < cost {
        return int64(viper.GetInt("checkout.review.packaging.max_charge"))
	}*/
	return cost;
}

// CalculateDeliveryCost same as GetDeliveryCostAndFreeness but returns 0 amount if delivery is free
// Provide distance = 0 for default behaviour 
func CalculateDeliveryCost(total int64, storeType string, distance int) (deliveryCost int64, eligibleForFree bool) {
	deliveryCost, eligibleForFree = GetDeliveryCostAndFreeness(total, storeType, distance)
	if eligibleForFree {
		deliveryCost = int64(0)
	}
	return deliveryCost, eligibleForFree
}

// GetDeliveryCostConfig returns config for a given store type and distance.
// Provide distance = 0 for default behaviour 
func GetDeliveryCostConfig(storeType string, distance int, total int64) (freeShippingEnabled bool, minCostForFreeShipping int64, charges int64) {
	key := "checkout.review.delivery_cost"
	switch storeType {
	case model.STORE_TYPE_REGULAR:
		key = key + ".default"
	case model.STORE_TYPE_NEXTDAY:
		key = key + ".nextday"
	case model.STORE_TYPE_EXPRESS:
		key = key + ".express"
	case model.STORE_TYPE_PRIMO:
		key = key + ".express"
	}

	distanceBased := viper.GetStringSlice(key + ".upto") // flattened array of distance, amount, free_above
	matchFound := false
	if distance > 0 && len(distanceBased) > 0 && len(distanceBased) % 3 == 0 {
		for i := 0; i < len(distanceBased); i += 3 {
			if d, err := strconv.Atoi(distanceBased[i]); err == nil && d >= distance {
				x, e1 := strconv.ParseInt(distanceBased[i + 1], 10, 64)
				y, e2 := strconv.ParseInt(distanceBased[i + 2], 10, 64)
				if e1 == nil && e2 == nil {
					charges = x
					minCostForFreeShipping = y
					matchFound = true
					break
				}
			}
		}
	}

	if !matchFound {
		// no match found in distance based config - fallback to default config
		charges = int64(viper.GetInt(key + ".default.amount"))
		minCostForFreeShipping = int64(viper.GetInt(key + ".default.free_above"))
	}

	baseCartAmount := int64(viper.GetInt(key + ".base_shipping_cart_amount"))

	quotient, remainder := total / baseCartAmount, total % baseCartAmount
 	if remainder > 0 {
 		quotient = quotient + 1
 	}
 	charges = charges * quotient

	// minCostForFreeShipping < 0 implies free shipping is turned off 
	freeShippingEnabled = (minCostForFreeShipping >= 0)
	if (!freeShippingEnabled) { minCostForFreeShipping = int64(math.MaxInt64) }
	return freeShippingEnabled, minCostForFreeShipping, charges
}

func GetClientVersion(source string) string {
	xv := strings.Split(source,"_")
	length := len(xv)
	if(length > 1){
		return xv[length-1]
	}
	return source
}

// GetDeliveryCostAndFreeness calculates the delivery cost and free-ness eligibility based on configs & total parameter
// Provide distance = -1 for default behaviour
func GetDeliveryCostAndFreeness(total int64, storeType string, distance int) (deliveryCost int64, eligibleForFree bool) {
	freeShippingEnabled, minFreeShipping, deliveryCost := GetDeliveryCostConfig(storeType, distance, total)
	if !freeShippingEnabled {
		// no need to check the amount
		return deliveryCost, false
	}

	eligibleForFree = (total >= minFreeShipping)
	return deliveryCost, eligibleForFree
}

// FormatTimeForEmail is equivalent of PHP format of date('l, d/m/Y - H:i')
func FormatTimeForEmail(time time.Time) string {
	return time.Format(`Monday, 02/01/2006 - 15:04`)
}

func CopyStringMap(source map[string]string, destination *map[string]string, excludeKeys ...string) {
Mainloop:
	for i, v := range source {
		for _, excludeKey := range excludeKeys {
			if excludeKey == i {
				continue Mainloop
			}
		}
		(*destination)[i] = v
	}
}

func StringInSlice(str string, list []string) bool {
	for _, v := range list {
		if v == str {
			return true
		}
	}
	return false
}

// @param {string} fileContent 		template file name
func FileGetContent(FilePath string) (string, error) {
	// Get Content File
	contentPath, _ := filepath.Abs(FilePath)

	file, err := os.Open(contentPath)
	if err != nil {
		return ``, err
	}
	defer file.Close()

	r, err := ioutil.ReadAll(file)
	if err != nil {
		return ``, err
	}

	return string(r), nil
}

func round(num float64) int {
	return int(num + math.Copysign(0.5, num))
}

// RoundFloat
func RoundFloat(num float64, precision int) float64 {
	output := math.Pow(10, float64(precision))
	return float64(round(num*output)) / output
}

func RandomNumber(strlen int) string {
	rand.Seed(time.Now().UTC().UnixNano())
	const chars = "0123456789"
	chars_length := len(chars)
	result := make([]byte, strlen)
	for i := 0; i < strlen; i++ {
		result[i] = chars[rand.Intn(chars_length)]
	}
	return string(result)
}

/**
 * InArray like PHP in_array function
 * @param  {[type]} val   interface{}  [description]
 * @param  {[type]} array interface{}) (exists       bool, index int [description]
 * @return {[type]}       [description]
 * source: http://codereview.stackexchange.com/questions/60074/in-array-in-go
 */
func InArray(val interface{}, array interface{}) (exists bool, index int) {
	if array == nil {
		return false, -1
	}
	exists = false
	index = -1

	switch reflect.TypeOf(array).Kind() {
	case reflect.Slice:
		s := reflect.ValueOf(array)

		for i := 0; i < s.Len(); i++ {
			if reflect.DeepEqual(val, s.Index(i).Interface()) == true {
				index = i
				exists = true
				return
			}
		}
	}

	return
}

// GetSubjectEmail get subject email from config email
func GetSubjectEmail(subject string) (string, error) {
	subjectFileContent, err := ioutil.ReadFile(viper.GetString(`directory.notification_email_subject_file`))
	if err != nil {
		return "", err
	}

	type subjectsStruct struct {
		Subject map[string]string `json:"subject"`
	}
	var subjects subjectsStruct
	json.Unmarshal(subjectFileContent, &subjects)

	return subjects.Subject["hyper_"+subject], nil
}

// IsDigitalStore checking for store type
func IsDigitalStore(storeID string) bool {
	for _, v := range viper.GetStringSlice("digital.stores") {
		if v == storeID {
			return true
		}
	}
	return false
}

// GetDigitalType get type of digital stores
func GetDigitalType(storeID string) string {
	switch storeID {
	case viper.GetString("digital.pulsa.store_id"):
		return model.DIGITAL_PRODUCT_TYPE_PULSA
	}

	return ""
}

// SetDigitalCartExtras setup cart extras for digital cart related attributes
func SetDigitalCartExtras(digital_type, number string) map[string]interface{} {
	return map[string]interface{}{
		"digital": map[string]string{
			"type":   digital_type,
			"number": number,
		},
	}
}

func SortPulsaVariant(vals map[string]model.PulsaVariantInfo) []model.PulsaVariantInfo {
	var keys []int
	for k := range vals {
		keys = append(keys, cast.ToInt(k))
	}
	sort.Ints(keys)

	var result []model.PulsaVariantInfo
	for _, v := range keys {
		result = append(result, vals[cast.ToString(v)])
	}
	return result
}

//encode with md5, return string
func MD5(text string) string {
	algorithm := md5.New()
	algorithm.Write([]byte(text))
	return hex.EncodeToString(algorithm.Sum(nil))
}

func ProductDataTypeJSONv3Compatability(data map[string]interface{}) map[string]interface{} {

	//attribute_ids
	//[]int => []string
	if v, ok := data["attribute_ids"]; ok {
		data["attribute_ids"] = cast.ToStringSlice(v)
	}

	//brand_id
	//int => string
	if v, ok := data["brand_id"]; ok {
		data["brand_id"] = cast.ToString(v)
	}

	//brand_image
	//if not exist, set brand_image as empty string
	if _, ok := data["brand_image"]; !ok {
		data["brand_image"] = ""
	}

	//category_id
	//int => string
	if v, ok := data["category_id"]; ok {
		data["category_id"] = cast.ToString(v)
	}

	//category_ids
	//[]int => []string
	if v, ok := data["category_ids"]; ok {
		data["category_ids"] = cast.ToStringSlice(v)
	}

	//deal_ids
	//if not exist, set deal_ids as null
	//if exist cast to []int
	if v, ok := data["deal_ids"]; ok {
		data["deal_ids"] = cast.ToIntSlice(v)
	} else {
		data["deal_ids"] = nil
	}

	//hashtags
	//if not exist, set hashtags with null
	if _, ok := data["hashtags"]; !ok {
		data["hashtags"] = nil
	}

	//limit_quantity_on_cart
	//int => string
	if v, ok := data["limit_quantity_on_cart"]; ok {
		data["limit_quantity_on_cart"] = cast.ToString(v)
	}

	//master_product_variant_status_id
	//int => string
	if v, ok := data["master_product_variant_status_id"]; ok {
		data["master_product_variant_status_id"] = cast.ToString(v)
	}

	//normal_price
	//int => string
	if v, ok := data["normal_price"]; ok {
		data["normal_price"] = cast.ToString(v)
	}

	//package_weight
	//float => string
	if v, ok := data["package_weight"]; ok {
		data["package_weight"] = cast.ToString(v)
	}

	//shipping_methods
	//if not exist  set default as empty []
	if _, ok := data["shipping_methods"]; !ok {
		data["shipping_methods"] = make([]string, 0)
	}

	//store_id
	//int => string
	if v, ok := data["store_id"]; ok {
		data["store_id"] = cast.ToString(v)
	}

	//weight
	//float => string
	if v, ok := data["weight"]; ok {
		data["weight"] = cast.ToString(v)
	}

	return data
}

func IsAlNum(s string) bool {
	return regexp.MustCompile(`^[a-zA-Z0-9]+$`).MatchString(s)
}

func TrimWhiteSpace(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

// StoreImage returns a store image url for given store type and id
func StoreImage(storeType, storeID string, mode int) string {
	// FIXME ignoring storeID for now. Ideally it should be used in conjunction with redis to get store specific images
	// redis can use root keys like `hyper_store_image_XXXX` with optional expiry for temporary images like NEW
	// mode = 0 (delivery), mode = 1 (pickup), mode = 3 (member promo mode)
	
	out := viper.GetString("stores.image.regular")
	if mode == 1 {
		switch storeType {
			case model.STORE_TYPE_EXPRESS:
				out = viper.GetString("stores.image.pickup.express")
			case model.STORE_TYPE_PRIMO:
				out = viper.GetString("stores.image.pickup.primo")
			case model.STORE_TYPE_NEXTDAY:
				out = viper.GetString("stores.image.pickup.nextday")
		}
	} else if mode == 3 {
		switch storeType {
			case model.STORE_TYPE_EXPRESS:
				out = viper.GetString("stores.image.member_promo.express")
			case model.STORE_TYPE_PRIMO:
				out = viper.GetString("stores.image.member_promo.primo")
			case model.STORE_TYPE_NEXTDAY:
				out = viper.GetString("stores.image.member_promo.nextday")
		}
	}  else {
		switch storeType {
			case model.STORE_TYPE_EXPRESS:
				out = viper.GetString("stores.image.express")
			case model.STORE_TYPE_PRIMO:
				out = viper.GetString("stores.image.primo")
			case model.STORE_TYPE_NEXTDAY:
				out = viper.GetString("stores.image.nextday")
		}
	}
	return out
}

func GetDistanceLimit(storeType string) float64 {
	dist := viper.GetString("stores.range_app_regular")
	switch storeType {
	case model.STORE_TYPE_EXPRESS, model.STORE_TYPE_PRIMO:
		dist = viper.GetString("stores.range_app_express")
	case model.STORE_TYPE_NEXTDAY:
		dist = viper.GetString("stores.range_app_nextday")
	}
	distFloat, _ := strconv.ParseFloat(dist, 64)
	distFloat = distFloat / 1000
	return distFloat
}
func HasStringInSlice(i []interface{}, e string) bool {
	for _, a := range i {
		if e == a.(string) {
			return true
		}
	}
	return false
}

func GetDefaultDeliveryServiceIdConfig() string {
	return viper.GetString("checkout.review.delivery_services.default_delivery_service")
}

func GetDefaultPaymentMethodIdConfig() string {
	return viper.GetString(`checkout.review.default_payment_method`)
}

func GetServiceFeeConfig() float64 {
	return viper.GetFloat64("checkout.review.service_fee")	
}

func GetDeliveryDateV2(date string) string {
	ret_layout := "2006-01-02"

	st, err := MysqlDateTimeToTime(date)
	if err != nil {
		return ""
	}
	return st.Format(ret_layout)
}

func GetSlotFromDate(str string) string {
	t, err := MysqlDateTimeToTime(str)
	if err != nil {
		return ""
	}
	return t.Format("15:04")
}

func GetBCAVirtualAccountNo(serviceId, userId, storeId string) string{
	//if viper.GetBool("uat_development.status") {
		// return "204373477128"
	//}
	return fmt.Sprintf("%s%s%s", serviceId, userId, storeId)
}

func FormatTotalSaleCount(count int64) string {
	return Dot(count) + `x`
}

func GetCurrencyText() string {
	currency := viper.GetString("payment.currency_text")
	if len(currency) == 0 {
		return "RP"
	}
	return currency
}

func GetStaticPageUrl(id, host string, isTLS bool ) string{
	return fmt.Sprintf("%s%s/pages/%s", GetProtocolInternal(isTLS), host, id)
}

func CreditCardType(cn string) (string) {
	fd := cn[:1]
	f2d := cn[:2]
	f3d := cn[:3]
	f4d := cn[:4]
	f6d := cn[:6]
	var cardType string
	switch {
	case fd == "4":
	 if f4d == "4026" || f6d == "417500" || f4d == "4508" || f4d == "4844" || f4d == "4913" || f4d == "4917" {
		cardType =  "visa_electron"
	 }
	 cardType = "visa"
	case f2d == "34" || f2d == "37":
		cardType = "amex"
	case f2d == "300" || f2d == "301" || f2d == "302" || f2d == "303" || f2d == "304" || f2d == "305":
		cardType = "diners_club_carte_blanche"
	case f2d == "51" || f2d == "52" || f2d == "53" || f2d == "54" || f2d == "55":
		cardType = "mastercard"
	case f2d == "35":
	 	jcbStr, err := strconv.Atoi(f4d)
		if err != nil {
		cardType = ""
		}
		if jcbStr >= 3528 && jcbStr <= 3589 {
		cardType = "jcb"
		}
	case f3d == "637" || f3d == "639" || f3d == "638":
		cardType = "instapayment"
	case f4d == "5018" || f4d == "5020" || f4d == "5038" || f4d == "6304" || f4d == "6759" || f4d == "6761" || f4d == "6762" || f4d == "6763":
		cardType = "maestro"
	case f4d == "6304" || f4d == "6706" || f4d == "6771" || f4d == "6709":
		cardType = "laser"
	case f4d == "6011" || f3d == "622" || f2d == "64" || f2d == "65":
		cardType = "discover"
	default:
		cardType = ""
	}
	return cardType
}

func FormatPhoneNumber(phone string) string {
	if strings.HasPrefix(phone, "0") {
		return  phone[1:]
	}else if strings.HasPrefix(phone, "62") {
		return phone[2:]
	}else if strings.HasPrefix(phone, "+62") {
		return  phone[3:]
	}
	return phone
}