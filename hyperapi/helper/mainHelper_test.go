package helper

import (
	"strings"
	"testing"

	"github.com/mataharimall/hyperapi/model"
	"github.com/spf13/viper"
)

func TestIsVersionLower(t *testing.T) {
	testdata := []struct {
		Version string
		Older   bool
	}{
		{"2.7.0", false},
		{"2.6.9", true},
		{"2.7.1", false},
	}
	for _, v := range testdata {
		isOlder, _ := IsVersionLower(v.Version, model.MINIMUM_VERSION_EXPRESS_STORE)
		if isOlder != v.Older {
			t.Error("Expect older ", v.Older)
		}
	}
}

func TestCalculateDeliveryCost(t *testing.T) {
	testdata := []struct {
		total           int64
		storeType       string
		expectation     bool
		expDeliveryCost int64
	}{
		{300000, "2", true, 0},
		{350000, "2", true, 0},
		{50000, "2", false, 13000},
		{200000, "1", true, 0},
		{350000, "1", true, 0},
		{50000, "1", false, 20000},
		{200000, "0", true, 0},
		{350000, "0", true, 0},
		{50000, "0", false, 20000},
	}
	myConfig := `{"checkout":{"review":{"delivery_cost_express":13000,
										"minimum_free_shipping_express":300000,
										"delivery_cost_nextday":20000,
										"minimum_free_shipping_nextday":200000,
										"delivery_cost":20000,
										"minimum_free_shipping":200000
										}}}`
	io := strings.NewReader(myConfig)
	viper.SetConfigType("json")
	err := viper.ReadConfig(io)
	if err != nil {
		t.Error(err)
	}

	for _, v := range testdata {
		d, bol := CalculateDeliveryCost(v.total, v.storeType, 0)
		if d != v.expDeliveryCost {
			t.Error("Unexpected delivery cost", d, "for", v.total)
		}
		if bol != v.expectation {
			t.Error("Somethings wrong", bol)
		}
	}
}
