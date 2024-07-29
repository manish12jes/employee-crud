package ovo

import (
	"crypto"
	"crypto/hmac"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/sha512"
	"crypto/x509"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"strings"
)

const PrivateKey = `-----BEGIN RSA PRIVATE KEY----- MIIEowIBAAKCAQEAghghSSsbhCKBllAWbLmqdvqkg/b/yrRXE3PHzH2zkOVUgV/u YtmLAaMUOt4UGiBKQa4TcRPPf6ITQpHCrpgpCadQAvikTFF+BW7pBdSvfZQVsscf 9MGLFkz7+uQlcnrDotHjeQ1Ei4wWU/kqe5rLRJZMl2+91yxWeaLTgockF6Mb8XrR DI4DdaxBY0Lr0B20QqOFgM54ti1i628vAQGFFZPw2rgKufLOmRkJ9A8+vjVhXxC3 8sB2Is81okJcQKsLQZT4IqLxayF8jfr2j9mZtTCpoBdjQIVcbCbOFKtNN7c1j7wy c8T9lWPPY43vKzfNf73w9JzKLfH6M8LDfJFIzwIDAQABAoIBAAsi2aaTxBU5hvJB BMpl0kvBBNgvCpJlgZausIm2sOpUVzmD5robeSS4uwCXBg1+ehzJM+zYD0kTrKZk J9AeQlULN3QpqJbH2wvIBLZ1EFilln3pQbkH4EoWaPN/GB2GmLyVTu2LzzRK15Z0 m8hc5c2HOCM2c3+50eUzpPtlaheDxRP5STPZVVpz87UyK09FAstzGNYmzZ733lDV JoVGaa7hWTxzm4M4oxo2Bb06FSW2g3HKkqWC8PGBQ4nxDo7Xy3AkEYI3fGsYXbjC fn/xMly/ARFWM1sICJTHzNdpHPIBuYtRJ8bEgc1Pew8g+JfAA1BFCWvYqcwjxIr9 6+JEfsECgYEA3AQdKGGq2sSPghbBbeWMotXxzXtwxJjxFAvRR32riIiu/qdtoC29 rsBpjvSs4jFVd4II6cE7xy0xJLtOU6asNIfhJbL3k3/f+HCN2PzkHwsNHIG6Xb8v m9W+YCJudOmQJzfWUDcwfYk+uL0f6DnhGpazr5HkPmvicVzEsV3cRBECgYEAl18Q 8SwA8qwf18wCbVTgX/u2XD33lnabnz8a4F/5N4pKs7FKPDz7bgW4Jyik9+THZsrG zepw8wXxzNqyTLC0WmyyYLTNp1x7EUBfAM40QYjydXcbXrTti28OGAKTh/DB3OvO vl9uO+FfwWFXIdVK4Ie8JWsFrn5ciBM04aY4Ht8CgYBgeiVXCczj9YGAZ/4V9KzA 0tQfaNvAOditE6mHkeHgEx+5Zy25KZWdxZ4EI+KTpVJ2/zxtVGCkLHr6QnBMWi/1 MQhXgazyrwZFaQWqeuqFelEbiP9yEF4OFaJPgYmyFqExsVh3AFxxD/fDBpuxN4Aw
         
   KplMicruXFyFnUpbBG+MIQKBgGFZfmfcSO/IyuHaDmWKBJM2Kt2/7I8T0Jnl178d egXCJrDSAFAlV/42J2znstDKjYMKPjkH4YQp+owoyiqQKi1NYprXLLvJukwp/e9i rjDHhkcNRsjtyye1UHcYkREIQWV3Mgs1DIvuMcsIcyULK5CjOtlFru29znyk/Ylx gP45AoGBAIBkUjJo+xd7sNNhNCW07rUiAWegEHOIk5pWzwLDlY2AVK9/tlNBI6wD GWLT6L5B9reN+982tOEBAYlP/p2e+eUBy8BPgvqbsPD3yHD3pR8WibrNEVwGhL8P SC/C9azKvNlBsN1HRWdRrEN9Fx5Eu15XNBlKX1RIiHkv8iW1n6F9
-----END RSA PRIVATE KEY---- `
const PublicKey = `-----BEGIN RSA PUBLIC KEY----- MIIBCgKCAQEAghghSSsbhCKBllAWbLmqdvqkg/b/yrRXE3PHzH2zkOVUgV/uYtmL AaMUOt4UGiBKQa4TcRPPf6ITQpHCrpgpCadQAvikTFF+BW7pBdSvfZQVsscf9MGL Fkz7+uQlcnrDotHjeQ1Ei4wWU/kqe5rLRJZMl2+91yxWeaLTgockF6Mb8XrRDI4D daxBY0Lr0B20QqOFgM54ti1i628vAQGFFZPw2rgKufLOmRkJ9A8+vjVhXxC38sB2 Is81okJcQKsLQZT4IqLxayF8jfr2j9mZtTCpoBdjQIVcbCbOFKtNN7c1j7wyc8T9 lWPPY43vKzfNf73w9JzKLfH6M8LDfJFIzwIDAQAB
-----END RSA PUBLIC KEY----- `
const RawBody = `{"foo": "bar"}`

func Logic() {
	specs := Specs{
		ClientID:     "test",
		PrivateKey:   PrivateKey,
		PublicKey:    PublicKey,
		ClientSecret: "foo-bar",
		HTTPMethod:   "POST",
		URI:          "/foo/bar",
		RawBody:      []byte(RawBody),
		Timestamp:    "2022-03-10T04:02:11.108+07:00", AccessToken: "foobar",
	}
	AccessTokenSignature := "730f96f44e95c3b9fe7cb3ed94efa0cf8424813c0aa5974bd1c66ca0dcd00150107decca4de63b5b776cc7f7db25cf67ba70740438af76776bd15cba75e4 604ae9 7e8b27f8ce36b87ad34ae6eaf4c3390a80db7e353b8384c85d8bf95ff8095e183d45520d739e12228fdbdf673b361ab97ac6de1bd544fd9b850d3cb5f91e47d6d7 975565004d7551e23ca5bf42db9090e200f65789eaa74ff50ecb3a316786831d0f89e66230fcbd7e7195ba9b5f40f46b3b7001ab6b8f47d7be68656f5be0a8ff4a5 1bebb2c2741e997ca33adcec1ec58137af5a61b6234f7791399be6c1fcdfd1c2650a39d29ff8c38c6350754255b4970db1f44da43175798637b47784c"
	SymmetricSignature := "9b4ad98c7e4107ac7008576fb0347eb2369d540f929435a438d81094d4cb6b65348e06cb9af4660deb86a4508694f8431b30351e57f9874662e3740779fc dc4b "
	AsymmetricSignature := "533c8f937b285ac9d258f85b01d48ad8a1cf66d7418686dcd030bb6d6775bd88b0526d4abe92e8f3a2142efd8905e4fa77460a5affc064b57a3607dc6849d3fb3 b7895d425e027f01f43f067c8bfcd1c25a039d2d9d3a8f1df36ab9d2607778b6d1f846e2f3e606aa87c8eca9b1a6a4bd35b072ea7beb0ec80714594ade85eede49 92892eaaa1f3a46f48cd17f2b6e46753e76546fa39990e0f4e7a5f077f2586092af0bfbff38ceceebf7dfcafe2e1a8c3b3cca003d4802aebb1f659b40bab08f43aaa93 49df9d69e6c3e88cae7b5a1721bf1c06f9c081e10fe6f8ef087fd4e3e616a4ae35040612a4abdbda211f02a386d07a988906a06e2bd29c1722583f3"
	err := Validate(AccessTokenSignature, AccessToken, specs)
	if err != nil {
		println(err.Error())
	} else {
		println("Validation success.")
	}
	err = Validate(SymmetricSignature, Symmetric, specs)
	if err != nil {
		println(err.Error())
	} else {
		println("Validation success.")
	}
	err = Validate(AsymmetricSignature, Asymmetric, specs)
	if err != nil {
		println(err.Error())
	} else {
		println("Validation success.")

	}
}

type ValidationType string

const (
	AccessToken ValidationType = "access-token"
	Symmetric   ValidationType = "symmetric"
	Asymmetric  ValidationType = "asymmetric"
)

var (
	ErrInvalidHMAC    = errors.New("invalid HMAC")
	ErrInvalidValType = errors.New("invalid validation type")
)

type Specs struct {
	ClientID     string
	PrivateKey   string
	PublicKey    string
	ClientSecret string
	HTTPMethod   string
	URI          string
	RawBody      []byte
	Timestamp    string
	AccessToken  string
}

func Validate(signature string, valType ValidationType, specs Specs) error {
	switch valType {
	case AccessToken:
		return validateAccessTokenSignature(signature, specs)
	case Symmetric:
		return validateSymmetricSignature(signature, specs)
	case Asymmetric:
		return validateAsymmetricSignature(signature, specs)
	default:
		return ErrInvalidValType
	}
}

func validateAccessTokenSignature(signature string, specs Specs) error {
	data := fmt.Sprintf("%s|%s", specs.ClientID, specs.Timestamp)
	decodedSignature, err := hex.DecodeString(signature)
	if err != nil {
		return err
	}
	ok, err := SHA256WithRSAValidate(decodedSignature, []byte(specs.PublicKey), []byte(data))
	if err != nil {
		return err
	}
	if !ok {
		return ErrInvalidHMAC
	}
	return nil
}

func validateSymmetricSignature(signature string, specs Specs) error {
	transformedBody, err := transformBody(specs.RawBody)

	if err != nil {
		return err
	}
	data := fmt.Sprintf("%s:%s:%s:%s:%s", specs.HTTPMethod, specs.URI, specs.AccessToken, transformedBody, specs.Timestamp)
	ok := SHA512HMACValidate([]byte(data), []byte(signature), []byte(specs.ClientSecret))
	if !ok {
		return ErrInvalidHMAC
	}
	return nil
}

func validateAsymmetricSignature(signature string, specs Specs) error {
	transformedBody, err := transformBody(specs.RawBody)
	if err != nil {
		return err
	}
	data := fmt.Sprintf("%s:%s:%s:%s", specs.HTTPMethod, specs.URI, transformedBody, specs.Timestamp)
	decodedSignature, err := hex.DecodeString(signature)
	if err != nil {
		return err
	}
	ok, err := SHA256WithRSAValidate(decodedSignature, []byte(specs.PublicKey), []byte(data))
	if err != nil {
		return err
	}
	if !ok {
		return ErrInvalidHMAC
	}
	return nil
}

func transformBody(body []byte) (string, error) {
	sha256Body := sha256.Sum256(body)
	hexBody := hex.EncodeToString(sha256Body[:])
	finalBody := strings.ToLower(hexBody)
	return finalBody, nil
}

func SHA256WithRSAValidate(sig, pubPEM, data []byte) (bool, error) {
	hashed := sha256.Sum256(data)
	block, _ := pem.Decode(pubPEM)
	if block == nil {
		return false, errors.New("failed to decode public PEM")
	}
	pub, err := x509.ParsePKCS1PublicKey(block.Bytes)
	if err != nil {
		return false, err
	}
	err = rsa.VerifyPKCS1v15(pub, crypto.SHA256, hashed[:], sig)
	if err != nil {
		//if errors.As(err, &rsa.ErrVerification) {
		//	return false, nil
		//}

		return false, err
	}
	return true, nil
}

func SHA512HMACValidate(message, messageMAC, key []byte) bool {
	mac := hmac.New(sha512.New, key)
	mac.Write(message)
	expectedMAC := mac.Sum(nil)
	expectedMacEncoded := hex.EncodeToString(expectedMAC)
	return hmac.Equal(messageMAC, []byte(expectedMacEncoded))
}
