package repository

import (
	"strconv"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
	"github.com/spf13/viper"
)

func GetCategory(con interface{}, store_id int, host, clientVersion string, isTLS bool) (*model.CategoryResponse, error) {
	esCon, _ := component.NewElastic(viper.GetString("elasticserver.server"))
	adapter := service.NewESHandler(esCon)

	params := map[string]string{
		"host": host,
		"tls":  "0",
	}
	if isTLS {
		params["tls"] = "1"
	}
	included_cp, cat_item_data, err := adapter.GetIncludedProductCategoryHomepage(store_id, 1, params, con, clientVersion, false)
	if err != nil {
		return nil, err
	}

	/*
		cats, sub_cats, err := service.NewRedisHandler(con.(*redis.Client)).GetHyperCategories(store_id)
		if err != nil {
			return nil, err
		}

		// loop parent categories
		parent_item_data := []model.ItemData{}
		included_data := []model.CategoryIncluded{}
		var idx int

		for _, v := range cats {
			fanBgColor, fanTextColor := helper.GetHyperFanBgColorAndTextColor(idx)

			item := model.ItemData{}
			item.Type = "category"
			item.ID = v["id"]

			// append the parent data
			parent_item_data = append(parent_item_data, item)

			included := model.CategoryIncluded{}
			included.Type = "category"
			included.ID = v["id"]
			included.Attributes.Title = v["name"]
			included.Attributes.URL = helper.GetPCPURL(store_id, v["id"], host, isTLS)
			included.Attributes.Code = helper.GetHyperCategoryCode(v["code"])
			included.Attributes.Fullcode = v["code"]
			included.Attributes.Count = "0"
			included.Attributes.FanBgColor = fanBgColor
			included.Attributes.FanTextColor = fanTextColor

			// check Relationship
			if _, ok := sub_cats[v["id"]]; ok {
				sl_subitem := []model.ItemData{}

				subitemAll := model.ItemData{}
				subitemAll.Type = "category"
				subitemAll.ID = "all-" + v["id"]

				sl_subitem = append(sl_subitem, subitemAll)

				for _, val := range sub_cats[v["id"]] {
					subitem := model.ItemData{}
					subitem.Type = "category"
					subitem.ID = val["id"]

					sl_subitem = append(sl_subitem, subitem)
				}

				included.Relationship = &model.SubCategory{
					SubCategories: &model.ItemDataCat{
						Data: &sl_subitem,
					},
				}

				includedAll := model.CategoryIncluded{}
				includedAll.Type = "category"
				includedAll.ID = "all-" + v["id"]
				includedAll.Attributes.Title = "Semua " + v["name"]
				includedAll.Attributes.URL = helper.GetPCPURL(store_id, v["id"], host, isTLS)
				includedAll.Attributes.Code = helper.GetHyperCategoryCode(v["code"])
				includedAll.Attributes.Fullcode = "SEMUA-" + v["code"]
				includedAll.Attributes.Count = "0"
				includedAll.Attributes.FanBgColor = ""
				includedAll.Attributes.FanTextColor = ""

				included_data = append(included_data, includedAll)
			}

			included_data = append(included_data, included)
			idx++
		}

		// loop the rest sub categories
		for _, v := range sub_cats {
			for _, val := range v {
				included := model.CategoryIncluded{}
				included.Type = "category"
				included.ID = val["id"]
				included.Attributes.Title = val["name"]
				included.Attributes.URL = helper.GetPCPURL(store_id, val["id"], host, isTLS)
				included.Attributes.Code = helper.GetHyperCategoryCode(val["code"])
				included.Attributes.Fullcode = val["code"]
				included.Attributes.Count = "0"
				included.Attributes.FanBgColor = ""
				included.Attributes.FanTextColor = ""

				included_data = append(included_data, included)
			}
		}
	*/

	// set the data into model
	out := &model.CategoryResponse{}
	out.Data.Type = "categories"
	out.Data.ID = strconv.Itoa(store_id)
	out.Data.Attributes.Title = "Categories List"
	out.Data.Relationships.ParentCategories.Data = cat_item_data
	out.Included = included_cp

	return out, nil
}
