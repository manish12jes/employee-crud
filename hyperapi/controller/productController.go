package controller

import (
	"fmt"
	"net/http"
	"strconv"

	"github.com/spf13/cast"

	"github.com/labstack/echo"
	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	repo "github.com/mataharimall/hyperapi/repository"
	"github.com/mataharimall/hyperapi/service"
	config "github.com/spf13/viper"
)

func GetProductByID(c echo.Context) error {

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		component.NewAppError(http.StatusBadRequest, "invalid parameter ID", c)
		return nil
	}

	adapter, err := service.GetProdSrcAdapter()
	if err != nil {
		component.NewAppError(http.StatusInternalServerError, err.Error(), c)
		return nil
	}

	doc, err := adapter.GetByID(id)
	if err != nil {
		component.NewAppError(http.StatusNotFound, fmt.Sprintf("product id:%d could not be found", id), c)
		return nil
	}
	pdpRes := populatePDPResponse(doc, model.PROD_SRC_FILE, adapter, c)
	userId := c.Get("UID").(string)
	go repo.AddToCustomerRecentlyViewed(doc.Get(`id`).(string), userId, pdpRes.Data.Attributes.StoreId)
	// Limit dipalying heiglights to 10 heiglights on product page
	highlights := pdpRes.Data.Attributes.Properties.([]interface{})
	l := config.GetInt("product.product_highlight_limit")
	if len(highlights) > l {
		highlights = highlights[0:l]
	}
	pdpRes.Data.Attributes.Properties = highlights
	c.JSON(http.StatusOK, pdpRes)
	return nil
}

func GetProductByUPC(c echo.Context) error {
	upc := c.Param("upc")
	store_id := c.Param("store_id")

	adapter, err := service.GetProdSrcAdapter()
	if err != nil {
		component.NewAppError(http.StatusInternalServerError, err.Error(), c)
		return nil
	}

	doc, err := adapter.GetByUPC(upc, store_id)
	if err != nil {
		component.NewAppError(http.StatusNotFound, fmt.Sprintf("product upc:%s could not be found", upc), c)
		return nil
	}
	c.JSON(http.StatusOK, populatePDPResponse(doc, model.PROD_SRC_ES, adapter, c))
	return nil
}

func populatePDPResponse(prod model.Product, source string, src model.ProdSrcAdapter, c echo.Context) repo.PDPResponse {

	fetcher, err := getProdAttrFetcher()
	if err == nil {
		prod.AttrFetcher = fetcher
	}

	userId := c.Get("UID").(string)
	deviceId := c.Get("DeviceID").(string)
	clientVersion, _ := c.Get("ClientVersion").(string)
	pdp := repo.PDPResponse{}
	pdp.Links.Self = c.Request().URL.String()
	pdp.Data = repo.ProductExtensiveTransformer(prod, source, userId, deviceId, clientVersion)

	variants := repo.VariantExtensiveTransformer(prod, src, clientVersion)
	installmentsProduct := repo.InstallmentProductExtensiveTransformer(prod, source, userId)

	pdp.Included = append(variants, installmentsProduct...)
	return pdp
}

func getProdAttrFetcher() (model.ProdAttrFetcher, error) {
	var (
		adapter_type string      = config.GetString("product.fetcher")
		adapter_con  interface{} = nil
	)

	if adapter_type == model.PROD_ATTR_FETCHER_REDIS {
		adapter_con = component.RedisClient("master")
	}

	return repo.NewProdAttrFetcher(adapter_type, adapter_con)

}

func GetRelatedProducts(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	clientVersion, _ := c.Get("ClientVersion").(string)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, "invalid parameter ID", c)
		return nil
	}

	adapter, err := service.GetProdSrcAdapter()
	if err != nil {
		component.NewAppError(http.StatusInternalServerError, err.Error(), c)
		return nil
	}

	productDocument, err := adapter.GetByID(id)

	if err != nil {
		component.NewAppError(http.StatusNotFound, fmt.Sprintf("product id:%d could not be found", id), c)
		return nil
	}

	product := productDocument.Attributes
	storeId := cast.ToInt(product["store_id"])
	brandId := cast.ToInt(product["brand_id"])
	cats := product["category_ids"].([]interface{})

	getMax := config.GetString("product.maximum_related_products")
	max, _ := strconv.Atoi(getMax)
	HostUrl := helper.GetHostUrl(c)
	SelfUrl := c.Request().URL.String()

	ret, err := adapter.GetRelatedProducts(id, storeId, brandId, max, HostUrl, SelfUrl, clientVersion, cats)

	c.JSON(http.StatusOK, ret)
	return nil
}

func GetProductsByBannerID(c echo.Context) error {

	clientVersion, _ := c.Get("ClientVersion").(string)
	store_id, err := strconv.Atoi(c.Param("store_id"))
	if err != nil {
		component.NewAppError(http.StatusBadRequest, "invalid parameter Store ID", c)
		return nil
	}

	banner_id, err := strconv.Atoi(c.Param("banner_id"))
	if err != nil {
		component.NewAppError(http.StatusBadRequest, "invalid parameter Banner ID", c)
		return nil
	}

	var p model.SearchPayload
	if err := c.Bind(&p); err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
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

	sort := string(p.Data.Attributes.Sort)
	HostUrl := helper.GetHostUrl(c)
	SelfUrl := helper.GetSelfLink(c)

	response, err := repo.GetProductsBanner(banner_id, store_id, page, perpage, sort, HostUrl, SelfUrl, clientVersion)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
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

func GetFlashSaleProducts(c echo.Context) error {
	storeId := c.Param("store_id")
	flashId := c.Param("id")
	if storeId == `` {
		component.NewAppError(http.StatusBadRequest, "invalid parameter Store ID", c)
		return nil
	}
	if flashId == `` {
		component.NewAppError(http.StatusBadRequest, "invalid parameter flashId", c)
		return nil
	}

	var p model.SearchPayload
	if err := c.Bind(&p); err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	pageStr := p.Data.Attributes.Page
	page, err := strconv.Atoi(pageStr)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, "invalid parameter page", c)
		return nil
	}
	// set the default page
	if page < 1 {
		p.Data.Attributes.Page = "1"
	}
	perpageStr := p.Data.Attributes.PerPage
	if perpageStr == `` {
		component.NewAppError(http.StatusBadRequest, "invalid parameter per_page", c)
		return nil
	}
	response, err := repo.GetFlashSaleProducts(flashId, storeId, pageStr, perpageStr, c.Request().Host, c.IsTLS())
	if err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func GetTopSaleProducts(c echo.Context) error {
	storeId := c.Param("store_id")
	if storeId == `` {
		component.NewAppError(http.StatusBadRequest, "invalid parameter Store ID", c)
		return nil
	}

	var p model.SearchPayload
	if err := c.Bind(&p); err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId == `` {
		glossaryId = `id`
	}
	pageStr := p.Data.Attributes.Page
	page, err := strconv.Atoi(pageStr)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, "invalid parameter page", c)
		return nil
	}
	// set the default page
	if page < 1 {
		p.Data.Attributes.Page = "1"
	}
	perpageStr := p.Data.Attributes.PerPage
	if perpageStr == `` {
		component.NewAppError(http.StatusBadRequest, "invalid parameter per_page", c)
		return nil
	}
	response, err := repo.TopSaleProducts(storeId, glossaryId, pageStr, perpageStr, c.Request().Host, c.IsTLS())
	if err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}


func GetVendorProducts(c echo.Context) error {
	storeId := c.Param("store_id")
	if storeId == `` {
		component.NewAppError(http.StatusBadRequest, "invalid parameter Store ID", c)
		return nil
	}
	vendorId := c.Param("vendor_id")
	if vendorId == `` {
		component.NewAppError(http.StatusBadRequest, "invalid parameter vendor ID", c)
		return nil
	}

	var p model.SearchPayload
	if err := c.Bind(&p); err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	pageStr := p.Data.Attributes.Page
	page, err := strconv.Atoi(pageStr)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, "invalid parameter page", c)
		return nil
	}
	// set the default page
	if page < 1 {
		p.Data.Attributes.Page = "1"
	}
	perpageStr := p.Data.Attributes.PerPage
	if perpageStr == `` {
		component.NewAppError(http.StatusBadRequest, "invalid parameter per_page", c)
		return nil
	}
	response, err := repo.VendorProducts(vendorId, storeId, pageStr, perpageStr, c.Request().Host, c.IsTLS())
	if err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}

	c.JSON(http.StatusOK, response)
	return nil
}

func GetDailyRecommendedProducts(c echo.Context) error {
	storeId := c.Param("store_id")
	if storeId == `` {
		component.NewAppError(http.StatusBadRequest, "invalid parameter Store ID", c)
		return nil
	}

	var p model.SearchPayload
	if err := c.Bind(&p); err != nil {
		component.NewAppError(422, err.Error(), c)
		return nil
	}
	glossaryId := c.Request().Header.Get("Accept-Language")
	if glossaryId == `` {
		glossaryId = `id`
	}
	pageStr := p.Data.Attributes.Page
	page, err := strconv.Atoi(pageStr)
	if err != nil {
		component.NewAppError(http.StatusBadRequest, "invalid parameter page", c)
		return nil
	}
	// set the default page
	if page < 1 {
		p.Data.Attributes.Page = "1"
	}
	perpageStr := p.Data.Attributes.PerPage
	if perpageStr == `` {
		component.NewAppError(http.StatusBadRequest, "invalid parameter per_page", c)
		return nil
	}
	response, err := repo.DailyRecommendedProducts(storeId, glossaryId, pageStr, perpageStr, c.Request().Host, c.IsTLS())
	if err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	c.JSON(http.StatusOK, response)
	return nil
}

func RecentlyViewProducts(c echo.Context) error {
	storeId := c.Param("store_id")
	if storeId == `` {
		component.NewAppError(http.StatusBadRequest, "invalid parameter Store ID", c)
		return nil
	}
	userId := c.Get("UID").(string)
	response, err := repo.RecentlyViewedProducts(storeId, userId, c.Request().Host, c.IsTLS())
	if err != nil {
		component.NewAppError(http.StatusBadRequest, err.Error(), c)
		return nil
	}
	c.JSON(http.StatusOK, response)
	return nil
}


