package usecase

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/infrastructure/repository"
	"GoTest/internal/utils"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

// ParametroService define la interfaz del servicio
type ParametroService interface {
	GetAllParametros(w http.ResponseWriter, r *http.Request)
	GetParametrosById(w http.ResponseWriter, r *http.Request)
	CreateParametro(w http.ResponseWriter, r *http.Request)
}

// parametroService implementa ParametroService
type parametroService struct {
	repo repository.ParametroRepository
}

// NewParametroService crea una nueva instancia del servicio
func NewParametroService(repo repository.ParametroRepository) ParametroService {
	return &parametroService{repo: repo}
}

// GetAllParametros obtiene todos los parámetros
func (s *parametroService) GetAllParametros(w http.ResponseWriter, r *http.Request) {
	parametros, err := s.repo.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "services",
			"func":   "GetAllParametros",
			"error":  err.Error(),
		}).Error("Error obteniendo los datos")

		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error obteniendo los datos", nil)), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{
		"module":   "services",
		"func":     "GetAllParametros",
		"cantidad": len(parametros),
	}).Info("Datos obtenidos correctamente")

	w.Header().Set("Content-Type", "application/json")
	/* 	w.Header().Set("Access-Control-Allow-Origin", "https://localhost:5173")
	   	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	   	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization") */
	w.Write(utils.JSONResponse(http.StatusOK, true, "Operación exitosa", parametros))
}

// GetParametrosById obtiene un único parámetro por ID
func (s *parametroService) GetParametrosById(w http.ResponseWriter, r *http.Request) {
	// Obtener el ID desde la URL usando chi
	idParam := chi.URLParam(r, "id")
	if idParam == "" {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID no proporcionado", nil)), http.StatusBadRequest)
		return
	}

	// Convertir ID a entero
	id, err := strconv.Atoi(idParam)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", nil)), http.StatusBadRequest)
		return
	}

	// Buscar el parámetro en la base de datos
	parametro, err := s.repo.GetByID(id)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Parámetro no encontrado", nil)), http.StatusNotFound)
		return
	}

	// Responder con el parámetro encontrado
	w.Header().Set("Content-Type", "application/json")
	/* 	w.Header().Set("Access-Control-Allow-Origin", "https://localhost:5173")
	   	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
	   	w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization") */
	w.Write(utils.JSONResponse(http.StatusOK, true, "Parámetro encontrado", parametro))
}

// CreateParametro crea un nuevo parámetro en la base de datos
func (s *parametroService) CreateParametro(w http.ResponseWriter, r *http.Request) {
	var p models.Parametro
	err := json.NewDecoder(r.Body).Decode(&p)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Solicitud incorrecta", []utils.ErrorDetail{{Field: "body", Message: "JSON inválido"}})), http.StatusBadRequest)
		return
	}

	err = s.repo.Create(&p)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error al insertar en la base de datos", nil)), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Parámetro creado exitosamente", p))
}
