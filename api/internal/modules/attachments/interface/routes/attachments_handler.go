// internal/modules/attachments/interface/routes/attachments_handler.go
package routes

import (
	"encoding/json"
	"net/http"
	"strconv"

	"GoTest/internal/modules/attachments/application/usecase"
	"GoTest/internal/utils"

	"github.com/go-chi/chi/v5"
)

// PresignUploadReq swagger:model
type PresignUploadReq struct {
	FileName    string `json:"file_name"`    // required: true
	ContentType string `json:"content_type"` // required: true
	Size        int64  `json:"size"`         // required: true
	RequestType string `json:"request_type"` // required: true  (p.ej. "SolicitudGasto")
}

// ConfirmReq swagger:model
type ConfirmReq struct {
	ObjectKey      string  `json:"object_key"`                // required: true
	FileName       string  `json:"file_name"`                 // required: true
	ContentType    string  `json:"content_type"`              // required: true
	Size           int64   `json:"size"`                      // required: true
	ChecksumSHA256 *string `json:"checksum_sha256,omitempty"` // optional
	RequestType    string  `json:"request_type"`              // required: true (persistir en BD)
}

// ConfirmResp swagger:model
type ConfirmResp struct {
	// ID del adjunto creado en base de datos
	ID int64 `json:"id"`
}

// ====== Handler ======

type Handler struct {
	svc *usecase.Service
}

// PresignUpload godoc
// @Summary     Generar URL firmada para subir un adjunto
// @Description Devuelve URL y headers para subir (PUT) el archivo directamente a MinIO. Valida tipo/tamaño/limite por solicitud.
// @Tags        Attachments
// @Security    Bearer
// @Accept      json
// @Produce     json
// @Param       id   path      int               true  "ID de la solicitud"
// @Param       body body      PresignUploadReq  true  "Datos del archivo"
// @Success     200  {object}  port.PresignUploadOut
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     401  {object}  utils.ErrorResponse
// @Router      /solicitudes/{id}/attachments/presign-upload [post]
func (h *Handler) PresignUpload(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var in PresignUploadReq
	if err := json.NewDecoder(req.Body).Decode(&in); err != nil {
		http.Error(w, `{"error":"bad request"}`, http.StatusBadRequest)
		return
	}
	sid, _ := strconv.Atoi(chi.URLParam(req, "id"))

	uid, ok := utils.UserIDFromContext(req.Context())
	if !ok || uid == 0 {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	out, err := h.svc.PresignUpload(req.Context(), usecase.PresignUploadIn{
		UserID:      int(uid),
		SolicitudID: sid,
		FileName:    in.FileName,
		ContentType: in.ContentType,
		SizeBytes:   in.Size,
		RequestType: in.RequestType, // <-- NUEVO
	})
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	_ = json.NewEncoder(w).Encode(out)
}

// Confirm godoc
// @Summary     Confirmar adjunto subido
// @Description Persiste en BD los metadatos del archivo subido (post-presign).
// @Tags        Attachments
// @Security    Bearer
// @Accept      json
// @Produce     json
// @Param       id   path      int          true  "ID de la solicitud"
// @Param       body body      ConfirmReq   true  "Metadatos del archivo"
// @Success     200  {object}  ConfirmResp
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     401  {object}  utils.ErrorResponse
// @Router      /solicitudes/{id}/attachments [post]
func (h *Handler) Confirm(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var in ConfirmReq
	if err := json.NewDecoder(req.Body).Decode(&in); err != nil {
		http.Error(w, `{"error":"bad request"}`, http.StatusBadRequest)
		return
	}
	sid, _ := strconv.Atoi(chi.URLParam(req, "id"))

	uid, ok := utils.UserIDFromContext(req.Context())
	if !ok || uid == 0 {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	id, err := h.svc.Confirm(req.Context(), usecase.ConfirmIn{
		UserID:         int(uid),
		SolicitudID:    sid,
		ObjectKey:      in.ObjectKey,
		FileName:       in.FileName,
		ContentType:    in.ContentType,
		SizeBytes:      in.Size,
		ChecksumSHA256: in.ChecksumSHA256,
		RequestType:    in.RequestType, // <-- NUEVO
	})
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	_ = json.NewEncoder(w).Encode(ConfirmResp{ID: id})
}

// List godoc
// @Summary     Listar adjuntos de una solicitud
// @Tags        Attachments
// @Security    Bearer
// @Produce     json
// @Param       id            path      int     true  "ID de la solicitud"
// @Param       requestType   query     string  false "Tipo de adjunto (SolicitudGasto | RendicionGasto)"
// @Success     200  {array}   port.Attachment
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     401  {object}  utils.ErrorResponse
// @Router      /solicitudes/{id}/attachments [get]
func (h *Handler) List(w http.ResponseWriter, req *http.Request) {
    w.Header().Set("Content-Type", "application/json")
    sid, _ := strconv.Atoi(chi.URLParam(req, "id"))

    requestType := req.URL.Query().Get("requestType") // <- ✅ parámetro opcional

    list, err := h.svc.List(req.Context(), sid, requestType)
    if err != nil {
        http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
        return
    }
    _ = json.NewEncoder(w).Encode(list)
}


// PresignGet godoc
// @Summary     Generar URL firmada de descarga por ID de adjunto
// @Tags        Attachments
// @Security    Bearer
// @Produce     json
// @Param       id     path      int   true  "ID de la solicitud"
// @Param       attID  path      int   true  "ID del adjunto"
// @Success     200    {object}  port.PresignGetOut
// @Failure     400    {object}  utils.ErrorResponse
// @Failure     401    {object}  utils.ErrorResponse
// @Router      /solicitudes/{id}/attachments/{attID}/presign-get [post]
func (h *Handler) PresignGet(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	attID, _ := strconv.ParseInt(chi.URLParam(req, "attID"), 10, 64)
	out, err := h.svc.PresignGet(req.Context(), attID)
	if err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	_ = json.NewEncoder(w).Encode(out)
}

// Delete godoc
// @Summary     Eliminar adjunto
// @Description Marca eliminado en BD y (si el caso de uso lo define) borra el objeto en S3/MinIO.
// @Tags        Attachments
// @Security    Bearer
// @Produce     json
// @Param       id     path      int  true  "ID de la solicitud"
// @Param       attID  path      int  true  "ID del adjunto"
// @Success     204    "No Content"
// @Failure     400    {object}  utils.ErrorResponse
// @Failure     401    {object}  utils.ErrorResponse
// @Router      /solicitudes/{id}/attachments/{attID} [delete]
func (h *Handler) Delete(w http.ResponseWriter, req *http.Request) {
	attID, _ := strconv.ParseInt(chi.URLParam(req, "attID"), 10, 64)

	uid, ok := utils.UserIDFromContext(req.Context())
	if !ok || uid == 0 {
		http.Error(w, `{"error":"unauthorized"}`, http.StatusUnauthorized)
		return
	}

	if err := h.svc.Delete(req.Context(), attID, int(uid)); err != nil {
		http.Error(w, `{"error":"`+err.Error()+`"}`, http.StatusBadRequest)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
