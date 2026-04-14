package rest

import (
	"context"
	"encoding/json"
	"net/http"

	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils"
	"GoTest/internal/utils/filter"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type modelEmployee = models.Employee

type EmployeeHandler struct {
	Service *application.EmployeeService
	Config  *config.Config
}

func NewEmployeeHandler(service *application.EmployeeService, cfg *config.Config) *EmployeeHandler {
	return &EmployeeHandler{Service: service, Config: cfg}
}

// Create creates a new employee.
// @Summary Crear empleado
// @Description Crea un nuevo empleado en el sistema.
// @Tags Empleado
// @Accept json
// @Produce json
// @Param employee body models.Employee true "Datos del empleado"
// @Success 201 {object} models.Employee
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /masters/employees [post]
func (h *EmployeeHandler) Create(w http.ResponseWriter, r *http.Request) {
	var bp modelEmployee
	if err := json.NewDecoder(r.Body).Decode(&bp); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": "Request inválido"}).Error("Error creando")
		utils.RespondError(w, http.StatusBadRequest, "Request inválido", "ERROR")
		return
	}
	errEmp := h.Service.Create(&bp)
	if errEmp.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": errEmp.Message}).Error("Error creando")
		utils.RespondError(w, http.StatusBadRequest, errEmp.Message, errEmp.Description)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "Create", "id": bp.ID}).Info("Empleado creado exitosamente")
	utils.RespondJSON(w, http.StatusCreated, "Creado exitosamente", bp)
}

// Listar returns all employees.
// @Summary Listar empleados
// @Description Obtiene el listado de todos los empleados.
// @Tags Empleado
// @Accept json
// @Produce json
// @Success 200 {array} models.Employee
// @Failure 500 {object} map[string]interface{}
// @Router /masters/employees [get]
func (h *EmployeeHandler) Listar(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	status := query.Get("status")
	list, err := h.Service.List(status)
	if err.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "Listar", "error": err.Message}).Error("Error listando empleados")
		utils.RespondError(w, http.StatusBadRequest, err.Message, err.Description)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Empleados obtenidos", list))
}

// GetByID returns an employee by ID.
// @Summary Obtener empleado por ID
// @Description Obtiene un empleado específico por su ID.
// @Tags Empleado
// @Accept json
// @Produce json
// @Param id path int true "ID del empleado"
// @Success 200 {object} models.Employee
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /masters/employees/{id} [get]
func (h *EmployeeHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, err := utils.ParseUintParam(idParam)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": "ID inválido"}).Error("Error al buscar por id")
		utils.RespondError(w, http.StatusBadRequest, "ID inválido", "ERROR")
		return
	}

	bp, errEmp := h.Service.GetByID(id)
	if errEmp.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": errEmp.Message}).Error("Error al buscar por id")
		utils.RespondError(w, http.StatusBadRequest, errEmp.Message, errEmp.Description)
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetByID", "id": bp.ID}).Info("Empleado encontrado")
	utils.RespondJSON(w, http.StatusOK, "Emplado encontrado", bp)
}

// Update updates an employee by ID.
// @Summary Actualizar empleado
// @Description Actualiza los datos de un empleado existente.
// @Tags Empleado
// @Accept json
// @Produce json
// @Param id path int true "ID del empleado"
// @Param employee body models.Employee true "Datos del empleado"
// @Success 200 {object} models.Employee
// @Failure 400 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /masters/employees/{id} [put]
func (h *EmployeeHandler) Update(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, err := utils.ParseUintParam(idParam)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "UpdateByID", "error": "ID inválido"}).Error("Error actualizando")
		utils.RespondError(w, http.StatusBadRequest, "ID inválido", "ERROR")
		return
	}

	var bp modelEmployee
	if err := json.NewDecoder(r.Body).Decode(&bp); err != nil {
		logrus.WithFields(logrus.Fields{"func": "UpdateByID", "error": "Request inválido"}).Error("Error actualizando")
		utils.RespondError(w, http.StatusBadRequest, "Request inválido", "ERROR")
		return
	}
	bp.ID = int(id)
	errEmp := h.Service.UpdateByID(&bp)
	if errEmp.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "UpdateByID", "error": errEmp.Message}).Error("Error actualizando")
		utils.RespondError(w, http.StatusBadRequest, errEmp.Message, errEmp.Description)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "UpdateByID", "id": id}).Info("Actualizado correctamente")
	utils.RespondJSON(w, http.StatusOK, "Actualizado correctamente", bp)
}

// Delete deletes an employee by ID.
// @Summary Eliminar empleado
// @Description Elimina un empleado por su ID.
// @Tags Empleado
// @Accept json
// @Produce json
// @Param id path int true "ID del empleado"
// @Success 200 {object} map[string]interface{}
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Failure 500 {object} map[string]interface{}
// @Router /masters/employees/{id} [delete]
func (h *EmployeeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idParam := chi.URLParam(r, "id")
	id, err := utils.ParseUintParam(idParam)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": "ID inválido"}).Error("Error eliminando")
		utils.RespondError(w, http.StatusBadRequest, "ID inválido", "ERROR")
		return
	}
	// Validar existencia
	_, errEmp := h.Service.GetByID(id)
	if errEmp.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": errEmp.Message}).Error("Error eliminando")
		utils.RespondError(w, http.StatusBadRequest, errEmp.Message, errEmp.Description)
		return
	}

	// Ejecutar eliminación
	errEmp = h.Service.DeleteByID(id)
	if errEmp.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": errEmp.Message}).Error("Error eliminando")
		utils.RespondError(w, http.StatusBadRequest, errEmp.Message, errEmp.Description)
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Delete", "id": id}).Info("Eliminado correctamente")
	utils.RespondJSON(w, http.StatusOK, "Eliminado correctamente", map[string]uint{"id": id})
}

// GetAll godoc
// @Summary Listar empleados con filtros y paginación
// @Tags Employees
// @Produce json
// @Param page query int false "Página"
// @Param pageSize query int false "Tamaño de página"
// @Param sortBy query string false "Campo para ordenar"
// @Param sortDesc query bool false "Orden descendente"
// @Param id query int false "ID de empleado"
// @Param employee_sap_code query string false "Código SAP del empleado"
// @Param employee_tm_code query string false "Código TM del empleado"
// @Param first_name query string false "Primer nombre del empleado"
// @Param last_name query string false "Apellido del empleado"
// @Param full_name query string false "Nombre completo del empleado"
// @Param regional_id query int false "ID de la región"
// @Param business_type query string false "Tipo de negocio"
// @Param business_parterns_type query string false "Tipo de socios"
// @Param identification_number query string false "Número de identificación"
// @Param mail query string false "Correo electrónico"
// @Param phone_number query string false "Número de teléfono"
// @Param cellular query string false "Número de celular"
// @Param bank_account query string false "Cuenta bancaria"
// @Param associated_account query string false "Cuenta asociada"
// @Param cfg_expense_limit query int false "Límite de gastos"
// @Param sla query int false "SLA"
// @Param currency query string false "Moneda"
// @Param depto_id query int false "ID de departamento"
// @Param position_id query int false "ID de puesto"
// @Param status query string false "Estado del empleado"
// @Param manager_id query int false "ID del manager"
// @Success 200 {object} utils.SuccessResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /employees [get]
func (h *EmployeeHandler) GetAll(w http.ResponseWriter, r *http.Request) {

	// Mapa de campos permitidos, incluyendo todos los nuevos campos de empleados
	fieldMap := map[string]filter.FieldType{
		"id":                     filter.Integer,
		"employee_sap_code":      filter.String,
		"employee_tm_code":       filter.String,
		"first_name":             filter.String,
		"last_name":              filter.String,
		"full_name":              filter.String,
		"regional_id":            filter.Integer,
		"business_type":          filter.String,
		"business_parterns_type": filter.String,
		"identification_number":  filter.String,
		"mail":                   filter.String,
		"phone_number":           filter.String,
		"cellular":               filter.String,
		"bank_account":           filter.String,
		"associated_account":     filter.String,
		"cfg_expense_limit":      filter.Integer,
		"sla":                    filter.Integer,
		"currency":               filter.String,
		"depto_id":               filter.Integer,
		"position_id":            filter.Integer,
		"status":                 filter.String,
		"manager_id":             filter.Integer, // Filtro para manager_id
	}

	// Parsear filtros y paginación desde la solicitud HTTP
	var filters []filter.FieldSearch = filter.ParseFiltersFromRequestExtra(r, fieldMap)
	pagination := filter.NewPaginationFromRequest(r, "id")

	// Obtener los resultados filtrados
	results, err := h.Service.ListAll(context.Background(), filters, pagination)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al listar", err.Error())
		return
	}

	// Responder con los resultados
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", results))
}
