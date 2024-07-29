package service

import (
	"database/sql"
	"fmt"
	"strconv"
	"encoding/json"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	log "github.com/sirupsen/logrus"
)

func (this *DBHandler) GetMemberPromoPageBanners(locationId, storeId int) ([]model.DataIncludedMemberPromo, []model.ItemData, []model.ItemData, []model.ItemData) {
	ctx := "GetMemberPromoPageBanners"
	dataIncluded := []model.DataIncludedMemberPromo{}
	promoCatelogueItems := []model.ItemData{}
	promoKoranItems := []model.ItemData{}
	mainBanner, promoBannerItems, _ := NewRedisHandler(component.RedisClient("master")).getPromoBannerRedis(storeId)
	dataIncluded = append(dataIncluded, mainBanner...)
	_sql := `SELECT id, membership_location_id, image_type, image_url, preview_image_url, image_name, start_time, end_time 
			 FROM membership_location_images where membership_location_id = ? and (image_type = 'catalogue' OR image_type = 'koran')`
	var (
		id, membershipLocationId 							int
		imageType 											string
		imageUrl 											string
		startTime, endTime, imageName, previewImageUrl 	    sql.NullString
	)
	rows, err := this.DB(false).Raw(_sql, locationId).Rows()
	if err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "GetMemberPromoPageBannersDB")
		return dataIncluded, promoBannerItems, promoCatelogueItems, promoKoranItems
	}
	defer rows.Close()
	for rows.Next() {
		if err := rows.Scan(&id, &membershipLocationId, &imageType, &imageUrl, &previewImageUrl, &imageName, &startTime, &endTime); err != nil {
			helper.Log(log.InfoLevel, err.Error(), ctx, "GetMemberPromoPageBannersRow")
			return dataIncluded, promoBannerItems, promoCatelogueItems, promoKoranItems
		}
		IdStr := strconv.Itoa(id)
		if imageType == `catalogue`{
			promoCatelogueItems = append(promoCatelogueItems, model.ItemData{ID: IdStr, Type: imageType})
		}else if imageType == `koran`{
			promoKoranItems = append(promoKoranItems, model.ItemData{ID: IdStr, Type: imageType})
		}

		dataIncluded = append(dataIncluded, model.DataIncludedMemberPromo {
			Type: imageType,
			ID: IdStr,
			Attributes: model.IncludedAttributes{
				BannerID: IdStr,
				BannerType: imageType,
				Image: imageUrl,
				PreviewImage: helper.FromNullString(previewImageUrl),
				BannerName: helper.FromNullString(imageName),
			},
		})
	}
	return dataIncluded, promoBannerItems, promoCatelogueItems, promoKoranItems
}

func(this *DBHandler) GetMemberLocations() ([]model.MemberLocation) {
	ctx := "GetMemberLocations"
	locations := []model.MemberLocation{}
	_sql := "SELECT id, store_id, location_name, category_id from membership_locations WHERE fg_active = 1"
	
	rows, err := this.DB(false).Raw(_sql).Rows()
	if err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "memberLocationDB")
		return locations
	}
	defer rows.Close()

	location := model.MemberLocation{Type: `member_location`}
	for rows.Next() {
		if err := rows.Scan(&location.Attributes.ID, &location.Attributes.StoreId, &location.Attributes.LocationName, &location.Attributes.CategoryId); err != nil {
			helper.Log(log.InfoLevel, err.Error(), ctx, "memberLocationRow")
			continue 
		}
		location.ID = location.Attributes.ID
		locations = append(locations, location)
	}
	return locations
}

func (this *DBHandler) GetMemberLocationById(id interface{}) (model.MemberLocation, error) {
	ctx := "GetMemberLocationById"
	locationID := ``
	switch v := id.(type) {
	case string:
		locationID = v
	case int, int8, int16, int32, int64:
		locationID = fmt.Sprintf("%v", v)
	}
	location := model.MemberLocation{Type: "member_location", ID: locationID}
	_sql := "SELECT id, store_id, location_name, category_id, created_time, modified_time from membership_locations WHERE id = ?"
	
	err := this.DB(false).Raw(_sql, locationID).Row().Scan(&location.Attributes.ID, &location.Attributes.StoreId, &location.Attributes.LocationName, &location.Attributes.CategoryId, &location.Attributes.CreatedTime, &location.Attributes.ModifiedTime)
	if err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "memberLocation")
		return location, nil
	}
	return location, nil
}

func (adapter *RedisHandler) getPromoBannerRedis(storeId int) ([]model.DataIncludedMemberPromo, []model.ItemData, error) {
	ctx := "getPromoBannerRedis"
	mainBanner := []model.DataIncludedMemberPromo{}
	mainBannersItems := []model.ItemData{}

	data, err := adapter.client.HGet("hyper_banners", strconv.Itoa(storeId)).Result()

	if err != nil {
		return mainBanner, mainBannersItems, err
	}
	banners := []model.Banners{}
	if err := json.Unmarshal([]byte(data), &banners); err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "parse data")
		return mainBanner, mainBannersItems, err
	}
	for _, val := range banners {
		if helper.IsBannerDisplayed(val.Start, val.End) && val.Type == "top"{
			remaining := helper.GetRemainingTime(val.End)
			mainBanner = append(mainBanner, model.DataIncludedMemberPromo{
				Type: "banner",
				ID:   val.ID,
				Attributes: model.IncludedAttributes{
					BannerID:              val.ID,
					Remaining:             remaining,
					Image:                 val.Image,
					BannerType:            val.Type,
					BannerName:            val.Title,
					LinkType:              val.LinkType,
					CategoryValue:         val.CategoryValue,
					AnalyticsCreativeName: val.Analytics,
					URL:                   "",
				},
			})
			mainBannersItems = append(mainBannersItems, model.ItemData{Type: "banner", ID: val.ID})
		}
	}
	return mainBanner, mainBannersItems, nil
}
/*
func (this *RedisHandler) getMemberPromoFindUsPageImages(memberLocationId string) ([]model.ItemData, []model.ItemData, []model.DataIncludedFindUsPage, error){

}
*/
func (this *DBHandler) GetMemberPromoFindUsPageImages() (model.FindUsItemDataRelationships, []model.DataIncludedFindUsPage, error){
	ctx := "getMemberPromoFindUsPageImages"
	dataRelationship := model.FindUsItemDataRelationships{}
	includedDataStoreGroup := []model.DataIncludedFindUsPage{}
	includedDataBrand := []model.DataIncludedFindUsPage{}
	result := []model.DataIncludedFindUsPage{}
	storeGroupData := []model.ItemData{}
	
	
	_sql := `SELECT id, name, fullcode FROM memberpromo_findus_sections WHERE fg_active = 1 order by sequence ASC`

	var (
		mfsId 						int
		fullcode, sectionName		string
	)

	rows, err := this.DB(false).Raw(_sql).Rows()
	if err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "getMemberPromoFindUsPageImages1")
		return dataRelationship, result, err
	}
	defer rows.Close()
	for rows.Next() {
		if err := rows.Scan(&mfsId, &sectionName, &fullcode); err != nil {
			helper.Log(log.InfoLevel, err.Error(), ctx, "getMemberPromoFindUsPageImages2")
			return dataRelationship, result, err
		}
		mfdIdStr := strconv.Itoa(mfsId)
		brandData := []model.ItemData{}
		findUsIncRelation := &model.FindUsRelationships{}
		storeGroupData = append(storeGroupData, model.ItemData {
			Type: "storegroup",
			ID: mfdIdStr,
		})
		// If cta_url url for whatsapp chat(Chat & Shop) is changed then update same chat url and whatsapp number to redis as well
		// Redis Keys: whatsapp_chat_url, whatsapp_chat_number, whatsapp_chat_label
		_sql1 := `SELECT id, image_url, image_type, cta_url, image_name FROM membership_location_images WHERE memberpromo_findus_section_id = ? `
		var (
			mliId 									int
			imageUrl, imageType, imageName  		string
			ctaUrl 	    							sql.NullString
		)
		sectionRows, err := this.DB(false).Raw(_sql1, mfsId).Rows()
		if err != nil {
			helper.Log(log.InfoLevel, err.Error(), ctx, "getMemberPromoFindUsPageImages3")
			continue
		}
		defer sectionRows.Close()
		count := 0
		for sectionRows.Next() {
			if err := sectionRows.Scan(&mliId, &imageUrl, &imageType, &ctaUrl, &imageName) ; err != nil {
				helper.Log(log.InfoLevel, err.Error(), ctx, "getMemberPromoFindUsPageImages4")
				return dataRelationship, result, err
			}
			mliIdStr := strconv.Itoa(mliId)
			includedDataBrand = append(includedDataBrand, model.DataIncludedFindUsPage{
				Type: "brand",
				ID: mliIdStr,
				Attributes: model.FindUsIncludedAttributes {
					ImageUrl: imageUrl,
					CtaUrl: helper.FromNullString(ctaUrl),
					Title: imageName,
					ImageType: imageType,
				},
			})
			brandData = append(brandData, model.ItemData{
				Type: "brand",
				ID: mliIdStr,
			})
			count = count + 1
		}
		findUsIncRelation.Brands.Data = brandData
		includedDataStoreGroup = append(includedDataStoreGroup, model.DataIncludedFindUsPage{
			Type: "storegroup",
			ID: mfdIdStr,
			Attributes: model.FindUsIncludedAttributes {
				Fullcode: fullcode,
				Title: sectionName,
				Count: strconv.Itoa(count),
			},
			Relationships: findUsIncRelation,
		})
	}
	dataRelationship.StoreGroups.Data = storeGroupData
	result = append(result, includedDataStoreGroup...)
	result = append(result, includedDataBrand...)
	return dataRelationship, result, nil
}
