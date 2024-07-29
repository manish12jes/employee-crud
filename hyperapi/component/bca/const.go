package bca

type (
	BalanceType string
	GrantType   string
)

const (
	GrantTypeAuthCode     GrantType = "authorization_code"
	GrantTypeRefreshToken GrantType = "refresh_token"
)
