package domain

type Keyboard struct {
	Id         uint
	KeycapType string
	BaseType   string
	SwitchType string
	Color      string
}

type User struct {
	ID           uint
	Login        string
	PasswordHash string
	IsAdmin      bool
}

type KeycapType struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}