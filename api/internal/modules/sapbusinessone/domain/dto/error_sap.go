package dto

// Definir la estructura del mensaje
type Message struct {
	Lang  string `json:"lang"`
	Value string `json:"value"`
}

// Definir la estructura de error
type Error struct {
	Code    int     `json:"code"`
	Message Message `json:"message"`
}

// Definir la estructura completa de la respuesta de error
type ErrorResponse struct {
	Error Error `json:"error"`
}
