package component

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/mataharimall/hyperapi/model"
	config "github.com/spf13/viper"
)

var netClient = &http.Client{
	Timeout: time.Second * 10,
}

type (
	// Suggestion interface
	Suggestion interface {
		Read(prefix string, request url.Values) (byteData []byte, err error)
		Write(request *model.SuggestionPayload) error
	}
	suggest struct{}
)

// NewSuggestion returns a Value representing a pointer to a new zero value
// for the specified type. That is, the returned Value's Type is PtrTo(suggest).
func NewSuggestion() Suggestion {
	return new(suggest)
}

func (s *suggest) Read(prefix string, request url.Values) (byteData []byte, err error) {
	url := config.GetString("suggestion.url") + "/" + prefix

	queries := []string{}
	for i, v := range request {
		queries = append(queries, i+"="+v[0])
	}

	query := strings.Join(queries, "&")

	if len(query) > 0 {
		url += "?" + query
	}
	fmt.Println(url)

	req, err := http.NewRequest("GET", url, nil)
	req.Header.Set("Content-Type", "application/vnd.api+json")

	resp, err := netClient.Do(req)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()
	byteData, err = ioutil.ReadAll(resp.Body)
	return
}

func (s *suggest) Write(dat *model.SuggestionPayload) error {
	jsonStr, err := json.Marshal(dat)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("PUT", config.GetString("suggestion.url"), bytes.NewBuffer(jsonStr))
	req.Header.Set("Content-Type", "application/vnd.api+json")

	resp, err := netClient.Do(req)
	if err != nil {
		return err
	}

	defer resp.Body.Close()
	byteData, err := ioutil.ReadAll(resp.Body)

	if resp.StatusCode != 200 {
		return errors.New(string(byteData))
	}
	return nil
}
