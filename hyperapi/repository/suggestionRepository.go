package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"sort"
	"strconv"
	"strings"

	"github.com/mataharimall/hyperapi/component"
	"github.com/mataharimall/hyperapi/helper"
	"github.com/mataharimall/hyperapi/model"
	"github.com/mataharimall/hyperapi/service"
	"github.com/olivere/elastic"
	"github.com/spf13/viper"
)

type (
	// SuggestionTransform struct
	SuggestionTransform struct{}

	// SuggestionTransformer interface
	SuggestionTransformer interface {
		Transform(url, params string, data url.Values) (response model.SuggestionTransform, err error)
	}

	Suggestion struct {
		Index string
		Type string
		Client elastic.Client

	}
)

// NewSuggestionTransformer returns a Value representing a pointer to a new zero value
// for the specified type. That is, the returned Value's Type is PtrTo(SuggestionTransform).
func NewSuggestionTransformer() SuggestionTransformer {
	return new(SuggestionTransform)
}

// Transform get suggestion and if return empty response it will write suggestion
func (s *SuggestionTransform) Transform(url, params string, data url.Values) (results model.SuggestionTransform, err error) {
	res := model.SuggestionTransform{}
	var dataByte []byte

	sid := data.Get("s")
	storeID, _ := strconv.Atoi(sid)

	data.Set("ch", viper.GetString("suggestion.channel"))
	data.Set("n", viper.GetString("suggestion.num_items"))

	dataByte, err = component.NewSuggestion().Read(params, data)
	if err != nil || len(dataByte) == 0 {
		return results, err
	}

	sr := new(model.SuggestionResponse)
	if err = json.Unmarshal(dataByte, sr); err != nil {
		return results, err
	}

	for _, v := range sr.Data.Product {
		products := &model.ProductTransform{
			ID:    strconv.Itoa(v.ID),
			Title: strings.ToUpper(v.Title),
			Image: v.Image,
		}
		products.Pricing.Currency = helper.GetCurrencyText()
		products.Pricing.BasePrice = strconv.FormatFloat(v.NormalPrice, 'f', 2, 64)
		products.Pricing.EffectivePrice = strconv.FormatFloat(v.SalePrice, 'f', 2, 64)
		products.Pricing.Discount = strconv.FormatFloat(helper.GetDiscount(v.NormalPrice, v.SalePrice), 'f', 0, 64)
		res.Products = append(res.Products, products)
	}
	for i, v := range sr.Data.Category {
		categoryPCPUrl := helper.GetPCPURL(storeID, strconv.Itoa(v.ID), url, false)
		fanBgColor, fanTextColor := helper.GetHyperFanBgColorAndTextColor(i)
		category := &model.CategoryTransform{
			ID:           strconv.Itoa(v.ID),
			Title:        v.Name,
			URL:          categoryPCPUrl,
			Code:         helper.GetHyperCategoryCode(v.Code),
			Fullcode:     v.Code,
			Count:        strconv.Itoa(v.Count),
			FanBgColor:   fanBgColor,
			FanTextColor: fanTextColor,
		}
		res.Categories = append(res.Categories, category)
	}
	for i, v := range sr.Data.Term {
		term := &model.TermTransform{
			ID:          strconv.Itoa(i),
			Phrase:      v.Phrase,
			Category:    "0",
			Channel:     viper.GetString("suggestion.channel"),
			Store:       sid,
			Popularity:  v.Popularity,
			LastUpdated: v.LastUpdated,
		}
		res.Terms = append(res.Terms, term)
	}

	res.ID = helper.GenUniqueTimeString()
	return res, nil
}

func NewSuggestions(client elastic.Client) *Suggestion {
	return &Suggestion {
		Index: viper.GetString("suggestion.index"),
		Type: viper.GetString("suggestion.type"),
		Client: client,
	}
}
func (s *Suggestion) SearchSuggestions(params string, data url.Values) (model.SuggestionTransform, error) {
	response := model.SuggestionTransform{}
	termTransform := []*model.TermTransform{}
	client := s.Client
	term := strings.TrimSpace(params)
	size := viper.GetString("suggestion.num_items")
	sizeInt, _ := strconv.Atoi(size)
	suggester := elastic.NewCompletionSuggester("search_suggest").Field("term").Text(term).
	Size(sizeInt)
	searchResult, err := client.Search().Index(s.Index).Type(s.Type).
		Suggester(suggester).
		Do(context.Background())

	if err != nil {
		return response, err
	}
	sid := data.Get("s")
	lenTerm := len(strings.Fields(term))
	for _, suggestions := range searchResult.Suggest["search_suggest"] {
		for _, suggestion := range suggestions.Options {
			var source map[string]interface{}
			json.Unmarshal(*suggestion.Source, &source)
			wc := int(source["word_count"].(float64))
			// Allow max words in response only t+2
			if wc < (lenTerm+2) {
				termTransform = append(termTransform, &model.TermTransform {
					ID: source["id"].(string),
					Phrase:  suggestion.Text,
					Popularity: int64(source["popularity"].(float64)),
					WordCount: wc,
					Store: sid,
					Channel: "search_suggest",
				})
			}
		}
	}
	sortTermsByPopularity(termTransform)
	response.Terms = termTransform
	response.ID = helper.GenUniqueTimeString()
	response.Limit = size
	return response, nil
}

func sortTermsByPopularity(terms []*model.TermTransform) {
	sort.Slice(terms, func(i, j int) bool {
		var sortByPopularity, sortByWordCount, sortBylength bool
		sortByPopularity = (terms[i].Popularity > terms[j].Popularity)
		if terms[i].Popularity == terms[j].Popularity {
			sortByWordCount = terms[i].WordCount < terms[j].WordCount
			if sortByWordCount{
				return sortByWordCount
			}
		}
		if (terms[i].Popularity == terms[j].Popularity) && (terms[i].WordCount == terms[j].WordCount) {
			sortBylength = len(terms[i].Phrase) < len(terms[j].Phrase)
			return sortBylength
		}
		return sortByPopularity
	})
}

func updateOrInsertSearchTerm(s model.SearchPayload) error {
	term := strings.TrimSpace(s.Data.Attributes.Terms)
	if term == "" {
		return nil
	}
	es, err := component.NewElastic(viper.GetString("elasticserver.server"))
	if err != nil {
		fmt.Println("Error in elasticsearch initialize : ", err)
		return nil
	}
	sg := NewSuggestions(*es)

	dbHandler := service.NewDBHandler()
	termSuggestion, err := dbHandler.UpdateOrInsertSearchTerm(s.Data.Attributes.TermId, s.Data.Attributes.Terms)
	if err != nil {
		fmt.Println("Error in mysql : ", err)
		return nil
	}
	esData := model.STEsJson {}
	esData.Id = termSuggestion.Id
	esData.Popularity = termSuggestion.Popularity
	esData.Term.Input = []string{termSuggestion.Phrase}
	esData.WordCount = termSuggestion.WordCount
	client := sg.Client
	_, err = client.Index().Index(sg.Index).Type(sg.Type).Id(esData.Id).BodyJson(esData).Do(context.Background())
	if err != nil {
		fmt.Println("Error whlile adding suggestion to elastic : ", err)
		return nil
	}
	return nil
}