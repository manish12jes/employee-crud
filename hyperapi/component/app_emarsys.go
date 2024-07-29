package component

import (
	"bytes"
	"crypto/sha1"
	b64 "encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"strings"
	"time"

	config "github.com/spf13/viper"
)

type (
	Emarsys interface {
		Read(prefix string, request map[string]string) (byteData []byte, err error)
		Write(prefix string, queryString string, payload interface{}) error
	}
	emarsys struct{}
)

func NewEmarsys() Emarsys {
	return new(emarsys)
}

func (s *emarsys) Read(prefix string, request map[string]string) (byteData []byte, err error) {
	url := config.GetString("suggestion.url") + "/" + prefix

	queries := []string{}
	for i, v := range request {
		queries = append(queries, i+"="+v)
	}
	query := strings.Join(queries, "&")
	if len(query) > 0 {
		url += "?" + query
	}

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

func (s *emarsys) Write(prefix string, queryString string, payload interface{}) error {
	var timestamp = time.Now().Format(time.RFC3339)
	url := config.GetString("emarsys.url") + prefix + queryString
	nonce := config.GetString("emarsys.nonce")

	text := (nonce + timestamp + config.GetString("emarsys.secret_key"))
	h := sha1.New()
	h.Write([]byte(text))
	sha1 := hex.EncodeToString(h.Sum(nil))

	passwordDigest := b64.StdEncoding.EncodeToString([]byte(sha1))

	jsonStr, err := json.Marshal(payload)
	fmt.Println(bytes.NewBuffer(jsonStr))
	if err != nil {
		return err
	}

	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(jsonStr))
	header := string(" UsernameToken Username=\"" + config.GetString("emarsys.username") + "\",PasswordDigest=\"" + passwordDigest + "\",Nonce=\"" + nonce + "\",Created=\"" + timestamp + "\"")

	req.Header.Set("X-WSSE", header)
	req.Header.Set("Content-Type", "application/json")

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
