package rest

import (
	"GoTest/internal/utils/filter"
	"context"
	"encoding/json"
	"net/http"

	"GoTest/internal/config"
	application "GoTest/internal/modules/masters/application/usecase"
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/utils"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type modelSupplier = models.Supplier

type SupplierHandler struct {
	Service *application.SupplierService
	Config  *config.Config
}

func NewSupplierHandler(service *application.SupplierService, cfg *config.Config) *SupplierHandler {
	return &SupplierHandler{Service: service, Config: cfg}
}

// Create godoc
// @Summary     Crear proveedor
// @Tags        Suppliers
// @Accept      json
// @Produce     json
// @Param       data  body      modelSupplier  true  "Datos del proveedor"
// @Success     201   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/suppliers [post]
func (h *SupplierHandler) Create(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	var supplier modelSupplier
	if err := json.NewDecoder(r.Body).Decode(&supplier); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Request inválido", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	if err := h.Service.Create(&supplier); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err}).Error("Error creando proveedor")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error creando proveedor", []utils.ErrorDetail{
			{Field: "create", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(utils.JSONResponse(http.StatusCreated, true, "Proveedor creado exitosamente", supplier))
}

// List godoc
// @Summary     Listar todos los proveedores
// @Tags        Suppliers
// @Produce     json
// @Success     200  {object}  utils.SuccessResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/suppliers [get]
func (h *SupplierHandler) List(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	query := r.URL.Query()
	status := query.Get("status")
	list, err := h.Service.List(status)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "List", "error": err}).Error("Error listando proveedores")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error listando proveedores", []utils.ErrorDetail{
			{Field: "list", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Proveedores encontrados", list))
}

// GetByID godoc
// @Summary     Obtener proveedor por ID
// @Tags        Suppliers
// @Produce     json
// @Param       id   path      uint  true  "ID del proveedor"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /masters/suppliers/{id} [get]
func (h *SupplierHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := utils.ParseUintParam(idParam)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	supplier, err := h.Service.GetByID(id)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err}).Error("No encontrado")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Proveedor no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusNotFound)
		return
	}
	w.Write(utils.JSONResponse(http.StatusOK, true, "Proveedor encontrado", supplier))
}

// Delete godoc
// @Summary     Eliminar proveedor
// @Tags        Suppliers
// @Produce     json
// @Param       id   path      uint  true  "ID del proveedor"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     500  {object}  utils.ErrorResponse
// @Router      /masters/suppliers/{id} [delete]
func (h *SupplierHandler) Delete(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := utils.ParseUintParam(idParam)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	// Validar existencia
	_, err = h.Service.GetByID(id)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "DeleteByID", "error": err}).Warn("Proveedor no encontrado")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusNotFound, "Proveedor no encontrado", []utils.ErrorDetail{
			{Field: "id", Message: "El proveedor con ese ID no existe"},
		})), http.StatusNotFound)
		return
	}

	// Ejecutar eliminación
	if err := h.Service.DeleteByID(id); err != nil {
		logrus.WithFields(logrus.Fields{"func": "DeleteByID", "error": err}).Error("Error eliminando proveedor")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error eliminando proveedor", []utils.ErrorDetail{
			{Field: "delete", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "DeleteByID", "id": id}).Info("Proveedor eliminado correctamente")
	w.Write(utils.JSONResponse(http.StatusOK, true, "Proveedor eliminado correctamente", map[string]uint{"id": id}))
}

// ListAll godoc
// @Summary Listar proveedores con filtros y paginación
// @Tags        Suppliers
// @Produce     json
// @Param page query int false "Página"
// @Param pageSize query int false "Tamaño de página"
// @Param sortBy query string false "Campo para ordenar"
// @Param sortDesc query bool false "Orden descendente"
// @Param id query int false "ID proveedor"
// @Param supplier_sap_code query string false "Código SAP proveedor"
// @Param supplier_name query string false "Nombre del proveedor"
// @Param supplier_trade_name query string false "Nombre comercial del proveedor"
// @Param regional_id query int false "ID regional"
// @Param business_type query string false "Tipo de negocio"
// @Param business_parterns_type query string false "Tipo de socio de negocio"
// @Param identification_number query string false "Número de identificación"
// @Param email query string false "Email"
// @Param phone_number query string false "Número de teléfono"
// @Param cellular query string false "Número celular"
// @Param bank_account query string false "Cuenta bancaria"
// @Param associated_account query string false "Cuenta asociada"
// @Param currency query string false "Moneda"
// @Param status query string false "Estado del proveedor"
// @Param user_created query string false "Usuario que creó"
// @Param date_created__gte query string false "Fecha creación desde"
// @Param date_created__lte query string false "Fecha creación hasta"
// @Param user_updated query string false "Usuario actualizado"
// @Param date_updated__gte query string false "Fecha actualización desde"
// @Param date_updated__lte query string false "Fecha actualización hasta"
// @Success 200 {object} utils.SuccessResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /masters/suppliers/pagined [get]
func (h *SupplierHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	// Map de campos permitidos para los filtros
	fieldMap := map[string]filter.FieldType{
		"id":                     filter.Integer,
		"supplier_sap_code":      filter.String,
		"supplier_name":          filter.String,
		"supplier_trade_name":    filter.String,
		"regional_id":            filter.Integer,
		"business_type":          filter.String,
		"business_parterns_type": filter.String,
		"identification_number":  filter.String,
		"email":                  filter.String,
		"phone_number":           filter.String,
		"cellular":               filter.String,
		"bank_account":           filter.String,
		"associated_account":     filter.String,
		"currency":               filter.String,
		"status":                 filter.String,
		"user_created":           filter.String,
		"date_created":           filter.Date,
		"user_updated":           filter.String,
		"date_updated":           filter.Date,
	}

	// Parse filtros y paginación
	var filters []filter.FieldSearch = filter.ParseFiltersFromRequestExtra(r, fieldMap)
	pagination := filter.NewPaginationFromRequest(r, "id")

	// Llamada al servicio para obtener los resultados filtrados y paginados
	results, err := h.Service.ListAll(context.Background(), filters, pagination)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "ListAll", "error": err}).Error("Error al listar proveedores")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error al listar proveedores", []utils.ErrorDetail{
			{Field: "list", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	// Construir respuesta

	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", results))
}

// Update godoc
// @Summary     Actualizar proveedor
// @Tags        Suppliers
// @Accept      json
// @Produce     json
// @Param       id   path      uint  true  "ID del proveedor"
// @Param       data body      modelSupplier  true  "Datos actualizados del proveedor"
// @Success     200   {object}  utils.SuccessResponse
// @Failure     400   {object}  utils.ErrorResponse
// @Failure     500   {object}  utils.ErrorResponse
// @Router      /masters/suppliers/{id} [put]
func (h *SupplierHandler) Update(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	idParam := chi.URLParam(r, "id")
	id, err := utils.ParseUintParam(idParam)
	if err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "ID inválido", []utils.ErrorDetail{
			{Field: "id", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	var supplier modelSupplier
	if err := json.NewDecoder(r.Body).Decode(&supplier); err != nil {
		http.Error(w, string(utils.JSONErrorResponse(http.StatusBadRequest, "Datos inválidos", []utils.ErrorDetail{
			{Field: "body", Message: err.Error()},
		})), http.StatusBadRequest)
		return
	}

	// Llamada al servicio para actualizar el proveedor
	supplier.ID = int(id)
	err = h.Service.UpdateByID(&supplier)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err}).Error("Error actualizando proveedor")
		http.Error(w, string(utils.JSONErrorResponse(http.StatusInternalServerError, "Error actualizando proveedor", []utils.ErrorDetail{
			{Field: "update", Message: err.Error()},
		})), http.StatusInternalServerError)
		return
	}

	logrus.WithFields(logrus.Fields{"func": "UpdateByID", "id": id}).Info("Actualizado correctamente")
	utils.RespondJSON(w, http.StatusOK, "Actualizado correctamente", supplier)
}

// ExistsByNIT godoc
// @Summary     Verificar existencia por NIT
// @Tags        Supplier
// @Produce     json
// @Param       nit  path      string  true  "NIT"
// @Success     200 {object}  utils.SuccessResponse
// @Router      /masters/suppliers/exists/{nit} [get]
func (h *SupplierHandler) ExistsByNIT(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	nit := chi.URLParam(r, "nit")
	ok, err := h.Service.ExistsByNIT(nit)
	if err != nil {
		http.Error(
			w,
			string(utils.JSONErrorResponse(http.StatusBadRequest, err.Error(), nil)),
			http.StatusBadRequest,
		)
		return
	}

	w.Write(utils.JSONResponse(
		http.StatusOK,
		true,
		"Consulta de existencia exitosa",
		map[string]bool{"exists": ok},
	))
}
