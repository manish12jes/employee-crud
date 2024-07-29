package repository

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
	config "github.com/spf13/viper"
	"gopkg.in/redis.v5"
)

type PDPResponse struct {
	Links struct {
		Self string `json:"self"`
	} `json:"links"`
	Data     model.ProductsPDP        `json:"data"`
	Included []map[string]interface{} `json:"included"`
}

// Product Attribute Fetcher
// ------------------------------------->

func NewProdAttrFetcher(name string, con interface{}) (model.ProdAttrFetcher, error) {
	if name == model.PROD_ATTR_FETCHER_REDIS {
		return service.NewRedisHandler(con.(*redis.Client)), nil
	}
	return nil, fmt.Errorf("unrecognized fetcher type [%s]", name)
}

/* Product Transformer Helpers
/------------------------------------------*/
func ProductSimpleTransformer(prod model.Product) model.ItemData {
	return model.ItemData{
		Type: "product",
		ID:   prod.Get("id").(string),
	}
}

func ProductCompactTransformer(prod model.Product, source, host string, isTLS bool, clientVersion string) map[string]interface{} {
	catNames, _ := prod.Get("category_names").([]interface{})
	flashDetail := service.GetFlashDetail(prod.Attributes)
	result := map[string]interface{}{
		"type": "product",
		"id":   prod.Get("id").(string),
		"attributes": map[string]interface{}{
			"title":           prod.Get("title"),
			"description":     prod.Get("description"),
			"seller":          prod.Get("store_name"),
			"properties":      prod.Get("highlights"),
			"thumbnail_url":   prod.GetThumbnail(),
			"pricing":         prod.GetPricing(source),
			"flash":           flashDetail,
			"stock_available": helper.FloatToString(prod.Get("stock_available").(float64), 0),
			"max_quantity":    strconv.Itoa(prod.GetMaxQuantity(source)),
			"brand":           prod.Get("brand_name"),
			"category_name":   catNames[0].(string),
		},
		"links": map[string]string{
			"self": helper.GetProductURL(prod.Get("id").(string), host, isTLS),
		},
	}
	return result
}

func ProductExtensiveTransformer(prod model.Product, source string, userId string, deviceId, clientVersion string) model.ProductsPDP {

	prod_variants := prod.GetVariants()
	prodInstallment := prod.GetInstallment(userId)
	if len(prod_variants) == 0 {
		prod_variants = []map[string]interface{}{}
	}

	var storeID string
	if source == model.PROD_SRC_FILE {
		storeID = prod.Get("store_id").(string)
	} else {
		storeID = helper.FloatToString(prod.Get("store_id").(float64), 0)
	}

	var brandID string
	if source == model.PROD_SRC_FILE {
		brandID = prod.Get("brand_id").(string)
	} else {
		brandID = helper.FloatToString(prod.Get("brand_id").(float64), 0)
	}

	cart, _, _ := service.GetCartByProductidStoreid(userId, deviceId, storeID, prod.Get("id").(string))
	dbHandler := service.NewDBHandler()
	var IsInShoppinglist string
	IsInShoppinglistStatus := dbHandler.IsInShoppinglist(userId, storeID, prod.Get("id").(string))
	if IsInShoppinglistStatus {
		IsInShoppinglist = "1"
	} else {
		IsInShoppinglist = "0"
	}
	flashDetail := service.GetFlashDetail(prod.Attributes)
	saleCount, _ := dbHandler.GetProductSaleCount(prod.Get("id").(string))
	
	//userId, uniqueId, storeID, productID
	resultPdp := model.ProductsPDP{}
	resultPdp.Type = "product"
	resultPdp.ID = prod.Get("id").(string)
	resultPdp.Attributes.Upc = prod.Get("upc").(string)
	resultPdp.Attributes.Title = prod.Get("title").(string)
	resultPdp.Attributes.Description = prod.Get("description").(string)
	resultPdp.Attributes.Properties = prod.Get("highlights")
	resultPdp.Attributes.Spec = prod.GetSpecs(source)
	resultPdp.Attributes.Pricing = prod.GetPricing(source)
	resultPdp.Attributes.Flash = flashDetail
	resultPdp.Attributes.ThumbnailUrl = prod.GetThumbnail()
	resultPdp.Attributes.ImageUrl = prod.GetImages()
	resultPdp.Attributes.StockAvailable = helper.FloatToString(prod.Get("stock_available").(float64), 0)
	resultPdp.Attributes.MaxQuantity = strconv.Itoa(prod.GetMaxQuantity(source))
	resultPdp.Attributes.IsProductAvailable = strconv.Itoa(prod.IsAvailable(source))
	resultPdp.Attributes.InShoppingList = IsInShoppinglist
	resultPdp.Attributes.Store = prod.Get("store_name")
	resultPdp.Attributes.StoreId = storeID
	resultPdp.Attributes.StoreLocation = prod.Get("store_location").(string)
	resultPdp.Attributes.Brand = prod.Get("brand_name").(string)
	resultPdp.Attributes.BrandId = brandID
	resultPdp.Attributes.Cart = cart
	if saleCount > 0 {
		resultPdp.Attributes.SaleCount = helper.FormatTotalSaleCount(saleCount)
	}
	resultPdp.Relationships.Variants.Data = prod_variants
	resultPdp.Relationships.Installment.Data = prodInstallment

	catNames := prod.Get("category_names").([]interface{})
	resultPdp.Attributes.CategoryName = catNames[0].(string)

	return resultPdp
}

func VariantExtensiveTransformer(prod model.Product, src model.ProdSrcAdapter, clientVersion string) []map[string]interface{} {
	s := []map[string]interface{}{}
	v := prod.Attributes["attribute_variants"]

	if v != nil && reflect.ValueOf(v).Len() > 0 {
		var (
			attr_id     string
			attr_title  string
			attr_prods  = []string{}
			attr_values = map[string]string{}
		)
		vv := v.([]interface{})
		for _, i := range vv {
			parts := strings.Split(i.(string), "|")
			if attr_id == "" {
				attr_id = parts[0]
			}
			if prod.AttrFetcher != nil {
				i, err := strconv.Atoi(parts[0])
				if err == nil {
					attr_title = prod.AttrFetcher.One(i)
					attr_prods = append(attr_prods, parts[2])
					attr_values[parts[2]] = parts[1]
				}
			}
		}

		// self variants @TODO convert to struct instead
		sf := map[string]interface{}{}
		sf["type"] = "variant"
		sf["id"] = attr_id
		sf["attributes"] = map[string]string{
			"title": attr_title,
		}
		sf["relationships"] = map[string]interface{}{
			"products": map[string]interface{}{
				"data": func(d []string) []map[string]interface{} {
					dd := []map[string]interface{}{}
					for _, k := range d {
						dd = append(dd, map[string]interface{}{
							"type": "product_variant",
							"id":   k,
						})
					}
					return dd
				}(attr_prods),
			},
		}
		s = append(s, sf)

		// detail variants
		raw_vars, err := src.GetByIds(attr_prods, -1, -1, "", true)
		if err == nil {
			for _, rv := range raw_vars {
				s = append(s, map[string]interface{}{
					"type": "product_variant",
					"id":   rv.Get("id"),
					"attributes": map[string]interface{}{
						"id":    rv.Get("id"),
						"name":  attr_values[rv.Get("id").(string)],
						"stock": helper.FloatToString(prod.Get("stock_available").(float64), 0),
					},
				})
			}
		}

	}
	return s
}

func InstallmentProductExtensiveTransformer(prod model.Product, source string, userId string) []map[string]interface{} {
	result := []map[string]interface{}{}

	var (
		term   = []int{}
		banks  = []string{}
		bankId = []string{}
		ID     = 0
	)

	productPrice := prod.GetPricing(source)
	BankInstallmentInc := service.GetBankInstallment(config.GetBool("payment.installment.show_all"), productPrice.SalesPrice)
	AllBank := service.GetBanks(config.GetBool("payment.installment.show_all"), productPrice.SalesPrice)

	bankInterface := []map[string]interface{}{}
	for _, bk := range AllBank {
		ID++
		banks = append(banks, bk.Bank)
		bankId = append(bankId, strconv.Itoa(ID))
		bankInterface = append(bankInterface, map[string]interface{}{
			"id":   strconv.Itoa(ID),
			"bank": bk.Bank,
		})
	}

	for _, rv := range BankInstallmentInc[1:] {
		if strings.Contains(rv.Attributes.SiteID, "Mandiri") {
			value, _ := strconv.Atoi(rv.Attributes.Term)
			term = append(term, value)
		}
	}

	sort.Ints(term)

	installmentProduct := map[string]interface{}{}
	installmentProduct["type"] = "installment_product"
	installmentProduct["id"] = userId
	installmentProduct["attributes"] = map[string]string{
		"title": "Cicilan",
	}
	installmentProduct["relationships"] = map[string]interface{}{
		"terms": map[string]interface{}{
			"data": func(test []int) []map[string]interface{} {
				dd := []map[string]interface{}{}

				for _, k := range test {
					value := strconv.Itoa(k)
					dd = append(dd, map[string]interface{}{
						"type": "term",
						"id":   value,
					})
				}
				return dd
			}(term),
		},
		"banks": map[string]interface{}{
			"data": func(d []string) []map[string]interface{} {
				dd := []map[string]interface{}{}
				for _, k := range d {
					dd = append(dd, map[string]interface{}{
						"type": "bank",
						"id":   k,
					})
				}
				return dd
			}(bankId),
		},
	}
	result = append(result, installmentProduct)

	for _, rv := range BankInstallmentInc[1:] {
		if strings.Contains(rv.Attributes.SiteID, "Mandiri") {
			result = append(result, map[string]interface{}{
				"type": "term",
				"id":   rv.Attributes.Term,
				"attributes": map[string]interface{}{
					"term":        rv.Attributes.Term,
					"amount":      rv.Attributes.Amount,
					"description": rv.Attributes.Description,
				},
			})
		}

	}

	for _, rv := range bankInterface {
		var imageUrl string

		switch rv["bank"] {
		case "BNI":
			imageUrl = "https://api.mataharimall.com/assets/images/installment_bank_logo/logo_bni.png"
		case "Mandiri":
			imageUrl = "https://api.mataharimall.com/assets/images/installment_bank_logo/logo_mandiri.png"
		default:
			imageUrl = "https://api.mataharimall.com/assets/images/installment_bank_logo/logo_bca.png"
		}

		result = append(result, map[string]interface{}{
			"type": "bank",
			"id":   rv["id"],
			"attributes": map[string]interface{}{
				"name":      rv["bank"],
				"image_url": imageUrl,
			},
		})
	}

	return result
}

// function for getting detail attributes
func GetCategoryNameAttributes(r model.SearchResult, p model.SearchPayload) model.SearchAttributes {
	res := model.SearchAttributes{}

	var parent_cat_name, cat_name string
	var pc_idx, c_idx int

	parent_cat_id, _ := strconv.Atoi(p.Data.Attributes.ParentCategoryID)
	cat_id, _ := strconv.Atoi(p.Data.Attributes.CategoryId)

	res = p.Data.Attributes
	// get category name
	if p.Data.Attributes.CategoryId != "" || p.Data.Attributes.ParentCategoryID != "" {
		for _, val := range r.Items {
			// check the name exists or not
			if parent_cat_name != "" && cat_name != "" {
				continue
			}

			if ids, ok := val.Attributes["category_ids"].([]interface{}); ok {
				for key, val := range ids {
					if val == float64(parent_cat_id) && pc_idx < 1 {
						pc_idx = key
					}

					if val == float64(cat_id) && c_idx < 1 {
						c_idx = key
					}
				}
			}
			if names, ok := val.Attributes["category_names"].([]interface{}); ok {
				for key, val := range names {
					if key == pc_idx {
						parent_cat_name, _ = val.(string)
					}

					if key == c_idx {
						cat_name, _ = val.(string)
					}
				}
			}
		}

		res.CategoryName = cat_name
		res.ParentCategoryName = parent_cat_name
	}

	return res
}

func GetProductsBanner(bannerID, storeID, page, perpage int, sort, HostUrl, SelfUrl, clientVersion string) (model.BannerProducts, error) {

	ids := []string{}

	response, caption, err := service.NewDBHandler().GetProductsBanner(bannerID, storeID)
	if err != nil {
		return model.BannerProducts{}, errors.New("Banner Id not found.")
	}

	var jsonBlob = []byte(response)

	idsInt := []int{}
	err = json.Unmarshal(jsonBlob, &idsInt)
	if err != nil {
		fmt.Println("error:", err)
	}

	for _, v := range idsInt {
		id := int(v)
		ids = append(ids, strconv.Itoa(id))
	}

	totalData := len(idsInt)

	start := (page - 1) * perpage

	//totalExp := page * perpage
	//if start > totalData-1 {
	//	return model.BannerProducts{}, nil
	//}
	//
	//if totalExp < totalData {
	//	ids = ids[start : start+perpage]
	//} else {
	//	ids = ids[start:totalData]
	//}

	adapter, err := service.GetProdSrcAdapter()
	if err != nil {
		fmt.Println("GetProdSrcAdapter error:", err)
	}
	docs, err := adapter.GetByIds(ids, start, perpage, sort, false)
	if err != nil {
		fmt.Println("GetByIds error:", err)
	}

	var productsRel []model.ItemData
	var productsInc []model.DataProductIncluded

	for _, v := range docs {
		productsRel = append(productsRel, model.ItemData{
			Type: `product`,
			ID:   v.Get("id").(string),
		})

		discount := helper.GetDiscount(v.Get("normal_price").(float64), v.Get("effective_price").(float64))
		thumbnail, _ := v.Get("images").([]interface{})
		var tb string
		if len(thumbnail) == 0 {
			tb = ``
		}else{
			tb, _ = thumbnail[0].(string)
		}

		productAtr := model.DataProductIncludedAttributes{}
		productAtr.ID = v.Get("id").(string)
		productAtr.Title = strings.ToUpper(v.Get("title").(string))
		productAtr.ThumbnailUrl = tb
		productAtr.Pricing.Currency = helper.GetCurrencyText()
		productAtr.Pricing.BasePrice = helper.FloatToString(v.Get("normal_price").(float64), 0)
		productAtr.Pricing.Discount = helper.FloatToString(discount, 2)
		productAtr.Pricing.EffectivePrice = helper.FloatToString(v.Get("effective_price").(float64), 0)
		productAtr.BrandName = v.Get("brand_name").(string)
		productAtr.StockAvailable = helper.FloatToString(v.Get("stock_available").(float64), 0)
		productAtr.Flash = service.GetFlashDetail(v.Attributes)

		catNames := v.Get("category_names").([]interface{})
		productAtr.CategoryName = catNames[0].(string)

		productsIncTemp := model.DataProductIncluded{}
		productsIncTemp.Type = "product"
		productsIncTemp.ID = v.Get("id").(string)
		productsIncTemp.Attributes = productAtr
		productsIncTemp.Links.Self = HostUrl + "/products/id/" + v.Get("id").(string)

		productsInc = append(productsInc, productsIncTemp)

	}

	res := model.BannerProducts{}
	res.Meta.ProductCount = strconv.Itoa(totalData)
	res.Data.ID = helper.RandomString(10)
	res.Data.Type = "search_result"

	res.Data.Attributes.Title = "Products Banner"
	res.Data.Attributes.BannerId = strconv.Itoa(bannerID)
	res.Data.Attributes.StoreId = strconv.Itoa(storeID)
	res.Data.Attributes.BannerName = caption
	res.Data.Attributes.Page = strconv.Itoa(page)
	res.Data.Attributes.PerPage = strconv.Itoa(perpage)
	res.Data.Attributes.Sort = sort
	res.Data.Relationships.Products.Data = productsRel
	res.Included = productsInc
	res.Links.Self = SelfUrl

	return res, nil
}

func GetFlashSaleProducts(flashId, storeId, page, perpage, host string, tls bool)(model.HomeLinkProducts, error) {
	res := model.HomeLinkProducts{}

	esCon, _ := component.NewElastic(config.GetString("elasticserver.server"))
	adapter := service.NewESHandler(esCon)
	pageInt, _ := strconv.Atoi(page)
	perpageInt, _ := strconv.Atoi(perpage)
	start := (pageInt - 1) * perpageInt
	storeIdInt, _ := strconv.Atoi(storeId)
	products, total, err := adapter.GetFlashSaleProducts(storeIdInt, start, perpageInt)
	if err != nil || total < 1{
		return res, errors.New("products not found")
	}
	var productsRel []model.ItemData
	var productsInc []model.DataProductIncluded
	var ok bool 
	endTime := time.Now()
	for _, v := range products {
		productsRel = append(productsRel, model.ItemData{
			Type: `product`,
			ID:   v.Get("id").(string),
		})

		discount := helper.GetDiscount(v.Get("normal_price").(float64), v.Get("effective_price").(float64))
		thumbnail, _ := v.Get("images").([]interface{})
		var img string
		for _, image := range thumbnail {
			img, ok = image.(string)
			if ok {
				break
			}
		}
		productAtr := model.DataProductIncludedAttributes{}
		productAtr.ID = v.Get("id").(string)
		productAtr.Title = strings.ToUpper(v.Get("title").(string))
		productAtr.ThumbnailUrl = img
		productAtr.Pricing.Currency = helper.GetCurrencyText()
		productAtr.Pricing.BasePrice = helper.FloatToString(v.Get("normal_price").(float64), 0)
		productAtr.Pricing.Discount = helper.FloatToString(discount, 2)
		productAtr.Pricing.EffectivePrice = helper.FloatToString(v.Get("effective_price").(float64), 0)
		productAtr.BrandName = v.Get("brand_name").(string)
		productAtr.StockAvailable = helper.FloatToString(v.Get("stock_available").(float64), 0)
		productAtr.Flash = service.GetFlashDetail(v.Attributes)
		
		catNames := v.Get("category_names").([]interface{})
		productAtr.CategoryName = catNames[0].(string)
		productsIncTemp := model.DataProductIncluded{}
		productsIncTemp.Type = "product"
		productsIncTemp.ID = v.Get("id").(string)
		productsIncTemp.Attributes = productAtr
		productsIncTemp.Links.Self = helper.GetProductURL(v.Get("id").(string), host, tls)
		productsInc = append(productsInc, productsIncTemp)
		saleEndTime, err := helper.MysqlDateTimeToTime(v.Get("sale_end_time").(string))
		if err == nil && endTime.Before(saleEndTime){
			endTime = saleEndTime
		}
	}
	totalInt := int(total)
	res.Meta.ProductCount = strconv.Itoa(totalInt)
	res.Data.ID = helper.RandomString(10)
	res.Data.Type = "flash_sale"

	res.Data.Attributes.Title = "Flash Sale"
	res.Data.Attributes.FlashId = flashId
	res.Data.Attributes.StoreId = storeId
	res.Data.Attributes.Name = `Flash Sale`
	res.Data.Attributes.Page = page
	res.Data.Attributes.SaleEndTime = endTime.Format("2006-01-02 15:04:05")
	res.Data.Attributes.PerPage = perpage
	res.Data.Relationships.Products.Data = productsRel
	res.Included = productsInc

	return res, nil
}

func TopSaleProducts(storeId, lang, page, perpage, host string, tls bool)(model.HomeLinkProducts, error) {
	res := model.HomeLinkProducts{}
	db := service.NewDBHandler()
	pageInt, _ := strconv.Atoi(page)
	perpageInt, _ := strconv.Atoi(perpage)
	start := (pageInt - 1) * perpageInt
	storeIdInt, _ := strconv.Atoi(storeId)
	
	products, err := db.GetTopSaleProducts(storeIdInt, start, perpageInt)
	if err != nil {
		return res, errors.New("products not found")
	}
	var productsRel []model.ItemData
	var productsInc []model.DataProductIncluded
	var ok bool 
	for _, v := range products {
		productsRel = append(productsRel, model.ItemData{
			Type: `product`,
			ID:   v.Get("id").(string),
		})

		discount := helper.GetDiscount(v.Get("normal_price").(float64), v.Get("effective_price").(float64))
		thumbnail, _ := v.Get("images").([]interface{})
		var img string
		for _, image := range thumbnail {
			img, ok = image.(string)
			if ok {
				break
			}
		}
		productAtr := model.DataProductIncludedAttributes{}
		productAtr.ID = v.Get("id").(string)
		productAtr.Title = strings.ToUpper(v.Get("title").(string))
		productAtr.ThumbnailUrl = img
		productAtr.Pricing.Currency = helper.GetCurrencyText()
		productAtr.Pricing.BasePrice = helper.FloatToString(v.Get("normal_price").(float64), 0)
		productAtr.Pricing.Discount = helper.FloatToString(discount, 2)
		productAtr.Pricing.EffectivePrice = helper.FloatToString(v.Get("effective_price").(float64), 0)
		productAtr.BrandName = v.Get("brand_name").(string)
		productAtr.StockAvailable = helper.FloatToString(v.Get("stock_available").(float64), 0)
		productAtr.Flash = service.GetFlashDetail(v.Attributes)
		catNames := v.Get("category_names").([]interface{})
		productAtr.CategoryName = catNames[0].(string)
		productsIncTemp := model.DataProductIncluded{}
		productsIncTemp.Type = "product"
		productsIncTemp.ID = v.Get("id").(string)
		productsIncTemp.Attributes = productAtr
		productsIncTemp.Links.Self = helper.GetProductURL(v.Get("id").(string), host, tls)
		productsInc = append(productsInc, productsIncTemp)
	}
	redisHandler := service.NewRedisHandler(component.RedisClient("master"))
	title := redisHandler.Translate(`label_top_sale`, false, lang)
	if title == `` {
		title = `Top Sales`
	}
	total := perpageInt + 1
	res.Meta.ProductCount = strconv.Itoa(total)
	res.Data.ID = helper.RandomString(10)
	res.Data.Type = "top_sale"
	res.Data.Attributes.Title = title
	res.Data.Attributes.StoreId = storeId
	res.Data.Attributes.Name = title
	res.Data.Attributes.Page = page
	res.Data.Attributes.PerPage = perpage
	res.Data.Relationships.Products.Data = productsRel
	res.Included = productsInc
	return res, nil
}

func VendorProducts(vendorId, storeId, page, perpage, host string, tls bool)(model.HomeLinkProducts, error) {
	res := model.HomeLinkProducts{}
	db := service.NewDBHandler()
	vendor, err := db.VendorById(vendorId)
	if err != nil || vendor.Attributes.DataStatus != `1` {
		return res, errors.New(`invalid vendor id`)
	}

	pageInt, _ := strconv.Atoi(page)
	perpageInt, _ := strconv.Atoi(perpage)
	start := (pageInt - 1) * perpageInt
	storeIdInt, _ := strconv.Atoi(storeId)
	ids := []string{vendor.ID}
	esCon, _ := component.NewElastic(config.GetString("elasticserver.server"))
	adapter := service.NewESHandler(esCon)
	products, total, err := adapter.GetByVendorsId(ids, storeIdInt, start, perpageInt)
	if err != nil {
		return res, errors.New("products not found")
	}
	var productsRel []model.ItemData
	var productsInc []model.DataProductIncluded
	var ok bool 
	for _, v := range products {
		productsRel = append(productsRel, model.ItemData{
			Type: `product`,
			ID:   v.Get("id").(string),
		})

		discount := helper.GetDiscount(v.Get("normal_price").(float64), v.Get("effective_price").(float64))
		thumbnail, _ := v.Get("images").([]interface{})
		var img string
		for _, image := range thumbnail {
			img, ok = image.(string)
			if ok {
				break
			}
		}
		productAtr := model.DataProductIncludedAttributes{}
		productAtr.ID = v.Get("id").(string)
		productAtr.Title = strings.ToUpper(v.Get("title").(string))
		productAtr.ThumbnailUrl = img
		productAtr.Pricing.Currency = helper.GetCurrencyText()
		productAtr.Pricing.BasePrice = helper.FloatToString(v.Get("normal_price").(float64), 0)
		productAtr.Pricing.Discount = helper.FloatToString(discount, 2)
		productAtr.Pricing.EffectivePrice = helper.FloatToString(v.Get("effective_price").(float64), 0)
		productAtr.BrandName = v.Get("brand_name").(string)
		productAtr.StockAvailable = helper.FloatToString(v.Get("stock_available").(float64), 0)
		productAtr.Flash = service.GetFlashDetail(v.Attributes)

		catNames := v.Get("category_names").([]interface{})
		productAtr.CategoryName = catNames[0].(string)
		productsIncTemp := model.DataProductIncluded{}
		productsIncTemp.Type = "product"
		productsIncTemp.ID = v.Get("id").(string)
		productsIncTemp.Attributes = productAtr
		productsIncTemp.Links.Self = helper.GetProductURL(v.Get("id").(string), host, tls)
		productsInc = append(productsInc, productsIncTemp)
	}
	totalCount := int(total)
	res.Meta.ProductCount = strconv.Itoa(totalCount)
	res.Data.ID = helper.RandomString(10)
	res.Data.Type = "vendor_products"
	res.Data.Attributes.Title = vendor.Attributes.DisplayName
	res.Data.Attributes.StoreId = storeId
	res.Data.Attributes.Name = vendor.Attributes.DisplayName
	res.Data.Attributes.Page = page
	res.Data.Attributes.PerPage = perpage
	res.Data.Relationships.Products.Data = productsRel
	res.Included = productsInc
	return res, nil
}

func DailyRecommendedProducts(storeId, lang, page, perpage, host string, tls bool)(model.HomeLinkProducts, error) {
	res := model.HomeLinkProducts{}
	db := service.NewDBHandler()
	pageInt, _ := strconv.Atoi(page)
	perpageInt, _ := strconv.Atoi(perpage)
	start := (pageInt - 1) * perpageInt
	storeIdInt, _ := strconv.Atoi(storeId)
	
	products, err := db.DailyRecommendedProducts(storeIdInt, start, perpageInt)
	if err != nil {
		return res, errors.New("products not found")
	}
	var productsRel []model.ItemData
	var productsInc []model.DataProductIncluded
	var ok bool 
	for _, v := range products {
		productsRel = append(productsRel, model.ItemData{
			Type: `product`,
			ID:   v.Get("id").(string),
		})

		discount := helper.GetDiscount(v.Get("normal_price").(float64), v.Get("effective_price").(float64))
		thumbnail, _ := v.Get("images").([]interface{})
		var img string
		for _, image := range thumbnail {
			img, ok = image.(string)
			if ok {
				break
			}
		}
		productAtr := model.DataProductIncludedAttributes{}
		productAtr.ID = v.Get("id").(string)
		productAtr.Title = strings.ToUpper(v.Get("title").(string))
		productAtr.ThumbnailUrl = img
		productAtr.Pricing.Currency = helper.GetCurrencyText()
		productAtr.Pricing.BasePrice = helper.FloatToString(v.Get("normal_price").(float64), 0)
		productAtr.Pricing.Discount = helper.FloatToString(discount, 2)
		productAtr.Pricing.EffectivePrice = helper.FloatToString(v.Get("effective_price").(float64), 0)
		productAtr.BrandName = v.Get("brand_name").(string)
		productAtr.StockAvailable = helper.FloatToString(v.Get("stock_available").(float64), 0)
		productAtr.Flash = service.GetFlashDetail(v.Attributes)

		catNames := v.Get("category_names").([]interface{})
		productAtr.CategoryName = catNames[0].(string)
		productsIncTemp := model.DataProductIncluded{}
		productsIncTemp.Type = "product"
		productsIncTemp.ID = v.Get("id").(string)
		productsIncTemp.Attributes = productAtr
		productsIncTemp.Links.Self = helper.GetProductURL(v.Get("id").(string), host, tls)
		productsInc = append(productsInc, productsIncTemp)
	}
	redisHandler := service.NewRedisHandler(component.RedisClient("master"))
	title := redisHandler.Translate(`label_today_recommendation`, false, lang)
	if title == `` {
		title = `Today's Recommendations`
	}
	total := perpageInt + 1
	res.Meta.ProductCount = strconv.Itoa(total)
	res.Data.ID = helper.RandomString(10)
	res.Data.Type = "daily_recommendation"
	res.Data.Attributes.Title = title
	res.Data.Attributes.StoreId = storeId
	res.Data.Attributes.Name = title
	res.Data.Attributes.Page = page
	res.Data.Attributes.PerPage = perpage
	res.Data.Relationships.Products.Data = productsRel
	res.Included = productsInc
	return res, nil
}

func AddToCustomerRecentlyViewed(pid, userId, storeId string) {
	userIdInt, _ := strconv.Atoi(userId)
	if userIdInt <= 1 {
		return
	}
	// Add to redis in future
	dbHandler := service.NewDBHandler()
	_sql := `INSERT INTO recently_viewed_products (customer_id, store_id, product_variant_id, date)
	VALUES (?,?,?,?)`
	t := time.Now().Format(`2006-01-02`)
	dbResult := dbHandler.DB(true).Exec(_sql, userIdInt, storeId, pid, t)
	if dbResult.Error != nil {
		helper.Log(helper.InfoLevelLog, dbResult.Error.Error(), "UserResentSearch", pid+userId)
	}
}

func RecentlyViewedProducts(storeId, userId, host string, tls bool)(model.HomeLinkProducts, error) {
	res := model.HomeLinkProducts{}
	db := service.NewDBHandler()
	
	products, _ := db.RecentlyViewedProducts(storeId, userId)
	var productsRel []model.ItemData
	var productsInc []model.DataProductIncluded
	var ok bool 
	for _, v := range products {
		productsRel = append(productsRel, model.ItemData{
			Type: `product`,
			ID:   v.Get("id").(string),
		})

		discount := helper.GetDiscount(v.Get("normal_price").(float64), v.Get("effective_price").(float64))
		thumbnail, _ := v.Get("images").([]interface{})
		var img string
		for _, image := range thumbnail {
			img, ok = image.(string)
			if ok {
				break
			}
		}
		productAtr := model.DataProductIncludedAttributes{}
		productAtr.ID = v.Get("id").(string)
		productAtr.Title = strings.ToUpper(v.Get("title").(string)) 
		productAtr.ThumbnailUrl = img
		productAtr.Pricing.Currency = helper.GetCurrencyText()
		productAtr.Pricing.BasePrice = helper.FloatToString(v.Get("normal_price").(float64), 0)
		productAtr.Pricing.Discount = helper.FloatToString(discount, 2)
		productAtr.Pricing.EffectivePrice = helper.FloatToString(v.Get("effective_price").(float64), 0)
		productAtr.BrandName = v.Get("brand_name").(string)
		productAtr.StockAvailable = helper.FloatToString(v.Get("stock_available").(float64), 0)
		productAtr.Flash = service.GetFlashDetail(v.Attributes)

		catNames := v.Get("category_names").([]interface{})
		productAtr.CategoryName = catNames[0].(string)
		productsIncTemp := model.DataProductIncluded{}
		productsIncTemp.Type = "product"
		productsIncTemp.ID = v.Get("id").(string)
		productsIncTemp.Attributes = productAtr
		productsIncTemp.Links.Self = helper.GetProductURL(v.Get("id").(string), host, tls)
		productsInc = append(productsInc, productsIncTemp)
	}
	res.Data.ID = helper.RandomString(10)
	res.Data.Type = "recently_viewed"
	res.Data.Attributes.Title = "Recently viewed"
	res.Data.Attributes.StoreId = storeId
	res.Data.Attributes.Name = `Recently viewed`
	res.Data.Relationships.Products.Data = productsRel
	res.Included = productsInc
	return res, nil
}
