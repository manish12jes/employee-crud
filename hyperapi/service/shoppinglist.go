package service

import (
	"errors"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/jinzhu/gorm"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	config "github.com/spf13/viper"
)

func (this *DBHandler) ShoppinglistCreate(p *model.Shoppinglist) (*model.Shoppinglist, error) {
	ctx := "ShoppinglistCreate"

	_sqlx := `SELECT
                count(id) AS num
            FROM hyper_shopping_lists WHERE hyper_store_id = ? AND customer_id = ? AND caption = ? AND is_default = ?`
	var num int
	if err := this.DB(false).Raw(_sqlx, p.StoreID, p.CustomerID, p.Title, `0`).Row().Scan(&num); err != nil {
		return nil, errors.New("error get info Shoppinglist")
	}
	if num > 0 {
		return nil, errors.New("shopping list  '" + p.Title + "' already exists")
	}

	tx := this.DB(true).Begin()
	_sql := `INSERT INTO hyper_shopping_lists
                   (caption, hyper_store_id, customer_id, created_time, is_default)
               VALUES
                   (?, ?, ?, ?, ?)`

	var e error
	e = tx.Exec(_sql, p.Title, p.StoreID, p.CustomerID, time.Now().Format("2006-01-02 15:04:05"), `0`).Error
	if e != nil {
		helper.Log(helper.InfoLevelLog, e.Error(), ctx, p.Title)
		tx.Rollback()
		return nil, e
	}
	tx.Commit()

	var shoplistID string
	_sqls := `SELECT id FROM hyper_shopping_lists WHERE customer_id = ? ORDER BY id DESC LIMIT 1`
	if err := this.DB(false).Raw(_sqls, p.CustomerID).Row().Scan(&shoplistID); err != nil {
		return nil, errors.New("error get latest shoppinglist")
	}
	p.ID = shoplistID

	return p, nil
}

/**
 * IsOwnShoppinglist check if given user id and shopping list id is corrected
 * @param {string} suid             user id in string
 * @return {status} shoppinglist_id shopping list id
 */
func (this *DBHandler) IsOwnShoppinglist(suid, shoppinglist_id string) (status bool) {
	ctx := "IsOwnShoppinglist"

	_sql := `SELECT
                count(id) AS num
            FROM hyper_shopping_lists WHERE id = ? AND customer_id = ?`
	var num int
	if err := this.DB(false).Raw(_sql, shoppinglist_id, suid).Row().Scan(&num); err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, shoppinglist_id)
		return false
	}
	if num < 1 {
		return false
	}
	return true
}

/**
 * IsInShoppinglist
 */
func (this *DBHandler) IsInShoppinglist(suid, storeID, productID string) (status bool) {
	ctx := "IsInShoppinglist"

	_sql := `SELECT
                count(b.id) AS total
            FROM hyper_shopping_lists a
						LEFT JOIN hyper_shopping_list_details b ON a.id=b.hyper_shopping_list_id
						WHERE a.hyper_store_id = ? AND a.customer_id = ? AND b.product_variant_id=?`
	var num int
	if err := this.DB(false).Raw(_sql, storeID, suid, productID).Row().Scan(&num); err != nil {
		helper.Log(helper.InfoLevelLog, err.Error(), ctx, storeID)
		return false
	}
	if num > 0 {
		return true
	}
	return false
}

/**
 * ShoppinglistDelete
 */
func (this *DBHandler) ShoppinglistDelete(suid, shoppinglist_id string) error {
	status := this.IsOwnShoppinglist(suid, shoppinglist_id)
	if status == false {
		err := errors.New("Shopping list can not be removed.")
		return err
	}

	tx := this.DB(true).Begin()

	var is_default string
	if e := tx.Raw(`SELECT is_default FROM hyper_shopping_lists WHERE id = ? AND customer_id = ?`, shoppinglist_id, suid).Row().Scan(&is_default); e != nil {
		tx.Rollback()
		return errors.New("failed get hyper_shopping_list_details")
	}

	if is_default == `1` { // Do not remove default shopping list
		return errors.New("Shopping list can't be removed.")
	}

	if e := tx.Exec(`DELETE FROM hyper_shopping_list_details WHERE hyper_shopping_list_id = ?`, shoppinglist_id).Error; e != nil {
		tx.Rollback()
		return errors.New("failed to remove the shopping list id.")
	}

	dbResult := tx.Exec(`DELETE FROM hyper_shopping_lists WHERE id = ? AND customer_id = ? AND is_default = "0"`, shoppinglist_id, suid)
	if dbResult.Error != nil {
		tx.Rollback()
		return errors.New("failed to remove the shopping list id.")
	}

	tx.Commit()

	if dbResult.RowsAffected == 0 {
		return errors.New(`No shopping list was removed.`)
	}

	return nil
}

/**
 * ShoppinglistUpdate
 */
func (this *DBHandler) ShoppinglistUpdate(suid, shoppinglist_id, title string) error {
	status := this.IsOwnShoppinglist(suid, shoppinglist_id)
	if status == false {
		return errors.New("user_id '" + suid + "' is not owner for shoppinglist_id '" + shoppinglist_id + "'")
	}

	tx := this.DB(true).Begin()
	_sql := `UPDATE hyper_shopping_lists SET caption = ? WHERE id = ? AND customer_id = ? AND is_default = "0"`
	dbResult := tx.Exec(_sql, title, shoppinglist_id, suid)
	if dbResult.Error != nil {
		tx.Rollback()
		return dbResult.Error
	}

	if dbResult.RowsAffected == 0 {
		tx.Rollback()
		return errors.New(`No shopping list was updated.`)
	}

	tx.Commit()
	return nil
}

func (this *DBHandler) ShoppinglistGetByStoreId(suid, storeID string) ([]model.ShoppinglistRows, error) {
	ShoppinglistRows := []model.ShoppinglistRows{}

	_sql := `SELECT id, caption, is_default FROM hyper_shopping_lists WHERE customer_id = ? AND hyper_store_id = ?`

	rows, err := this.DB(false).Raw(_sql, suid, storeID).Rows()
	if err != nil {
		return ShoppinglistRows, errors.New("failed get shoppinglist data")
	}
	defer rows.Close()

	var id, title, is_default string

	default_shopping_lists := config.GetStringMapString("default_shopping_lists")

	for rows.Next() {
		if err := rows.Scan(&id, &title, &is_default); err != nil {
			return ShoppinglistRows, errors.New("failed get shoppinglist data")
		}

		if is_default == `1` { // Delete already existed shopping lists from the list
			titleTemp := title
			title = default_shopping_lists[titleTemp]
			delete(default_shopping_lists, titleTemp)
		}

		totalItem := this.getTotalItemShoppinglist(id)
		ShoppinglistRow := model.ShoppinglistRows{
			ID:         id,
			Title:      title,
			TotalItems: totalItem,
			Default:    is_default,
		}
		ShoppinglistRows = append(ShoppinglistRows, ShoppinglistRow)
	}

	for i, v := range default_shopping_lists { // Append missing default shopping lists
		ShoppinglistRow := model.ShoppinglistRows{
			ID:         suid + `_` + storeID + `_` + i,
			Title:      v,
			TotalItems: `0`,
			Default:    `1`,
		}
		ShoppinglistRows = append(ShoppinglistRows, ShoppinglistRow)
	}

	return ShoppinglistRows, nil

}

func (this *DBHandler) getTotalItemShoppinglist(id string) string {
	_sqlx := `SELECT
                count(id) AS num
            FROM hyper_shopping_list_details WHERE hyper_shopping_list_id = ?`
	var num string
	this.DB(false).Raw(_sqlx, id).Row().Scan(&num)
	return num
}

func (this *DBHandler) ShoppinglistAddProduct(adapter model.ProdSrcAdapter, p *model.ShoppinglistProduct) (*model.ShoppinglistProduct, error) {
	ctx := "ShoppinglistAddProduct"

	var id, store_id string

	productIdInt, err := strconv.Atoi(p.ProductID)
	if err != nil {
		return nil, errors.New("Invalid product")
	}

	prod, err := adapter.GetByID(productIdInt)
	if err != nil {
		return nil, errors.New("Error get info product variant")
	}

	productStoreId := prod.Attributes[`store_id`].(string)

	if strings.Contains(p.ShoppinglistID, `_`) { // In case of pseudo ID for default shopping list
		regex := regexp.MustCompile(`(^[0-9]+)_([0-9]+)_([0-9]+)$`)
		regexResult := regex.FindStringSubmatch(p.ShoppinglistID)
		if len(regexResult) == 4 {
			defaultShoppingListCustomerId := regexResult[1]
			store_id = regexResult[2]
			defaultShoppingListId := regexResult[3]

			if defaultShoppingListCustomerId != p.CustomerID {
				return nil, errors.New(`Invalid shoppinglist`)
			}

			if productStoreId != store_id {
				return nil, errors.New("Product not found in store")
			}

			id, _ = _getDefaultShoppingList(this.DB(true), defaultShoppingListId, store_id, p.CustomerID, true)
			if id == `` {
				return nil, errors.New(`couldn't get or insert default shopping list`)
			}

			p.ShoppinglistID = id // Update shopping list id with real ID

		} else {
			return nil, errors.New(`Shopping list is not in correct format.`)
		}

	} else { // Normal shopping list ID
		var _sqlx string
		_sqlx = `SELECT id, hyper_store_id FROM hyper_shopping_lists WHERE id = ? AND customer_id = ?`
		if err := this.DB(false).Raw(_sqlx, p.ShoppinglistID, p.CustomerID).Row().Scan(&id, &store_id); err != nil {
			return nil, errors.New("error get info shoppinglist")
		}
		if id < `1` {
			return nil, errors.New("Invalid shoppinglist")
		}

		if productStoreId != store_id {
			return nil, errors.New("Product not found in store")
		}
	}

	_sqlx3 := `SELECT
                count(id) AS num
            FROM hyper_shopping_list_details WHERE hyper_shopping_list_id = ? AND product_variant_id = ?`
	var num3 int
	if err := this.DB(false).Raw(_sqlx3, p.ShoppinglistID, p.ProductID).Row().Scan(&num3); err != nil {
		return nil, errors.New("error get info hyper_shopping_list_details")
	}
	if num3 > 0 {
		return nil, errors.New("Product already exist in shoppinglist")
	}

	tx := this.DB(true).Begin()
	_sql := `INSERT INTO hyper_shopping_list_details (hyper_shopping_list_id, product_variant_id) VALUES (?, ?)`

	var e error
	e = tx.Exec(_sql, p.ShoppinglistID, p.ProductID).Error
	if e != nil {
		helper.Log(helper.InfoLevelLog, e.Error(), ctx, p.ShoppinglistID)
		tx.Rollback()
		return nil, e
	}
	tx.Commit()

	return p, nil
}

func (this *DBHandler) ShoppinglistDeleteProduct(p *model.ShoppinglistProduct) (*model.ShoppinglistProduct, error) {
	ctx := "ShoppinglistDeleteProduct"
	_sqlx := `SELECT
                count(id) AS num
            FROM hyper_shopping_lists WHERE id = ? AND customer_id = ?`
	var num int
	if err := this.DB(false).Raw(_sqlx, p.ShoppinglistID, p.CustomerID).Row().Scan(&num); err != nil {
		return nil, errors.New("error get info shoppinglist")
	}
	if num < 1 {
		return nil, errors.New("Invalid shoppinglist")
	}

	_sqlx2 := `SELECT
                count(id) AS num
            FROM hyper_shopping_list_details WHERE hyper_shopping_list_id = ? AND product_variant_id = ?`
	var num2 int
	if err := this.DB(false).Raw(_sqlx2, p.ShoppinglistID, p.ProductID).Row().Scan(&num2); err != nil {
		return nil, errors.New("Error in getting shopping list")
	}
	if num2 < 1 {
		return nil, errors.New("Product not found in shopping list")
	}

	tx := this.DB(true).Begin()
	_sql := `DELETE FROM  hyper_shopping_list_details WHERE hyper_shopping_list_id = ? AND product_variant_id  = ?`

	var e error
	e = tx.Exec(_sql, p.ShoppinglistID, p.ProductID).Error
	if e != nil {
		helper.Log(helper.InfoLevelLog, e.Error(), ctx, p.ShoppinglistID)
		tx.Rollback()
		return nil, e
	}
	tx.Commit()

	return p, nil
}

func (this *DBHandler) ShoppinglistGetDetail(adapter model.ProdSrcAdapter, suid string, ShoppinglistID string) ([]model.DataIncludedShoppinglistDetailByIDAttribute, string, string, string, error) {
	ShoppinglistRows := []model.DataIncludedShoppinglistDetailByIDAttribute{}
	var num int
	var caption string
	var is_default string = `0`

	if strings.Contains(ShoppinglistID, `_`) {
		is_default = `1`
		// In case of pseudo ID for default shopping list
		regex := regexp.MustCompile(`(^[0-9]+)_([0-9]+)_([0-9]+)$`)
		regexResult := regex.FindStringSubmatch(ShoppinglistID)
		if len(regexResult) == 4 {
			defaultShoppingListCustomerId := regexResult[1]
			defaultShoppingListStoreId := regexResult[2]
			defaultShoppingListId := regexResult[3]

			if defaultShoppingListCustomerId != suid {
				return nil, "", ShoppinglistID, is_default, errors.New(`Invalid shoppinglist`)
			}

			var tempShoppinglistID string
			tempShoppinglistID, caption = _getDefaultShoppingList(this.DB(true), defaultShoppingListId, defaultShoppingListStoreId, defaultShoppingListCustomerId, false)
			if caption == `` && tempShoppinglistID == `` {
				return nil, "", ShoppinglistID, is_default, errors.New(`Couldn't get or insert default shopping list from DB.`)
			} else if tempShoppinglistID != `` {
				ShoppinglistID = tempShoppinglistID
			}
		} else {
			return nil, "", ShoppinglistID, is_default, errors.New(`Shopping list id is not in correct format.`)
		}
	} else {
		_sql := `SELECT id, caption, is_default FROM hyper_shopping_lists WHERE customer_id = ? AND id = ?`
		if err := this.DB(false).Raw(_sql, suid, ShoppinglistID).Row().Scan(&num, &caption, &is_default); err != nil {
			return nil, "", ShoppinglistID, is_default, errors.New("failed get shoppinglist data")
		}
		if num < 1 {
			return nil, "", ShoppinglistID, is_default, errors.New("Invalid shopping list")
		}

		if is_default == `1` { // Get default shopping list title from config
			caption = _getDefaultShoppingListTitle(caption)
		}
	}

	_sql2 := `SELECT product_variant_id  FROM hyper_shopping_list_details WHERE hyper_shopping_list_id = ?`
	rows, err := this.DB(false).Raw(_sql2, ShoppinglistID).Rows()
	if err != nil {
		return ShoppinglistRows, "", ShoppinglistID, is_default, errors.New("failed get shoppinglist detail data")
	}
	defer rows.Close()

	var ProductVariantID int

	for rows.Next() {
		if err := rows.Scan(&ProductVariantID); err != nil {
			return ShoppinglistRows, caption, ShoppinglistID, is_default, errors.New("failed get product detail")
		}
		prod, err := adapter.GetByID(ProductVariantID)
		if err == nil {
			bp, _ := strconv.ParseFloat(prod.Attributes["normal_price"].(string), 64)
			sp, found := prod.Attributes["effective_price"].(float64)
			if !found {
				sp, _ = strconv.ParseFloat(prod.Attributes["effective_price"].(string), 64)
			}
			dc := helper.GetDiscount(bp, sp)
			ShoppinglistRow := model.DataIncludedShoppinglistDetailByIDAttribute{
				ID:           strconv.Itoa(ProductVariantID),
				Title:        prod.Get("title"),
				ThumbnailUrl: prod.GetThumbnail(),
				Pricing: struct {
					Currency       string `json:"currency"`
					BasePrice      string `json:"base_price"`
					Discount       string `json:"discount"`
					EffectivePrice string `json:"effective_price"`
				}{
					Currency:       helper.GetCurrencyText(),
					BasePrice:      helper.FloatToString(bp, 2),
					EffectivePrice: helper.FloatToString(sp, 2),
					Discount:       helper.FloatToString(dc, 2),
				},
				StockAvailable: helper.FloatToString(prod.Get("stock_available").(float64), 0),
				Flash:	GetFlashDetail(prod.Attributes),
			}
			ShoppinglistRows = append(ShoppinglistRows, ShoppinglistRow)
		}
	}

	return ShoppinglistRows, caption, ShoppinglistID, is_default, nil
}

func (this *DBHandler) GetStoreByShoppinglistID(ShoppinglistID string) (string, string, error) {
	var StoreID, StoreName string
	_sql3 := `SELECT a.id, a.name FROM stores a LEFT JOIN hyper_shopping_lists b ON b.hyper_store_id = a.id WHERE b.id = ? AND master_store_type_id = ?`
	if err := this.DB(false).Raw(_sql3, ShoppinglistID, model.MASTER_STORE_TYPE_HYPER).Row().Scan(&StoreID, &StoreName); err != nil {
		return "", "", errors.New("failed to get store ")
	}

	return StoreID, StoreName, nil
}

/**
Helper function to find default shopping list on hyper_shopping_lists table and if doesn't exists insert it
*/
func _getDefaultShoppingList(dbw *gorm.DB, shoppingListId, storeId, customerId string, insert bool) (realId, title string) {

	title = _getDefaultShoppingListTitle(shoppingListId)

	if title == `` { // If title is empty it means that this default shopping list is not defined in the config
		return
	}

	transaction := dbw.Begin()

	// First check if default shopping list already exists in the DB
	transaction.Raw(`SELECT id FROM hyper_shopping_lists WHERE caption = ? AND customer_id = ? AND hyper_store_id = ? AND is_default = ?`, shoppingListId, customerId, storeId, `1`).Row().Scan(&realId)

	if realId == `` && insert { // If default shopping list doesn't exists in the DB then insert it
		dbResult := transaction.Exec(`INSERT INTO hyper_shopping_lists (caption, hyper_store_id, customer_id, created_time, is_default)
               				VALUES (?, ?, ?, ?, ?)`, shoppingListId, storeId, customerId, time.Now().Format("2006-01-02 15:04:05"), `1`)
		if dbResult.Error != nil {
			transaction.Rollback()
			return
		}

		transaction.Raw(`SELECT LAST_INSERT_ID()`).Row().Scan(&realId)
	}

	transaction.Commit()

	return
}

func _getDefaultShoppingListTitle(shoppingListId string) (title string) {
	default_shopping_lists := config.GetStringMapString("default_shopping_lists")
	if val, ok := default_shopping_lists[shoppingListId]; ok {
		title = val
	}

	return
}
