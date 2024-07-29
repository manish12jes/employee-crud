package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/mataharimall/hyperapi/model"
)


func (db *DBHandler) UpdateOrInsertSearchTerm(id, term string) (model.TermsSuggestion, error){
	idInt, _ := strconv.ParseInt(id, 10, 64)
	term = strings.TrimSpace(term)
	var _sql string
	var popularity int64
	termSuggestion := model.TermsSuggestion{}
	isUpdate := false
	if idInt == 0 {
		var idx int64
		_sql = "SELECT id from searchable_terms where term = ?"
		_ = db.DB(false).Raw(_sql, term).Row().Scan(&idx)
		if idx > 0 {
			isUpdate = true
			idInt = idx
		}
	}
	if isUpdate || idInt > 0 {
		_sql := "UPDATE searchable_terms set popularity = popularity + 1 where id = ? "
		_, err := db.DB(true).DB().Exec(_sql, idInt)
		if err != nil {
			fmt.Println("Error in update : ", err)
			return termSuggestion, err
		}
		_sql = "SELECT popularity from searchable_terms where id = ?"
		err = db.DB(false).Raw(_sql, idInt).Row().Scan(&popularity)
		if err != nil {
			return termSuggestion, err
		}
	}else{
		_sql = "INSERT into searchable_terms (term, popularity, fg_active, created_at, updated_at) VALUES (?,?,?,?,?)"
		res, err := db.DB(true).DB().Exec(_sql, term, 1, 1, time.Now(), time.Now())
		if err != nil {
			return termSuggestion, err
		}
		idInt, _ = res.LastInsertId()
	}
	if popularity == 0 {
		popularity = 1
	}
	termSuggestion.Id = strconv.FormatInt(idInt, 10)
	termSuggestion.Phrase = term
	termSuggestion.Popularity = popularity
	termSuggestion.WordCount = len(strings.Fields(term))
	return termSuggestion, nil
}