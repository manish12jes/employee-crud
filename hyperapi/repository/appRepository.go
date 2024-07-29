package repository

import (
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
	config "github.com/spf13/viper"
)

type AppInitParams struct {
	Platform        string `json:"platform"`
	ClientVersion   string `json:"client_version"`
	GlossaryVersion string `json:"glossary_version"`
	Lang            string `json:"lang"`
}

type AppGlossaryParams struct {
	LocalizationId  string `json:"localization_id"`
	GlossaryVersion string `json:"glossary_version"`
}

// function for getting intialization data for app
func (opt AppInitParams) AppInit(host, tls string) (*model.InitResponse, error) {

	if len(opt.Platform) == 0 {
		return nil, errors.New("platform is required")
	}
	if len(opt.ClientVersion) == 0 {
		return nil, errors.New("client_version is required")
	}
	if len(opt.GlossaryVersion) == 0 {
		return nil, errors.New("glossary_version is required")
	}

	// set response variable
	response := &model.InitResponse{}
	time_id := int(time.Now().Unix())

	app_versions := []model.ItemData{}
	static_images := []model.ItemData{}
	localization_lists := []model.ItemData{}
	localization_glossaries := []model.ItemData{}
	survey_lists := []model.ItemData{}
	static_pages_en := []model.ItemData{}
	static_pages_id := []model.ItemData{}

	included_data := []model.DataInitIncluded{}

	// set mobile platform
	mob_platform := "android"
	if strings.HasPrefix(opt.Platform, "ios") {
		mob_platform = "ios"
	}
	// if config.GetString("mobile_version." + mob_platform + ".under_maintenance") == `1` {
	// 	return nil, errors.New("Aplikasi sedang dalam pengembangan, mohon coba lagi secara berkala.")
	// }
	// get global version from config.json
	glob_glossary_version := config.GetString("glossary_version")
	glob_client_version := config.GetString("mobile_version." + mob_platform + ".version")
	localization_id := opt.Lang

	is_glossary_newer, err := helper.IsVersionLower(opt.GlossaryVersion, glob_glossary_version)
	if err != nil {
		return nil, errors.New("glossary version is invalid")
	}
	is_client_newer, err := helper.IsVersionLower(opt.ClientVersion, glob_client_version)
	if err != nil {
		return nil, errors.New("client version is invalid")
	}
	// set return variables
	var data_glossary map[string]string
	var need_update int
	if is_glossary_newer {
		var e error
		data_glossary, e = service.NewRedisHandler(component.RedisClient("master")).GetDataGlossaryRedis(localization_id, false)
		if e != nil {
			data_glossary, e = service.NewDBHandler().GetDataGlossaryDB(localization_id, false)
			if e != nil {
				return nil, errors.New("cannot get data glossary")
			}
		}
	}

	if is_client_newer {
		need_update = 1
	}
	force_update := config.GetString("mobile_version." + mob_platform + ".force_update")
	minimum_version := config.GetString("mobile_version." + mob_platform + ".minimum_version")
	if force_update == `0` {
		is_depreciated_version, err := helper.IsVersionLower(opt.ClientVersion, minimum_version)
		if err != nil {
			return nil, errors.New("client version is invalid")
		}
		if is_depreciated_version {
			force_update = `1`
		}
	}
	// set the response variable
	app_version := model.ItemData{
		Type: "app_version_item",
		ID:   mob_platform,
	}

	localization_glossary := model.ItemData{
		Type: "localization_glossary_item",
		ID:   localization_id,
	}

	this_uniq_store := config.GetStringSlice("stores.special")
	uniq_store := []model.UniqStore{}

	for _, vs := range this_uniq_store {
		this_store := model.UniqStore{
			ID: vs,
		}

		uniq_store = append(uniq_store, this_store)
	}
	
	// get app version item
	included_version := model.DataInitIncluded{}
	included_version.Type = "app_version_item"
	included_version.ID = mob_platform
	included_version.Attributes.Platform = mob_platform
	included_version.Attributes.Version = config.GetString("mobile_version." + mob_platform + ".version")
	included_version.Attributes.NeedUpdate = strconv.Itoa(need_update)
	included_version.Attributes.ForceUpdate = force_update
	included_version.Attributes.Title = config.GetString("mobile_version." + mob_platform + ".title_" + localization_id)
	included_version.Attributes.Message = config.GetString("mobile_version." + mob_platform + ".message_" + localization_id)
	included_data = append(included_data, included_version)

	// get localization list
	language := config.GetStringMap("language")

	for key, val := range language {
		included_localization_list := model.DataInitIncluded{}
		included_localization_list.Type = "localization_list_item"
		included_localization_list.ID = key
		included_localization_list.Attributes.Title = val.(string)
		included_data = append(included_data, included_localization_list)

		localization_list := model.ItemData{
			Type: "localization_list_item",
			ID:   key,
		}
		localization_lists = append(localization_lists, localization_list)
	}

	// get data glossary
	included_glossary := model.DataInitIncluded{}
	included_glossary.Type = "localization_glossary_item"
	included_glossary.ID = localization_id
	included_glossary.Attributes.Data = data_glossary
	included_data = append(included_data, included_glossary)

	// get survey list
	parsed_static_images := service.NewRedisHandler(component.RedisClient("master")).GetStaticImages()
	if len(parsed_static_images) > 0 {
		for _, img := range parsed_static_images {
			static_image := model.ItemData{
				Type: "static_images_item",
				ID:   img.ID,
			}

			static_images = append(static_images, static_image)
			included_data = append(included_data, img)
		}
	}

	// parsed_survey_lists := service.NewDBHandler().GetSurveyList(localization_id)
	// if len(parsed_survey_lists) > 0 {
	// 	for _, sl := range parsed_survey_lists {
	// 		survey_list := model.ItemData{
	// 			Type: "survey_list_item",
	// 			ID:   strconv.Itoa(sl.ID),
	// 		}

	// 		included_datum := model.DataInitIncluded{}
	// 		included_datum.Type = "survey_list_item"
	// 		included_datum.ID = strconv.Itoa(sl.ID)
	// 		included_datum.Attributes.Title = sl.Text

	// 		survey_lists = append(survey_lists, survey_list)
	// 		included_data = append(included_data, included_datum)
	// 	}
	// }

	//= set response item
	app_versions = append(app_versions, app_version)

	localization_glossaries = append(localization_glossaries, localization_glossary)

	static_pages, _ := service.NewDBHandler().StaticPages()
	included_pages := model.DataInitIncluded{}
	isTls := false
	if tls == "1" {
		isTls = true
	}
	for _, page := range static_pages {
		included_pages.ID = page.Id
		included_pages.Attributes.Url = helper.GetStaticPageUrl(page.Id, host, isTls)
		included_pages.Attributes.Image = helper.FromNullString(page.Image) 
		included_pages.Attributes.Title = page.Title
		if page.Language == `en`{
			static_pages_en = append(static_pages_en, model.ItemData{
				ID: page.Id,
				Type: `static_page_en`,
			})
			included_pages.Type = `static_page_en`
		}else{
			static_pages_id = append(static_pages_id, model.ItemData{
				ID: page.Id,
				Type: `static_page_id`,
			})
			included_pages.Type = `static_page_id`
		}
		included_data = append(included_data, included_pages)
	}

	response.Data.Type = "init"
	response.Data.ID = strconv.Itoa(time_id)
	response.Data.Attributes.Title = "Initialization"
	response.Data.Attributes.GlossaryVersion = glob_glossary_version
	response.Data.Attributes.PrivacyPolicyVersion = config.GetString("privacy_policy_version")
	response.Data.Attributes.WhatsappOtp = config.GetString("modules.whatsapp.enable_otp")
	response.Data.Attributes.HicardLink =  config.GetString("mobile_version." + mob_platform + ".hicard_link")
	response.Data.Attributes.Environment = config.GetString("environment")
	response.Data.Attributes.GoogleLogin = config.GetString("mobile_version." + mob_platform + ".social.google")
	response.Data.Attributes.FbLogin 	= config.GetString("mobile_version." + mob_platform + ".social.facebook")
	response.Data.Attributes.AppleLogin 	= config.GetString("mobile_version." + mob_platform + ".social.apple")
	response.Data.Relationships.AppVersion.Data = app_versions
	response.Data.Relationships.StaticImages.Data = static_images
	response.Data.Relationships.LocalizationList.Data = localization_lists
	response.Data.Relationships.LocalizationGlossary.Data = localization_glossaries
	response.Data.Relationships.SurveyList.Data = survey_lists
	response.Data.Relationships.StaticPageEn.Data = static_pages_en
	response.Data.Relationships.StaticPageId.Data = static_pages_id
	response.Data.Attributes.UniqStore = uniq_store
	response.Included = included_data

	return response, nil
}

func (opt AppGlossaryParams) AppGlossary() (*model.GlossaryResponse, error) {

	if len(opt.GlossaryVersion) == 0 {
		return nil, errors.New("glossary_version is required")
	}
	if len(opt.LocalizationId) == 0 {
		return nil, errors.New("localization_id is required")
	}
	if opt.LocalizationId != "en" && opt.LocalizationId != "id" {
		return nil, errors.New("localization_id is not valid")
	}

	glob_glossary_version := config.GetString("glossary_version")

	var data_glossary map[string]string
	var e error

	// check the version between app version and glossary version
	// when the parameter version is lower than global version set on config.json then show the glossary
	is_version_lower, err := helper.IsVersionLower(opt.GlossaryVersion, glob_glossary_version)
	if err != nil {
		return nil, errors.New("glossary version is invalid")
	}

	if is_version_lower {
		data_glossary, e = service.NewRedisHandler(component.RedisClient("master")).GetDataGlossaryRedis(opt.LocalizationId, false)
		if e != nil {
			data_glossary, e = service.NewDBHandler().GetDataGlossaryDB(opt.LocalizationId, false)
			if e != nil {
				return nil, errors.New("cannot get data glossary")
			}
		}
	}

	response := &model.GlossaryResponse{}
	response.Data.Type = "localization_glossary"
	response.Data.ID = opt.LocalizationId
	response.Data.Attributes.GlossaryVersion = glob_glossary_version
	response.Data.Attributes.Data = data_glossary

	return response, nil
}
