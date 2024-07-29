package service

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/olivere/elastic"
	log "github.com/sirupsen/logrus"
	config "github.com/spf13/viper"
	"github.com/vanng822/go-solr/solr"
	"gopkg.in/redis.v5"
)

/**
 * GetNearestLocation function using Google maps api to get nearest location from user coordinate and location name
 * @param {string} lat              Latitude, ex: -6.219569
 * @param {string} lng              Longitude , ex: 106.832587
 * @param {string} loc              Location name nearest coordinate, ex: setiabudi
 * @return {model.LocationRespons}  model location respons
 * @return {err}                    error message
 */

func GetNearestLocation(lat, lng, loc string) (*model.LocationsResponse, error) {

	locations := &model.LocationsResponse{}
	var dataLocation []model.DataIncludedStores
	var dataRelLocation []model.ItemData

	var err error
	if loc != "" {
		dataLocation, dataRelLocation, err = GetAutocompletesData(loc)
		if err != nil {
			return locations, err
		}
	} else {
		dataLocation, dataRelLocation, err = GetDirectDetailData(lat, lng)
		if err != nil {
			return locations, err
		}
	}

	locations.Data.Type = "location_list"
	locations.Data.ID = helper.RandomString(10)
	locations.Data.Attributes.Title = "Find Locations"
	locations.Data.Attributes.LocationName = loc
	locations.Data.Attributes.Latitude = lat
	locations.Data.Attributes.Longitude = lng

	if len(dataRelLocation) > 0 {
		locations.Data.Relationships.Locations.Data = dataRelLocation
	} else {
		locations.Data.Relationships.Locations.Data = nil
	}

	if len(dataLocation) > 0 {
		locations.Included = dataLocation
	} else {
		locations.Included = nil
	}

	return locations, nil

}

// Returns the hyper_store_type for a given store ID
func (this *DBHandler) GetStoreType(storeID string) (storeType string) {
	if err := this.DB(false).Raw("SELECT hyper_store_type FROM stores WHERE id = ? LIMIT 1", storeID).Row().Scan(&storeType); err == nil {
		return storeType;
	}
	return ""
}

func (this *DBHandler) GetListStores(hash string) (*model.ListStoresResponse, error) {
	ctx := "GetListSores"
	response := &model.ListStoresResponse{}
	helper.Log(log.InfoLevel, "hash", ctx, hash)
	var modifTime string
	_sql := `SELECT modified_time
			FROM stores
			WHERE master_store_type_id = 20
			ORDER BY modified_time 
			DESC LIMIT 0,1;`

	err := this.DB(false).Raw(_sql).Row().Scan(&modifTime)

	if err != nil {
		return response, err
	}

	my_hash := helper.MD5(modifTime)
	if my_hash != hash {
		data_store_list := []model.ItemData{}
		data_store_included := []model.DataIncludedStores{}

		_sql := `SELECT id, name, hyper_store_type, store_logo, latitude, longitude
			FROM stores
			WHERE master_store_type_id = 20`

		rows, err := this.DB(false).Raw(_sql).Rows()
		if err != nil {
			helper.Log(log.InfoLevel, err.Error(), ctx, "fetch")
			return response, err
		}
		defer rows.Close()
		var (
			id, name, hyp_store_type, latitude, longitude string
			store_logo                                    sql.NullString
		)

		for rows.Next() {
			if err := rows.Scan(&id, &name, &hyp_store_type, &store_logo, &latitude, &longitude); err != nil {
				helper.Log(helper.InfoLevelLog, err.Error(), "ctx", "scan")
				continue
			}

			data_store_list_temp := model.ItemData{
				Type: `store`,
				ID:   id,
			}
			data_store_list = append(data_store_list, data_store_list_temp)

			data_store_included_temp := model.DataIncludedStores{}
			data_store_included_temp.Type = `store`
			data_store_included_temp.ID = id
			data_store_included_temp.Attributes.StoreName = name
			data_store_included_temp.Attributes.StoreType = hyp_store_type
			data_store_included_temp.Attributes.Image = helper.FromNullString(store_logo)
			data_store_included_temp.Attributes.Latitude = latitude
			data_store_included_temp.Attributes.Longitude = longitude

			data_store_included = append(data_store_included, data_store_included_temp)
		}
	}
	response.Data.Type = `stores`
	response.Data.ID = helper.RandomString(10)
	response.Data.Attributes.Title = "Store List"
	response.Data.Attributes.Hash = my_hash
	return response, nil

}

func (this *DBHandler) GetAllStores(lat, lng, currentVersion string) ([]model.DataIncludedStorePage, []model.ItemData, []model.ItemData, error) {
	ctx := "GetAllStore"
	nearbystoreItemData := []model.ItemData{}
	provinceDataItems := []model.ItemData{}
	includedData := []model.DataIncludedStorePage{}
	rangeAreaFloat := config.GetFloat64("stores.range_area")

	var (
		rows *sql.Rows
		err error
	)

	_sql := `SELECT s.id, s.name, s.address, s.hyper_store_type, s.latitude, s.longitude, 
	s.store_logo, st_distance_sphere(point(longitude, latitude), point(?,?))/1000 AS distance, 
	a.id, a.name, a.image
	FROM stores s
	JOIN store_coverage_areas sa ON sa.store_id = s.id
	JOIN areas a ON a.id = sa.area_id
	WHERE master_store_type_id = 20 AND s.fg_status = 1 and hyper_store_type in (1,2,3) and a.fg_active = 1 ORDER BY a.sequence ASC, distance ASC`
	
	rows, err = this.DB(false).Raw(_sql, lng, lat).Rows()
	
	if err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "fetch")
		return includedData, nearbystoreItemData, provinceDataItems, err
	}
	defer rows.Close()
	var (
		id, name, address, aId, distance, hyp_store_type, latitude, longitude, area string
		store_logo, areaImage                                           sql.NullString
	)

	ok := rows.Next()
	if err := rows.Scan(&id, &name, &address, &hyp_store_type, &latitude, &longitude, &store_logo, &distance, &aId, &area, &areaImage); err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "scan")
		return includedData, nearbystoreItemData, provinceDataItems, err
	}
	prevAreaId := aId
	for ok {
		aImage := helper.FromNullString(areaImage)
		if aImage == `` {
			aImage = config.GetString(`default_images.area`)
		}
		provinceInc := model.DataIncludedStorePage {
			Type: `area`,
			ID: aId,
			Attributes: model.IncludedAttributes{
				Title: area,
				Image: aImage,
			},
		}
		provinceDataItems = append(provinceDataItems, model.ItemData{Type: `area`, ID: aId})
		storeDataItems := []model.ItemData{}
		provinceDataRelation := &model.DataRelationships{}
		provinceRelation := &model.StoreRelationships{}
		for {
			distanceFloat, _ := strconv.ParseFloat(distance, 64) 
			if distanceFloat <= rangeAreaFloat {
				nearbystoreItemData = append(nearbystoreItemData, model.ItemData{Type: `store`, ID: id})
			}
			sImage := helper.FromNullString(store_logo)
			if sImage == `` {
				sImage = config.GetString(`default_images.store`)
			}
			storeDataItems = append(storeDataItems, model.ItemData{Type: `store`, ID: id})
			includedData = append(includedData, model.DataIncludedStorePage{
				Type: `store`,
				ID: id,
				Attributes: model.IncludedAttributes{
					StoreName: name,
					StoreAddress: address,
					Image: sImage,
					Latitude: latitude,
					Longitude: longitude,
					Distance: fmt.Sprintf("%.2f", distanceFloat),

				},
			})
			ok = rows.Next()
			if !ok {
				break
			}
			if err := rows.Scan(&id, &name, &address, &hyp_store_type, &latitude, &longitude, &store_logo, &distance, &aId, &area, &areaImage); err != nil {
				helper.Log(helper.InfoLevelLog, err.Error(), ctx, "scan")
				return includedData, nearbystoreItemData, provinceDataItems, err
			}
			if prevAreaId != aId {
				break
			}
		}
		provinceDataRelation.Data = storeDataItems
		provinceRelation.StoresData = provinceDataRelation
		provinceInc.Relationships = provinceRelation
		prevAreaId = aId
		includedData = append(includedData, provinceInc)
	}
	return includedData, nearbystoreItemData, provinceDataItems, err
}

//Checks Redis for storeImage if not available fallback to config
// uses key as storeID_Mode for Redis
func GetStoreImage(storeType, storeID string, mode int) string {
	redisHandler := NewRedisHandler(component.RedisClient("master"))
	image_key := fmt.Sprintf(storeID + "_") + strconv.Itoa(mode)
	storeImage, err := redisHandler.GetStoreImage(image_key)
	if err == nil {
		return storeImage
	}

	return helper.StoreImage(storeType, storeID, mode)
}

func GetStoreBackgroundColor(storeID string) (string, error) {
	redisHandler := NewRedisHandler(component.RedisClient("master"))
	return redisHandler.GetStoreBackgroundColor(storeID)
}

//deliveryMode can be used to differentiate between Areas servicable under Delivery,Pickup and Locker modes
func (this *DBHandler) GetServiceAreas(deliveryType string) (*model.ServiceAreasResponse, error) {
	ctx := "GetServiceAreassDB"
	response := &model.ServiceAreasResponse{}
	data_area_list := []model.ItemData{}
	data_area_included := []model.DataIncludedAreas{}

	var (
		rows *sql.Rows
		err error
	)
	_sql := `SELECT c.id, CONCAT(c.city,',',p.province)
		FROM stores s
		LEFT JOIN cities c ON c.id = s.city_id
		LEFT JOIN provinces p ON p.id = c.province_id
		WHERE master_store_type_id = 20 AND fg_status = 1`

	if deliveryType == `pickup` {
		_sql = _sql + ` AND fg_o2o = 1`
	}
	_sql = _sql + ` GROUP BY c.id`
	rows, err = this.DB(false).Raw(_sql).Rows()
	if err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "fetch")
		return response, err
	}
	defer rows.Close()
	var (
		id, title string
	)

	for rows.Next() {
		if err := rows.Scan(&id, &title); err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "ctx", "scan")
			continue
		}

		data_area_list_temp := model.ItemData{
			Type: `area`,
			ID:   id,
		}

		data_area_list = append(data_area_list, data_area_list_temp)

		data_area_included_temp := model.DataIncludedAreas{}
		data_area_included_temp.Type = `area`
		data_area_included_temp.ID = id
		data_area_included_temp.Attributes.Title = title

		data_area_included = append(data_area_included, data_area_included_temp)
	}

	response.Data.Type = `areas`
	response.Data.ID = helper.RandomString(10)

	if len(data_area_list) > 0 {
		response.Data.Relationships.ListAreas.Data = data_area_list
	}

	if len(data_area_included) > 0 {
		response.Included = data_area_included
	}

	return response, nil
}

func (adapter *RedisHandler) GetIncludedBannerHomepage(store_id int, params map[string]string) ([]model.DataIncludedStores, []model.ItemData, []model.ItemData, error) {
	ctx := "GetIncludedBannerHomepage"
	res := []model.DataIncludedStores{}
	main_banner := []model.ItemData{}
	small_banner := []model.ItemData{}

	data, err := adapter.client.HGet("hyper_banners", strconv.Itoa(store_id)).Result()

	if err != nil {
		return res, main_banner, small_banner, err
	}
	banners := []model.Banners{}
	if err := json.Unmarshal([]byte(data), &banners); err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "parse data")
		return res, main_banner, small_banner, err
	}

	tls := false
	if params["tls"] == "1" {
		tls = true
	}
	checkDupe := make(map[string]bool, 0)

	bnrs := make([]model.Banners, 0)
	for _, val := range banners {
		if helper.IsBannerDisplayed(val.Start, val.End) {
			if val.Type == "left" || val.Type == "right" {
				if !checkDupe[val.Type] {
					checkDupe[val.Type] = true
					bnrs = append(bnrs, val)
				}
			} else {
				// chekc for ios and andriod 
				if val.Type == "popup" {
					if params[`clientId`] == "hyper_ios_phone"  && !config.GetBool(`stores.banners.popup.enable_ios`) {
						continue
					}else if params[`clientId`] == "hyper_droid_phone"  && !config.GetBool(`stores.banners.popup.enable_android`) {
						continue
					}
				}
				bnrs = append(bnrs, val)
			}
		}
	}

	for _, val := range bnrs {
		// check the type of top banner
		if helper.IsBannerDisplayed(val.Start, val.End) {
			if val.Type == "top" || val.Type == "left" || val.Type == "right" || val.Type == "popup" {
				main_banner = append(main_banner, model.ItemData{Type: "banner", ID: val.ID})
			} else {
				small_banner = append(small_banner, model.ItemData{Type: "banner", ID: val.ID})
			}

			// check remaining time for each banner
			remaining := helper.GetRemainingTime(val.End)
			bannerLink := ""
			if val.LinkType == "product" {
				bannerLink = helper.GetBannerURL(store_id, val.ID, params["host"], tls)
			} else {
				bannerLink = helper.GetPCPURL(store_id, val.CategoryValue, params["host"], tls)
			}

			res = append(res, model.DataIncludedStores{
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
					URL:                   bannerLink,
					TermsConditions: val.TermsConditions,
				},
			})
		}
	}

	return res, main_banner, small_banner, nil
}

type catsType []map[string]string

func (c catsType) Len() int {
	return len(c)
}
func (c catsType) Less(i, j int) bool {
	iSequence, _ := strconv.Atoi(c[i][`sequence`])
	jSequence, _ := strconv.Atoi(c[j][`sequence`])
	return iSequence <= jSequence
}
func (c catsType) Swap(i, j int) {
	c[i], c[j] = c[j], c[i]
}

func (adapter *ESHandler) GetIncludedProductCategoryHomepage(store_id, limit int, params map[string]string, redis_con interface{}, clientVersion string, includeProducts bool ) ([]model.DataIncludedStores, []model.ItemData, error) {
	ctx := "GetStoreHomepage"
	cntx := context.Background()
	itemData := []model.ItemData{}
	res := []model.DataIncludedStores{}
	cats, subCats, errH := NewRedisHandler(component.RedisClient("master")).GetHyperCategories(store_id)
	if errH != nil {
		helper.Log(helper.InfoLevelLog, errH.Error(), ctx, `GetHyperCategories`)
		return res, itemData, errH
	}

	catsSlice := make(catsType, len(cats))
	var catArry []interface{}

	i := 0
	for _, v := range cats {
		catsSlice[i] = v
		i++
	}

	sort.Sort(catsSlice)

	for _, v := range catsSlice {
		catArry = append(catArry, v[`id`])
	}

	must := []elastic.Query{
		elastic.NewTermQuery("store_id", store_id),
		elastic.NewRangeQuery("stock_available").Gt(0),
	}

	brandAggr := elastic.NewTermsAggregation().
		Field("category_ids").IncludeValues(catArry...).Size(1000).
		SubAggregation(
			"product",
			elastic.NewTopHitsAggregation().
				Size(limit).
				FetchSourceContext(elastic.NewFetchSourceContext(true).Include("id",
					"title", "store_id",
					"effective_price",
					"normal_price",
					"images",
					"variant_sku",
					"category_ids",
					"category_names",
					"limit_quantity_on_cart",
					"stock_available",
					"brand_name")),
		)

	q := elastic.NewBoolQuery().Must(must...)

	source := elastic.NewSearchSource()
	var result, err = adapter.client.Search().
		SearchSource(source).
		Index(config.GetString("elasticserver.index.products")).
		Type(config.GetString("elasticserver.type")).
		Query(q).
		Size(0).
		Aggregation("category", brandAggr).
		Do(cntx)

	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "elastic search")
		return res, itemData, err
	}

	isTLS := false
	if params["tls"] == "1" {
		isTLS = true
	}

	//defaultMaximumOnCart := config.GetString("product.maximum_on_cart")
	// defaultMaximumOnCartInt, err := strconv.Atoi(defaultMaximumOnCart)

	var index int
	ctgry, found := result.Aggregations.Terms("category")
	if found {
		for _, v := range ctgry.Buckets {
			categoryID := v.Key.(float64)
			categoryIDStr := strconv.FormatFloat(categoryID, 'f', 0, 64)
			categoryPCPUrl := helper.GetPCPURL(store_id, categoryIDStr, params["host"], isTLS)
			numFound := float64(v.DocCount)

			// ignore categories with no products -- redundant really coz elastic wouldn't return any such categories anyway .... but whatever
			if numFound <= 0 {
				continue
			}

			numFoundStr := strconv.FormatFloat(numFound, 'f', 0, 64)

			bn, ok := v.Aggregations.TopHits("product")

			productItems := []model.ItemData{}
			productsIncluded := []model.DataIncludedStores{}
			subCategoriesItems := []model.ItemData{}
			subCategoriesIncluded := []model.DataIncludedStores{}

			// START Products
			if ok && includeProducts {
			for _, hit := range bn.Hits.Hits {
				var dc map[string]interface{}
				buf, _ := hit.Source.MarshalJSON()
				_ = json.Unmarshal(buf, &dc)
				images, _ := dc["images"].([]interface{})

				var img string
				for _, image := range images {
					img, ok = image.(string)
					if ok {
						break
					}
				}

				productIDStr, _ := dc["id"].(string)
				productName, _ := dc["title"].(string)
				productBrand, _ := dc["brand_name"].(string)
				productCategoryNames, _ := dc["category_names"].([]interface{})
				discount := helper.GetDiscount(dc["normal_price"].(float64), dc["effective_price"].(float64))
				/*maxQuantity, ok := dc["limit_quantity_on_cart"].(float64)
				var quantity string
				if ok && int(maxQuantity) > 0 {
					maxQuantityInt := int(maxQuantity)
					if maxQuantityInt > defaultMaximumOnCartInt {
						quantity = defaultMaximumOnCart
					} else {
						quantity = helper.FloatToString(maxQuantity, 0)
					}
				} else {
					quantity = defaultMaximumOnCart
				}*/

				// set the included products
				tls := false
				if params["tls"] == "1" {
					tls = true
				}

				productData := model.DataIncludedStores{
					Type: "product",
					ID:   productIDStr,
					Attributes: model.IncludedAttributes{
						Title:          productName,
						Thumbnail:      img,
						MaxQuantity:    GetProductMaxQuantity(dc),
						StockAvailable: helper.FloatToString(dc["stock_available"].(float64), 0),
						Pricing: &model.Pricing{
							Currency:       helper.GetCurrencyText(),
							BasePrice:      helper.FloatToString(dc["normal_price"].(float64), 2),
							EffectivePrice: helper.FloatToString(dc["effective_price"].(float64), 2),
							Discount:       helper.FloatToString(discount, 2),
						},
						Flash: GetFlashDetail(dc),
						BrandName:    productBrand,
						CategoryName: productCategoryNames[0].(string),
					},
					Links: &model.Links{
						Self: helper.GetProductURL(productIDStr, params["host"], tls),
					},
				}

				productItems = append(productItems, model.ItemData{
					Type: "product",
					ID:   productIDStr,
				})

				productsIncluded = append(productsIncluded, productData)

			}
			}
			// END products

			// START Sub categories
			if !includeProducts {
				// START All-* Category
				subItemAll := model.ItemData{
					Type: "category",
					ID:   "all-" + categoryIDStr,
				}
				subCategoriesItems = append(subCategoriesItems, subItemAll)

				subCategory := model.DataIncludedStores{
					Type: "category",
					ID:   "all-" + categoryIDStr,
				}
				subCategory.Attributes.Title = "Semua " + cats[categoryIDStr]["name"]
				subCategory.Attributes.URL = categoryPCPUrl
				subCategory.Attributes.Code = helper.GetHyperCategoryCode(cats[categoryIDStr]["code"])
				subCategory.Attributes.Fullcode = "SEMUA-" + cats[categoryIDStr]["code"]
				subCategory.Attributes.Count = "0"
				subCategory.Attributes.FanBgColor = ""
				subCategory.Attributes.FanTextColor = ""

				subCategoriesIncluded = append(subCategoriesIncluded, subCategory)
				// END All-* Category

				if _, ok := subCats[categoryIDStr]; ok {
					// START rest of sub categories
					for _, val := range subCats[categoryIDStr] {
						subitem := model.ItemData{
							Type: "category",
							ID:   val["id"],
						}
						subCategoriesItems = append(subCategoriesItems, subitem)

						subCategory := model.DataIncludedStores{
							Type: "category",
							ID:   val["id"],
						}
						subCategory.Attributes.Title = val["name"]
						subCategory.Attributes.URL = helper.GetPCPURL(store_id, val["id"], params["host"], isTLS)
						subCategory.Attributes.Code = helper.GetHyperCategoryCode(val["code"])
						subCategory.Attributes.Fullcode = val["code"]
						subCategory.Attributes.Count = "0"
						subCategory.Attributes.FanBgColor = ""
						subCategory.Attributes.FanTextColor = ""

						subCategoriesIncluded = append(subCategoriesIncluded, subCategory)
					}
					// END rest of sub categories
				}
			}
			// END Sub categories
			fanBgColor, fanTextColor := helper.GetHyperFanBgColorAndTextColor(index)
			// Main Category
			categoryIncluded := model.DataIncludedStores{
				Type: "category",
				ID:   categoryIDStr,
				Attributes: model.IncludedAttributes{
					Title:        cats[categoryIDStr]["name"],
					URL:          categoryPCPUrl,
					Code:         helper.GetHyperCategoryCode(cats[categoryIDStr]["code"]),
					Fullcode:     cats[categoryIDStr]["code"],
					Count:        numFoundStr,
					FanBgColor:   fanBgColor,
					FanTextColor: fanTextColor,
				},
			}

			productRelationships := &model.ProductRelationships{}
			if len(productItems) > 0 {
				productRelationships.Products = &model.DataRelationships{
					Data: productItems,
				}
			}

			if len(subCategoriesItems) > 0 {
				productRelationships.SubCategories = &model.DataRelationships{
					Data: subCategoriesItems,
				}
			}
			categoryIncluded.Relationships = productRelationships

			itemData = append(itemData, model.ItemData{Type: "category", ID: categoryIDStr})
			res = append(res, categoryIncluded)
			res = append(res, productsIncluded...)
			res = append(res, subCategoriesIncluded...)

			index++
		}
	}

	return res, itemData, nil

}

func (adapter *SolrHandler) GetIncludedProductCategoryHomepage(store_id, limit int, params map[string]string, redis_con interface{}, includeProducts bool) ([]model.DataIncludedStores, []model.ItemData, error) {
	ctx := "GetStoreHomepage"

	itemData := []model.ItemData{}
	res := []model.DataIncludedStores{}
	cats, subCats, err := NewRedisHandler(component.RedisClient("master")).GetHyperCategories(store_id)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, `GetHyperCategories`)
		return res, itemData, err
	}

	query := solr.NewQuery()
	query.Q(fmt.Sprintf("store_id:%d AND stock_available:[1 TO *] AND category_ids:[* TO *]", store_id))
	query.AddParam(`fl`, `id,title,store_id,effective_price,normal_price,images,variant_sku,category_ids,category_names, limit_quantity_on_cart, stock_available, brand_name`)
	query.AddParam(`group`, `true`)
	// query.AddParam(`group.field`, `category_names`)
	query.AddParam(`group.limit`, strconv.Itoa(limit))

	catsSlice := make(catsType, len(cats))
	i := 0
	for _, v := range cats {
		catsSlice[i] = v
		i++
	}
	sort.Sort(catsSlice)
	for _, v := range catsSlice {
		query.AddParam(`group.query`, fmt.Sprintf(`category_ids:%v`, v[`id`]))
	}

	query.AddParam(`wt`, `json`)

	sorting := []string{"or(stock_available) desc", "created_time desc"}
	query.Sort(strings.Join(sorting, ","))

	query.Start(0)
	query.Rows(1000)

	result, err := adapter.client.Search(query).Result(nil)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, query.String())
		return res, itemData, err
	}

	if len(result.Error) > 0 {
		return res, itemData, fmt.Errorf(result.Error["msg"].(string))
	}

	isTLS := false
	if params["tls"] == "1" {
		isTLS = true
	}

	//defaultMaximumOnCart := config.GetString("product.maximum_on_cart")
	// defaultMaximumOnCartInt, err := strconv.Atoi(defaultMaximumOnCart)

	var index int
	for _, cat := range catsSlice {
		group := result.Grouped["category_ids:"+cat[`id`]]
		categoryIDStr := cat[`id`]
		data_group, ok := group.(map[string]interface{})
		if !ok {
			helper.Log(helper.InfoLevelLog, fmt.Errorf("Failed to parse data.").Error(), ctx, query.String())
			return res, itemData, fmt.Errorf("Failed to parse data.")
		}
		categoryPCPUrl := helper.GetPCPURL(store_id, categoryIDStr, params["host"], isTLS)
		docs, _ := data_group["doclist"].(map[string]interface{})

		numFound, _ := docs["numFound"].(float64)
		numFoundStr := strconv.FormatFloat(numFound, 'f', 0, 64)
		if numFound == 0 {
			index++
			continue
		}
		data, ok := docs["docs"].([]interface{})

		productItems := []model.ItemData{}
		productsIncluded := []model.DataIncludedStores{}
		subCategoriesItems := []model.ItemData{}
		subCategoriesIncluded := []model.DataIncludedStores{}
		// START Products
		if ok && includeProducts {
			for _, data_doc := range data {
				dc, _ := data_doc.(map[string]interface{})
				images, _ := dc["images"].([]interface{})

				var img string
				for _, image := range images {
					img, ok = image.(string)
					if ok {
						break
					}
				}

				productIDStr, _ := dc["id"].(string)
				productName, _ := dc["title"].(string)
				productBrand, _ := dc["brand_name"].(string)
				productCategoryNames, _ := dc["category_names"].([]interface{})
				discount := helper.GetDiscount(dc["normal_price"].(float64), dc["effective_price"].(float64))
				/*maxQuantity, ok := dc["limit_quantity_on_cart"].(float64)
				var quantity string
				if ok && int(maxQuantity) > 0 {
					maxQuantityInt := int(maxQuantity)
					if maxQuantityInt > defaultMaximumOnCartInt {
						quantity = defaultMaximumOnCart
					} else {
						quantity = helper.FloatToString(maxQuantity, 0)
					}
				} else {
					quantity = defaultMaximumOnCart
				}*/

				// set the included products
				tls := false
				if params["tls"] == "1" {
					tls = true
				}

				productData := model.DataIncludedStores{
					Type: "product",
					ID:   productIDStr,
					Attributes: model.IncludedAttributes{
						Title:          productName,
						Thumbnail:      img,
						MaxQuantity:    GetProductMaxQuantity(dc),
						StockAvailable: helper.FloatToString(dc["stock_available"].(float64), 0),
						Pricing: &model.Pricing{
							Currency:       helper.GetCurrencyText(),
							BasePrice:      helper.FloatToString(dc["normal_price"].(float64), 2),
							EffectivePrice: helper.FloatToString(dc["effective_price"].(float64), 2),
							Discount:       helper.FloatToString(discount, 2),
						},
						Flash: GetFlashDetail(dc),
						BrandName:    productBrand,
						CategoryName: productCategoryNames[0].(string),
					},
					Links: &model.Links{
						Self: helper.GetProductURL(productIDStr, params["host"], tls),
					},
				}

				productItems = append(productItems, model.ItemData{
					Type: "product",
					ID:   productIDStr,
				})

				productsIncluded = append(productsIncluded, productData)
			}
		}
		// END products

		// START Sub categories
		if _, ok := subCats[categoryIDStr]; ok {
			// START All-* Category
			subItemAll := model.ItemData{
				Type: "category",
				ID:   "all-" + categoryIDStr,
			}
			subCategoriesItems = append(subCategoriesItems, subItemAll)

			subCategory := model.DataIncludedStores{
				Type: "category",
				ID:   "all-" + categoryIDStr,
			}
			subCategory.Attributes.Title = "Semua " + cats[categoryIDStr]["name"]
			subCategory.Attributes.URL = categoryPCPUrl
			subCategory.Attributes.Code = helper.GetHyperCategoryCode(cats[categoryIDStr]["code"])
			subCategory.Attributes.Fullcode = "SEMUA-" + cats[categoryIDStr]["code"]
			subCategory.Attributes.Count = "0"
			subCategory.Attributes.FanBgColor = ""
			subCategory.Attributes.FanTextColor = ""

			subCategoriesIncluded = append(subCategoriesIncluded, subCategory)
			// END All-* Category

			// START rest of sub categories
			for _, val := range subCats[categoryIDStr] {
				subitem := model.ItemData{
					Type: "category",
					ID:   val["id"],
				}
				subCategoriesItems = append(subCategoriesItems, subitem)

				subCategory := model.DataIncludedStores{
					Type: "category",
					ID:   val["id"],
				}
				subCategory.Attributes.Title = val["name"]
				subCategory.Attributes.URL = helper.GetPCPURL(store_id, val["id"], params["host"], isTLS)
				subCategory.Attributes.Code = helper.GetHyperCategoryCode(val["code"])
				subCategory.Attributes.Fullcode = val["code"]
				subCategory.Attributes.Count = "0"
				subCategory.Attributes.FanBgColor = ""
				subCategory.Attributes.FanTextColor = ""

				subCategoriesIncluded = append(subCategoriesIncluded, subCategory)
			}
			// END rest of sub categories
		}
		// END Sub categories

		fanBgColor, fanTextColor := helper.GetHyperFanBgColorAndTextColor(index)

		// Main Category
		categoryIncluded := model.DataIncludedStores{
			Type: "category",
			ID:   categoryIDStr,
			Attributes: model.IncludedAttributes{
				Title:        cats[categoryIDStr]["name"],
				URL:          categoryPCPUrl,
				Code:         helper.GetHyperCategoryCode(cats[categoryIDStr]["code"]),
				Fullcode:     cats[categoryIDStr]["code"],
				Count:        numFoundStr,
				FanBgColor:   fanBgColor,
				FanTextColor: fanTextColor,
			},
		}

		productRelationships := &model.ProductRelationships{}
		if len(productItems) > 0 {
			productRelationships.Products = &model.DataRelationships{
				Data: productItems,
			}
		}

		if len(subCategoriesItems) > 0 {
			productRelationships.SubCategories = &model.DataRelationships{
				Data: subCategoriesItems,
			}
		}
		categoryIncluded.Relationships = productRelationships

		itemData = append(itemData, model.ItemData{Type: "category", ID: categoryIDStr})
		res = append(res, categoryIncluded)
		res = append(res, productsIncluded...)
		res = append(res, subCategoriesIncluded...)

		index++
	}

	return res, itemData, nil
}

/**
 * IsHyperStore check if given store id is hyper store or not
 * @param {string} StoreID              Store ID, ex: 1
 * @return {status} boolean checking result, true or false
 */
func (this *DBHandler) IsHyperStore(StoreID string) (status bool) {
	ctx := "IsHyperStore"
	_sql := `SELECT
                count(id) AS num
            FROM stores WHERE id = ? AND master_store_type_id = ?`
	var num int
	if err := this.DB(false).Raw(_sql, StoreID, model.MASTER_STORE_TYPE_HYPER).Row().Scan(&num); err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, StoreID)
		return false
	}
	if num < 1 {
		return false
	}
	return true
}

// function for getting list of address
func (this *DBHandler) GetStoreNameById(storeID string) (string, string, error) {
	ctx := "GetStoreNameById"
	var storeName string
	var storeLogo sql.NullString
	_sql := `SELECT
            name, store_logo
            FROM stores
            WHERE master_store_type_id = ? AND id=?`
	if err := this.DB(false).Raw(_sql, model.MASTER_STORE_TYPE_HYPER, storeID).Row().Scan(&storeName, &storeLogo); err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "fetch")
		return "", "", errors.New("can't get store name.")
	}

	return storeName, helper.FromNullString(storeLogo), nil
}

/**
 * function to get configurable categories of any store
 * @param {int} store_id
 */
func (this *DBHandler) GetInactiveCategories(storeID int) ([]int, error) {
	ctx := "GetInactiveCategories"
	var (
		inactives                        []int
		inactiveCategoriesStr            []string
		id, lastID, fdStoreId, fdFgState int
	)

	redisClient := component.RedisClient("master")
	storeIDStr := strconv.Itoa(storeID)
	dataStr, err := redisClient.HGet("hyper_inactive_categories", storeIDStr).Result()
	if err != nil && err != redis.Nil {
		return inactives, err
	} else if err == nil {
		inactiveCategoriesStr = append(inactiveCategoriesStr, strings.Split(dataStr, `,`)...)
		for _, v := range inactiveCategoriesStr {
			inActive, err := strconv.Atoi(v)
			if err == nil {
				inactives = append(inactives, inActive)
			}
		}
		return inactives, nil
	}

	_sql := `SELECT category_id, store_id, fg_state
	FROM hyper_category_configs
	WHERE store_id=0 OR store_id=? order by category_id, fg_state asc`

	rows, err := this.DB(false).Raw(_sql, storeID).Rows()
	if err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "fetch")
		return inactives, err
	}
	defer rows.Close()

	for rows.Next() {
		if err := rows.Scan(&id, &fdStoreId, &fdFgState); err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "ctx", "scan")
			continue
		}

		if fdFgState == 1 && id == lastID {
			inactives = inactives[:len(inactives)-1]
			inactiveCategoriesStr = inactiveCategoriesStr[:len(inactiveCategoriesStr)-1]

		} else if fdFgState == 0 {
			inactives = append(inactives, id)
			idStr := strconv.Itoa(id)
			inactiveCategoriesStr = append(inactiveCategoriesStr, idStr)
            lastID = id
		}
	}

	redisClient.HSet("hyper_inactive_categories", storeIDStr, strings.Join(inactiveCategoriesStr, `,`))
	redisClient.Expire("hyper_inactive_categories", time.Minute*5)

	return inactives, nil

}

/**
 * function for getting hyper code category
 */
func (this RedisHandler) GetHyperCodeCategory() (map[string]string, error) {
	cats := make(map[string]string)
	data, err := this.client.HGetAll("hyper_categories").Result()
	if err != nil {
		return cats, err
	}

	for cat_id, cat := range data {
		var raw_cat map[string]string
		if err := json.Unmarshal([]byte(cat), &raw_cat); err != nil {
			continue
		}

		cats[cat_id] = raw_cat["code"]
	}

	return cats, nil
}

/**
 * function for getting hyper categories
 */
func (this RedisHandler) GetHyperCategories(store_id int) (map[string]map[string]string, map[string][]map[string]string, error) {
	// define slice for categories
	cats := make(map[string]map[string]string)
	sub_cats := make(map[string][]map[string]string)

	data, err := this.client.HGetAll("hyper_categories").Result()
	if err != nil {
		return cats, sub_cats, err
	}

	/*
		// not necessary
		if !NewDBHandler().IsHyperStore(strconv.Itoa(store_id)) {
			helper.Log(log.ErrorLevel, errors.New("Invalid store.").Error(), "GetCategory", strconv.Itoa(store_id))
			return cats, sub_cats, errors.New("Invalid store.")
		}
	*/

	// get category config per store
	inactive_cat, err := NewDBHandler().GetInactiveCategories(store_id)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "GetCategory", strconv.Itoa(store_id))
		return cats, sub_cats, err
	}

	parentCategoryIDStr := config.GetString("parent_category_id")
	sort.Ints(inactive_cat)
	for cat_id, cat := range data {
		// sort and find
		i_cat, _ := strconv.Atoi(cat_id)
		i := sort.SearchInts(inactive_cat, i_cat)

		// sort slices and search whether the cat_id exists as invalid category or not
		if i >= len(inactive_cat) || inactive_cat[i] != i_cat {

			// parse the json
			var raw_cat map[string]string
			if err := json.Unmarshal([]byte(cat), &raw_cat); err != nil {
				continue
			}

			if raw_cat["fg_active"] != "1" || raw_cat["fg_active_hyper"] != "1" {
				continue
			}
			if raw_cat["parent_category_id"] == parentCategoryIDStr {
				// check the index first
				if _, ok := cats[raw_cat["id"]]; !ok {
					cats[raw_cat["id"]] = make(map[string]string)
				}
				cImage := raw_cat["image"]
				if cImage == `` {
					cImage = config.GetString(`default_images.category`)
				}
				cats[raw_cat["id"]]["id"] = raw_cat["id"]
				cats[raw_cat["id"]]["code"] = raw_cat["code"]
				cats[raw_cat["id"]]["name"] = raw_cat["category"]
				cats[raw_cat["id"]]["sequence"] = raw_cat["sequence"]
				cats[raw_cat["id"]]["image"] = cImage
			} else {
				scat := make(map[string]string)
				// check the index of parent category first
				if _, ok := sub_cats[raw_cat["parent_category_id"]]; !ok {
					sub_cats[raw_cat["parent_category_id"]] = make([]map[string]string, 0, 1000)
				}
				cImage := raw_cat["image"]
				if cImage == `` {
					cImage = config.GetString(`default_images.category`)
				}
				scat["id"] = raw_cat["id"]
				scat["code"] = raw_cat["code"]
				scat["name"] = raw_cat["category"]
				scat["image"] = cImage
				if storeId, ok := raw_cat["store_id"]; ok {
					resultStoreId := strings.Split(storeId, ",")
					if ok, _ := helper.InArray(strconv.Itoa(store_id), resultStoreId); ok {
						sub_cats[raw_cat["parent_category_id"]] = append(sub_cats[raw_cat["parent_category_id"]], scat)
					}
				} else {
					sub_cats[raw_cat["parent_category_id"]] = append(sub_cats[raw_cat["parent_category_id"]], scat)
				}
			
			}
		}

	}
	return cats, sub_cats, nil
}

func (this *DBHandler) IsNearestStore(lat, lng, store_id string) (string, error) {

	range_area := config.GetFloat64("stores.range_area")
	var distance float64
	_sql := `SELECT 
			st_distance_sphere(point(longitude, latitude), point(?,?))/1000 AS distance 
			FROM stores
			WHERE master_store_type_id = 20 AND id = ?`

	err := this.DB(false).Raw(_sql, lng, lat, store_id).Row().Scan(&distance)
	if err != nil {
		return "", err
	}

	if distance > range_area {
		return "0", nil
	} else {
		return "1", nil
	}

}

func (this *DBHandler) GetStoreById(ID interface{}) (*model.Store, error) {
	storeID := ``
	switch v := ID.(type) {
	case string:
		storeID = v
	case int, int8, int16, int32, int64:
		storeID = fmt.Sprintf("%v", v)
	default:
		return nil, errors.New(`parameter type is not supported`)
	}
	var name string
	var country, city, province, district, email, email2, email3, longitude, latitude, storelogo sql.NullString
	store := &model.Store{Type: `store`, ID: storeID}
	err := this.DB(false).Raw(`SELECT  s.name, s.hyper_store_type, s.address, co.name, ci.city, p.province, s.district, s.fg_o2o, s.store_email, s.store_email_2, s.store_email_3, s.longitude, s.latitude, s.store_logo
		FROM stores AS s
		LEFT JOIN cities AS ci on ci.id = s.city_id
		LEFT JOIN countries AS co on co.id = ci.country_id
		LEFT JOIN provinces AS p on p.id = ci.province_id
		WHERE s.id = ? AND master_store_type_id = ?`, storeID, model.MASTER_STORE_TYPE_HYPER).Row().Scan(&name, &store.Attributes.StoreType, &store.Attributes.Address, &country, &city, &province, &district, &store.Attributes.IsO2o, &email, &email2, &email3, &longitude, &latitude, &storelogo)
	if err != nil {
		helper.Log(helper.ErrorLevelLog, err.Error(), "GetStoreById", storeID)
		return nil, errors.New("Can't find the store")
	}
	logo := helper.FromNullString(storelogo)
	if logo == `` {
		logo = config.GetString(`default_images.store`)
	}
	store.Attributes.Name = name
	store.Attributes.Country = helper.FromNullString(country)
	store.Attributes.City = helper.FromNullString(city)
	store.Attributes.Province = helper.FromNullString(province)
	store.Attributes.District = helper.FromNullString(district)
	store.Attributes.Email = helper.FromNullString(email)
	store.Attributes.Emailcsv = helper.ConcatIfNotNull(email2,email3)
	store.Attributes.Latitude = helper.FromNullString(latitude)
	store.Attributes.Longitude = helper.FromNullString(longitude)
	store.Attributes.StoreLogo = logo

	return store, nil
}

func (adapter *SolrHandler) GetStoreById(ID string) (*model.Store, error) {

	query := solr.NewQuery()
	query.Q(`id:` + ID)
	query.Start(0)
	query.Rows(1000)
	store := &model.Store{}
	result, err := adapter.client.Search(query).Result(nil)
	if err != nil {
		return nil, err
	}
	for _, v := range result.Results.Docs {
		id := strconv.FormatFloat(v[`id`].(float64), 'f', 0, 64)
		store.Type = `store`
		store.ID = id
		store.Attributes.Name = v[`name`].(string)
		store.Attributes.StoreType = strconv.FormatFloat(v[`type`].(float64), 'f', 0, 64)
	}
	return store, nil
}

func (*ESHandler) GetIncludedPulsaHomepage() ([]model.DataIncludedStores, []model.ItemData, error) {
	itemData := []model.ItemData{}
	includedData := []model.DataIncludedStores{}

	pulsaInfos, err := NewRedisHandler(component.RedisClient("master")).GetPulsaInfo()
	if err != nil {
		return includedData, itemData, err
	}
	if len(pulsaInfos) > 0 {
		for _, v := range pulsaInfos {
			itemData = append(itemData, model.ItemData{
				Type: "operator",
				ID:   v.ProductID,
			})

			variantData := []model.ItemData{}
			var variantIncl []model.DataIncludedStores

			pvs := helper.SortPulsaVariant(v.ProductVariants)

			for _, vv := range pvs {
				variantData = append(variantData, model.ItemData{
					Type: "product",
					ID:   vv.VariantID,
				})

				variantIncl = append(variantIncl, model.DataIncludedStores{
					Type: "product",
					ID:   vv.VariantID,
					Attributes: model.IncludedAttributes{
						Title:     v.Title,
						Thumbnail: v.Images[0],
						Pricing: &model.Pricing{
							EffectivePrice: vv.EffectivePrice,
							Currency:       helper.GetCurrencyText(),
							PriceTag:       vv.PriceTag,
							PulsaValue:     vv.PulsaValue,
						},
					},
				})
			}

			if len(variantIncl) > 0 {
				includedData = append(includedData, variantIncl...)
			}

			incl := model.DataIncludedStores{
				Type: "operator",
				ID:   v.ProductID,
				Attributes: model.IncludedAttributes{
					Image:   v.Images[0],
					Prefix:  strings.Split(v.Prefix, ","),
					StoreID: v.StoreID,
					Title:   v.Title,
				},
				Relationships: &model.ProductRelationships{
					Products: &model.DataRelationships{
						Data: variantData,
					},
				},
			}

			includedData = append(includedData, incl)

		}
	}

	return includedData, itemData, nil
}

func (db DBHandler) GetNearestStoreByLatLong(lat, long string) (*model.Store, error) {
	allowedDistance := config.GetInt64("stores.range_area")
	var (
		id, name, address, distance, hyp_store_type, latitude, longitude string
		store_logo                                              sql.NullString
	)

	_sql := `SELECT id, name, address, hyper_store_type, latitude, longitude, store_logo,
	st_distance_sphere(point(longitude, latitude), point(?,?))/1000 AS distance 
	FROM stores
	WHERE master_store_type_id = 20 AND fg_status = 1 and hyper_store_type > 0 HAVING distance <= ? ORDER BY distance limit 1`
	err := db.DB(false).Raw(_sql, long, lat, allowedDistance).Row().
	Scan(&id, &name, &address, &hyp_store_type, &latitude, &longitude, &store_logo, &distance)
	if err != nil {
		return nil, err
	}
	store := &model.Store{}
	store.Type = `store`
	store.ID = id
	store.Attributes.Address = address
	store.Attributes.Name = name
	store.Attributes.StoreType = hyp_store_type
	store.Attributes.Latitude = latitude
	store.Attributes.Longitude = longitude
	store.Attributes.Distance = distance
	store.Attributes.StoreLogo = helper.FromNullString(store_logo)
	return store, nil
}

func (adapter *ESHandler) GetHyperCategoriesHomepage(store_id int, params map[string]string) ([]model.DataIncludedStores, []model.ItemData, error) {
	ctx := "GetHyperCategoriesHomepage"
	itemData := []model.ItemData{}
	res := []model.DataIncludedStores{}
	cntx := context.Background()
	cats, _, errH := NewRedisHandler(component.RedisClient("master")).GetHyperCategories(store_id)
	if errH != nil {
		helper.Log(helper.InfoLevelLog, errH.Error(), ctx, `GetHyperCategoriesHomepage`)
		return res, itemData, errH
	}

	catsSlice := make(catsType, len(cats))
	var catArry []interface{}

	i := 0
	for _, v := range cats {
		catsSlice[i] = v
		i++
	}
	sort.Stable(catsType(catsSlice))
	for _, v := range catsSlice {
		catArry = append(catArry, v[`id`])
	}
	must := []elastic.Query{
		elastic.NewTermQuery("store_id", store_id),
		elastic.NewRangeQuery("stock_available").Gt(0),
	}

	brandAggr := elastic.NewTermsAggregation().
		Field("category_ids").IncludeValues(catArry...).Size(1000).
		SubAggregation(
			"product",
			elastic.NewTopHitsAggregation().
				Size(1).
				FetchSourceContext(elastic.NewFetchSourceContext(true).Include("id",
					"title", "store_id",
					"images",
					"category_ids",
					"category_names")),
		)

	q := elastic.NewBoolQuery().Must(must...)

	source := elastic.NewSearchSource()
	var result, err = adapter.client.Search().
		SearchSource(source).
		Index(config.GetString("elasticserver.index.products")).
		Type(config.GetString("elasticserver.type")).
		Query(q).
		Size(0).
		Aggregation("category", brandAggr).
		Do(cntx)

	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, "elastic search")
		return res, itemData, err
	}

	isTLS := false
	if params["tls"] == "1" {
		isTLS = true
	}

	var index int
	var catWithProducts []string
	ctgry, found := result.Aggregations.Terms("category")
	if found {
		for _, v := range ctgry.Buckets {
			categoryID := v.Key.(float64)
			categoryIDStr := strconv.FormatFloat(categoryID, 'f', 0, 64)
			numFound := float64(v.DocCount)
			// ignore categories with no products -- redundant really coz elastic wouldn't return any such categories anyway .... but whatever
			if numFound <= 0 && categoryIDStr != config.GetString("parent_category_id") {
				continue
			}
			catWithProducts = append(catWithProducts, categoryIDStr)
		}
	}

	for _, cId := range catArry {
		categoryIDStr := cId.(string)
		if helper.StringInSlice(categoryIDStr, catWithProducts){
			fanBgColor, fanTextColor := helper.GetHyperFanBgColorAndTextColor(index)
			categoryPCPUrl := helper.GetPCPURL(store_id, categoryIDStr, params["host"], isTLS)
			res = append(res, model.DataIncludedStores{
				Type: "category",
				ID:   categoryIDStr,
				Attributes: model.IncludedAttributes{
					Title:        cats[categoryIDStr]["name"],
					URL:          categoryPCPUrl,
					Code:         helper.GetHyperCategoryCode(cats[categoryIDStr]["code"]),
					Fullcode:     cats[categoryIDStr]["code"],
					FanBgColor:   fanBgColor,
					FanTextColor: fanTextColor,
					Image: cats[categoryIDStr]["image"],
				},
			})
			itemData = append(itemData, model.ItemData{Type: "category", ID: categoryIDStr})
			index++
		}
	}
	return res, itemData, nil
}

func (adapter *ESHandler) GetFlashStoreHomepage(store_id string, params map[string]string) ([]model.DataIncludedStores, []model.ItemData, error){
	cntx := context.Background()
	res := []model.DataIncludedStores{}
	itemData := []model.ItemData{}
	date := time.Now().Format(`2006-01-02 15:04:05`)
	limit := config.GetInt(`product.maximum_flash_products`)
	query := []elastic.Query{
		elastic.NewRangeQuery("sale_stock_available").Gt(0),
		elastic.NewRangeQuery("sale_start_time").Format("yyyy-MM-dd HH:mm:ss").Lt(date),
		elastic.NewRangeQuery("sale_end_time").Format("yyyy-MM-dd HH:mm:ss").Gt(date),
	}
	q := elastic.NewBoolQuery().Filter(query...).Must(
		elastic.NewTermQuery("store_id", store_id),
		elastic.NewTermQuery("master_product_variant_status_id", 1),
	)
	
	source := elastic.NewSearchSource()
	var result, err = adapter.client.Search().
		SearchSource(source).
		Index(config.GetString("elasticserver.index.products")).
		Type(config.GetString("elasticserver.type")).
		Query(q).
		Size(limit).
		Do(cntx)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "GetFlashStoreHomepage", store_id)
		return res, itemData, err
	}
	if result.Hits.TotalHits >= 1 {
		redisHandler := NewRedisHandler(component.RedisClient("master"))
		lang := params[`lang`]
		if lang == `` {
			lang = `id`
		}
		title := redisHandler.Translate(`label_flash_sale`, false, lang)
		if title == `` {
			title = `FLASH SALE`
		}
		var ok bool
		tls := false
		if params["tls"] == "1" {
			tls = true
		}
		endTime := time.Now()
		productItems := []model.ItemData{}
		productsIncluded := []model.DataIncludedStores{}
		productRelationships := &model.ProductRelationships{}
		itemData = append(itemData, model.ItemData{Type: `flash_sale`, ID: `1`}) 
		count := strconv.Itoa(int(result.Hits.TotalHits))
		flashIncluded := model.DataIncludedStores {
			Type: `flash_sale`,
			ID: `1`,
			Attributes: model.IncludedAttributes{
				Title: title,
				Count: count,
				URL: helper.GetFlashSaleURL("1", store_id, params["host"], tls),
			},
		}
		for _, hit := range result.Hits.Hits {
			var dc map[string]interface{}
			buf, _ := hit.Source.MarshalJSON()
			_ = json.Unmarshal(buf, &dc)
			images, _ := dc["images"].([]interface{})
			var img string
			for _, image := range images {
				img, ok = image.(string)
				if ok {
					break
				}
			}
			productIDStr, _ := dc["id"].(string)
			productName, _ := dc["title"].(string)
			productBrand, _ := dc["brand_name"].(string)
			productCategoryNames, _ := dc["category_names"].([]interface{})
			discount := helper.GetDiscount(dc["normal_price"].(float64), dc["effective_price"].(float64))
			//maxQuantity, _ := dc["limit_quantity_on_cart"].(float64)
			//quantity := helper.FloatToString(maxQuantity, 0)
			// set the included products
			productData := model.DataIncludedStores{
				Type: "product",
				ID:   productIDStr,
				Attributes: model.IncludedAttributes{
					Title:          productName,
					Thumbnail:      img,
					MaxQuantity:    GetProductMaxQuantity(dc),
					StockAvailable: helper.FloatToString(dc["stock_available"].(float64), 0),
					Pricing: &model.Pricing {
						Currency:       helper.GetCurrencyText(),
						BasePrice:      helper.FloatToString(dc["normal_price"].(float64), 2),
						EffectivePrice: helper.FloatToString(dc["effective_price"].(float64), 2),
						Discount:       helper.FloatToString(discount, 2),
					},
					Flash: GetFlashDetail(dc),
					BrandName:    productBrand,
					CategoryName: productCategoryNames[0].(string),
				},
				Links: &model.Links{
					Self: helper.GetProductURL(productIDStr, params["host"], tls),
				},
			}

			productItems = append(productItems, model.ItemData{
				Type: "product",
				ID:   productIDStr,
			})
			productsIncluded = append(productsIncluded, productData)
			saleEndTime, err := helper.MysqlDateTimeToTime(dc["sale_end_time"].(string))
			if err == nil && endTime.Before(saleEndTime){
				endTime = saleEndTime
			}
		}
		productRelationships.Products = &model.DataRelationships{
			Data: productItems,
		} 
		flashIncluded.Attributes.Remaining = endTime.Format("2006-01-02 15:04:05")
		flashIncluded.Relationships = productRelationships
		res = append(res, flashIncluded)
		res = append(res, productsIncluded...)
	}
	return res, itemData, nil
}

func GetTopSaleHomePageProducts(storeId int, params map[string]string) ([]model.DataIncludedStores, *model.ItemData, error){
	productsIncluded := []model.DataIncludedStores{}
	newDBHandler := NewDBHandler()
	storeIdStr := strconv.Itoa(storeId)
	limit := config.GetInt(`product.maximum_top_sale_products`)
	products, err := newDBHandler.GetTopSaleProducts(storeId, 0, limit)
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "GetTopSaleHomePageProducts", storeIdStr)
		return productsIncluded, nil, nil
	}
	totalProducts := len(products)
	if totalProducts > 0 {
		redisHandler := NewRedisHandler(component.RedisClient("master"))
		lang := params[`lang`]
		if lang == `` {
			lang = `id`
		}
		title := redisHandler.Translate(`label_top_sale`, false, lang)
		if title == `` {
			title = `Top Sales`
		}
		tls := false
		if params["tls"] == "1" {
			tls = true
		}
		itemData := &model.ItemData{Type: `top_sale`, ID: `1`}
		topSaleIncluded := model.DataIncludedStores {
			Type: `top_sale`,
			ID: `1`,
			Attributes: model.IncludedAttributes{
				Title: title,
				Count: strconv.Itoa(totalProducts),
				URL: helper.GetTopSaleURL(storeIdStr, params["host"], tls),
			},
		}
		var ok bool
		productItems := []model.ItemData{}
		productRelationships := &model.ProductRelationships{}
		for _, v := range products {
			product := v.Attributes
			images, _ := product["images"].([]interface{})
			var img string
			for _, image := range images {
				img, ok = image.(string)
				if ok {
					break
				}
			}
			productIDStr, _ := product["id"].(string)
			productName, _ := product["title"].(string)
			productBrand, _ := product["brand_name"].(string)
			productCategoryNames, _ := product["category_names"].([]interface{})
			discount := helper.GetDiscount(product["normal_price"].(float64), product["effective_price"].(float64))
			// maxQuantity, _ := product["limit_quantity_on_cart"].(float64)
			// quantity := helper.FloatToString(maxQuantity, 0)
			// set the included products
			productData := model.DataIncludedStores{
				Type: "product",
				ID:   productIDStr,
				Attributes: model.IncludedAttributes{
					Title:          productName,
					Thumbnail:      img,
					MaxQuantity:    GetProductMaxQuantity(product),
					StockAvailable: helper.FloatToString(product["stock_available"].(float64), 0),
					Pricing: &model.Pricing{
						Currency:       helper.GetCurrencyText(),
						BasePrice:      helper.FloatToString(product["normal_price"].(float64), 2),
						EffectivePrice: helper.FloatToString(product["effective_price"].(float64), 2),
						Discount:       helper.FloatToString(discount, 2),
					},
					Flash: GetFlashDetail(product),
					BrandName:    productBrand,
					CategoryName: productCategoryNames[0].(string),
				},
				Links: &model.Links{
					Self: helper.GetProductURL(productIDStr, params["host"], tls),
				},
			}
	
			productItems = append(productItems, model.ItemData{
				Type: "product",
				ID:   productIDStr,
			})
			productsIncluded = append(productsIncluded, productData)
		}
		productRelationships.Products = &model.DataRelationships{
			Data: productItems,
		} 
		topSaleIncluded.Relationships = productRelationships
		productsIncluded = append(productsIncluded, topSaleIncluded)
		return productsIncluded, itemData, nil
	}else{
		return productsIncluded, nil, nil
	}
}

func(adapter *ESHandler)  GetVendorHomePageProducts(store_id string, params map[string]string)([]model.DataIncludedStores, []model.ItemData, error) {
	includedData := []model.DataIncludedStores{}
	itemData := []model.ItemData{}
	cntx := context.Background()
	query := `SELECT id, name, display_name from vendors where fg_data_status = 1`
	var (
		id, name string
		displayName sql.NullString
	)
	db := NewDBHandler()
	rows, err := db.DB(false).Raw(query).Rows()
	if err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), "GetVendorHomePageProducts", store_id)
		return includedData, itemData, err
	}
	defer rows.Close()
	vendorList := make(map[string]string, 0)
	ids := make([]interface{}, 0)
	for rows.Next() {
		if err := rows.Scan(&id, &name, &displayName); err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "GetVendorHomePageProducts", store_id)
			continue
		}
		if displayName.Valid {
			vendorList[id] = helper.FromNullString(displayName)
		}else{
			vendorList[id] = name
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		helper.Log(helper.InfoLevelLog, "Avtive vendors not found", "ctx", "scan")
		return includedData, itemData, nil
	}
	tls := false
	if params["tls"] == "1" {
		tls = true
	}
	q := elastic.NewBoolQuery()
	q.Filter(
		elastic.NewTermQuery("store_id", store_id),
		elastic.NewTermQuery("master_product_variant_status_id", 1),
		elastic.NewRangeQuery("stock_available").Gt(0),
	)
	vendorAggr := elastic.NewTermsAggregation().
	Field("vendor_id").IncludeValues(ids...).Size(1000).
	SubAggregation(
		"product",
		elastic.NewTopHitsAggregation().Size(100),
	)
	source := elastic.NewSearchSource()
	ESresult, err := adapter.client.Search().
		SearchSource(source).
		Index(config.GetString("elasticserver.index.products")).
		Type(config.GetString("elasticserver.type")).
		Query(q).
		Size(0).
		Aggregation("vendor_id", vendorAggr).
		Do(cntx)

	if err != nil {
		helper.Log(helper.InfoLevelLog, "Avtive vendors not found", "ctx", "scan")
		return includedData, itemData, nil
	}
	vendor, found := ESresult.Aggregations.Terms("vendor_id")
	if found {
		for _, c := range vendor.Buckets {
			// defaultMaximumOnCart := config.GetString("product.maximum_on_cart")
			// defaultMaximumOnCartInt, _ := strconv.Atoi(defaultMaximumOnCart)
			productRelation := model.ProductRelationships{}
			productDataRelation := &model.DataRelationships{}
			productItems := []model.ItemData{}
			prdCount := float64(c.DocCount)
			if prdCount <= 0 {
				continue
			}
			topProducts, ok := c.Aggregations.TopHits("product")
			if ok {
				vendorId := c.Key.(float64)
				vendorIdStr := strconv.FormatFloat(vendorId, 'f', 0, 64)
				prdCountStr := strconv.FormatFloat(prdCount, 'f', 0, 64)
				itemData = append(itemData, model.ItemData{Type: `vendor`, ID: vendorIdStr})
				var catName string
				vendorName := vendorList[vendorIdStr]
				for _, v := range topProducts.Hits.Hits {
					x, _ := v.Source.MarshalJSON()
					var product map[string]interface{}
					_ = json.Unmarshal(x, &product)
					var img string
					var ok bool
					images, _ := product["images"].([]interface{})
					for _, image := range images {
						img, ok = image.(string)
						if ok {
							break
						}
					}

					productCategoryNames, _ := product["category_names"].([]interface{})
					discount := helper.GetDiscount(product["normal_price"].(float64), product["effective_price"].(float64))
					/* maxQuantity, ok := product["limit_quantity_on_cart"].(float64)
					var quantity string
					if ok && int(maxQuantity) > 0 {
						maxQuantityInt := int(maxQuantity)
						if maxQuantityInt > defaultMaximumOnCartInt {
							quantity = defaultMaximumOnCart
						} else {
							quantity = helper.FloatToString(maxQuantity, 0)
						}
					} else {
						quantity = defaultMaximumOnCart
					}*/

					productItems = append(productItems, model.ItemData{ID: product["id"].(string), Type: `product`})
					catName = productCategoryNames[0].(string)
					includedData = append(includedData, model.DataIncludedStores{
						Type: `product`,
						ID: product["id"].(string),
						Attributes: model.IncludedAttributes{
							Title:          product["title"].(string),
							Thumbnail:      img,
							MaxQuantity:    GetProductMaxQuantity(product),
							StockAvailable: helper.FloatToString(product["stock_available"].(float64), 0),
							Pricing: &model.Pricing{
								Currency:       helper.GetCurrencyText(),
								BasePrice:      helper.FloatToString(product["normal_price"].(float64), 2),
								EffectivePrice: helper.FloatToString(product["effective_price"].(float64), 2),
								Discount:       helper.FloatToString(discount, 2),
							},
							Flash: GetFlashDetail(product),
							BrandName:    product["brand_name"].(string),
							CategoryName: catName,
						},
						Links: &model.Links{
							Self: helper.GetProductURL(product["id"].(string), params["host"], tls),
						},
					})
				}
				vendorIncludeData :=  model.DataIncludedStores{
					Type: `vendor`,
					ID:  vendorIdStr,
					Attributes: model.IncludedAttributes {
						Title: vendorName,
						Count: prdCountStr,
						URL: helper.GetVendorProductURL(store_id, vendorIdStr, params["host"], tls),
					},
				}
				productDataRelation.Data = productItems
				productRelation.Products = productDataRelation
				vendorIncludeData.Relationships = &productRelation
				includedData = append(includedData, vendorIncludeData)
			}
		}
	}
	return includedData, itemData, nil
}

func (db *DBHandler) VendorById(id string) (model.Vendor, error){
	vendor := model.Vendor{}
	_sql := `SELECT name, display_name, fg_data_status from vendors where id = ?`
	var (
		name, dataStatus string
		displayName sql.NullString
	)
	if err := db.DB(false).Raw(_sql, id).Row().Scan(&name, &displayName, &dataStatus); err != nil {
		return vendor, err
	}
	vendor.Type = `vendor`
	vendor.ID = id
	vendor.Attributes.DataStatus = dataStatus
	vendor.Attributes.Name = name
	vendor.Attributes.DisplayName = helper.FromNullString(displayName)
	return vendor, nil
}

func (adapter *ESHandler) GetRecommendedHomePageProducts(storeId int, params map[string]string) ([]model.DataIncludedStores, *model.ItemData, error){
	productsIncluded := []model.DataIncludedStores{}
	newDBHandler := NewDBHandler()
	limit := config.GetInt(`product.maximum_daily_recommendation_products`)
	storeIdStr := strconv.Itoa(storeId)
	products, err := newDBHandler.DailyRecommendedProducts(storeId, 0, limit)
	if err != nil {
		helper.Log(log.InfoLevel, "error while fetching recommended items", "GetRecommendedHomePageProducts", storeIdStr)
		return productsIncluded, nil, err
	}
	totalProducts := len(products)
	if totalProducts > 0 {
		redisHandler := NewRedisHandler(component.RedisClient("master"))
		lang := params[`lang`]
		if lang == `` {
			lang = `id`
		}
		title := redisHandler.Translate(`label_today_recommendation`, false, lang)
		if title == `` {
			title = `Today's Recommendation`
		}
		tls := false
		if params["tls"] == "1" {
			tls = true
		}
		itemData := &model.ItemData{Type: `daily_recommendation`, ID: `1`}
		recommendIncluded := model.DataIncludedStores {
			Type: `daily_recommendation`,
			ID: `1`,
			Attributes: model.IncludedAttributes{
				Title: title,
				Count: strconv.Itoa(totalProducts),
				URL: helper.GetDailyRecommendationURL(storeIdStr, params["host"], tls),
			},
		}
		var ok bool
		productItems := []model.ItemData{}
		productRelationships := &model.ProductRelationships{}
		for _, v := range products {
			product := v.Attributes
			images, _ := product["images"].([]interface{})
			var img string
			for _, image := range images {
				img, ok = image.(string)
				if ok {
					break
				}
			}
			productIDStr, _ := product["id"].(string)
			productName, _ := product["title"].(string)
			productBrand, _ := product["brand_name"].(string)
			productCategoryNames, _ := product["category_names"].([]interface{})
			discount := helper.GetDiscount(product["normal_price"].(float64), product["effective_price"].(float64))
			// maxQuantity, _ := product["limit_quantity_on_cart"].(float64)
			//quantity := helper.FloatToString(maxQuantity, 0)
			// set the included products
			productData := model.DataIncludedStores{
				Type: "product",
				ID:   productIDStr,
				Attributes: model.IncludedAttributes{
					Title:          productName,
					Thumbnail:      img,
					MaxQuantity:    GetProductMaxQuantity(product),
					StockAvailable: helper.FloatToString(product["stock_available"].(float64), 0),
					Pricing: &model.Pricing{
						Currency:       helper.GetCurrencyText(),
						BasePrice:      helper.FloatToString(product["normal_price"].(float64), 2),
						EffectivePrice: helper.FloatToString(product["effective_price"].(float64), 2),
						Discount:       helper.FloatToString(discount, 2),
					},
					Flash: GetFlashDetail(product),
					BrandName:    productBrand,
					CategoryName: productCategoryNames[0].(string),
				},
				Links: &model.Links{
					Self: helper.GetProductURL(productIDStr, params["host"], tls),
				},
			}
	
			productItems = append(productItems, model.ItemData{
				Type: "product",
				ID:   productIDStr,
			})
			productsIncluded = append(productsIncluded, productData)
		}
		productRelationships.Products = &model.DataRelationships{
			Data: productItems,
		} 
		recommendIncluded.Relationships = productRelationships
		productsIncluded = append(productsIncluded, recommendIncluded)
		return productsIncluded, itemData, nil
	}else{
		return productsIncluded, nil, nil
	}
}

func (db *DBHandler) GetAllMemberStores(currentVersion string, memberLocationIdInt int) (*model.NearByStoresResponse, error) {
	ctx := "GetAllMemberStores"
	response := &model.NearByStoresResponse{}
	data_store_list := []model.ItemData{}
	data_store_included := []model.DataIncludedStores{}
	var (
		rows *sql.Rows
		err error
	)
	_sql := `SELECT id, name, address, hyper_store_type, latitude, longitude, store_logo, 0 AS distance 
			FROM stores
			WHERE master_store_type_id = 20 AND fg_status = 1 AND hyper_store_type in (1, 3)`
	_sql = _sql + ` AND membership_location_id = ? ORDER BY hyper_store_type desc, name asc`
	rows, err = db.DB(false).Raw(_sql, memberLocationIdInt).Rows()
	
	if err != nil {
		helper.Log(log.InfoLevel, err.Error(), ctx, "fetch")
		return response, err
	}
	defer rows.Close()
	
	var (
		id, name, address, distance, hyp_store_type, latitude, longitude string
		store_logo                                              sql.NullString
	)
	for rows.Next() {
		if err := rows.Scan(&id, &name, &address, &hyp_store_type, &latitude, &longitude, &store_logo, &distance); err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "ctx", "scan")
			continue
		}
		data_store_list_temp := model.ItemData{
			Type: `store`,
			ID:   id,
		}
		data_store_list = append(data_store_list, data_store_list_temp)
		data_store_included_temp := model.DataIncludedStores{}
		data_store_included_temp.Type = `store`
		data_store_included_temp.ID = id
		data_store_included_temp.Attributes.StoreName = name
		data_store_included_temp.Attributes.StoreType = hyp_store_type
		data_store_included_temp.Attributes.Image = helper.FromNullString(store_logo)
		data_store_included_temp.Attributes.StoreImage = GetStoreImage(hyp_store_type, id, 0)
		data_store_included_temp.Attributes.Distance = distance
		data_store_included_temp.Attributes.Latitude = latitude
		data_store_included_temp.Attributes.Longitude = longitude
		data_store_included_temp.Attributes.StoreAddress = address

		color, err := GetStoreBackgroundColor(id)
		if err == nil {
			data_store_included_temp.Attributes.BackgroundColor = color
		}

		data_store_included = append(data_store_included, data_store_included_temp)
	}
	response.Data.Type = `stores`
	response.Data.ID = helper.RandomString(10)
	response.Data.Attributes.MaxDistanceReg = config.GetInt("stores.range_app_regular")
	response.Data.Attributes.MaxDistanceNxt = config.GetInt("stores.range_app_nextday")
	response.Data.Attributes.MaxDistanceExp = config.GetInt("stores.range_app_express")
	response.Data.Attributes.MeasurementUnit = `km`

	if len(data_store_list) > 0 {
		response.Data.Relationships.ListStores.Data = data_store_list
	}

	if len(data_store_included) > 0 {
		response.Included = data_store_included
	}
	return response, nil
}

func (db DBHandler) GetNearestStores(lat, long string) ([]*model.Store, error) {
	allowedDistance := config.GetInt64("stores.range_area")
	var (
		id, name, address, distance, hyp_store_type, latitude, longitude string
		store_logo                                              sql.NullString
	)
	stores := []*model.Store{}
	_sql := `SELECT id, name, address, hyper_store_type, latitude, longitude, store_logo,
	st_distance_sphere(point(longitude, latitude), point(?,?))/1000 AS distance 
	FROM stores
	WHERE master_store_type_id = 20 AND fg_status = 1 and hyper_store_type > 0 HAVING distance <= ? ORDER BY distance`
	rows, err := db.DB(false).Raw(_sql, long, lat, allowedDistance).Rows()
	if err != nil {
		return stores, err
	}
	defer rows.Close()
	
	for rows.Next() {
		if err := rows.Scan(&id, &name, &address, &hyp_store_type, &latitude, &longitude, &store_logo, &distance); err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "GetNearestStores", "DB row scan")
			continue
		}
		store := &model.Store{}
		store.Type = `store`
		store.ID = id
		store.Attributes.Address = address
		store.Attributes.Name = name
		store.Attributes.StoreType = hyp_store_type
		store.Attributes.Latitude = latitude
		store.Attributes.Longitude = longitude
		store.Attributes.Distance = distance
		store.Attributes.StoreLogo = helper.FromNullString(store_logo)
		stores = append(stores, store)
	}
	return stores, nil
}
