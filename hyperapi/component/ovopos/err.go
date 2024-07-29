package ovo

import (
    "errors"
)

//TErr : Translate OVO related error message
func TErr(keyword, locale string) error {

    v, ok := ErrMessage[keyword][locale]
    if ok {
        return errors.New(v)
    }
    v, ok = ErrMessage[keyword]["en"] // fallback to english
    if ok {
        return errors.New(v)
    }

    return errors.New("Unknown OVO Service error")
}
