package helper

import (
	"fmt"
	"testing"
)

func TestCreateHash(t *testing.T) {
	rand := RandomString(7)

	val, err := CreateHash(rand)
	fmt.Println(val)
	if err != nil {
		t.Error(err)
	}

}

func TestHashChecker(t *testing.T) {
	rand := RandomString(510)
	hash, err := CreateHash(rand)
	if err != nil {
		t.Error(err)
	}

	if !HashChecker(hash, rand) {
		t.Error(err)
	}
}
