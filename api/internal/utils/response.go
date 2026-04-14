package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
)

// SuccessResponse estructura para respuestas exitosas
type SuccessResponse struct {
	Success bool        `json:"success"`
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// ErrorDetail estructura para errores detallados
type ErrorDetail struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

// ErrorResponse estructura para respuestas de error
type ErrorResponse struct {
	Success bool        `json:"success"`
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Error   interface{} `json:"error,omitempty"`
}
type Errors struct {
	ErrorApp    bool
	Status      int    `json:"status"`
	Message     string `json:"message"`
	Description string `json:"description"`
}

// Función para devolver respuestas en JSON
func JSONResponse(status int, success bool, message string, data interface{}) []byte {
	response := SuccessResponse{
		Success: success,
		Status:  status,
		Message: message,
		Data:    data,
	}
	jsonData, _ := json.Marshal(response)
	return jsonData
}

// Función para devolver errores en JSON
func JSONErrorResponse(status int, message string, errorDetails []ErrorDetail) []byte {
	response := ErrorResponse{
		Success: false,
		Status:  status,
		Message: message,
		Error:   errorDetails,
	}
	jsonData, _ := json.Marshal(response)
	return jsonData
}

// Función para devolver errores en JSON
func JSONError(status int, message string, errorDetails Errors) []byte {
	response := ErrorResponse{
		Success: false,
		Status:  status,
		Message: message,
		Error:   errorDetails,
	}
	jsonData, _ := json.Marshal(response)
	return jsonData
}

// función: Parsear JSON desde el request
func ParseJSONRequest(w http.ResponseWriter, r *http.Request, v interface{}) error {
	decoder := json.NewDecoder(r.Body)
	err := decoder.Decode(v)
	if err != nil {
		// Respuesta de error si el JSON no es válido
		http.Error(w, string(JSONErrorResponse(http.StatusBadRequest, "JSON inválido", []ErrorDetail{
			{Field: "body", Message: "No se pudo leer el JSON correctamente"},
		})), http.StatusBadRequest)
		return err
	}
	return nil
}

func ParseUintParam(param string) (uint, error) {
	parsed, err := strconv.ParseUint(param, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("valor inválido: %v", err)
	}
	return uint(parsed), nil
}

func WriteJSONError(w http.ResponseWriter, status int, message string, details []ErrorDetail) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(JSONErrorResponse(status, message, details))
}

func IsValidEmail(email string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)
	return re.MatchString(email)
}

// nuevo
func RespondJSON(w http.ResponseWriter, status int, message string, payload interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(JSONResponse(status, true, message, payload))
}

func RespondError(w http.ResponseWriter, status int, message, description string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	var errors = []ErrorDetail{{Message: description}}
	w.Write(JSONErrorResponse(status, message, errors))
}

func RespondErrorList(w http.ResponseWriter, status int, message string, description []ErrorDetail) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	w.Write(JSONErrorResponse(status, message, description))
}
