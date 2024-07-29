package controller

import (
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	repo "github.com/mataharimall/hyperapi/repository"
	"github.com/spf13/viper"
)

type SearchResponse struct {
	Meta struct {
		ProductCount string `json:"product_count"`
	} `json:"meta"`
	Data struct {
		ID            string                 `json:"id"`
		Type          string                 `json:"type"`
		Attributes    model.SearchAttributes `json:"attributes"`
		Relationships struct {
			Facets struct {
				Data []model.ItemData `json:"data"`
			} `json:"facets"`
			Products struct {
				Data []model.ItemData `json:"data"`
			} `json:"products"`
			SubCategories struct {
				Data []model.ItemData `json:"data"`
			} `json:"sub_categories"`
		} `json:"relationships"`
	} `json:"data"`
	Included []interface{} `json:"included"`
	Links    struct {
		Self string `json:"self"`
	} `json:"links"`
}

func Search(c echo.Context) error {
	store_id, err := strconv.Atoi(c.Param("store_id"))
	clientVersion, _ := c.Get("ClientVersion").(string)
	if err != nil || store_id < 1 {
		component.NewAppError(http.StatusBadRequest, "invalid parameter Store ID", c)
		return nil
	}

	var p model.SearchPayload
	if err := c.Bind(&p); err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	// add parameter terms and parent_category_id checking
	// this condition will distinguish whether PCP or product search
	if c.Param("parent_category_id") != "" {
		// for PCP
		category := c.Param("parent_category_id")
		if strings.Contains(category, `all-`){
			catSlice := strings.Split(category, "all-")
			category = catSlice[1]
		}
		parentcatmatch, _ := regexp.MatchString("^[0-9]+", category)
		parent_cat_id, err := strconv.Atoi(category)
		if err != nil || !parentcatmatch || parent_cat_id < 1 {
			component.NewAppError(http.StatusBadRequest, "invalid parameter Parent Category ID", c)
			return nil
		}

		p.Data.Attributes.ParentCategoryID = strconv.Itoa(parent_cat_id)
	} else {
		// for product search
		if len(p.Data.Attributes.Terms) == 0 {
			component.NewAppError(http.StatusBadRequest, "terms parameter is required", c)
			return nil
		}
	}

	page, err := strconv.Atoi(p.Data.Attributes.Page)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, "invalid parameter page", c)
		return nil
	}
	// set the default page
	if page < 1 {
		p.Data.Attributes.Page = "1"
	}

	perpage, err := strconv.Atoi(p.Data.Attributes.PerPage)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, "invalid parameter per_page", c)
		return nil
	}
	// set the default per page
	if perpage < 1 {
		p.Data.Attributes.PerPage = "10"
	}

	// check whether price range exists
	if p.Data.Attributes.PriceRange != "" {
		prange := strings.Split(p.Data.Attributes.PriceRange, "-")
		if len(prange) != 2 {
			component.NewAppError(http.StatusBadRequest, "invalid parameter pricerange", c)
			return nil
		}
		for _, v := range prange {
			val, _ := strconv.Atoi(v)

			p.Data.Attributes.PRangeSlice = append(p.Data.Attributes.PRangeSlice, val)
		}
	}

	p.Data.Attributes.StoreId = strconv.Itoa(store_id)

	fetcher, err := getProdAttrFetcher()
	if err != nil {
		fetcher = nil
	}
	esServer, _ := component.NewElastic(viper.GetString("elasticserver.server"))
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	adapter := repo.NewESSearcher(esServer, fetcher)
	result, err := adapter.Search(p, c.Request().Header.Get("Accept-Language"), clientVersion, c.Request().Host, c.IsTLS())
	if err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}

	attr := repo.GetCategoryNameAttributes(result, p)

	r := SearchResponse{}
	r.Links.Self = c.Request().URL.String()
	r.Meta.ProductCount = strconv.Itoa(result.Count)
	r.Data.ID = helper.RandomString(10)
	r.Data.Type = "search_result"
	r.Data.Attributes = attr

	var pr, pf, subCat []model.ItemData
	var pi []interface{}
	for _, prod := range result.Items {
		pr = append(pr, repo.ProductSimpleTransformer(prod))
		// silly convert from map to interface
		pi = append(pi, func(d interface{}) interface{} {
			return d
		}(repo.ProductCompactTransformer(prod, model.PROD_SRC_SOLR, c.Request().Host, c.IsTLS(), clientVersion)))
	}

/*	if len(result.Items) > 0 {
		categoryID, _ := strconv.Atoi(p.Data.Attributes.CategoryId)

		err = component.NewSuggestion().Write(&model.SuggestionPayload{
			Popularity: 1,
			Phrase:     p.Data.Attributes.Terms,
			Channel:    viper.GetString("suggestion.channel"),
			CategoryID: categoryID,
			StoreID:    store_id,
		})
	}
*/
	for _, field_facets := range result.Facets {
		effId := field_facets.ID
		if effId == "effective_price" {
			effId = "pricerange"
		}
		pi = append(pi, field_facets)
		pf = append(pf, model.ItemData{
			Type: "facet",
			ID:   effId,
		})
	}

	for _, subCats := range result.SubCategory {
		pi = append(pi, subCats)
		subCat = append(subCat, model.ItemData{
			Type: "sub_category",
			ID:   subCats.ID,
		})
	}

	r.Data.Relationships.Products.Data = pr
	r.Data.Relationships.Facets.Data = pf
	r.Data.Relationships.SubCategories.Data = subCat
	r.Included = pi

	c.JSON(http.StatusOK, r)
	return nil
}
