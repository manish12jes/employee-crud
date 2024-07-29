package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

const (
	PROD_SRC_SOLR           = "solr"
	PROD_SRC_FILE           = "file"
	PROD_SRC_DEFAULT        = "solr"
	PROD_ATTR_FETCHER_REDIS = "redis"
	PROD_SRC_ES             = "elastic"

	DEFAULT_LIMIT_STORE_PRODUCT = 6
	
)

type ProdFacetInfo struct {
	Type  string
	Key   string
	Value string
	Count int
}

type ESProductItem struct {
	Id                         string   `json:"id"`
	ProductId                  int64    `json:"product_id"`
	AppPrice                   float64  `json:"app_price"`
	ProductSKU                 string   `json:"product_sku"`
	VariantSKU                 string   `json:"variant_sku"`
	StoreSKU                   string   `json:"store_sku"`
	StoreID                    int      `json:"store_id"`
	StoreTypeId                int64    `json:"store_type_id"`
	StoreName                  string   `json:"store_name"`
	StoreImage                 string   `json:"store_image"`
	StoreLocationID            int64    `json:"store_location_id"`
	StoreLocation              string   `json:"store_location"`
	StoreProvince              string   `json:"store_province"`
	StoreProvinceId            int64    `json:"store_province_id"`
	StoreUrl                   string   `json:"store_url"`
	StoreFgStatus              int64    `json:"store_fg_status"`
	BrandId                    int      `json:"brand_id"`
	BrandName                  string   `json:"brand_name"`
	BrandSlug                  string   `json:"brand_slug"`
	BrandUrl                   string   `json:"brand_url"`
	Title                      string   `json:"title"`
	Description                string   `json:"description"`
	Highlights                 []string `json:"highlights"`
	FlagInsuranceOption        int64    `json:"fg_insurance_option"`
	FlagLocation               int64    `json:"fg_location"`
	FlagItemCondition          int64    `json:"fg_item_condition"`
	Weight                     float64  `json:"weight"`
	Dimension                  string   `json:"dimension"`
	PackageWeight              float64  `json:"package_weight"`
	PackageDimension           string   `json:"package_dimension"`
	UPC                        string   `json:"upc"`
	LimitQuantityOnCart        int64    `json:"limit_quantity_on_cart"`
	YoutubeUrl                 string   `json:"youtube_url"`
	VariantEnergy              float64  `json:"energy"`
	MasterProductVariantStatus int64    `json:"master_product_variant_status_id"`
	HandlingFee                float64  `json:"handling_fee"`
	NormalPrice                float64  `json:"normal_price"`
	EffectivePrice             float64  `json:"effective_price"`
	StockAvailable             int64    `json:"stock_available"`
	Path                       string   `json:"path"`
	Images                     []string `json:"images"`
	VideoPath                  string   `json:"video_path"`
	VideoThumbPath             string   `json:"video_thumb_path"`
	ShippingMethods            []int64  `json:"shipping_methods"`
	FgTesting                  bool     `json:"fg_testing"`
	Hashtags                   []string `json:"hashtags"`
	BrandFacet                 string   `json:"brand_facet"`
	StoreFacet                 string   `json:"store_facet"`
	StoreProvinceFacet         string   `json:"store_province_facet"`
	StoreCityFacet             string   `json:"store_city_facet"`
	FgInternationalSeller      int      `json:"fg_international_seller"`
	CategoryID                 int      `json:"category_id"`
	CategoryIDs                []int    `json:"category_ids"`
	CategoryNames              []string `json:"category_names"`
	CategoryFacet              []string `json:"category_facet"`
	AttributeCategoryLevel     string   `json:"attribute_category_level"`
	AttributeVariants          []string `json:"attribute_variants"`
	AttributeIds               []int64  `json:"attribute_ids"`
	DealIDs                    int      `json:"deal_ids"`
	CreatedTime                string   `json:"created_time"`
	ModifiedTime               string   `json:"modified_time"`
	ModerationTime             string   `json:"moderation_time"`
}

func (p ProdFacetInfo) MarshalJSON() ([]byte, error) {
	/*
		// This block was used for facet range of `effective_price` field, see HYP-289
		if p.Type == "effective_price" {
			min_max := strings.Split(p.Key, " TO ")
			if len(min_max) != 2 {
				return []byte(p.Key), errors.New("could not split strings for range facet")
			}
			return json.Marshal(struct {
				Min   string `json:"min"`
				Max   string `json:"max"`
				Count string `json:"count"`
			}{
				Min:   min_max[0],
				Max:   min_max[1],
				Count: strconv.Itoa(p.Count),
			})
		}*/

	// Following block is used for `effective_price` field's stat, see HYP-289
	if p.Type == "effective_price" {
		minMax := strings.Split(p.Key, ":")
		if len(minMax) != 2 {
			return []byte(p.Key), errors.New("could not split strings for range facet")
		}
		return json.Marshal(struct {
			Min string `json:"min"`
			Max string `json:"max"`
		}{
			Min: minMax[0],
			Max: minMax[1],
		})
	}

	return json.Marshal(struct {
		Key   string `json:"facetrange"`
		Value string `json:"facetdisplay"`
		Count string `json:"count"`
	}{
		Key:   p.Key,
		Value: p.Value,
		Count: strconv.Itoa(p.Count),
	})
}

type ProdFacet struct {
	ID       string          `json:"id"`
	Title    string          `json:"title"`
	Type     string          `json:"facet_type"`
	Currency string          `json:"currency"`
	Data     []ProdFacetInfo `json:"data"`
}

func (p ProdFacet) MarshalJSON() ([]byte, error) {
	if p.ID == "effective_price" {
		p.ID = "pricerange"
	}
	return json.Marshal(struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			ID    string          `json:"id"`
			Title string          `json:"title"`
			Type  string          `json:"facet_type"`
			Data  []ProdFacetInfo `json:"data"`
		} `json:"attributes"`
	}{
		Type: "facet",
		ID:   p.ID,
		Attributes: struct {
			ID    string          `json:"id"`
			Title string          `json:"title"`
			Type  string          `json:"facet_type"`
			Data  []ProdFacetInfo `json:"data"`
		}{
			ID:    p.ID,
			Title: p.Title,
			Type:  p.Type,
			Data:  p.Data,
		},
	})
}

type ProdFacets map[string]ProdFacet

func (p ProdFacets) Get(id string) (ProdFacet, error) {
	if value, ok := p[id]; ok {
		return value, nil
	}
	return ProdFacet{}, errors.New("facet not found")
}

// Product Pricing
// ------------------------------------->
type ProdPricing struct {
	Currency   string  `json:"currency"`
	BasePrice  float64 `json:"base_price"`
	SalesPrice float64 `json:"sales_price"`
	Discount   float64 `json:"discount"`
}

func (p ProdPricing) MarshalJSON() ([]byte, error) {
	return json.Marshal(struct {
		Currency       string `json:"currency"`
		BasePrice      string `json:"base_price"`
		EffectivePrice string `json:"effective_price"`
		Discount       string `json:"discount"`
	}{
		Currency:       viper.GetString("payment.currency_text"),
		BasePrice:      strconv.FormatFloat(p.BasePrice, 'f', 0, 64),
		EffectivePrice: strconv.FormatFloat(p.SalesPrice, 'f', 0, 64),
		Discount:       strconv.FormatFloat(p.Discount, 'f', 2, 64),
	})
}

// Product
// ------------------------------------->
type Product struct {
	AttrFetcher ProdAttrFetcher
	Attributes  map[string]interface{}
}

func (o Product) All() map[string]interface{} {
	return o.Attributes
}

func (o Product) Get(f string) interface{} {
	return o.Attributes[f]
}

func (o Product) WithDefault(f string, df interface{}) interface{} {
	val := o.Attributes[f]
	if val == nil {
		return df
	}
	return val
}

func (o Product) GetThumbnail() string {
	thumb := o.Attributes["thumbnail_url"]
	images := o.GetImages()
	if thumb == nil {
		if len(images) == 0 {
			return ""
		}
		return images[0].(string)
	}
	return thumb.(string)
}

func (o Product) GetImages() []interface{} {
	images := o.Attributes["images"]
	if images == nil {
		return []interface{}{}
	}
	return images.([]interface{})
}

func (o Product) GetPricing(source string) ProdPricing {
	var bp float64
	var sp float64
	var ok bool

	if source == PROD_SRC_FILE {
		bp, ok = o.Attributes["normal_price"].(float64)
		if !ok {
			bp, _ = strconv.ParseFloat(o.Attributes["normal_price"].(string), 64)
		}
		sp, ok = o.Attributes["effective_price"].(float64)
		if !ok {
			sp, _ = strconv.ParseFloat(o.Attributes["effective_price"].(string), 64)
		}
	} else {
		bp = o.Attributes["normal_price"].(float64)
		sp = o.Attributes["effective_price"].(float64)
	}

	dc := 100 - math.Floor(((sp / bp) * 100))
	return ProdPricing{
		Currency:   viper.GetString("payment.currency_text"),
		BasePrice:  bp,
		SalesPrice: sp,
		Discount:   dc,
	}
}

func (o Product) IsAvailable(source string) int {
	var MPVSI float64
	var StockAvailable float64

	if source == PROD_SRC_FILE {
		MPVSI, _ = strconv.ParseFloat(o.Attributes["master_product_variant_status_id"].(string), 64)
	} else {
		MPVSI = o.Attributes["master_product_variant_status_id"].(float64)
	}

	StockAvailable = o.Attributes["stock_available"].(float64)
	if MPVSI == 1 &&
		StockAvailable > 0 {
		return 1
	}
	return 0
}

func (o Product) GetMaxQuantity(source string) int {
	ok, saleStock := o.IsFlashSaleActive()
	if ok {
		saleMaxQuantity := o.Attributes["limit_quantity_on_cart_sale"].(float64)
		if saleStock < saleMaxQuantity {
			return int(saleStock)
		}
		return int(saleMaxQuantity)
	}
	d := o.Attributes["limit_quantity_on_cart"]
	if d == nil || d == "0" {
		return 24
	}

	if source == PROD_SRC_FILE {
		i, _ := strconv.Atoi(d.(string))
		return i
	} else {
		stock := o.Attributes["stock_available"].(float64)
		if stock < d.(float64) {
			return int(stock)
		}
		return int(d.(float64))
	}
}

func (o Product) GetSpecs(source string) []map[string]interface{} {
	sp := []map[string]interface{}{}
	sp = append(sp, map[string]interface{}{
		"key":   "SKU",
		"value": o.Attributes["variant_sku"],
	})

	if o.AttrFetcher == nil {
		return sp
	}

	raw_attr_ids, ok := o.Attributes["attribute_ids"].([]interface{})
	if !ok {
		return sp
	}
	attr_ids := []int{}
	for _, v := range raw_attr_ids {
		// FIXME G10 commenting out based on a hunch
		//if source == PROD_SRC_FILE {
			IdInt, _ := strconv.Atoi(v.(string))
			attr_ids = append(attr_ids, IdInt)
		//} else {
			//attr_ids = append(attr_ids, int(v.(float64)))
		//}

	}

	attr_maps := o.AttrFetcher.Any(attr_ids)
	for _, v := range attr_ids {
		sp = append(sp, map[string]interface{}{
			"key":   attr_maps[v],
			"value": o.Attributes[fmt.Sprintf("attribute_%d_value", v)],
		})
	}
	return sp
}

func (o Product) GetVariants() []map[string]interface{} {
	v := o.Attributes["attribute_variants"]
	if v != nil {
		vv := v.([]interface{})
		for _, i := range vv {
			parts := strings.Split(i.(string), "|")
			return []map[string]interface{}{
				{
					"type": "variant",
					"id":   parts[0],
				},
			}
		}
	}
	return []map[string]interface{}{}
}

func (o Product) GetInstallment(ID string) []map[string]interface{} {
	return []map[string]interface{}{
		{
			"type": "installment_product",
			"id":   ID,
		},
	}
}


func (o Product) IsFlashSaleActive() (bool, float64) {
	product := o.Attributes
	StartTime, ok1 := product[`sale_start_time`].(string)
	EndTime, ok2 := product[`sale_end_time`].(string)
	availableSaleStock, ok3 := product[`sale_stock_available`].(float64)
	if !ok1 || !ok2 || !ok3 {
		return false, 0.0
	}
	//@TODO:Parse StartTime and EndTime according to mongo
	StartTime = strings.Join(strings.Split(StartTime, " "), "T")
	EndTime = strings.Join(strings.Split(EndTime, " "), "T")
	
	t1, _ := time.Parse(time.RFC3339, StartTime +`+07:00`)
	t2, _ := time.Parse(time.RFC3339, EndTime +`+07:00`)
	
	now := time.Now()
	if now.After(t1) && now.Before(t2) && availableSaleStock > 0 {
		return true, availableSaleStock
	}
	
	return false, 0.0
}

type ProdCategory struct {
	ID   int    `json:"id"`
	Code string `json:"code"`
	Name string `json:"name"`
}

type ProdBrand struct {
	ID    int    `json:"id"`
	Brand string `json:"brand"`
}

// Product Attribute Fetcher Interface
// ------------------------------------->
type ProdAttrFetcher interface {
	All() map[int]string
	Any(ids []int) map[int]string
	One(id int) string
	GetQueryFacets() ProdFacets
	GetCategory(id int) (ProdCategory, error)
	GetBrand(id int) (ProdBrand, error)
}

// Product Source Interface
// ------------------------------------->
type ProdSrcAdapter interface {
	GetByID(id int) (Product, error)
	GetByUPC(upc, store_id string) (Product, error)
	GetByIds(ids []string, offset, perpage int, sort string, exclNoStock bool) ([]Product, error)
	GetRelatedProducts(id, storeId, brandId, max int, HostUrl, SelfUrl, clientVersion string, cats []interface{}) (RecomendationProducts, error)
	GetAllByIDs(ids []string) ([]Product, error)
	UpdateLatestPrice(cart *Cart) ([]string, error)
}

// Recomendation Products
type RecomendationProducts struct {
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title     string `json:"title"`
			ProductId string `json:"product_id"`
		} `json:"attributes"`
		Relationships struct {
			Products struct {
				Data []ItemData `json:"data"`
			} `json:"products,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []DataProductIncluded `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

//product
type DataProductIncluded struct {
	Type       string                        `json:"type"`
	ID         string                        `json:"id"`
	Attributes DataProductIncludedAttributes `json:"attributes"`
	Links      struct {
		Self string `json:"self"`
	} `json:"links"`
}

type DataProductIncludedAttributes struct {
	ID             string                               `json:"id,omitempty"`
	Title          string                               `json:"title"`
	ThumbnailUrl   string                               `json:"thumbnail_url,omitempty"`
	Pricing        DataProductIncludedAttributesPricing `json:"pricing"`
	Flash          *FlashProduct               			`json:"flash,omitempty"`
	BrandName      string                               `json:"brand,omitempty"`
	CategoryName   string                               `json:"category_name,omitempty"`
	StockAvailable string                               `json:"stock_available,omitempty"`
}

type FlashProduct struct {
	Currency 				string 		`json:"currency"`
	BasePrice				string 		`json:"base_price"`
	SalePrice 				string 		`json:"sale_price"`
	Discount 				string 		`json:"discount"`
	SaleStockAvailable 		float64 	`json:"sale_stock_available"`
	SaleStockTotal 			float64 	`json:"sale_stock_total"`
	SaleStartTime 			string 		`json:"sale_start_time"`
	SaleEndTime 			string  	`json:"sale_end_time"`
	SaleMaxQuantity 		float64 	`json:"sale_max_quantity"`
	SalePromoName 			string 		`json:"sale_promo_name"`
}

type DataProductIncludedAttributesPricing struct {
	Currency       string `json:"currency"`
	BasePrice      string `json:"base_price"`
	Discount       string `json:"discount"`
	EffectivePrice string `json:"effective_price"`
	SubTotal       string `json:"sub_total,omitempty"`
}

type ProductsPDP struct {
	Type       string `json:"type"`
	ID         string `json:"id"`
	Attributes struct {
		Upc                string                   `json:"upc"`
		Title              string                   `json:"title"`
		Description        string                   `json:"description"`
		Properties         interface{}              `json:"properties"`
		Spec               []map[string]interface{} `json:"spec"`
		Pricing            ProdPricing              `json:"pricing"`
		Flash              *FlashProduct   			`json:"flash"`
		ThumbnailUrl       string                   `json:"thumbnail_url"`
		ImageUrl           []interface{}            `json:"images_url"`
		StockAvailable     string                   `json:"stock_available"`
		MaxQuantity        string                   `json:"max_quantity"`
		IsProductAvailable string                   `json:"is_product_available"`
		InShoppingList     string                   `json:"in_shopping_list"`
		Store              interface{}              `json:"store"`
		StoreId            string                   `json:"store_id"`
		StoreLocation      string                   `json:"store_location"`
		Brand              string                   `json:"brand"`
		BrandId            string                   `json:"brand_id"`
		Cart               *ActiveStoreCartSummary  `json:"cart"`
		CategoryName       string                   `json:"category_name"`
		SaleCount 		   string                   `json:"sale_count,omitempty"`
	} `json:"attributes"`
	Relationships struct {
		Variants struct {
			Data []map[string]interface{} `json:"data"`
		} `json:"variants, omitempty"`
		Installment struct {
			Data []map[string]interface{} `json:"data"`
		} `json:"installment, omitempty"`
	} `json:"relationships,omitempty"`
}

type BannerProducts struct {
	Meta struct {
		ProductCount string `json:"product_count"`
	} `json:"meta"`
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title      string `json:"title"`
			BannerId   string `json:"banner_id"`
			StoreId    string `json:"store_id"`
			BannerName string `json:"banner_name"`
			Page       string `json:"page"`
			PerPage    string `json:"per_page"`
			Sort       string `json:"sort"`
		} `json:"attributes"`
		Relationships struct {
			Products struct {
				Data []ItemData `json:"data"`
			} `json:"products,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []DataProductIncluded `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

type DataPDPIncluded struct {
	Type          string                        `json:"type"`
	ID            string                        `json:"id"`
	Attributes    DataProductIncludedAttributes `json:"attributes"`
	Relationships struct {
		Bank struct {
			Data []ItemData `json:"data,omitempty"`
		} `json:"banks, omitempty"`
		Installment struct {
			Data []ItemData `json:"data,omitempty"`
		} `json:"installment,omitempty"`
	} `json:"relationships,omitempty"`
}

type HomeLinkProducts struct {
	Meta struct {
		ProductCount string `json:"product_count"`
	} `json:"meta"`
	Data struct {
		Type       string `json:"type"`
		ID         string `json:"id"`
		Attributes struct {
			Title      string `json:"title"`
			FlashId    string `json:"id,omitempty"`
			StoreId    string `json:"store_id"`
			Name 	   string `json:"name"`
			Page       string `json:"page"`
			PerPage    string `json:"per_page"`
			SaleEndTime    string `json:"sale_end_time,omitempty"`
		} `json:"attributes"`
		Relationships struct {
			Products struct {
				Data []ItemData `json:"data"`
			} `json:"products,omitempty"`
		} `json:"relationships,omitempty"`
	} `json:"data,omitempty"`
	Included []DataProductIncluded `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}
