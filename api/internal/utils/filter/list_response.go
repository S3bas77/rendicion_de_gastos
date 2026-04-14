package filter

import (
	"encoding/json"
	"net/http"
)

// ListResponse estructura estandarizada para respuestas paginadas
type ListResponse struct {
	Success  bool        `json:"success"`
	Message  string      `json:"message"`
	Data     interface{} `json:"data"`
	Page     int         `json:"page"`
	PageSize int         `json:"pageSize"`
	Total    int64       `json:"total"`
	Status   int         `json:"status"`
}

// RespondList envía una respuesta paginada
func RespondList(w http.ResponseWriter, data interface{}, page, pageSize int, total int64) {
	response := ListResponse{
		Success:  true,
		Message:  "Listado exitoso",
		Data:     data,
		Page:     page,
		PageSize: pageSize,
		Total:    total,
		Status:   http.StatusOK,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(response)
}
