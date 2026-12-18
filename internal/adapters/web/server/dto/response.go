package dto

// SuccessResponse — типизированный ответ с данными. T — конкретный DTO.
type SuccessResponse[T any] struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    T      `json:"data"`
}

// MessageResponse — для эндпоинтов без полезной нагрузки (DELETE).
type MessageResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
}

// ErrorResponse — единый формат ошибок.
type ErrorResponse struct {
	Success bool   `json:"success"`
	Error   string `json:"error"`
}

// AuthResponse — ответ логина (поля совместимы с script.js).
type AuthResponse struct {
	Success  bool   `json:"success"`
	Message  string `json:"message,omitempty"`
	UserID   uint   `json:"user_id"`
	Login    string `json:"login"`
	IsAdmin  bool   `json:"is_admin"`
	Token    string `json:"token"`
	Redirect string `json:"redirect,omitempty"`
}

// RegisterResponse — ответ регистрации.
type RegisterResponse struct {
	Success bool   `json:"success"`
	Message string `json:"message"`
	UserID  uint   `json:"user_id"`
	Login   string `json:"login"`
	IsAdmin bool   `json:"is_admin"`
}