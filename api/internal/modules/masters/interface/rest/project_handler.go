package rest

import (
	application "GoTest/internal/modules/masters/application/usecase"
	"GoTest/internal/utils"

	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
)

type ProjectHandler struct {
	svc *application.ProjectService
}

func NewProjectHandler(svc *application.ProjectService) *ProjectHandler {
	return &ProjectHandler{svc: svc}
}

// CreateProject maneja la petición POST /masters/projects
// @Summary Crear un nuevo proyecto
// @Description Inserta un nuevo proyecto en la base de datos
// @Tags Proyectos
// @Accept json
// @Produce json
// @Param request body models.Project true "Datos del proyecto"
// @Success 201 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /masters/projects [post]
/* func (h *ProjectHandler) Create(w http.ResponseWriter, r *http.Request) {
	bodyBytes, _ := io.ReadAll(r.Body)
	if len(bodyBytes) == 0 {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": "Empty request body"}).Error("Error creando proyecto")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", "Empty request body")
		return
	}
	r.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var proj models.Project
	if err := json.NewDecoder(r.Body).Decode(&proj); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Error()}).Error("Error creando proyecto")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	if err := validate.Struct(proj); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Error()}).Error("Error creando proyecto")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	if err := h.svc.Create(&proj); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Create", "error": err.Error()}).Error("Error creando proyecto")
		utils.RespondError(w, http.StatusInternalServerError, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Create", "id": proj.ID}).Info("Proyecto creado exitosamente")
	utils.RespondJSON(w, http.StatusCreated, "Creado exitosamente", proj)
} */

// GetProjectByID maneja la petición GET /masters/projects/{id}
// @Summary Obtener un proyecto por ID
// @Description Devuelve un único proyecto si existe
// @Tags Proyectos
// @Produce json
// @Param id path int true "ID del proyecto"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Router /masters/projects/{id} [get]
/* func (h *ProjectHandler) GetByID(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	proj, err := h.svc.GetByID(id)
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetByID", "error": err.Error()}).Error("Proyecto no encontrado")
		utils.RespondError(w, http.StatusNotFound, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetByID", "id": proj.ID}).Info("Proyecto encontrado")
	utils.RespondJSON(w, http.StatusOK, "Encontrado", proj)
} */

// ListProjects maneja la petición GET /masters/projects
// @Summary Listar proyectos
// @Description Devuelve la lista de todos los proyectos
// @Tags Proyectos
// @Produce json
// @Success 200 {object} utils.SuccessResponse
// @Failure 500 {object} utils.ErrorResponse
// @Router /masters/projects [get]
func (h *ProjectHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	projects, err := h.svc.GetAll()
	if err != nil {
		logrus.WithFields(logrus.Fields{"func": "GetAll", "error": err.Error()}).Error("Error listando proyectos")
		utils.RespondError(w, http.StatusInternalServerError, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetAll", "count": len(projects)}).Info("Listado de proyectos exitoso")
	utils.RespondJSON(w, http.StatusOK, "Listado exitoso", projects)
}

// UpdateProject maneja la petición PUT /masters/projects/{id}
// @Summary Actualizar un proyecto existente
// @Description Modifica los datos de un proyecto
// @Tags Proyectos
// @Accept json
// @Produce json
// @Param id path int true "ID del proyecto"
// @Param request body models.Project true "Datos del proyecto a actualizar"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Router /masters/projects/{id} [put]
/* func (h *ProjectHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	var proj models.Project
	if err := json.NewDecoder(r.Body).Decode(&proj); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err.Error()}).Error("Error actualizando proyecto")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	proj.ID = id
	if err := h.svc.Update(&proj); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Update", "error": err.Error()}).Error("Error actualizando proyecto")
		utils.RespondError(w, http.StatusInternalServerError, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Update", "id": id}).Info("Proyecto actualizado correctamente")
	utils.RespondJSON(w, http.StatusOK, "Actualizado correctamente", proj)
} */

// DeleteProject maneja la petición DELETE /masters/projects/{id}
// @Summary Eliminar un proyecto
// @Description Elimina un proyecto por su ID
// @Tags Proyectos
// @Produce json
// @Param id path int true "ID del proyecto"
// @Success 204 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Router /masters/projects/{id} [delete]
/* func (h *ProjectHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, _ := strconv.Atoi(chi.URLParam(r, "id"))
	if err := h.svc.Delete(id); err != nil {
		logrus.WithFields(logrus.Fields{"func": "Delete", "error": err.Error()}).Error("Error eliminando proyecto")
		utils.RespondError(w, http.StatusBadRequest, "ERROR", err.Error())
		return
	}
	logrus.WithFields(logrus.Fields{"func": "Delete", "id": id}).Info("Proyecto eliminado correctamente")
	w.WriteHeader(http.StatusNoContent)
} */

// GetByUClient
// @Summary Obtiene proyectos por cliente SAP
// @Description Devuelve una lista de proyectos asociados a un cliente SAP específico
// @Tags Proyectos
// @Accept json
// @Produce json
// @Param sapCode path string true "u_client_code del proyecto"
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Failure 404 {object} utils.ErrorResponse
// @Router /masters/projects/ucliencode/{sapCode} [get]
func (h *ProjectHandler) GetByUClient(w http.ResponseWriter, r *http.Request) {
	sapCode := chi.URLParam(r, "sapCode")
	bu, err := h.svc.GetByUClient(sapCode)
	if err.ErrorApp {
		logrus.WithFields(logrus.Fields{"func": "GetByUClient", "error": err.Message}).Error("No encontrado")
		utils.RespondError(w, http.StatusBadRequest, err.Message, err.Description)
		return
	}
	logrus.WithFields(logrus.Fields{"func": "GetByUClient", "cantidad": len(bu)}).Info("Encontrado")
	utils.RespondJSON(w, http.StatusOK, "Encontrado", bu)

}

// GetAdministrative
// @Summary Lista proyectos administrativos
// @Description Devuelve la lista de proyectos administrativos (clientes 113, 235, 375, 561, 614 y área Back Office)
// @Tags Proyectos
// @Produce json
// @Success 200 {object} utils.SuccessResponse
// @Failure 400 {object} utils.ErrorResponse
// @Router /masters/projects/administrative [get]
func (h *ProjectHandler) GetAdministrative(w http.ResponseWriter, r *http.Request) {
	proj, err := h.svc.GetAdministrative()
	if err.ErrorApp {
		logrus.WithFields(logrus.Fields{
			"func":  "GetAdministrative",
			"error": err.Message,
		}).Error("Error listando proyectos administrativos")
		utils.RespondError(w, http.StatusBadRequest, err.Message, err.Description)
		return
	}

	logrus.WithFields(logrus.Fields{
		"func":  "GetAdministrative",
		"count": len(proj),
	}).Info("Listado de proyectos administrativos exitoso")

	utils.RespondJSON(w, http.StatusOK, "Listado exitoso", proj)
}
