package repository

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/mataharimall/hyperapi/component"
	"github.com/olivere/elastic"
	"github.com/spf13/viper"

	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
)

const (
	SearchBrandBoosting     = 5.0
	SearchStoreNameBoosting = 1.0
	SearchTitleBoosting     = 5.0
	SearchCatBoosting       = 2.0
	SearchDescBoosting      = 1.0
	SearchSlop              = 2

	SortCheap        = "products.price"
	SortExpensive    = "-products.price"
	SortNew          = "-products.date"
	SortAlphabetUp   = "products.title"
	SortAlphabetDown = "-products.title"
	SortDiscountUp   = "lowdiscount"
	SortDiscountDown = "bigdiscount"
	SortPopuler      = "-products.populer"

	FacetColor = "attribute_102_value"
)

type SolrSearcher struct {
	client  *elastic.Client
	fetcher model.ProdAttrFetcher
}

func NewESSearcher(client *elastic.Client, fetcher model.ProdAttrFetcher) *SolrSearcher {
	return &SolrSearcher{
		client:  client,
		fetcher: fetcher,
	}
}

func _getCacheDir(key, path string) (string, error) {
	length := len(key)
	if length < 4 {
		return ``, errors.New(`length is less than 4 character`)
	}

	first := key[length-2:]
	second := key[length-4 : length-2]
	third := second
	if length >= 6 {
		third = key[length-6 : length-4]
	}

	directory := path + second + `/` + first + `/` + third + `/`

	//fmt.Println("directory: ", directory)

	if directoryStat, err := os.Stat(directory); err != nil {
		if !os.IsNotExist(err) {
			return ``, err
		} else if err := os.MkdirAll(directory, 0755); err != nil {
			return directory, err
		} else {
			return directory, err
		}
	} else if !directoryStat.IsDir() {
		return directory, errors.New(`the path exists but is not directory`)
	}

	return directory, nil
}

func _searchNostock(client *elastic.Client, storeId, max int, search model.SearchPayload, products []model.Product) ([]model.Product, int, error) {
	ctx := context.Background()

	matcher := elastic.NewBoolQuery()
	matcher.Filter(
		elastic.NewTermQuery("store_id", storeId),
		elastic.NewTermQuery("master_product_variant_status_id", 1),
		elastic.NewRangeQuery("stock_available").Lte(0),
	)

	if search.Data.Attributes.Terms != "" {
		if search.Data.Attributes.Terms != "" {
			matcher.Should(
				elastic.NewTermQuery("variant_sku", search.Data.Attributes.Terms),
				elastic.NewTermQuery("highlights", search.Data.Attributes.Terms).Boost(SearchTitleBoosting),
				elastic.NewMatchQuery("brand_name", search.Data.Attributes.Terms).Fuzziness("1").
				FuzzyTranspositions(true).Boost(SearchBrandBoosting),
				elastic.NewMatchQuery("title", search.Data.Attributes.Terms).Fuzziness("1").
				FuzzyTranspositions(true).Boost(SearchTitleBoosting),
				elastic.NewMatchQuery("category_names", search.Data.Attributes.Terms).Fuzziness("1").
				FuzzyTranspositions(true).Boost(SearchCatBoosting),
			)
			matcher.Should(
				elastic.NewMatchPhraseQuery("highlights", search.Data.Attributes.Terms).Slop(SearchSlop),
				elastic.NewMatchPhraseQuery("brand_name", search.Data.Attributes.Terms).Slop(1),
				elastic.NewMatchPhraseQuery("title", search.Data.Attributes.Terms).Slop(SearchSlop),
				elastic.NewMatchPhraseQuery("category_names", search.Data.Attributes.Terms),
			)
			matcher.MinimumNumberShouldMatch(1)
		}
		matcher.MinimumNumberShouldMatch(1)
	}

	// set the category
	cats := []int{}

	if search.Data.Attributes.CategoryId != "" {
		CatsFilter := search.Data.Attributes.CategoryId
		if strings.Contains(CatsFilter, ",") {
			idsInt := []int{}
			var jsonBlob = []byte("[" + CatsFilter + "]")
			_ = json.Unmarshal(jsonBlob, &idsInt)

			for _, id := range idsInt {
				cats = append(cats, id)
			}
		} else {
			cat_id, _ := strconv.Atoi(search.Data.Attributes.CategoryId)
			if cat_id > 0 {
				cats = append(cats, cat_id)
			}
		}
	}

	// check the slice or category IDs
	if len(cats) > 0 {
		// when category more than 1 using OR
		cat_text := make([]interface{}, len(cats))
		for i, v := range cats {
			cat_text[i] = v
		}

		if search.Data.Attributes.ParentCategoryID != "" {
			int_pcat, _ := strconv.Atoi(search.Data.Attributes.ParentCategoryID)
			matcher.Filter(
				elastic.NewTermQuery("category_ids", int_pcat),
				elastic.NewTermsQuery("category_ids", cat_text...),
			)
		} else {
			matcher.Filter(elastic.NewTermsQuery("category_ids", cat_text...))
		}

	} else if search.Data.Attributes.ParentCategoryID != "" {
		int_pcat, _ := strconv.Atoi(search.Data.Attributes.ParentCategoryID)
		if int_pcat > 0 {
			matcher.Filter(elastic.NewTermQuery("category_ids", int_pcat))
		}
	}

	// (title: "" || brand = "") && (brand: "A" || brand = "B") && stock > 0
	if search.Data.Attributes.Brand != "" {
		brand := strings.Split(search.Data.Attributes.Brand, ",")
		brandFilter := make([]elastic.Query, len(brand))
		for i, value := range brand {
			brandFilter[i] = elastic.NewMatchQuery("brand_name", value)
		}
		matcher.Filter(elastic.NewBoolQuery().Should(brandFilter...))

	}

	if len(search.Data.Attributes.PRangeSlice) > 0 {
		priceFilter := elastic.NewRangeQuery("effective_price").Gte(search.Data.Attributes.PRangeSlice[0])
		if search.Data.Attributes.PRangeSlice[1] > 0 {
			priceFilter.Lte(search.Data.Attributes.PRangeSlice[1])
		}
		matcher.Filter(priceFilter)
	}

	var q elastic.Query
	q = matcher

	var discount = elastic.NewScript("doc['effective_price'].value / doc['normal_price'].value")
	var sorting []elastic.Sorter
	if search.Data.Attributes.Sort != "" {
		switch search.Data.Attributes.Sort {
		case SortCheap:
			sorting = append(sorting, elastic.NewFieldSort("effective_price").Asc())
		case SortExpensive:
			sorting = append(sorting, elastic.NewFieldSort("effective_price").Desc())
		case SortNew:
			sorting = append(sorting, elastic.NewFieldSort("created_time").Desc())
		case SortAlphabetUp:
			sorting = append(sorting, elastic.NewFieldSort("title.raw").Asc())
		case SortAlphabetDown:
			sorting = append(sorting, elastic.NewFieldSort("title.raw").Desc())
		case SortDiscountUp:
			sorting = append(sorting, elastic.NewScriptSort(discount, "number").Asc())
		case SortDiscountDown:
			sorting = append(sorting, elastic.NewScriptSort(discount, "number").Desc())
		case SortPopuler:
			sorting = append(sorting, elastic.NewFieldSort("energy").Desc())
		}
	}

	brandAggr := elastic.NewTermsAggregation().
		Field("brand_id").
		SubAggregation(
			"brand_name",
			elastic.NewTopHitsAggregation().
				Size(1).
				FetchSourceContext(elastic.NewFetchSourceContext(true).Include("brand_name")),
		)

	source := elastic.NewSearchSource()
	ESresult, err := client.Search().
		SearchSource(source).
		Index(viper.GetString("elasticserver.index.products")).
		Type(viper.GetString("elasticserver.type")).
		SortBy(sorting...).
		Query(q).
		Size(max).
		Aggregation("brand", brandAggr).
		Aggregation("pricerange", elastic.NewStatsAggregation().Field("effective_price")).
		Do(ctx)

	if err != nil {
		return products, 0, err
	}

	if ESresult.Hits.TotalHits < 1 {
		return products, 0, errors.New("no products matched query")
	}

	count := 0
	for _, v := range ESresult.Hits.Hits {
		x, _ := v.Source.MarshalJSON()
		var JsonMap map[string]interface{}
		_ = json.Unmarshal(x, &JsonMap)
		//doc := helper.ProductDataTypeJSONv3Compatability(JsonMap)
		products = append(products, model.Product{Attributes: JsonMap})
		count = count + 1
	}
	return products, count, nil
}

func (o *SolrSearcher) Search(search model.SearchPayload, lang, clientVersion string, host string, isHTTPS bool) (model.SearchResult, error) {
	ctx := context.Background()

	result := model.SearchResult{}

	store_id, _ := strconv.Atoi(search.Data.Attributes.StoreId)
	matcher := elastic.NewBoolQuery()
	matcher.Filter(
		elastic.NewTermQuery("store_id", store_id),
		elastic.NewTermQuery("master_product_variant_status_id", 1),
		elastic.NewRangeQuery("stock_available").Gt(0),
	)

	if search.Data.Attributes.Terms != "" {
        matcher.Should(
            elastic.NewTermQuery("variant_sku", search.Data.Attributes.Terms),
            elastic.NewTermQuery("highlights", search.Data.Attributes.Terms).Boost(SearchTitleBoosting),
            elastic.NewMatchQuery("brand_name", search.Data.Attributes.Terms).Fuzziness("1").
            FuzzyTranspositions(true).Boost(SearchBrandBoosting),
            elastic.NewMatchQuery("title", search.Data.Attributes.Terms).Fuzziness("1").
            FuzzyTranspositions(true).Boost(SearchTitleBoosting),
            elastic.NewMatchQuery("category_names", search.Data.Attributes.Terms).Fuzziness("1").
            FuzzyTranspositions(true).Boost(SearchCatBoosting),
        )
        matcher.Should(
            elastic.NewMatchPhraseQuery("highlights", search.Data.Attributes.Terms).Slop(SearchSlop),
            elastic.NewMatchPhraseQuery("brand_name", search.Data.Attributes.Terms).Slop(1),
            elastic.NewMatchPhraseQuery("title", search.Data.Attributes.Terms).Slop(SearchSlop),
            elastic.NewMatchPhraseQuery("category_names", search.Data.Attributes.Terms),
        )
		matcher.MinimumNumberShouldMatch(1)
	}

	// set the category
	cats := []int{}

	if search.Data.Attributes.CategoryId != "" {
		CatsFilter := search.Data.Attributes.CategoryId
		if strings.Contains(CatsFilter, ",") {
			idsInt := []int{}
			var jsonBlob = []byte("[" + CatsFilter + "]")
			_ = json.Unmarshal(jsonBlob, &idsInt)

			for _, id := range idsInt {
				cats = append(cats, id)
			}
		} else {
			cat_id, _ := strconv.Atoi(search.Data.Attributes.CategoryId)
			if cat_id > 0 {
				cats = append(cats, cat_id)
			}
		}
	}

	// check the slice or category IDs
	if len(cats) > 0 {
		// when category more than 1 using OR
		cat_text := make([]interface{}, len(cats))
		for i, v := range cats {
			cat_text[i] = v
		}

		if search.Data.Attributes.ParentCategoryID != "" {
			int_pcat, _ := strconv.Atoi(search.Data.Attributes.ParentCategoryID)
			matcher.Filter(
				elastic.NewTermQuery("category_ids", int_pcat),
				elastic.NewTermsQuery("category_ids", cat_text...),
			)
		} else {
			matcher.Filter(elastic.NewTermsQuery("category_ids", cat_text...))
		}

	} else if search.Data.Attributes.ParentCategoryID != "" {
		int_pcat, _ := strconv.Atoi(search.Data.Attributes.ParentCategoryID)
		if int_pcat > 0 {
			matcher.Filter(elastic.NewTermQuery("category_ids", int_pcat))
		}
	}

	// (title: "" || brand = "") && (brand: "A" || brand = "B") && stock > 0
	if search.Data.Attributes.Brand != "" {
		brand := strings.Split(search.Data.Attributes.Brand, ",")
		brandFilter := make([]elastic.Query, len(brand))
		for i, value := range brand {
			brandFilter[i] = elastic.NewMatchQuery("brand_name", value)
		}
		matcher.Filter(elastic.NewBoolQuery().Should(brandFilter...))

	}

	if len(search.Data.Attributes.PRangeSlice) > 0 {
		priceFilter := elastic.NewRangeQuery("effective_price").Gte(search.Data.Attributes.PRangeSlice[0])
		if search.Data.Attributes.PRangeSlice[1] > 0 {
			priceFilter.Lte(search.Data.Attributes.PRangeSlice[1])
		}
		matcher.Filter(priceFilter)
	}

	var q elastic.Query
	q = matcher

	var discount = elastic.NewScript("doc['effective_price'].value / doc['normal_price'].value")
	var sorting []elastic.Sorter
	if search.Data.Attributes.Sort != "" {
		switch search.Data.Attributes.Sort {
		case SortCheap:
			sorting = append(sorting, elastic.NewFieldSort("effective_price").Asc())
		case SortExpensive:
			sorting = append(sorting, elastic.NewFieldSort("effective_price").Desc())
		case SortNew:
			sorting = append(sorting, elastic.NewFieldSort("created_time").Desc())
		case SortAlphabetUp:
			sorting = append(sorting, elastic.NewFieldSort("title.raw").Asc())
		case SortAlphabetDown:
			sorting = append(sorting, elastic.NewFieldSort("title.raw").Desc())
		case SortDiscountUp:
			sorting = append(sorting, elastic.NewScriptSort(discount, "number").Asc())
		case SortDiscountDown:
			sorting = append(sorting, elastic.NewScriptSort(discount, "number").Desc())
		case SortPopuler:
			sorting = append(sorting, elastic.NewFieldSort("energy").Desc())
		}
	}

	// set limit offset based on page number
	page, _ := strconv.Atoi(search.Data.Attributes.Page)
	perpage, _ := strconv.Atoi(search.Data.Attributes.PerPage)
	start_row := (page * perpage) - perpage

	brandAggr := elastic.NewTermsAggregation().
		Field("brand_id").
		SubAggregation(
			"brand_name",
			elastic.NewTopHitsAggregation().
				Size(1).
				FetchSourceContext(elastic.NewFetchSourceContext(true).Include("brand_name")),
		)

	source := elastic.NewSearchSource()
	ESresult, err := o.client.Search().
		SearchSource(source).
		Index(viper.GetString("elasticserver.index.products")).
		Type(viper.GetString("elasticserver.type")).
		SortBy(sorting...).
		Query(q).
		From(start_row).
		Size(perpage).
		Aggregation("brand", brandAggr).
		Aggregation("pricerange", elastic.NewStatsAggregation().Field("effective_price")).
		Do(ctx)

	if err != nil {
		return result, err
	}

	var products []model.Product

	if ESresult.Hits.TotalHits >= 1 {
		for _, v := range ESresult.Hits.Hits {
			x, _ := v.Source.MarshalJSON()
			var JsonMap map[string]interface{}
			_ = json.Unmarshal(x, &JsonMap)
			//doc := helper.ProductDataTypeJSONv3Compatability(JsonMap)
			products = append(products, model.Product{Attributes: JsonMap})
		}
	}

	additionalProds := 0
	if (start_row + len(products)) == int(ESresult.Hits.TotalHits) {
		count := perpage - len(products)
        maxNoStock := viper.GetInt("product.maximum_nostock_products")
		if count <= 0 || count > maxNoStock {
			count = maxNoStock
		}
		products, additionalProds, _ = _searchNostock(o.client, store_id, count, search, products)
	}

	if ESresult.Hits.TotalHits < 1 && additionalProds < 1 {
		if start_row == 0 {
			return result, errors.New("no products matched query")
		} else {
			return result, nil
		}
	}

	facetResults := model.ProdFacets{}
	b, found := ESresult.Aggregations.Terms("brand")
	if found {
		options := []model.ProdFacetInfo{}
		i := 0
		for _, v := range b.Buckets {
			if bn, found := v.Aggregations.TopHits("brand_name"); found {
				buf, _ := bn.Hits.Hits[0].Source.MarshalJSON()
				var x struct {
					Name string `json:"brand_name"`
				}
				json.Unmarshal(buf, &x)
				i++
				count := int(i)
				options = append(options, model.ProdFacetInfo{
					Key:   x.Name,
					Value: x.Name,
					Count: count,
				})
			}

		}
		facetResults[`brand`] = model.ProdFacet{
			ID:    `brand`,
			Title: `brand`,
			Type:  `list`,
			Data:  options,
		}
	}

	//for facet_id, facet_values := range response.FacetCounts {
	//	switch facet_id {
	//	case "facet_queries":
	//		facetResults = o.getQueryFacets(query_facets, facet_values.(map[string]interface{}))
	//	case "facet_fields":
	//		fieldFacetsResult = o.getFieldFacets(facet_values.(map[string]interface{}))
	//	}
	//}

	if priceStat, found := ESresult.Aggregations.Stats("pricerange"); found && priceStat.Min != nil && priceStat.Max != nil {
		options := []model.ProdFacetInfo{
			{
				Type: "effective_price",
				Key:  strconv.FormatFloat(*priceStat.Min, 'f', 0, 64) + `:` + strconv.FormatFloat(*priceStat.Max, 'f', 0, 64),
			},
		}
		facetResults[`effective_price`] = model.ProdFacet{
			ID:       `effective_price`,
			Title:    service.Translate("button_filter_price", lang, false),
			Type:     `range`,
			Currency: helper.GetCurrencyText(),
			Data:     options,
		}
	}

	subCategoriesIncluded := []model.DataIncludedStores{}
	_, subCategory, err := service.NewRedisHandler(component.RedisClient("master")).GetHyperCategories(store_id)

	if err != nil {
		return model.SearchResult{}, fmt.Errorf(err.Error())
	}

	for _, val := range subCategory[search.Data.Attributes.CategoryId] {
		subCategory := model.DataIncludedStores{
			Type: "sub_category",
			ID:   val["id"],
		}
		subCategory.Attributes.Title = val["name"]
		subCategory.Attributes.URL = helper.GetPCPURL(store_id, val["id"], host, isHTTPS)
		subCategory.Attributes.Code = helper.GetHyperCategoryCode(val["code"])
		subCategory.Attributes.Fullcode = val["code"]
		subCategory.Attributes.Count = "0"
		subCategory.Attributes.FanBgColor = ""
		subCategory.Attributes.FanTextColor = ""
		subCategoriesIncluded = append(subCategoriesIncluded, subCategory)
	}

	result.Count = int(ESresult.Hits.TotalHits) + additionalProds
	result.Items = products
	result.SubCategory = subCategoriesIncluded
	result.Facets = facetResults

	go updateOrInsertSearchTerm(search)
	return result, nil
}

func (o *SolrSearcher) getFieldFacets(rqf map[string]interface{}) model.ProdFacets {
	f := model.ProdFacets{}
	for field_name, field_stats := range rqf {
		list_values := field_stats.([]interface{})
		var (
			title string
			key   string
			value string
			count int
		)

		options := []model.ProdFacetInfo{}
		max := len(list_values)

		switch field_name {
		case "brand_id":
			title = "brand"
			for i := 0; i < max; i++ {
				if i%2 == 0 {
					fk, err := strconv.ParseFloat(list_values[i].(string), 64)
					if err == nil {
						key = strconv.Itoa(int(fk))
						value = func(i int) string {
							rc, err := o.fetcher.GetBrand(i)
							if err != nil {
								return ""
							}
							return rc.Brand
						}(int(fk))
					} else {
						key = list_values[i].(string)
						value = ""
					}
				} else {
					if len(value) == 0 {
						continue
					}
					count = int(list_values[i].(float64))
					options = append(options, model.ProdFacetInfo{
						Key:   value,
						Value: value,
						Count: count,
					})
				}
			}
		case "category_ids":
			continue

			title = "category"
			for i := 0; i < max; i++ {
				if i%2 == 0 {
					fk, err := strconv.ParseFloat(list_values[i].(string), 64)
					if err == nil {
						key = strconv.Itoa(int(fk))
						value = func(i int) string {
							rc, err := o.fetcher.GetCategory(i)
							if err != nil {
								return ""
							}
							return rc.Name
						}(int(fk))
					} else {
						key = list_values[i].(string)
						value = ""
					}
				} else {
					if len(value) == 0 {
						continue
					}
					count = int(list_values[i].(float64))
					options = append(options, model.ProdFacetInfo{
						Key:   key,
						Value: value,
						Count: count,
					})
				}
			}
		}

		if len(options) == 0 {
			continue
		}

		// change into brand name
		if field_name == "brand_id" {
			field_name = "brand"
		}

		f[field_name] = model.ProdFacet{
			ID:    field_name,
			Title: title,
			Type:  "list",
			Data:  options,
		}
	}
	return f
}

func (o *SolrSearcher) getQueryFacets(qf model.ProdFacets, rqf map[string]interface{}) model.ProdFacets {
	f := model.ProdFacets{}
	for range_id, query_facet := range qf {
		options := []model.ProdFacetInfo{}
		for _, fo := range query_facet.Data {
			field_name := fmt.Sprintf("%s:[%s]", range_id, fo.Key)
			if facet_count, ok := rqf[field_name]; ok {
				count := int(facet_count.(float64))
				if count == 0 {
					continue
				}
				options = append(options, model.ProdFacetInfo{
					Type:  range_id,
					Key:   fo.Key,
					Value: fo.Value,
					Count: count,
				})
			}
		}

		if len(options) == 0 {
			continue
		}

		f[range_id] = model.ProdFacet{
			ID:    range_id,
			Title: query_facet.Title,
			Type:  query_facet.Type,
			Data:  options,
		}
	}
	return f
}
