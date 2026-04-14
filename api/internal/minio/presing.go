package miniofx

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/google/uuid"
)

// ====== Tipos de request/response ======

type presignUploadReq struct {
	SolicitudID string `json:"solicitud_id"`
	FileName    string `json:"file_name"`
	// content_type es opcional; con tu versión de minio-go no se firma en PUT
	ContentType string `json:"content_type,omitempty"`
}

type presignUploadResp struct {
	UploadURL  string            `json:"upload_url"`
	ObjectKey  string            `json:"object_key"`
	Headers    map[string]string `json:"headers,omitempty"` // queda vacío en esta variante
	ExpiresSec int               `json:"expires_sec"`
}

type presignGetReq struct {
	ObjectKey string `json:"object_key"`
}

type presignGetResp struct {
	URL string `json:"url"`
}

// ====== Handlers ======

// HandlePresignUpload devuelve una URL firmada (PUT) para subir un archivo a MinIO.
// Firma usando s.Signer (con el endpoint público), para que el host de la URL
// coincida con lo que usará el cliente (p.ej. http://localhost:9000).
func (s *S3) HandlePresignUpload(w http.ResponseWriter, r *http.Request) {
	var req presignUploadReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	if req.SolicitudID == "" || req.FileName == "" {
		http.Error(w, "solicitud_id y file_name son requeridos", http.StatusBadRequest)
		return
	}

	// Construir object key: solicitud/<id>/<uuid>.<ext>
	ext := ""
	if i := strings.LastIndexByte(req.FileName, '.'); i >= 0 {
		ext = req.FileName[i:]
	}
	key := path.Join("solicitud", req.SolicitudID, uuid.NewString()+ext)

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	// Firma con el cliente "Signer" (host público). Variante de 4 parámetros.
	u, err := s.Signer.PresignedPutObject(ctx, s.Bucket, key, 15*time.Minute)
	if err != nil {
		http.Error(w, fmt.Sprintf("presign upload: %v", err), http.StatusInternalServerError)
		return
	}

	resp := presignUploadResp{
		UploadURL:  u.String(), // ya con host público, no hay que reescribir
		ObjectKey:  key,
		ExpiresSec: 900,
		// Headers vacío: no se firman headers en esta variante
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(resp)
}

// HandlePresignGet devuelve una URL firmada (GET) para descargar/ver un archivo.
// También firma con s.Signer para que el host sea el público.
func (s *S3) HandlePresignGet(w http.ResponseWriter, r *http.Request) {
	var req presignGetReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "JSON inválido", http.StatusBadRequest)
		return
	}
	if req.ObjectKey == "" {
		http.Error(w, "object_key es requerido", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	u, err := s.Signer.PresignedGetObject(ctx, s.Bucket, req.ObjectKey, 15*time.Minute, nil)
	if err != nil {
		http.Error(w, fmt.Sprintf("presign get: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(presignGetResp{URL: u.String()})
}
