package component

import (
	config "github.com/spf13/viper"
	"github.com/vanng822/go-solr/solr"
)

var solrClient = make(map[string]*solr.SolrInterface)

func SolrClient(core string) *solr.SolrInterface {
	if core == "" {
		core = `products`
	}

	if val, ok := solrClient[core]; ok {
		return val
	}

	host := config.GetString("solr.host")
	con, err := solr.NewSolrInterface(host, core)
	if err != nil {
		panic(err) //temporarily
	}
	solrClient[core] = con

	return con
}
