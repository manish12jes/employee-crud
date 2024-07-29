package model

const (
	PULSA_NOMINAL_ATTRID       = "115"
	DIGITAL_PRODUCT_TYPE_PULSA = "PULSA"
	DIGITAL_DELIVERY_TYPE      = "api"
)

type PulsaSKUInfo struct {
	Title           string                      `json:"title"`
	StoreID         string                      `json:"store_id"`
	ProductID       string                      `json:"product_id"`
	Images          []string                    `json:"images"`
	Prefix          string                      `json:"prefix"`
	ProductVariants map[string]PulsaVariantInfo `json:"product_variants"`
	ProductSKU      string                      `json:"product_sku"`
	StoreImage      string                      `json:"store_image"`
	StoreName       string                      `json:"store_name"`
	StoreURL        string                      `json:"store_url"`
	StoreSKU        string                      `json:"store_sku"`
}

type PulsaVariantInfo struct {
	EffectivePrice string `json:"effective_price"`
	PriceTag       string `json:"price_string"`
	PulsaValue     string `json:"pulsa_value"`
	PulsaVoucher   string `json:"pulsa_voucher"`
	VariantID      string `json:"variant_id"`
	VariantSKU     string `json:"variant_sku"`
}
