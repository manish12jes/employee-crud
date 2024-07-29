package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/olivere/elastic"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/vanng822/go-solr/solr"

	"github.com/spf13/cast"
	"github.com/spf13/viper"
	config "github.com/spf13/viper"
)

const (
	SortCheap        = "products.price"
	SortExpensive    = "-products.price"
	SortNew          = "-products.date"
	SortAlphabetUp   = "products.title"
	SortAlphabetDown = "-products.title"
	SortDiscountUp   = "lowdiscount"
	SortDiscountDown = "bigdiscount"
	SortPopuler      = "-products.populer"
)

func (this ESHandler) GetByID(id int) (model.Product, error) {
	var dataSource map[string]interface{}
	var product model.Product
	ctx := context.Background()
	termQuery := elastic.NewTermQuery("id", id)
	res, err := this.client.Search().
		Index(config.GetString("elasticserver.index.products")).
		Type(config.GetString("elasticserver.type")).
		Query(termQuery).
		Do(ctx)
	if err != nil {
		return model.Product{}, err
	}

	if res.Hits.TotalHits < 1 {
		return model.Product{}, errors.New("no products matched query")
	}

	var JsonMap map[string]interface{}

	for _, v := range res.Hits.Hits {
		a, _ := v.Source.MarshalJSON()
		_ = json.Unmarshal(a, &dataSource)
		doc := helper.ProductDataTypeJSONv3Compatability(dataSource)

		x, _ := json.Marshal(doc)
		json.Unmarshal(x, &JsonMap)

	}

	product.Attributes = JsonMap

	return product, nil
}

func (this ESHandler) GetByIds(ids []string, offset, perpage int, sort string, exclNoStock bool) ([]model.Product, error) {
	ctx := context.Background()
	qq := make([]interface{}, len(ids))
	for i, v := range ids {
		qq[i] = v
	}
	q := elastic.NewBoolQuery().
		Filter(elastic.NewTermsQuery("id", qq...))

	var sorting []elastic.Sorter
	if exclNoStock {
		q.Filter(elastic.NewRangeQuery("stock_available").Gte(1))
	} else {
		var stocked = elastic.NewScript("doc['stock_available'].value > 0 ? 1 : 0")
		sorting = append(sorting, elastic.NewScriptSort(stocked, "number").Desc())
	}

	if sort != "" {

		var discount = elastic.NewScript("doc['effective_price'].value / doc['normal_price'].value")
		switch sort {
		case SortCheap:
			sorting = append(sorting, elastic.NewFieldSort("effective_price").Asc())
		case SortExpensive:
			sorting = append(sorting, elastic.NewFieldSort("effective_price").Desc())
		case SortNew:
			sorting = append(sorting, elastic.NewFieldSort("created_time").Desc())
		case SortAlphabetUp:
			sorting = append(sorting, elastic.NewFieldSort("title").Asc())
		case SortAlphabetDown:
			sorting = append(sorting, elastic.NewFieldSort("title").Desc())
		case SortDiscountUp:
			sorting = append(sorting, elastic.NewScriptSort(discount, "number").Asc())
		case SortDiscountDown:
			sorting = append(sorting, elastic.NewScriptSort(discount, "number").Desc())
		case SortPopuler:
			sorting = append(sorting, elastic.NewFieldSort("energy").Desc())
		}
	}

	srchSrvc := this.client.Search().
		Index(config.GetString("elasticserver.index.products")).
		Type(config.GetString("elasticserver.type")).
		SortBy(sorting...).
		Query(q)
	if offset >= 0 && perpage > 0 {
		srchSrvc = srchSrvc.From(offset).Size(perpage)
	} else {
		srchSrvc = srchSrvc.From(0).Size(len(ids))
	}
	ESresult, err := srchSrvc.Do(ctx)

	if err != nil {
		return []model.Product{}, nil
	}

	if ESresult.Hits.TotalHits < 1 {
		return []model.Product{}, errors.New("no products matched query")
	}

	var Products []model.Product

	for _, v := range ESresult.Hits.Hits {
        var JsonMap map[string]interface{}
		x, _ := v.Source.MarshalJSON()
		_ = json.Unmarshal(x, &JsonMap)
		//doc := helper.ProductDataTypeJSONv3Compatability(JsonMap)
		Products = append(Products, model.Product{Attributes: JsonMap})
	}

	return Products, nil
}

func (this ESHandler) GetByUPC(upc, store_id string) (model.Product, error) {
	var dataSource map[string]interface{}
	var product model.Product
	ctx := context.Background()
	query := elastic.NewBoolQuery()
	q := query.Must(elastic.NewTermQuery("upc", upc))
	q = q.Must(elastic.NewTermQuery("store_id", store_id))

	res, err := this.client.Search().
		Index(config.GetString("elasticserver.index.products")).
		Type(config.GetString("elasticserver.type")).
		Query(q).
		Do(ctx)

	if err != nil {
		fmt.Println(err.Error())
		return model.Product{}, err
	}

	if res.Hits.TotalHits < 1 {
		return model.Product{}, errors.New("no products matched query")
	}

	for _, v := range res.Hits.Hits {
		a, _ := v.Source.MarshalJSON()
		_ = json.Unmarshal(a, &dataSource)
	}

	product.Attributes = dataSource

	return product, nil
}

func (this ESHandler) GetRelatedProducts(id, storeId, brandId, max int, HostUrl, SelfUrl, clientVersion string, cats []interface{}) (model.RecomendationProducts, error) {

	attr_ids := []string{}
	for _, v := range cats {
		cat := cast.ToInt(v)
		attr_ids = append(attr_ids, strconv.Itoa(cat))
	}

	ctx := context.Background()

	query := elastic.NewBoolQuery()
	q := query.Must(elastic.NewMatchQuery("store_id", storeId))
	q = q.MustNot(elastic.NewMatchPhraseQuery("id", id))
	q = q.Must(elastic.NewMatchQuery("brand_id", brandId))
	q = q.Should(elastic.NewExistsQuery("images"))
	q = q.Should(elastic.NewExistsQuery("path"))
	q = q.MustNot(elastic.NewRangeQuery("stock_available").Lt(1))
	q = q.Must(elastic.NewMatchQuery("master_product_variant_status_id", 1))

	ESresult, err := this.client.Search().
		Index(config.GetString("elasticserver.index.products")).
		Type(config.GetString("elasticserver.type")).
		Query(q).
		Do(ctx)
	if err != nil {
		return model.RecomendationProducts{}, nil
	}

	res := model.RecomendationProducts{}
	res.Data.ID = helper.RandomString(10)
	res.Data.Type = "products_recommendation"
	res.Data.Attributes.Title = "Products Recomendation"
	res.Data.Attributes.ProductId = strconv.Itoa(id)
	res.Data.Relationships.Products.Data = []model.ItemData{}
	res.Included = []model.DataProductIncluded{}

	if ESresult.TotalHits() < 1 {
		return model.RecomendationProducts{}, nil
	}

	var products []model.Product
	for _, v := range ESresult.Hits.Hits {
		var dataSource map[string]interface{}
		var mProd model.Product
		a, _ := v.Source.MarshalJSON()
		_ = json.Unmarshal(a, &dataSource)
		mProd.Attributes = dataSource
		products = append(products, mProd)
	}

	var productsRel []model.ItemData
	var productsInc []model.DataProductIncluded

	for _, v := range products {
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
		productAtr.Pricing.BasePrice = helper.FloatToString(v.Get("normal_price").(float64), 2)
		productAtr.Pricing.Discount = helper.FloatToString(discount, 2)
		productAtr.Pricing.EffectivePrice = helper.FloatToString(v.Get("effective_price").(float64), 2)
		productAtr.BrandName = v.Get("brand_name").(string)
		productAtr.Flash = GetFlashDetail(v.Attributes)

		catNames := v.Get("category_names").([]interface{})
		productAtr.CategoryName = catNames[0].(string)

		productsIncTemp := model.DataProductIncluded{}
		productsIncTemp.Type = "product"
		productsIncTemp.ID = v.Get("id").(string)
		productsIncTemp.Attributes = productAtr
		productsIncTemp.Links.Self = HostUrl + "/products/id/" + v.Get("id").(string)

		productsInc = append(productsInc, productsIncTemp)
	}

	res.Data.Relationships.Products.Data = productsRel
	res.Included = productsInc
	res.Links.Self = SelfUrl

	return res, nil
}

func (this ESHandler) GetAllByIDs(ids []string) ([]model.Product, error) {
	ctx := context.Background()
	vals := make([]interface{}, len(ids))
	for i, v := range ids {
		vals[i] = v
	}
	q := elastic.NewBoolQuery().
		Must(elastic.NewTermsQuery("id", vals...)).
		MustNot(elastic.NewRangeQuery("stock_available").Lt(1))

	ESresult, err := this.client.Search().
		Index(config.GetString("elasticserver.index.products")).
		Type(config.GetString("elasticserver.type")).
		Query(q).
		Size(len(ids)).
		Do(ctx)

	if err != nil {
		return []model.Product{}, err
	}
	if ESresult.Hits.TotalHits < 1 {
		return []model.Product{}, errors.New("no products matched query")
	}

	var Products []model.Product
	for _, v := range ESresult.Hits.Hits {
		x, _ := v.Source.MarshalJSON()
		var JsonMap map[string]interface{}
		_ = json.Unmarshal(x, &JsonMap)
		//doc := helper.ProductDataTypeJSONv3Compatability(JsonMap)
		Products = append(Products, model.Product{Attributes: JsonMap})
	}

	return Products, nil
}

func (this ESHandler) UpdateLatestPrice(cart *model.Cart) ([]string, error) {
	var variantIDs []string
	var diffPrices []string

	if len(cart.Products) <= 0 {
		return nil, nil
	}

	cartPrices := make(map[string]float64)
	cartQty := make(map[string]string)

	for k, v := range cart.Products {
		variantIDs = append(variantIDs, k)
		cartPrices[k] = v["price"].(float64)
		cartQty[k] = v["qty"].(string)
	}

	latestProducts, err := this.GetAllByIDs(variantIDs)
	if err != nil {
		if len(latestProducts) > 0 && err.Error() != "no products matched query" {
			return nil, err
		}
		errD := CartDelete(cart.Id)
		if errD != nil {
			return nil, errors.New(err.Error() + "( " + errD.Error() + " )")
		}
	}
	var (
		priceFloat, availableStock float64
		quantityInt,cartQtyInt int
		isActive, errStock bool
		quantity string
	)

	for _, v := range latestProducts {
		if _, found := cartPrices[v.Attributes["id"].(string)]; found {
			if x, ok := v.Attributes["limit_quantity_on_cart"]; ok {
				v.Attributes["limit_quantity_on_cart"] = cast.ToString(x)
			}
			if isActive, priceFloat, availableStock, errStock = GetApplicablePrice(v.Attributes); errStock {
				continue
			}
			quantityInt, quantity = GetQtyAllowed(v.Attributes, cartQty[v.Attributes["id"].(string)], isActive)
			if quantityInt > int(availableStock) {
				quantityInt = int(availableStock)
				quantity = strconv.FormatFloat(availableStock,'f', 0, 64)
			}
			cartQtyInt, _ = strconv.Atoi(cartQty[v.Attributes["id"].(string)])
			if cartPrices[v.Attributes["id"].(string)] != priceFloat || cartQtyInt > quantityInt {
				diffPrices = append(diffPrices, v.Attributes["id"].(string))
				v.Attributes["qty"] = quantity
				errAddCart := UpdateCartProductDetail(cart, v, priceFloat, isActive)
				if errAddCart != nil {
					return nil, errAddCart
				}
			}
			delete(cartPrices, v.Attributes["id"].(string))
		}
	}
	if len(cartPrices) > 0 {
		lostProdID := []string{}
		for k, _ := range cartPrices {
			lostProdID = append(lostProdID, k)
			delete(cart.Products, k)
		}
		if len(latestProducts) > 0 {
			err := RemoveCartProductDetail(cart.StoreId, cart.CustomerId, lostProdID)
			if err != nil {
				fmt.Println(err)
				return nil, err
			}
		}
	}

	return diffPrices, nil
}

func (this SolrHandler) GetByID(id int) (model.Product, error) {
	fmt.Println("OLD GetByID")

	if config.GetBool("product.pdp_use_solr") {
		return this.solrDSrc(id)
	}

	return this.jsonV3DSrc(id)
}

func (this SolrHandler) solrDSrc(id int) (model.Product, error) {
	query := solr.NewQuery()
	query.Q(fmt.Sprintf("(id:%s)", cast.ToString(id)))

	r, err := this.client.Search(query).Result(&solr.StandardResultParser{})
	if err != nil {
		return model.Product{}, err
	}

	if r.Results.NumFound == 0 {
		return model.Product{}, errors.New("no products matched query")
	}

	//Backward compatibility for jsonV3 pdp document because of different data type with solr
	//RE-Initialize data type
	doc := helper.ProductDataTypeJSONv3Compatability(r.Results.Docs[0])
	var JsonMap map[string]interface{}
	x, _ := json.Marshal(doc)
	json.Unmarshal(x, &JsonMap)

	return this.fromDoc(JsonMap)

}

func (this SolrHandler) jsonV3DSrc(id int) (model.Product, error) {
	productID := strconv.Itoa(id)
	file := config.GetString("directory.data_files") + getVariantFilePath(productID) + productID + ".json"
	fmt.Println(file) // @todo: remove laters
	var JsonMap []map[string]interface{}
	if Data, err := helper.FileGetContent(file); err == nil {
		var JsonData = []byte(Data)
		_ = json.Unmarshal(JsonData, &JsonMap)

		return this.fromDoc(JsonMap[0])
	} else {

		return model.Product{}, err
	}
}

func (this SolrHandler) GetByUPC(upc, store_id string) (model.Product, error) {
	query := solr.NewQuery()
	query.Q(fmt.Sprintf("upc:%s AND store_id:%s", upc, store_id))
	return this.getBy(query)
}

func (this SolrHandler) getBy(query *solr.Query) (model.Product, error) {
	r, err := this.client.Search(query).Result(&solr.ExtensiveResultParser{})
	if err != nil {
		return model.Product{}, err
	}

	if r.Results.NumFound == 0 {
		return model.Product{}, errors.New("product not found")
	}

	doc := r.Results.Docs[0]
	return this.fromDoc(doc)
}

func (this SolrHandler) GetByIds(ids []string, offset, perpage int, sort string, exclNoStock bool) ([]model.Product, error) {
	fmt.Println("OLD GetByIds")
	query := solr.NewQuery()
	query.Q(fmt.Sprintf("(id:%s) AND stock_available:[1 TO *] AND images:[* TO *]", strings.Join(ids, " OR id:")))

	if sort != "" {
		sorting := []string{"or(stock_available) desc"}
		switch sort {
		case SortCheap:
			sorting = append(sorting, "effective_price asc")
		case SortExpensive:
			sorting = append(sorting, "effective_price desc")
		case SortNew:
			sorting = append(sorting, "created_time desc")
		case SortAlphabetUp:
			sorting = append(sorting, "title_str asc")
		case SortAlphabetDown:
			sorting = append(sorting, "title_str desc")
		case SortDiscountUp:
			sorting = append(sorting, "div(effective_price,normal_price) asc")
		case SortDiscountDown:
			sorting = append(sorting, "div(effective_price,normal_price) desc")
		case SortPopuler:
			sorting = append(sorting, "energy desc")
		}
		sorting = append(sorting, "score desc")

		query.Sort(strings.Join(sorting, ","))
	}

	if offset >= 0 && perpage >= 0 {
		query.Start(offset)
		query.Rows(perpage)
	}

	r, err := this.client.Search(query).Result(&solr.StandardResultParser{})
	if err != nil {
		return []model.Product{}, err
	}

	if r.Results.NumFound == 0 {
		return []model.Product{}, errors.New("no products matched query")
	}

	var products []model.Product
	for _, v := range r.Results.Docs {
		products = append(products, model.Product{Attributes: v})
	}
	return products, nil
}

func (this SolrHandler) fromDoc(doc solr.Document) (model.Product, error) {
	return model.Product{Attributes: doc}, nil
}

func (this *RedisHandler) GetBrand(id int) (model.ProdBrand, error) {
	raw, err := this.client.HGet("brands", strconv.Itoa(id)).Result()
	c := model.ProdBrand{}
	if err != nil {
		return c, err
	}
	return this.parseBrandDetail(raw)
}

// fetching data product facet from redis
func (this *RedisHandler) parseBrandDetail(raw string) (model.ProdBrand, error) {
	var c model.ProdBrand
	// cleanup raw data, its encoded + wrapped string
	raw = strings.Replace(raw, `\`, "", -1)
	raw = strings.Trim(raw, `"`)
	re, err := regexp.Compile(`=("([^"]*)")`)
	if err != nil {
		return c, err
	}
	raw = re.ReplaceAllStringFunc(raw, func(s string) string {
		return strings.Replace(s, `"`, `\"`, -1)
	})

	var mapper map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &mapper); err != nil {
		return c, err
	}

	f64, err := strconv.ParseFloat(mapper["id"].(string), 64)
	if err != nil {
		return c, err
	}
	brand_id := int(f64)

	return model.ProdBrand{
		ID:    brand_id,
		Brand: mapper["brand"].(string),
	}, nil
}

func (this *RedisHandler) GetCategory(id int) (model.ProdCategory, error) {
	raw, err := this.client.HGet("categories", strconv.Itoa(id)).Result()
	c := model.ProdCategory{}
	if err != nil {
		return c, err
	}
	return this.parseCategoryDetail(raw)
}

func (this *RedisHandler) parseCategoryDetail(raw string) (model.ProdCategory, error) {
	var c model.ProdCategory
	// cleanup raw data, its encoded + wrapped string
	raw = strings.Replace(raw, `\`, "", -1)
	raw = strings.Trim(raw, `"`)
	re, err := regexp.Compile(`=("([^"]*)")`)
	if err != nil {
		return c, err
	}
	raw = re.ReplaceAllStringFunc(raw, func(s string) string {
		return strings.Replace(s, `"`, `\"`, -1)
	})

	var mapper map[string]interface{}
	if err := json.Unmarshal([]byte(raw), &mapper); err != nil {
		return c, err
	}

	f64, err := strconv.ParseFloat(mapper["id"].(string), 64)
	if err != nil {
		return c, err
	}
	cat_id := int(f64)

	return model.ProdCategory{
		ID:   cat_id,
		Code: mapper["code"].(string),
		Name: mapper["category"].(string),
	}, nil
}

func (this *RedisHandler) GetQueryFacets() model.ProdFacets {

	if this.queryFacets != nil {
		return this.queryFacets
	}

	result := model.ProdFacets{}

	as, err := this.client.HGet("master", "productAttributesIdFacet").Result()
	if err != nil {
		return result
	}

	var i interface{}
	if nil != json.Unmarshal([]byte(as), &i) {
		return result
	}

	json_string, ok := i.(string)
	if !ok {
		json_string = as
	}

	var raw_mapper map[string]interface{}
	if err := json.Unmarshal([]byte(json_string), &raw_mapper); err != nil {
		return result
	}

	for k, v := range raw_mapper {
		if v == nil || v.(string) == "" {
			continue
		}

		title := "-"
		attr_id, err := strconv.Atoi(k)
		if err == nil {
			title = this.One(attr_id)
		}

		p := model.ProdFacet{
			ID:       fmt.Sprintf("attribute_%s_value", k),
			Title:    title,
			Type:     "range",
			Currency: helper.GetCurrencyText(),
		}
		options := []model.ProdFacetInfo{}
		raw_options := strings.Split(v.(string), "\r\n")
		for _, o := range raw_options {
			raw_opt_items := strings.Split(o, "|")
			options = append(options, model.ProdFacetInfo{
				Key:   strings.Replace(raw_opt_items[0], "-", " TO ", 1),
				Value: raw_opt_items[1],
				Count: 0,
			})
		}
		p.Data = options
		result[p.ID] = p
	}

	this.queryFacets = result

	return result
}

func (this *RedisHandler) All() map[int]string {
	if this.attrNames != nil {
		return this.attrNames
	}

	as, err := this.client.HGet("master", "productAttributesName").Result()
	if err != nil {
		return map[int]string{}
	}

	var i interface{}
	if nil != json.Unmarshal([]byte(as), &i) {
		return map[int]string{}
	}

	json_string, ok := i.(string)
	if !ok {
		json_string = as
	}

	var raw_mapper map[string]string
	if err := json.Unmarshal([]byte(json_string), &raw_mapper); err != nil {
		return map[int]string{}
	}

	mapper := map[int]string{}
	for k, v := range raw_mapper {
		kk, _ := strconv.Atoi(k)
		mapper[kk] = v
	}

	this.attrNames = mapper

	return mapper
}

func (this RedisHandler) Any(ids []int) map[int]string {
	all := this.All()
	res := map[int]string{}
	for _, id := range ids {
		if s, ok := all[id]; ok {
			res[id] = s
		} else {
			res[id] = ""
		}
	}
	return res
}

func (this RedisHandler) One(id int) string {
	all := this.All()
	if s, ok := all[id]; ok {
		return s
	}
	return ""
}

func (this SolrHandler) GetRelatedProducts(id, storeId, brandId, max int, HostUrl, SelfUrl, clientVersion string, cats []interface{}) (model.RecomendationProducts, error) {

	attr_ids := []string{}
	for _, v := range cats {
		cat, _ := strconv.Atoi(v.(string))
		attr_ids = append(attr_ids, strconv.Itoa(cat))
	}
	re := strings.Join(attr_ids, " ")
	category_ids := "(" + re + ")"

	SolrQuery := []string{
		fmt.Sprintf("store_id:%d", storeId),
		fmt.Sprintf("!id:%d", id),
		fmt.Sprintf("brand_id:%d", brandId),
		fmt.Sprintf("category_ids:%s", category_ids),
		"images:[* TO *]^0.1",
		"path:[* TO *]^0.1",
		"stock_available:[1 TO *]^0.1",
		"master_product_variant_status_id:1",
	}

	query_raw := strings.Join(SolrQuery, " AND ")

	fmt.Println("query_raw:", query_raw)

	query := solr.NewQuery()
	query.Q(query_raw)
	query.Rows(max)

	r, err := this.client.Search(query).Result(&solr.StandardResultParser{})
	if err != nil {
		return model.RecomendationProducts{}, err
	}
	var productsRel []model.ItemData
	var productsInc []model.DataProductIncluded

	res := model.RecomendationProducts{}
	res.Data.ID = helper.RandomString(10)
	res.Data.Type = "products_recommendation"

	res.Data.Attributes.Title = "Products Recomendation"
	res.Data.Attributes.ProductId = strconv.Itoa(id)
	res.Data.Relationships.Products.Data = []model.ItemData{}
	res.Included = []model.DataProductIncluded{}

	if r.Results.NumFound == 0 {
		return res, nil
	}

	var products []model.Product
	for _, v := range r.Results.Docs {
		products = append(products, model.Product{Attributes: v})
	}

	for _, v := range products {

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
		productAtr.Pricing.BasePrice = helper.FloatToString(v.Get("normal_price").(float64), 2)
		productAtr.Pricing.Discount = helper.FloatToString(discount, 2)
		productAtr.Pricing.EffectivePrice = helper.FloatToString(v.Get("effective_price").(float64), 2)
		productAtr.BrandName = v.Get("brand_name").(string)
		productAtr.Flash = GetFlashDetail(v.Attributes)

		catNames := v.Get("category_names").([]interface{})
		productAtr.CategoryName = catNames[0].(string)

		productsIncTemp := model.DataProductIncluded{}
		productsIncTemp.Type = "product"
		productsIncTemp.ID = v.Get("id").(string)
		productsIncTemp.Attributes = productAtr
		productsIncTemp.Links.Self = HostUrl + "/products/id/" + v.Get("id").(string)

		productsInc = append(productsInc, productsIncTemp)

	}

	res.Data.Relationships.Products.Data = productsRel
	res.Included = productsInc
	res.Links.Self = SelfUrl

	return res, nil
}

func (this *DBHandler) GetProductsBanner(bannerID, storeID int) (string, string, error) {

	_sql := `SELECT caption, data FROM hyper_store_banners WHERE id = ? AND store_id = ?`

	var data, caption string

	if err := this.DB(false).Raw(_sql, bannerID, storeID).Row().Scan(&caption, &data); err != nil {
		return data, caption, err
	}

	return data, caption, nil
}

func GetMerchandisingClassIdByVariantSKU(variantSKU string) (MerchandisingClassId string) {

	dbr := component.GetReadDB()
	_sql := `SELECT a.id FROM product_variants v JOIN products p ON p.id = v.product_id JOIN attribute_sets a ON a.id = p.attribute_set_id  WHERE v.variant_sku = ?`

	if err := dbr.Raw(_sql, variantSKU).Row().Scan(&MerchandisingClassId); err != nil {
		return ""
	}

	return MerchandisingClassId
}

func getVariantFilePath(productID string) string {
	length := len(productID)
	pathFolder := "/"

	switch length {
	case 1, 2, 3:
		pathFolder = productID[length-2:length] + "/common/"
	case 4, 5:
		pathFolder = productID[length-2:length] + "/" + productID[length-4:length-2] + "/common/"
	case 6, 7:
		pathFolder = productID[length-2:length] + "/" + productID[length-4:length-2] + "/" + productID[:2] + "/"
	}

	path := "products" + "/" + pathFolder

	return path
}

func (this SolrHandler) GetAllByIDs(ids []string) ([]model.Product, error) {
	query := solr.NewQuery()
	joinedIDs := strings.Join(ids, " OR ")
	q := fmt.Sprintf("stock_available:[1 TO *]^0.1 AND id:(%s)", joinedIDs)
	query.Q(q)
	query.Start(0)
	query.Rows(len(ids))

	r, err := this.client.Search(query).Result(&solr.StandardResultParser{})
	if err != nil {
		return []model.Product{}, err
	}
	if r.Results.NumFound == 0 {
		return []model.Product{}, errors.New("no products matched query")
	}

	var products []model.Product
	for _, v := range r.Results.Docs {
		products = append(products, model.Product{Attributes: v})
	}
	return products, nil
}

func (this SolrHandler) UpdateLatestPrice(cart *model.Cart) ([]string, error) {
	var variantIDs []string
	var diffPrices []string

	if len(cart.Products) <= 0 {
		return nil, nil
	}

	cartPrices := make(map[string]float64)
	cartQty := make(map[string]string)

	for k, v := range cart.Products {
		variantIDs = append(variantIDs, k)
		cartPrices[k] = v["price"].(float64)
		cartQty[k] = v["qty"].(string)
	}

	latestProducts, err := this.GetAllByIDs(variantIDs)
	if err != nil {
		if len(latestProducts) > 0 && err.Error() != "no products matched query" {
			return nil, err
		}
		errD := CartDelete(cart.Id)
		if errD != nil {
			return nil, errors.New(err.Error() + "( " + errD.Error() + " )")
		}
	}
	var (
		priceFloat float64
		isActive bool
	)
	for _, v := range latestProducts {
		if _, found := cartPrices[v.Attributes["id"].(string)]; found {
			if x, ok := v.Attributes["limit_quantity_on_cart"]; ok {
				v.Attributes["limit_quantity_on_cart"] = cast.ToString(x)
			}
			//@TODO: Make code for this method identical to Elastic Handler method
			isActive, priceFloat, _, _ = GetApplicablePrice(v.Attributes)
			if cartPrices[v.Attributes["id"].(string)] != priceFloat || v.Attributes["limit_quantity_on_cart"] != cartQty[v.Attributes["id"].(string)] {
				diffPrices = append(diffPrices, v.Attributes["id"].(string))
				_, quantity := GetQtyAllowed(v.Attributes, cartQty[v.Attributes["id"].(string)], isActive)
				v.Attributes["qty"] = quantity
				errAddCart := UpdateCartProductDetail(cart, v, priceFloat, isActive)
				if errAddCart != nil {
					return nil, errAddCart
				}
			}
			delete(cartPrices, v.Attributes["id"].(string))
		}
	}
	if len(cartPrices) > 0 {
		lostProdID := []string{}
		for k, _ := range cartPrices {
			lostProdID = append(lostProdID, k)
			delete(cart.Products, k)
		}
		if len(latestProducts) > 0 {
			err := RemoveCartProductDetail(cart.StoreId, cart.CustomerId, lostProdID)
			if err != nil {
				fmt.Println(err)
				return nil, err
			}
		}
	}

	return diffPrices, nil
}

func (db *DBHandler) GetTopSaleProducts(storeId, offset, limit int) ([]model.Product, error){
	tillDays := config.GetString(`product.top_sale_day_limits`)
	query := `SELECT soi.product_variant_id as id, sum(soi.qty*soi.price) as totalPrice from sales_orders so join sales_order_items soi on soi.sales_order_id = so.id 
	where Date(so.so_date) >= Date(DATE_ADD(now(), interval -`+tillDays+` day)) and store_id = ? group by soi.product_variant_id order by totalPrice DESC `
	if limit > 0 {
		limtStr := strconv.Itoa(limit)
		offsetStr := strconv.Itoa(offset)
		query = query + `limit ` + offsetStr + `,`+ limtStr
	}
	products := []model.Product{}
	rows, err := db.DB(false).Raw(query, storeId).Rows()
	if err != nil {
		return products, err
	}
	defer rows.Close()
	var (
		id 	string
		price float64
	)
	ids := make([]string, 0)
	for rows.Next() {
		if err := rows.Scan(&id, &price); err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "ctx", "scan")
			continue
		}
		ids = append(ids, id)
	}
	if len(ids) < 1 {
		return products, nil
	}
	esCon, _ := component.NewElastic(viper.GetString("elasticserver.server"))
	products, err = NewESHandler(esCon).GetAllByIDs(ids)
	if err != nil {
		return products, err
	}
	return products, nil
}

func (this ESHandler) GetByVendorsId(ids []string, store_id, start, perpage int) ([]model.Product, int64, error) {
	ctx := context.Background()
	qq := make([]interface{}, len(ids))
	for i, v := range ids {
		qq[i] = v
	}
	q := elastic.NewBoolQuery().Filter(elastic.NewTermsQuery("vendor_id", qq...)).
	Filter(elastic.NewRangeQuery("stock_available").Gte(1)).
	Must(elastic.NewTermQuery("store_id", store_id))
	search := this.client.Search().
		Index(config.GetString("elasticserver.index.products")).
		Type(config.GetString("elasticserver.type")).
		Query(q)

	if start >= 0 && perpage > 0 {
		search = search.From(start).Size(perpage)
	} else {
		search = search.From(0).Size(10)
	}
	result, err := search.Do(ctx)
	if err != nil {
		return []model.Product{}, 0, err
	}
	totalProducts := result.Hits.TotalHits
	if totalProducts < 1 {
		return []model.Product{}, totalProducts, errors.New("no products found")
	}
	var Products []model.Product
	for _, v := range result.Hits.Hits {
        var JsonMap map[string]interface{}
		x, _ := v.Source.MarshalJSON()
		_ = json.Unmarshal(x, &JsonMap)
		Products = append(Products, model.Product{Attributes: JsonMap})
	}
	return Products, totalProducts, nil
}

func (adapter *ESHandler) GetFlashSaleProducts(storeId, start, perpage int) ([]model.Product, int64, error){
	cntx := context.Background()
	date := time.Now().Format(`2006-01-02 15:04:05`)
	query := []elastic.Query{
		elastic.NewRangeQuery("sale_stock_available").Gt(0),
		elastic.NewRangeQuery("sale_start_time").Format("yyyy-MM-dd HH:mm:ss").Lt(date),
		elastic.NewRangeQuery("sale_end_time").Format("yyyy-MM-dd HH:mm:ss").Gt(date),
	}
	q := elastic.NewBoolQuery().Filter(query...).Must(
		elastic.NewTermQuery("store_id", storeId),
		elastic.NewTermQuery("master_product_variant_status_id", 1),
	)
	source := elastic.NewSearchSource()
	search := adapter.client.Search().
	SearchSource(source).
	Index(config.GetString("elasticserver.index.products")).
	Type(config.GetString("elasticserver.type")).
	Query(q)
	if start >= 0 && perpage > 0 {
		search = search.From(start).Size(perpage)
	} else {
		search = search.From(0).Size(10)
	}
	var result, err = search.Do(cntx)
	if err != nil {
		return []model.Product{}, 0, err
	}
	totalProducts := result.Hits.TotalHits
	if totalProducts < 1 {
		return []model.Product{}, totalProducts, errors.New("no products found")
	}
	
	var Products []model.Product
	for _, v := range result.Hits.Hits {
        var JsonMap map[string]interface{}
		x, _ := v.Source.MarshalJSON()
		_ = json.Unmarshal(x, &JsonMap)
		Products = append(Products, model.Product{Attributes: JsonMap})
	}

	return Products, totalProducts, nil
}

func (db *DBHandler) DailyRecommendedProducts(storeId, offset, limit int) ([]model.Product, error){
	t := time.Now()
	today := t.Format("2006-01-02")
	query := "SELECT product_variant_ids FROM daily_product_recommendations where store_id = ? AND DATE(`date`) = ?"
	products := []model.Product{}
	var pvids 	string
	if err := db.DB(false).Raw(query, storeId, today).Row().Scan(&pvids); err != nil {
		return products, err
	}
	ids := strings.Split(pvids, ",")
	if len(ids) < 1 {
		return products, errors.New("products not found")
	}
	esCon, _ := component.NewElastic(viper.GetString("elasticserver.server"))
	products, err := NewESHandler(esCon).GetByIds(ids, offset, limit, "", true)
	if err != nil {
		fmt.Println("Error is elastic: ", err )
		return products, err
	}
	return products, nil
}

func (db *DBHandler) GetProductSaleCount(id string) (int64, error) {
	query := `select count(*) from sales_orders so join sales_order_items soi on soi.sales_order_id = so.id join orders o on o.id =so.order_id where soi.product_variant_id = ?`
	var count int64
	if err := db.DB(false).Raw(query, id).Row().Scan(&count); err != nil {
		return 0, err
	}
	return count, nil
}

func (db *DBHandler) RecentlyViewedProducts(storeId, userId string) ([]model.Product, error){
	products := []model.Product{}
	query := "SELECT distinct(product_variant_id) FROM recently_viewed_products where store_id = ? AND customer_id = ? order by date DESC "
	rows, err := db.DB(false).Raw(query, storeId, userId).Rows()
	if err != nil {
		return products, err
	}
	defer rows.Close()
	var (
		product_variant_id 	string
	)
	ids := make([]string, 0)
	for rows.Next() {
		if err := rows.Scan(&product_variant_id); err != nil {
			helper.Log(helper.InfoLevelLog, err.Error(), "ctx", "scan")
			continue
		}
		ids = append(ids, product_variant_id)
	}
	if len(ids) < 1 {
		return products, errors.New("products not found")
	}
	esCon, _ := component.NewElastic(viper.GetString("elasticserver.server"))
	products, err = NewESHandler(esCon).GetAllByIDs(ids)
	if err != nil {
		return products, err
	}
	return products, nil
}


func GetFlashDetail(product map[string]interface{}) *model.FlashProduct {
	//Just to avoid error checking in all flash related fields, if it returns true assume all other keys would be present in elastic response
	//Also if stock is not available, avoid parsing flash fields
	flash := &model.FlashProduct{}

	isActive,_ := IsProductSaleActive(product)
	if !isActive {
			return nil
	}
	bp, ok := product["normal_price"].(float64)
	if !ok {
		bp, _ = strconv.ParseFloat(product["normal_price"].(string), 64)	
	}

	sp, ok1 := product["sale_price"].(float64)
	if !ok1 {
		sp, _ = strconv.ParseFloat(product["sale_price"].(string), 64)
	}
	
	StartTime := strings.Join(strings.Split(product["sale_start_time"].(string), " "), "T")
	EndTime := strings.Join(strings.Split(product["sale_end_time"].(string), " "), "T")

	StartTime = StartTime +`+07:00`
	EndTime = EndTime +`+07:00`
	
	flash.Currency 		= 	helper.GetCurrencyText()
	flash.BasePrice 	= 	helper.FloatToString(bp, 2)
	flash.SalePrice 	= 	helper.FloatToString(sp, 2)
	flash.Discount 		= 	helper.FloatToString(helper.GetDiscount(bp, sp), 2)
	flash.SaleStockAvailable =  product["sale_stock_available"].(float64)
	flash.SaleStockTotal 	 =	product["sale_stock_total"].(float64)
	flash.SaleStartTime 	 =	StartTime
	flash.SaleEndTime 		 = 	EndTime
	flash.SaleMaxQuantity 	 = 	product["limit_quantity_on_cart_sale"].(float64)
	flash.SalePromoName 	 = 	product["sale_promo_name"].(string)
	return flash
}

func IsProductSaleActive(product map[string]interface{}) (bool, float64) {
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

func GetApplicablePrice(product map[string]interface{}) (isActive bool, price float64, stock float64, err bool) {
	if isActive, stock = IsProductSaleActive(product); isActive {
		var ok bool
		if price, ok = product[`sale_price`].(float64); ok {
            return
		}
	}
	isActive = false
	price, ok1 := product[`effective_price`].(float64)
	stock, ok2 := product[`stock_available`].(float64)
	if !ok1 || !ok2{
		err = true
		return
	}
	return
}

func GetReviewRecommendationProducts(excludeproducts, catIds, brandIds []string, storeId string) ([]model.Product, error) {
	catIdInter := make([]interface{}, len(catIds))
	for i, v := range catIds {
		catIdInter[i] = v
	}
	brandIdInter := make([]interface{}, len(brandIds))
	for i, v := range brandIds {
		brandIdInter[i] = v
	}
	excludeproductInter := make([]interface{}, len(excludeproducts))
	for i, v := range excludeproducts {
		excludeproductInter[i] = v
	}
	esCon, _ := component.NewElastic(viper.GetString("elasticserver.server"))
	esHandler := NewESHandler(esCon)
	ctx := context.Background()
	q := elastic.NewBoolQuery().
	Must(elastic.NewTermsQuery("category_id", catIdInter...).Boost(5)).
		Must(elastic.NewTermsQuery("brand_id", brandIdInter...).Boost(2)).
		MustNot(elastic.NewTermsQuery("id", excludeproductInter...)).
		Must(elastic.NewTermQuery("store_id", storeId)).
		MustNot(elastic.NewRangeQuery("stock_available").Lt(1))
		

	ESresult, err := esHandler.client.Search().
		Index(config.GetString("elasticserver.index.products")).
		Type(config.GetString("elasticserver.type")).
		Query(q).
		Size(15).
		Do(ctx)

	if err != nil {
		return []model.Product{}, err
	}
	if ESresult.Hits.TotalHits < 1 {
		return []model.Product{}, errors.New("no products matched query")
	}

	var Products []model.Product
	for _, v := range ESresult.Hits.Hits {
		x, _ := v.Source.MarshalJSON()
		var jsonMap map[string]interface{}
		_ = json.Unmarshal(x, &jsonMap)
		Products = append(Products, model.Product{Attributes: jsonMap})
	}

	return Products, nil
}

func GetCartRelatedProducts(products map[string]map[string]interface{}, storeId string) ([]model.Product, error) {
	if len(products) == 0 {
		return []model.Product{}, errors.New(`cart products not found`)
	}
	var excludeproducts, productCatIds, productBrandIds []interface{}
	for prodID, product := range products {
		detail, _ := product["productdetail"].(map[string]interface{})
		productCatIds = append(productCatIds, detail["category_id"])
		productBrandIds = append(productBrandIds, detail["brand_id"])
		excludeproducts = append(excludeproducts, prodID)
	}
	esCon, _ := component.NewElastic(viper.GetString("elasticserver.server"))
	esHandler := NewESHandler(esCon)
	ctx := context.Background()
	q := elastic.NewBoolQuery().
	Must(elastic.NewTermsQuery("category_id", productCatIds...).Boost(5)).
		Must(elastic.NewTermsQuery("brand_id", productBrandIds...).Boost(2)).
		MustNot(elastic.NewTermsQuery("id", excludeproducts...)).
		Must(elastic.NewTermQuery("store_id", storeId)).
		MustNot(elastic.NewRangeQuery("stock_available").Lt(1))
		

	ESresult, err := esHandler.client.Search().
		Index(config.GetString("elasticserver.index.products")).
		Type(config.GetString("elasticserver.type")).
		Query(q).
		Size(15).
		Do(ctx)

	if err != nil {
		return []model.Product{}, err
	}
	if ESresult.Hits.TotalHits < 1 {
		return []model.Product{}, errors.New("no products matched query")
	}

	var products1 []model.Product
	for _, v := range ESresult.Hits.Hits {
		x, _ := v.Source.MarshalJSON()
		var jsonMap map[string]interface{}
		_ = json.Unmarshal(x, &jsonMap)
		products1 = append(products1, model.Product{Attributes: jsonMap})
	}

	return products1, nil
}

func GetProductMaxQuantity(product map[string]interface{}) (string){
	if isActive, saleStock := IsProductSaleActive(product); isActive {
		saleMaxQuantity := cast.ToFloat64(product["limit_quantity_on_cart_sale"])
		if saleStock < saleMaxQuantity {
			return cast.ToString(saleStock)
		}
		return cast.ToString(saleMaxQuantity)
	}

	maxQuantity := cast.ToFloat64(product["limit_quantity_on_cart"])
	stock := cast.ToFloat64(product["stock_available"])
	if stock < maxQuantity {
		return cast.ToString(stock)
	}
	
	return cast.ToString(maxQuantity)
}

func GetProductByStoreSkus(skus []string, storeId string) ([]model.Product, error) {
	esCon, _ := component.NewElastic(viper.GetString("elasticserver.server"))
	esHandler := NewESHandler(esCon)
	ctx := context.Background()
	skusInter := make([]interface{}, len(skus))
	for i, v := range skus {
		skusInter[i] = v
	}
	aggr := elastic.NewTermsAggregation().Field("store_sku").Size(1)
	q := elastic.NewBoolQuery().
		Must(elastic.NewTermQuery("store_id", storeId)).
		Must(elastic.NewTermsQuery("store_sku", skusInter...))

	source := elastic.NewSearchSource()
	ESresult, err := esHandler.client.Search().
		SearchSource(source).
		Index(viper.GetString("elasticserver.index.products")).
		Type(viper.GetString("elasticserver.type")).
		Query(q).
		Aggregation("store_sku", aggr).
		Do(ctx)

	if err != nil {
		return []model.Product{}, err
	}
	if ESresult.Hits.TotalHits < 1 {
		return []model.Product{}, errors.New("no products matched query")
	}

	var products []model.Product
	for _, v := range ESresult.Hits.Hits {
		x, _ := v.Source.MarshalJSON()
		fmt.Println("Product : ", string(x))
		var jsonMap map[string]interface{}
		_ = json.Unmarshal(x, &jsonMap)
		products = append(products, model.Product{Attributes: jsonMap})
	}
	return products, nil
}