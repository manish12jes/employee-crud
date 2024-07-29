package model

type EmarsysRegisterContact struct {
	FirstName     string `json:"1,omitempty"`
	LastName      string `json:"2,omitempty"`
	Email         string `json:"3,omitempty"`
	Gender        string `json:"5,omitempty"`
	ContactStatus string `json:"32213,omitempty"`
	ContactSource string `json:"32212,omitempty"`
}
