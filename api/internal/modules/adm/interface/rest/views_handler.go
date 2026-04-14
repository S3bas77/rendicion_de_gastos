package rest

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/utils"
	"GoTest/internal/utils/filter"
	"context"
	"net/http"

	"github.com/sirupsen/logrus"
)

type viewsHandler struct {
	service *usecase.ViewService
	config  *config.Config
}

func NewViewsHandler(service *usecase.ViewService, cfg *config.Config) *viewsHandler {
	return &viewsHandler{service: service, config: cfg}
}

func (h *viewsHandler) GetBusinessPartners(w http.ResponseWriter, r *http.Request) {
	result, err := h.service.GetBusinessPartners()
	if err.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "GetBusinessPartners", "error": err.Description}).Error("Error al obtener socios de negocio")
		utils.RespondError(w, http.StatusBadRequest, "Error al obtener socios de negocio", err.Description)
	}
	logrus.WithFields(logrus.Fields{"func": "GetBusinessPartners", "cantidad": len(result)}).Info("Socios de negocio obtenidos exitosamente")
	utils.RespondJSON(w, http.StatusOK, "Socios de negocio obtenidos exitosamente", result)
}

// GetAll godoc
// @Summary     Listar Business Partners con filtros y paginación
// @Description Devuelve una lista paginada de Business Partners aplicando filtros y ordenación.
// @Tags        BusinessPartners
// @Produce     json
// @Param       page              query int    false "Página (por defecto 1)"
// @Param       pageSize          query int    false "Tamaño de página (por defecto 20)"
// @Param       sortBy            query string false "Campo para ordenar (id, business_unit_id, name, bank_name, bank_account, associated_account, source_table)"
// @Param       sortDesc          query bool   false "Orden descendente (true/false)"
// @Param       id                query int    false "ID interno"
// @Param       business_unit_id  query int    false "ID de la unidad de negocio"
// @Param       sap_code          query string false "Código SAP del socio de negocios"
// @Param       name              query string false "Nombre del socio de negocios"
// @Param       bank_name         query string false "Nombre del banco"
// @Param       bank_account      query string false "Número de cuenta bancaria"
// @Param       associated_account query string false "Cuenta contable asociada/origen"
// @Param       source_table      query string false "Tabla fuente del dato"
// @Success     200 {object} utils.SuccessResponse "data: Paginado de BusinessPartnersView"
// @Failure     400 {object} utils.ErrorResponse
// @Failure     500 {object} utils.ErrorResponse
// @Router      /admin/business-partners/paginado [get]
func (h *viewsHandler) GetAll(w http.ResponseWriter, r *http.Request) {

	// Mapa de campos permitidos, incluyendo todos los nuevos campos de empleados
	fieldMap := map[string]filter.FieldType{
		"id":                 filter.Integer, // ID de usuario
		"business_unit_id":   filter.Integer, // Tipo de usuario (e.g., "system")
		"sap_code":           filter.String,  // Código SAP del empleado
		"name":               filter.String,  // Nombre de usuario
		"bank_name":          filter.String,  // Nombre completo del usuario
		"bank_account":       filter.String,  // Correo electrónico
		"associated_account": filter.String,  // Fecha de validez del usuario
		"source_table":       filter.String,  // Último inicio de sesión
	}

	// Parsear filtros y paginación desde la solicitud HTTP
	var filters = filter.ParseFiltersFromRequestExtra(r, fieldMap)
	pagination := filter.NewPaginationFromRequest(r, "id")

	// Obtener los resultados filtrados
	results, err := h.service.GetBusinessPartnersPaginado(context.Background(), filters, pagination)
	if err != nil {
		utils.RespondError(w, http.StatusInternalServerError, "Error al listar", err.Error())
		return
	}

	// Responder con los resultados
	w.Write(utils.JSONResponse(http.StatusOK, true, "Listado exitoso", results))
}
