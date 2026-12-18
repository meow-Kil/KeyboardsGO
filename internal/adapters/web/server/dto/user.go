package dto

type User struct {
	ID      uint   `json:"id"`
	Login   string `json:"login"`
	IsAdmin bool   `json:"is_admin"`
}