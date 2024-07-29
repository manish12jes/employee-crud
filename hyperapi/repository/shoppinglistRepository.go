package repository

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
)

type ShoppinglistParams struct {
	Data struct {
		Attributes struct {
			Title   string `json:"title"`
			StoreID string `json:"store_id"`
		} `json:"attributes"`
	} `json:"data"`
}

type ShoppinglistProductParams struct {
	Data struct {
		Attributes struct {
			ShoppinglistID string `json:"shoppinglist_id"`
			ProductID      string `json:"product_id"`
		} `json:"attributes"`
	} `json:"data"`
}

func (params ShoppinglistParams) ShoppinglistCreate(hosturl, suid string) (*model.ShoppinglistDetailByID, error) {
	uid, _ := strconv.Atoi(suid)
	if uid == 1 {
		return nil, errors.New("please login to continue")
	}

	IsHyperStore := service.NewDBHandler().IsHyperStore(params.Data.Attributes.StoreID)
	if IsHyperStore == false {
		return nil, errors.New("store_id '" + params.Data.Attributes.StoreID + "' is not hyper store")
	}

	_, err := service.NewDBHandler().GetCustomerById(uid)
	if err != nil {
		return nil, errors.New("Customer is Not Found.")
	}

	failed_response := "Uncomplete parameters."

	if strings.TrimSpace(params.Data.Attributes.Title) == "" {
		return nil, errors.New(failed_response + " - title is invalid.")
	}

	if strings.TrimSpace(params.Data.Attributes.StoreID) == "" {
		return nil, errors.New(failed_response + " - store id is invalid.")
	}

	data := &model.Shoppinglist{
		Title:      params.Data.Attributes.Title,
		CustomerID: suid,
		StoreID:    params.Data.Attributes.StoreID,
	}
	data, e := service.NewDBHandler().ShoppinglistCreate(data)
	if e != nil {
		return nil, errors.New(e.Error())
	}
	ShoppinglistID := data.ID
	response, e := ShoppinglistGetDetail(hosturl, suid, ShoppinglistID)
	if e != nil {
		return nil, errors.New(e.Error())
	}

	return response, nil
}

func ShoppinglistDelete(suid string, shoppinglist_id string) (*model.SuccessResponse, error) {
	uid, _ := strconv.Atoi(suid)
	if uid == 1 {
		return nil, errors.New("please login to continue")
	}

	e := service.NewDBHandler().ShoppinglistDelete(suid, shoppinglist_id)
	if e != nil {
		return nil, errors.New(e.Error())
	}
	response := &model.SuccessResponse{}
	response.Data.Type = "success"
	response.Data.ID = shoppinglist_id
	response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
	response.Data.Attributes.Title = "Success"
	response.Data.Attributes.Message = "Shopping List Deleted."

	return response, nil

}

func (params ShoppinglistParams) ShoppinglistUpdate(suid string, shoppinglist_id string) (*model.SuccessResponse, error) {
	uid, _ := strconv.Atoi(suid)
	if uid == 1 {
		return nil, errors.New("please login to continue")
	}
	failed_response := "Uncomplete parameters."
	if strings.TrimSpace(params.Data.Attributes.Title) == "" {
		return nil, errors.New(failed_response + " - title is invalid.")
	}
	e := service.NewDBHandler().ShoppinglistUpdate(suid, shoppinglist_id, params.Data.Attributes.Title)
	if e != nil {
		return nil, errors.New(e.Error())
	}
	response := &model.SuccessResponse{}
	response.Data.Type = "success"
	response.Data.ID = shoppinglist_id
	response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
	response.Data.Attributes.Title = "Success"
	response.Data.Attributes.Message = "Shopping List Updated."

	return response, nil

}

func ShoppinglistGet(hosturl, suid, storeID string) (*model.ShoppinglistByStore, error) {
	uid, _ := strconv.Atoi(suid)
	if uid == 1 {
		return nil, errors.New("please login to continue")
	}

	timeID := int(time.Now().Unix())
	response := &model.ShoppinglistByStore{}
	response.Data.Type = "shopping_list"
	response.Data.ID = strconv.Itoa(timeID)
	storeName, _, err := service.NewDBHandler().GetStoreNameById(storeID)
	if err != nil {
		return nil, errors.New(err.Error())
	}
	response.Data.Attributes.Title = "Shopping List"
	response.Data.Attributes.StoreID = storeID
	response.Data.Attributes.StoreName = storeName
	rows, err := service.NewDBHandler().ShoppinglistGetByStoreId(suid, storeID)
	if err != nil {
		return nil, errors.New(err.Error())
	}
	response.Data.Relationships.ListShopping.Data = ShoppinglistDataTransformer(rows)
	response.Included = ShoppinglistIncludedDataTransformer(hosturl, rows)

	return response, nil
}

func ShoppinglistDataTransformer(rows []model.ShoppinglistRows) []model.ItemData {
	var rsX []model.ItemData
	for _, v := range rows {
		x := model.ItemData{
			Type: "shopping",
			ID:   v.ID,
		}
		rsX = append(rsX, x)
	}
	return rsX
}

func ShoppinglistIncludedDataTransformer(hosturl string, rows []model.ShoppinglistRows) []model.DataIncludedShoppinglistByStore {
	var rsX []model.DataIncludedShoppinglistByStore
	for _, v := range rows {
		x := model.DataIncludedShoppinglistByStore{
			Type: "shopping",
			ID:   v.ID,
			Attributes: model.ShoppinglistRows{
				Title:      v.Title,
				Url:        hosturl + "/shoppinglist/detail/" + v.ID,
				TotalItems: v.TotalItems,
				Default:    v.Default,
			},
		}
		rsX = append(rsX, x)
	}
	return rsX
}

func ShoppinglistDataProductTransformer(rows []model.DataIncludedShoppinglistDetailByIDAttribute) []model.ItemData {
	var rsX []model.ItemData
	for _, v := range rows {
		x := model.ItemData{
			Type: "product",
			ID:   v.ID,
		}
		rsX = append(rsX, x)
	}
	return rsX
}

func ShoppinglistProductIncludedDataTransformer(hosturl string, rows []model.DataIncludedShoppinglistDetailByIDAttribute) []model.DataIncludedShoppinglistDetailByID {
	var rsX []model.DataIncludedShoppinglistDetailByID
	for _, v := range rows {
		x := model.DataIncludedShoppinglistDetailByID{
			Type:       "product",
			ID:         v.ID,
			Attributes: v,
		}
		x.Links.Self = hosturl + "/products/id/" + v.ID
		rsX = append(rsX, x)
	}
	return rsX
}

func ShoppinglistGetDetail(hosturl, suid, shoppinglistID string) (*model.ShoppinglistDetailByID, error) {
	uid, _ := strconv.Atoi(suid)
	if uid == 1 {
		return nil, errors.New("please login to continue")
	}

	response := &model.ShoppinglistDetailByID{}
	response.Data.Type = "shopping"
	response.Data.ID = shoppinglistID

	adapter, err := service.GetProdSrcAdapter()
	if err != nil {
		return nil, errors.New("failed get product source adapter")
	}

	var (
		rows               []model.DataIncludedShoppinglistDetailByIDAttribute
		caption, isDefault string
		StoreID, StoreName string
	)

	if !strings.Contains(shoppinglistID, `_`) { //[]model.DataIncludedShoppinglistDetailByIDAttribute, string, string, string, error
		rows, caption, shoppinglistID, isDefault, err = service.NewDBHandler().ShoppinglistGetDetail(adapter, suid, shoppinglistID)
		if err != nil {
			return nil, errors.New(err.Error())
		}

		StoreID, StoreName, err = service.NewDBHandler().GetStoreByShoppinglistID(shoppinglistID)
		if err != nil {
			return nil, errors.New(err.Error())
		}
	}

	response.Data.Attributes.ID = shoppinglistID
	response.Data.Attributes.Title = caption
	response.Data.Attributes.Items = strconv.Itoa(len(rows))
	response.Data.Attributes.StoreID = StoreID
	response.Data.Attributes.StoreName = StoreName
	response.Data.Attributes.Default = isDefault
	if len(rows) > 0 {
		response.Data.Relationships.Product.Data = ShoppinglistDataProductTransformer(rows)
		response.Included = ShoppinglistProductIncludedDataTransformer(hosturl, rows)
	} else {
		response.Data.Relationships.Product.Data = make([]model.ItemData, 0)
		response.Included = make([]model.DataIncludedShoppinglistDetailByID, 0)
	}
	return response, nil
}

func (params ShoppinglistProductParams) ShoppinglistAddProduct(suid string) (*model.SuccessResponse, error) {
	uid, _ := strconv.Atoi(suid)
	if uid == 1 {
		return nil, errors.New("please login to continue")
	}

	failed_response := "Uncomplete parameters."

	if strings.TrimSpace(params.Data.Attributes.ShoppinglistID) == "" {
		return nil, errors.New(failed_response + " - shoppinglist_id is invalid.")
	}

	if strings.TrimSpace(params.Data.Attributes.ProductID) == "" {
		return nil, errors.New(failed_response + " - product_id is invalid.")
	}

	data := &model.ShoppinglistProduct{
		ShoppinglistID: params.Data.Attributes.ShoppinglistID,
		ProductID:      params.Data.Attributes.ProductID,
		CustomerID:     suid,
	}

	adapter, err := service.GetProdSrcAdapter()
	if err != nil {
		return nil, errors.New("failed get product source adapter")
	}

	data, e := service.NewDBHandler().ShoppinglistAddProduct(adapter, data)
	if e != nil {
		return nil, errors.New(e.Error())
	}
	response := &model.SuccessResponse{}
	response.Data.Type = "success"
	response.Data.ID = data.ShoppinglistID
	response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
	response.Data.Attributes.Title = "Success"
	response.Data.Attributes.Message = "Product Success Added to Shopping List."

	return response, nil

}

func (params ShoppinglistProductParams) ShoppinglistDeleteProduct(suid string) (*model.SuccessResponse, error) {
	uid, _ := strconv.Atoi(suid)
	if uid == 1 {
		return nil, errors.New("please login to continue")
	}

	failed_response := "Uncomplete parameters."

	if strings.TrimSpace(params.Data.Attributes.ShoppinglistID) == "" {
		return nil, errors.New(failed_response + " - shoppinglist_id is invalid.")
	}

	if strings.TrimSpace(params.Data.Attributes.ProductID) == "" {
		return nil, errors.New(failed_response + " - product_id is invalid.")
	}

	data := &model.ShoppinglistProduct{
		ShoppinglistID: params.Data.Attributes.ShoppinglistID,
		ProductID:      params.Data.Attributes.ProductID,
		CustomerID:     suid,
	}
	_, e := service.NewDBHandler().ShoppinglistDeleteProduct(data)
	if e != nil {
		return nil, errors.New(e.Error())
	}
	response := &model.SuccessResponse{}
	response.Data.Type = "success"
	response.Data.ID = params.Data.Attributes.ShoppinglistID
	response.Data.Attributes.Status = strconv.Itoa(http.StatusOK)
	response.Data.Attributes.Title = "Success"
	response.Data.Attributes.Message = "Product succes removed from List."

	return response, nil

}
