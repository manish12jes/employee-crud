package repository

import (
	"errors"
	"strconv"
	"strings"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
	"github.com/spf13/viper"
	"gopkg.in/mgo.v2"
)

type LocationAddressParams struct {
	Terms string `json:"terms"`
}

type SearchNearByStoresParams struct {
	Latitude   string `json:"latitude"`
	Longitude  string `json:"longitude"`
	PickupOnly string `json:"pickup_only"`
	AreaID     string `json:"area_id"`
	MemberLocationId     string `json:"membership_location_id"`
}

type ServiceAreaParams struct {
	DeliveryType  string  `json:"delivery_type"`
}
type GetListStoresParams struct {
	Hash string `json:"hash"`
}

func (opt LocationAddressParams) GetAddressLocation() (*model.LocationsResponse, error) {

	Latitude := ""
	Longitude := ""
	LocationName := ""

	if len(opt.Terms) == 0 {
		return nil, errors.New("Can not empty all parameters")
	}

	Terms := opt.Terms
	lmap := strings.Split(Terms, ",")

	if len(lmap) == 2 && helper.IsFloat(lmap[0]) && helper.IsFloat(lmap[1]) {

		Latitude = lmap[0]
		Longitude = lmap[1]

	} else {
		LocationName = Terms
	}

	response, err := service.GetNearestLocation(Latitude, Longitude, LocationName)
	if err != nil {
		return nil, errors.New(err.Error())
	}
	return response, nil

}

func (opt SearchNearByStoresParams) GetAllStores(currentVersion string) (*model.Storepageresponse, error) {
	// if len(opt.Latitude) == 0{
	// 	return nil, errors.New("latitude is required")
	// }
	// if len(opt.Longitude) == 0 {
	// 	return nil, errors.New("longitude is required")
	// }

	newDBHandler := service.NewDBHandler()

	includedData, nearbystoreItemData, provinceDataItems, err := newDBHandler.GetAllStores(opt.Latitude, opt.Longitude, currentVersion)
	if err != nil {
		return nil, errors.New(err.Error())
	}
	rangeAreaFloat := viper.GetFloat64("stores.range_area")

	response := model.Storepageresponse{}
	response.Data.Type = `storepage`
	response.Data.ID = helper.RandomString(8)
	response.Data.Attributes.MaxDistance = strconv.FormatFloat(rangeAreaFloat, 'f', 0, 64) 
	response.Data.Attributes.MeasurementUnit = `km`
	response.Data.Relationships.Nearbystores.Data = nearbystoreItemData
	response.Data.Relationships.Storebyarea.Data = provinceDataItems
	response.Included = includedData
	return &response, nil

}

func (opt ServiceAreaParams) GetServiceAreas(currentVersion string) (*model.ServiceAreasResponse, error) {

	newDBHandler := service.NewDBHandler()

	response, err := newDBHandler.GetServiceAreas(opt.DeliveryType)
	if err != nil {
		return nil, errors.New(err.Error())
	}
	return response, nil
}

func (opt GetListStoresParams) GetListStores() (*model.ListStoresResponse, error) {
	response, err := service.NewDBHandler().GetListStores(opt.Hash)
	if err != nil {
		return nil, errors.New(err.Error())
	}
	return response, nil
}

func GetStoreHomepage(storeId, limit int, params map[string]string) (model.HomepageResponse, error) {
	res := model.HomepageResponse{}
	message := ""
	// set default limit
	if limit < 1 {
		limit = model.DEFAULT_LIMIT_STORE_PRODUCT
	}
	redisHandler := service.NewRedisHandler(component.RedisClient("master"))
	noStoreError := redisHandler.Translate(`label_change_location_no_store`, false, params[`lang`]) 
	if noStoreError == `` {
		noStoreError = `No nearest store found, please change you location`
	}

	if storeId == 0 && (params[`lat`] == `` || params[`long`] == ``){
		res.Data.Type = "homepage"
		res.Data.ID = `0`
		res.Data.Attributes.Message = noStoreError
		return res, nil
	}
	newDBHandler := service.NewDBHandler()
	var (
		store *model.Store
		err error
	)
	storeChanged := false
	if storeId == 0 {
		store, err = newDBHandler.GetNearestStoreByLatLong(params[`lat`], params[`long`])
		if err != nil {
			res.Data.Type = "homepage"
			res.Data.ID = `0`
			res.Data.Attributes.Message = noStoreError
			return res, nil
		}
	}else if storeId > 0 && params[`skip_coordinates`] == `0` && params[`lat`] != `` && params[`long`] != `` {
		// if skip_coordinates = 0 then we have to find nearest stores using lat & long and if storeId is present in nearest stores
		// then return storeId else return first nearest store
		stores, _ := newDBHandler.GetNearestStores(params[`lat`], params[`long`])
		if len(stores) > 0 {
			store = stores[0]
			storeChanged = true
			for _, s := range stores {
				if s.ID == strconv.Itoa(storeId) {
					storeChanged = false
					store = s 
					break
				}
			}
		}else{
			store, err = newDBHandler.GetStoreById(storeId)
			if err != nil {
				res.Data.Type = "homepage"
				res.Data.ID = `0`
				res.Data.Attributes.Message = noStoreError
				return res, nil
			}
		}
	}else {
		store, err = newDBHandler.GetStoreById(storeId)
		if err != nil {
			res.Data.Type = "homepage"
			res.Data.ID = `0`
			res.Data.Attributes.Message = noStoreError
			return res, nil
		}
	}

	storeId, _ = strconv.Atoi(store.ID) 
	storeIdStr := store.ID
	esCon, _ := component.NewElastic(viper.GetString("elasticserver.server"))
	adapter := service.NewESHandler(esCon)
	includedCat, catItem, _ := adapter.GetHyperCategoriesHomepage(storeId, params)

	// prepare to get banner
	includedBanner, mainBanner, smallBanner, _ := redisHandler.GetIncludedBannerHomepage(storeId, params)
	included := append(includedCat, includedBanner...)
	// Get cart products
	cart, _, err := service.GetCartData(storeIdStr, params["userId "], params["deviceId"], false, false)
	if err != nil && err != mgo.ErrNotFound {
		return res, err
	}

	_, cartIncludedData, _, _, _ := service.GetCartIncluded(cart, params)
	cartProductData := []model.ItemData{}
	for _, v := range cartIncludedData {
		datail, ok := cart.Products[v.ID]["productdetail"].(map[string]interface{})
		if !ok {
			continue
		}
		if v.Type == `cart_product` {
			cartProductData = append(cartProductData, model.ItemData{Type: `cart_product`, ID: v.ID})
			productOnCartIncludedAttributes := model.IncludedAttributes{
				Title:        v.Attributes.Title,
				Code:         v.Attributes.Code,
				Variant:      v.Attributes.Variant,
				Thumbnail:    v.Attributes.Thumbnail,
				Pricing:      v.Attributes.Pricing,
				Quantity:     v.Attributes.Quantity,
				BrandName:    v.Attributes.BrandName,
				CategoryName: v.Attributes.CategoryName,
				Flash: service.GetFlashDetail(datail),
				MaxQuantity: service.GetProductMaxQuantity(datail),
			}
			productOnCartIncluded := model.DataIncludedStores{
				Type:       `cart_product`,
				ID:         v.ID,
				Attributes: productOnCartIncludedAttributes,
				Links:      v.Links,
			}
			included = append(included, productOnCartIncluded)
		}
	}
	
	cartSum, _, _ := service.GetCartByProductidStoreid(params["userId "], params["deviceId"], storeIdStr, "")
	
	flashIncluded, flashItem, _ :=  adapter.GetFlashStoreHomepage(storeIdStr, params)
	included = append(included, flashIncluded...)
	
	topSaleIncluded, topSaleData, _ := service.GetTopSaleHomePageProducts(storeId, params)
	included = append(included, topSaleIncluded...)

	vendorIncluded, vendorData, _ := adapter.GetVendorHomePageProducts(storeIdStr, params)
	included = append(included, vendorIncluded...)

	recommendedIncluded, recommendedData, _ := adapter.GetRecommendedHomePageProducts(storeId, params)
	included = append(included, recommendedIncluded...)
	rangeAreaFloat := viper.GetFloat64("stores.range_area")
	
	cartExpired := "0"
	if service.CartExpired(cart) {
		cartExpired = "1"
	}
	if storeChanged {
		message = redisHandler.Translate(`label_user_store_changed`, false, params[`lang`]) 
		if message == `` {
			message = `The current store is not serviceable to your location, changed to store near your location.`
		}
	}
	res.Data.Type = "homepage"
	res.Data.ID = storeIdStr
	res.Data.Attributes.Title = store.Attributes.Name
	res.Data.Attributes.StoreType = store.Attributes.StoreType
	res.Data.Attributes.StoreImage = service.GetStoreImage(store.Attributes.StoreType, storeIdStr, 0)
	res.Data.Attributes.MaxDistance = strconv.FormatFloat(rangeAreaFloat, 'f', 0, 64)
	res.Data.Attributes.MeasurementUnit = `km`
	res.Data.Attributes.Message = message
	res.Data.Attributes.Distance = store.Attributes.Distance
	res.Data.Attributes.Cart = (*cartSum)
	res.Data.Attributes.Location.Latitude = store.Attributes.Latitude
	res.Data.Attributes.Location.Longitude = store.Attributes.Longitude
	res.Data.Attributes.ShowCategoryCTA = viper.GetString(`stores.show_category_cta`)
	res.Data.Attributes.CartExpired = cartExpired
	res.Data.Relationships.MainBanners.Data = mainBanner
	res.Data.Relationships.SmallBanners.Data = smallBanner
	res.Data.Relationships.CartProducts.Data = cartProductData
	res.Data.Relationships.Categories.Data = catItem
	res.Data.Relationships.Flash.Data = flashItem
	res.Data.Relationships.Topsale.Data = topSaleData
	res.Data.Relationships.Vendors.Data = vendorData
	res.Data.Relationships.Recomendation.Data = recommendedData
	res.Included = included
	return res, nil
}

func (opt SearchNearByStoresParams) GetAllMemberStores(currentVersion string) (*model.NearByStoresResponse, error) {
	memberLocationIdInt := 0
	if len(opt.MemberLocationId) > 0 {
		memberLocationIdInt, _ = strconv.Atoi(opt.MemberLocationId)
	}
	newDBHandler := service.NewDBHandler()
	response, err := newDBHandler.GetAllMemberStores(currentVersion, memberLocationIdInt)
	if err != nil {
		return nil, errors.New(err.Error())
	}
	return response, nil
}
