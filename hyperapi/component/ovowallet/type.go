package ovo

// Client : Constructor for OVO Client/App
type Client struct {
	BaseURL    string
	APIKey     string
	AppID      string
	MID        string
	TID        string
	MerchantID string
	StoreCode  string
	LocaleID   string

	AccessToken         string
	RefreshToken        string
	Version             string
	TimeStamp           string
	PrivateKey          string
	ClientId            string
	ClientSecret        string
	ExternalId          string
	PartnerId           string
	DeviceId            string
	SignatureSymmetric  string // Use Symmetric for InitiatePayment, Balance Inquiry, Check Status, Account Binding, Account Unbinding
	SignatureAsymmetric string // Use Asymmetric for Token request
	Signature           string // Use Signature for Lookup, GenerateToken
}
