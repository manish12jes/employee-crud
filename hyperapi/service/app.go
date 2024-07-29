package service

import (
	"encoding/json"
	"strconv"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	log "github.com/sirupsen/logrus"
	config "github.com/spf13/viper"
)

func (this *RedisHandler) GetStaticImages() []model.DataInitIncluded {
	ctx := "GetDataGlossaryRedis"
	banners := []model.DataInitIncluded{}

	data, err := this.client.HGetAll("hyper_static_images").Result()
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), ctx, "getting data")
		return banners
	}

	for img_id, imgs := range data {
		// parse the json
		var raw_img map[string]string
		if err := json.Unmarshal([]byte(imgs), &raw_img); err != nil {
			continue
		}

		banner := model.DataInitIncluded{
			Type: "static_images_item",
			ID:   img_id,
		}
		banner.Attributes.Small = raw_img["high_image"]
		banner.Attributes.Medium = raw_img["medium_image"]
		banner.Attributes.High = raw_img["small_image"]

		banners = append(banners, banner)
	}

	return banners
}

func (this *RedisHandler) GetDataGlossaryRedis(id string, isError bool) (map[string]string, error) {
	ctx := "GetDataGlossaryRedis"
	glossaries := make(map[string]string)

	// get whole non error first
	data, err := this.client.HGetAll("hyper_glossaries_" + id).Result()
	if isError {
		data, err = this.client.HGetAll("hyper_glossaries_err_" + id).Result()
	}
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error()+": "+id, ctx, "getting data")
		return glossaries, err
	}

	for glossary_id, glossary := range data {
		glossaries[glossary_id] = glossary
	}

	// insert distance limiters from config into glossary info
	glossaries["__max_distance_express"] = config.GetString("stores.range_app_express")
	glossaries["__max_distance_nextday"] = config.GetString("stores.range_app_nextday")
	glossaries["__max_distance_regular"] = config.GetString("stores.range_app_regular")

	return glossaries, nil
}

func (this *DBHandler) GetDataGlossaryDB(id string, isError bool) (map[string]string, error) {
	ctx := "GetDataGlossaryDB"
	glossaries := make(map[string]string)

	var (
		fg_e string
	)

	// set the field of tables
	_sql := ""

	if id == "id" {
		_sql = "SELECT keyword, id_word FROM hyper_glossaries WHERE fg_error = ?"
	} else if id == "en" {
		_sql = "SELECT keyword, en_word FROM hyper_glossaries WHERE fg_error = ?"
	}

	if isError {
		fg_e = "1"
	} else if !isError {
		fg_e = "0"
	}

	rows, err := this.DB(false).Raw(_sql, fg_e).Rows()
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), ctx, "fetch")
		return glossaries, err
	}
	defer rows.Close()

	var (
		keyword, value string
	)

	for rows.Next() {
		if err := rows.Scan(&keyword, &value); err != nil {
			helper.Log(log.ErrorLevel, err.Error(), ctx, "scanning row")
			return glossaries, err
		}

		glossaries[keyword] = value
	}

	// insert distance limiters from config into glossary info
	glossaries["__max_distance_express"] = config.GetString("stores.range_app_express")
	glossaries["__max_distance_nextday"] = config.GetString("stores.range_app_nextday")
	glossaries["__max_distance_regular"] = config.GetString("stores.range_app_regular")

	return glossaries, nil
}

func (this *DBHandler) GetSurveyList(id string) []model.SurveyList {
	ctx := "GetSurveyList"
	surveys := []model.SurveyList{}

	// set the field of tables
	_sql := `SELECT id, text_en FROM hyper_survey_lists`
	if id == "id" {
		_sql = `SELECT id, text_id FROM hyper_survey_lists`
	}

	rows, err := this.DB(false).Raw(_sql).Rows()
	if err != nil {
		helper.Log(log.ErrorLevel, err.Error(), ctx, "fetch")
		return surveys
	}
	defer rows.Close()

	var (
		s_id int64
		text string
	)

	for rows.Next() {
		if err := rows.Scan(&s_id, &text); err != nil {
			helper.Log(log.ErrorLevel, err.Error(), ctx, "scanning row")
			return surveys
		}

		survey := model.SurveyList{
			ID:   int(s_id),
			Text: text,
		}

		surveys = append(surveys, survey)
	}

	return surveys

}

func Translate(key, lg string, isError bool) string {
	redisHandler := NewRedisHandler(component.RedisClient("master"))
	return redisHandler.Translate(key, isError, lg)
}

// GetShipText function for setting shipping caption
func GetShipText(total, minCharge float64, glossary string) string {
	var stat string
	if total > 0 && total < minCharge {
		stat = "cheap"
	} else {
		stat = "expensive"
	}

	// when the total amount is 0
	if total == 0 {
		return ""
	}

	var ShipText = map[string]map[string]string{
		"en": {
			"cheap":     Translate(`checkout_non_free_shipping`, "en", false),
			"expensive": Translate(`checkout_get_free_shipping`, "en", false),
		},
		"id": {
			"cheap":     Translate(`checkout_non_free_shipping`, "id", false),
			"expensive": Translate(`checkout_get_free_shipping`, "id", false),
		},
	}

	return ShipText[glossary][stat]
}

// GetFreeShippingConfig returns nil or FreeShipping based on total and distance
func GetFreeShippingConfig(distance int, total float64, storeType string, glossary string) *model.FreeShipping {
	freeShippingEnabled, minCharge, _ := helper.GetDeliveryCostConfig(storeType, distance, int64(total))
	if !freeShippingEnabled {
		return nil;
	}
	return &model.FreeShipping{
		Minimal: strconv.FormatInt(minCharge, 10),
		Text:    GetShipText(total, float64(minCharge), glossary),
	}
}


func (db *DBHandler)  StaticPages() ([]model.StaticPage, error) {
	pages := []model.StaticPage{}
	rows, err := db.DB(false).Table(`static_pages`).Select(`id, title, content, language, path, sequence, image`).
	Where(`fg_active = ?`, 1).Order(`sequence asc`).Rows()
	if err != nil {
		return pages, err
	}
	defer rows.Close()
	for rows.Next() {
		page := model.StaticPage{}
		if err := rows.Scan(&page.Id, &page.Title, &page.Content, &page.Language, &page.Path, &page.Sequence, &page.Image); err != nil {
			continue
		}
		pages = append(pages, page)
	}
	return pages, nil
}

func (db *DBHandler) StaticPage(id string) (model.StaticPage, error) {
	page := model.StaticPage{}
	if err := db.DB(false).Table(`static_pages`).Select(`id, title, content, language, path, sequence`).
	Where(`id = ?`, id).Row().
	Scan(&page.Id, &page.Title, &page.Content, &page.Language, &page.Path, &page.Sequence); err != nil {
		return page, err
	}
	return page, nil
}