package helper

import (
	"crypto/sha512"
	"errors"
	"os"
	"strings"
)

const (
	// HashLength is the maximum number of hash length
	HashLength = 55
	// HashCount is the valid count for hash
	HashCount = 15
	// MinHashCount is the minimum allowed log2 number of iterations for password stretching.
	MinHashCount = 7
	// MaxHashCount is the maximum allowed log2 number of iterations for password stretching.
	MaxHashCount = 30
	// MMEncode is the corresponding mapping to the  base 64 character.
	MMEncode = "./0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
)

// Hash struct
type Hash struct {
	salt     string
	key      string
	pass     string
	err      error
	countLog int
}

// HashChecker return a hash that required for password matching
func HashChecker(hash string, param string) (result bool) {
	if len(hash) < HashCount {
		return false
	}
	switch hash[0:3] {
	case "$S$":
		h, err := NewHash(hash, param)
		if err != nil {
			return
		}
		pass := h.SHA512()

		if h.err != nil {
			return
		}

		return hash == pass
	default:
		return false
	}
}

// NewHash accept hash / salt and pass to generate a password
func NewHash(hash, pass string) (*Hash, error) {
	if len(pass) > 512 {
		return nil, errors.New("unable to generate new hash: over limit")
	}
	key := hash[:12]
	h := &Hash{
		pass:     pass,
		key:      key,
		salt:     key[4:12],
		countLog: strings.Index(MMEncode, string([]rune(key)[3])),
	}

	if h.countLog < MinHashCount || h.countLog > MaxHashCount {
		return nil, errors.New("countlog is not valid")
	}

	// Hashes must have an 8 character salt.
	if len(h.salt) != 8 {
		return nil, errors.New("salt is less than 8")
	}

	return h, nil
}

// limitBoundaries ensures that hashCount is within set bounds.
func limitBoundaries(hashCount int) int {
	if hashCount < MinHashCount {
		return MinHashCount
	} else if hashCount > MaxHashCount {
		return MaxHashCount
	}
	return hashCount
}

// CreateHash create a hash based on password parameter using SHA512 algorithm
func CreateHash(pass string) (string, error) {
	h, err := NewHash(saltGenerator(HashCount), pass)
	if err != nil {
		return "", err
	}
	return h.SHA512(), nil
}

// saltGenerator Generates a random base 64-encoded salt prefixed with settings for the hash.
func saltGenerator(hashLength int) (out string) {
	hashLength = limitBoundaries(hashLength)
	data := "$S$" + string(MMEncode[hashLength]) + mmRandom(6)
	return data
}

// baseEncode64 is an encodes bytes into printable base64.
func baseEncode64(input []byte) (out []byte) {
	count := len(input)
	i := 0
	for i < count {
		if i+2 >= len(input) {
			break
		}
		value := rune(input[i])
		out = append(out, MMEncode[value&0x3f])
		if i < count {
			value |= rune(input[i+1]) << 8
		}
		out = append(out, MMEncode[(value>>6)&0x3f])
		if i < count {
			value |= rune(input[i+2]) << 16
		}
		out = append(out, MMEncode[(value>>12)&0x3f])
		out = append(out, MMEncode[(value>>18)&0x3f])
		i += 3
	}
	return out
}

// SHA512 is an algorithm option for hash encoding
func (h *Hash) SHA512() string {
	var container []byte
	crypt := sha512.New()
	_, err := crypt.Write([]byte(h.salt + h.pass))
	if err != nil {
		h.err = err
	}
	container = crypt.Sum(nil)
	count := 1 << uint(h.countLog)
	for i := count; i > 0; i-- {
		crypt := sha512.New()
		_, err := crypt.Write([]byte(string(container) + h.pass))
		if err != nil {
			h.err = err
			return ""
		}
		container = crypt.Sum(nil)
	}
	output := h.key + string(baseEncode64(container))
	return output[:HashLength]
}

func mmRandom(length int) string {
	var container []byte
	r := RandomString(length)

	crypt := sha512.New()
	_, err := crypt.Write([]byte(r + string(os.Getpid())))
	if err != nil {
		return ""
	}

	container = crypt.Sum(nil)

	for i := length; i > 0; i-- {
		d := append(container[:], r[:]...)

		crypt := sha512.New()
		_, err := crypt.Write(d)
		if err != nil {
			return ""
		}
		container = crypt.Sum(nil)
	}

	return string(baseEncode64(container[:length]))
}

// Error return if any errors occurs
func (h *Hash) Error() string {
	return h.err.Error()
}
