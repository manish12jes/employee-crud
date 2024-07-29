package repository

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
	"github.com/olivere/elastic"
	"github.com/spf13/viper"
)

func GetMemberPromoPage(memberLocationId int, params map[string]string, esServer *elastic.Client, fetcher model.ProdAttrFetcher) (model.MemberPromoPageResponse, error) {
	dbHandler := service.NewDBHandler()
	memberPromoResponse := model.MemberPromoPageResponse{}

	memberLocation, err := dbHandler.GetMemberLocationById(memberLocationId)
	memberShipLocations := dbHandler.GetMemberLocations()
	if err != nil {
		return memberPromoResponse, err
	}
	storeId, _ := strconv.Atoi(memberLocation.Attributes.StoreId)
	dataIncludedAllBanners, promoBanners, promoCatelogue, promoKoran := dbHandler.GetMemberPromoPageBanners(memberLocationId, storeId)

	adapter := NewESSearcher(esServer, fetcher)
	catId := viper.GetInt("membership_promo.category_id")
	if catId == 0 {
		catId = viper.GetInt("parent_category_id")
	}
	productIncluded, catRelation, err := adapter.GetIncludedProductPromopage(storeId, catId, params)
	if err != nil {
		return memberPromoResponse, nil
	}
	whereToFindRel := model.PromoWhereToFind {
		Type: `find_us`,
		Title: `find_us`,
		Image: viper.GetString("membership_promo.find_us_image"),
	}
	includedResult := dataIncludedAllBanners
	includedResult = append(includedResult, productIncluded...)

	memberPromoResponse.Data.Type = `member_promo_response`
	memberPromoResponse.Data.ID = strconv.Itoa(memberLocationId)
	memberPromoResponse.Data.Attributes.StoreId = memberLocation.Attributes.StoreId
	memberPromoResponse.Data.Attributes.MemberShipLocationId = memberLocation.ID
	memberPromoResponse.Data.Attributes.CategoryId = strconv.Itoa(catId)
	memberPromoResponse.Data.Attributes.MemberLocations = MemberShipLocationResponseData(memberShipLocations)
	memberPromoResponse.Data.Attributes.FindUs = whereToFindRel

	memberPromoResponse.Data.Relationships.PromoBanners.Data = promoBanners
	memberPromoResponse.Data.Relationships.Catalogues.Data = promoCatelogue
	memberPromoResponse.Data.Relationships.Koran.Data = promoKoran
	memberPromoResponse.Data.Relationships.Categories.Data = catRelation
	memberPromoResponse.Included = includedResult
	return memberPromoResponse, nil
}

func MemberShipLocationResponseData(memberLocations []model.MemberLocation) []model.MemberShipLocationResponse {
	locations := []model.MemberShipLocationResponse{}

	for _, location := range memberLocations {
		locations = append(locations, model.MemberShipLocationResponse{ID: location.ID, Title: location.Attributes.LocationName})
	}
	return locations
}

func (o *SolrSearcher) GetIncludedProductPromopage(store_id, catId int, params map[string]string) ([]model.DataIncludedMemberPromo, []model.ItemData, error) {
	result := []model.DataIncludedMemberPromo{}
	catItem := []model.ItemData{}
	ctx := context.Background()
	matcher := elastic.NewBoolQuery()
	matcher.Filter(
		elastic.NewTermQuery("store_id", store_id),
		elastic.NewTermQuery("master_product_variant_status_id", 1),
		elastic.NewRangeQuery("stock_available").Gt(0),
	)

	matcher.Filter(elastic.NewTermQuery("category_ids", catId))
	var q elastic.Query
	q = matcher
	var sorting elastic.Sorter
	sorting = elastic.NewFieldSort("energy").Desc()
	limit := model.LIMIT_PROMO_MEMBER_PRODUCT + model.LIMIT_SPECIAL_DEAL_PRODUCT
	// set limit offset based on page number
	source := elastic.NewSearchSource()
	ESresult, err := o.client.Search().
		SearchSource(source).
		Index(viper.GetString("elasticserver.index.products")).
		Type(viper.GetString("elasticserver.type")).
		SortBy(sorting).
		Query(q).
		Size(limit).
		Do(ctx)

	if err != nil {
		return result, catItem, err
	}

	// set the included products
	tls := false
	if params["tls"] == "1" {
		tls = true
	}

	category, errCat := service.NewDBHandler().GetCategoryById(catId)
	if errCat != nil {
		return result, catItem, errCat
	}
	catIdStr := strconv.Itoa(catId)
	addCTAFalse := new(bool)
	*addCTAFalse = false
	addCTATrue := new(bool)
	*addCTATrue = true
	catIncluded := model.DataIncludedMemberPromo{
		Type: `category`,
		ID:  category.ID,
		Attributes: model.IncludedAttributes {
			Title: "Promo Member",
			URL: helper.GetPCPURL(store_id, catIdStr, params["host"], tls),
			Code: "q",
			Fullcode: "promo_member",
			Count: "0",
			FanBgColor: "",
			FanTextColor: "",
			AddCTA: addCTATrue,
		},
	}
	catIncludedPromo := catIncluded
	catIncludedPromo.ID = category.ID + `_1`
	catIncludedPromo.Attributes.Title = "Special Deal"
	catIncludedPromo.Attributes.Fullcode = "special_deal"
	catIncludedPromo.Attributes.URL = ""
	// When AddCTA is false app will not show link for See More
	catIncludedPromo.Attributes.AddCTA = addCTAFalse
	
	catItem = append(catItem, model.ItemData{ID: category.ID + `_1`, Type: `category`})
	catItem = append(catItem, model.ItemData{ID: category.ID, Type: `category`})

	defaultMaximumOnCart := viper.GetString("product.maximum_on_cart")
	defaultMaximumOnCartInt, err := strconv.Atoi(defaultMaximumOnCart)
	if ESresult.Hits.TotalHits >= 1 {
		productRelationPromo := model.ProductRelationships{}
		productPromoDataRel := &model.DataRelationships{}
		productItmDataPromo := []model.ItemData{}
		productRelationSpecialDealPrice := model.ProductRelationships{}
		productItmDataSpecialDealPrice := []model.ItemData{}
		productSpecialDealDataRel := &model.DataRelationships{}

		counter := 0
		productSpecialPromoCount := 0
		productMemberPromoCount := 0
		for _, v := range ESresult.Hits.Hits {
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
			maxQuantity, ok := product["limit_quantity_on_cart"].(float64)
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
			}

			// Set 3 products having highest discount as promo products
			if counter < model.LIMIT_SPECIAL_DEAL_PRODUCT {
				productItmDataSpecialDealPrice = append(productItmDataSpecialDealPrice, model.ItemData{ID: product["id"].(string), Type: `product`})
				productSpecialPromoCount = productSpecialPromoCount + 1
			}else{
				productItmDataPromo = append(productItmDataPromo, model.ItemData{ID: product["id"].(string), Type: `product`})
				productMemberPromoCount = productMemberPromoCount + 1
			}
			result = append(result, model.DataIncludedMemberPromo{
				Type: `product`,
				ID: product["id"].(string),
				Attributes: model.IncludedAttributes{
					Title:          product["title"].(string),
					Thumbnail:      img,
					MaxQuantity:    quantity,
					StockAvailable: helper.FloatToString(product["stock_available"].(float64), 0),
					Pricing: &model.Pricing{
						Currency:       helper.GetCurrencyText(),
						BasePrice:      helper.FloatToString(product["normal_price"].(float64), 2),
						EffectivePrice: helper.FloatToString(product["effective_price"].(float64), 2),
						Discount:       helper.FloatToString(discount, 2),
					},
					BrandName:    product["brand_name"].(string),
					CategoryName: productCategoryNames[0].(string),
				},
				Links: &model.Links{
					Self: helper.GetProductURL(product["id"].(string), params["host"], tls),
				},
			})
			counter = counter + 1
		}

		catIncluded.Attributes.Count = strconv.Itoa(productMemberPromoCount)
		catIncludedPromo.Attributes.Count = strconv.Itoa(productSpecialPromoCount)
		productSpecialDealDataRel.Data = productItmDataSpecialDealPrice
		productRelationSpecialDealPrice.Products = productSpecialDealDataRel
		catIncludedPromo.Relationships = &productRelationSpecialDealPrice

		productPromoDataRel.Data = productItmDataPromo
		productRelationPromo.Products = productPromoDataRel
		catIncluded.Relationships = &productRelationPromo
	}
	result = append(result, catIncluded)
	result = append(result, catIncludedPromo)
	return result, catItem, nil
}

func GetMemberPromoFindUsPage(params map[string]string) (model.MemberPromoFindUsPageResponse, error) {
	// redisHandler := service.NewRedisHandler(component.RedisClient("master"))
	response := model.MemberPromoFindUsPageResponse{}
	// dataPurchasingService, dataOurShop, includedData, err := redisHandler.getMemberPromoFindUsPageImages(memberLocationId)
	// if err != nil {
	dbHandler := service.NewDBHandler()
	dataRelationships, includedData, err := dbHandler.GetMemberPromoFindUsPageImages()
	if err != nil {
		return response, err 
	}
	//}
	
	response.Data.Type = `member_promo_findus_response`
	response.Data.Id = `1`
	response.Data.Relationships = dataRelationships
	response.Included = includedData
	return response, nil
}

func GetNewMemberOfferPage(params map[string]string, tls bool) (model.MemberPromoOfferPageResponse, error) {
	response := model.MemberPromoOfferPageResponse{}
	
	disclaimerURL := helper.GetHelpPageURL(model.PROMO_NEW_MEMBER_DISCLAIMER, params["host"], tls)
	response.Data.Type = `member_promo_offer_response`
	response.Data.ID = "1"
	response.Data.Attributes.UpperColor = 	viper.GetString("membership_promo.new_member_offer_screen.upper_color")
	response.Data.Attributes.LowerColor = 	viper.GetString("membership_promo.new_member_offer_screen.lower_color")
	response.Data.Attributes.ImageUrl 	=	viper.GetString("membership_promo.new_member_offer_screen.image_url")
	response.Data.Attributes.DisclaimerUrl 	=	disclaimerURL
	return response, nil
}

func GetMembershipLocations() (model.MemberLocatonsResponse, error) {
	response := model.MemberLocatonsResponse{}
	locations := service.NewDBHandler().GetMemberLocations()
	if len(locations) == 0 {
		return response, errors.New("locations not found")
	}
	locationData := []model.ItemData{}
	locationIncluded := []model.DataIncludedMemberLocatons{}
	response.Data.ID = helper.RandomString(10)
	response.Data.Type = `MemberLocationResponse`
	for _, location := range locations {
		locationData = append(locationData, model.ItemData{ID: location.Attributes.ID, Type: `member_location`})
		locationIncludedTemp := model.DataIncludedMemberLocatons{}
		locationIncludedTemp.ID = location.Attributes.ID
		locationIncludedTemp.Type = `member_location`
		locationIncludedTemp.Attributes.Title = location.Attributes.LocationName
		locationIncluded = append(locationIncluded, locationIncludedTemp)
	}
	response.Data.Relationships.ListLocations.Data = locationData
	response.Included = locationIncluded
	return response, nil
}