package models

type Errors struct {
	Type    string
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Description   string `json:"description"`
}
