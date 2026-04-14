package authx

import (
	"encoding/json"
	"errors"
	"myapps/authsvc/internal/authx/utils"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("not found")

type SourceDTO struct {
	Name               string         `json:"name" binding:"required"`
	Type               string         `json:"type" binding:"required"`
	URL                string         `json:"url" binding:"required"`
	Method             string         `json:"method" binding:"required"`
	Path               string         `json:"path" binding:"required"`
	Headers            map[string]any `json:"headers"`
	Body               map[string]any `json:"body"`
	CookieName         *string        `json:"cookie_name"`
	TokenField         *string        `json:"token_field"`
	ExpiresInSeconds   *int           `json:"expires_in_seconds"`
	TLSInsecure        *bool          `json:"tls_insecure"`
	DefaultContentType *string        `json:"default_content_type"`
}

// GET /auth/sources?q=&page=1&page_size=20
func (h *Handlers) ListSources(c *gin.Context) {
	q := strings.TrimSpace(c.Query("q"))
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}
	ps, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if ps <= 0 || ps > 200 {
		ps = 20
	}

	items, total, err := h.mgr.repo.ListSources(c, q, page, ps)
	if err != nil {
		utils.RespondError(c, http.StatusInternalServerError, "Error listando fuentes",
			utils.ErrorDetail{Field: "repo", Message: err.Error()},
		)
		return
	}
	utils.RespondOK(c, "Fuentes listadas",
		gin.H{
			"total":     total,
			"page":      page,
			"page_size": ps,
			"items":     items,
		},
	)
}

// GET /auth/sources/:id
func (h *Handlers) GetSource(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		utils.RespondError(c, http.StatusBadRequest, "ID inválido",
			utils.ErrorDetail{Field: "id", Message: "debe ser numérico > 0"},
		)
		return
	}
	src, err := h.mgr.repo.GetSourceByID(id)
	if err != nil {
		utils.RespondError(c, http.StatusNotFound, "Fuente no encontrada",
			utils.ErrorDetail{Field: "id", Message: err.Error()},
		)
		return
	}
	utils.RespondOK(c, "Fuente encontrada", src)
}

// POST /auth/sources  (crea; repo cifra antes de persistir)
func (h *Handlers) CreateSource(c *gin.Context) {
	var dto SourceDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		utils.RespondError(c, http.StatusBadRequest, "JSON inválido",
			utils.ErrorDetail{Field: "body", Message: err.Error()},
		)
		return
	}
	model := dtoToModel(dto)
	if err := h.mgr.repo.CreateSource(c, model); err != nil {
		utils.RespondError(c, http.StatusConflict, "No se pudo crear fuente",
			utils.ErrorDetail{Field: "create", Message: err.Error()},
		)
		return
	}
	src, _ := h.mgr.repo.GetSourceByID(model.ID) // devuelve descifrado
	utils.RespondCreated(c, "Fuente creada", src)
}

// PUT /auth/sources/:id  (actualiza; repo cifra antes de persistir)
func (h *Handlers) UpdateSource(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		utils.RespondError(c, http.StatusBadRequest, "ID inválido",
			utils.ErrorDetail{Field: "id", Message: "debe ser numérico > 0"},
		)
		return
	}

	var dto SourceDTO
	if err := c.ShouldBindJSON(&dto); err != nil {
		utils.RespondError(c, http.StatusBadRequest, "JSON inválido",
			utils.ErrorDetail{Field: "body", Message: err.Error()},
		)
		return
	}

	model := dtoToModel(dto)
	model.ID = id

	if err := h.mgr.repo.UpdateSource(c, model); err != nil {
		switch {
		case errors.Is(err, ErrNotFound), errors.Is(err, gorm.ErrRecordNotFound):
			utils.RespondError(c, http.StatusNotFound, "Fuente no encontrada",
				utils.ErrorDetail{Field: "id", Message: "no existe"},
			)
		default:
			utils.RespondError(c, http.StatusBadRequest, "No se pudo actualizar fuente",
				utils.ErrorDetail{Field: "update", Message: err.Error()},
			)
		}
		return
	}

	src, err := h.mgr.repo.GetSourceByID(id)
	if err != nil || src == nil {
		// Si por alguna razón no se encuentra luego del update, responde 404
		if errors.Is(err, gorm.ErrRecordNotFound) || errors.Is(err, ErrNotFound) {
			utils.RespondError(c, http.StatusNotFound, "Fuente no encontrada",
				utils.ErrorDetail{Field: "id", Message: "no existe"},
			)
			return
		}
		utils.RespondError(c, http.StatusInternalServerError, "No se pudo leer la fuente actualizada",
			utils.ErrorDetail{Field: "read_after_update", Message: err.Error()},
		)
		return
	}

	utils.RespondOK(c, "Fuente actualizada", src)
}

// DELETE /auth/sources/:id
func (h *Handlers) DeleteSource(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		utils.RespondError(c, http.StatusBadRequest, "ID inválido",
			utils.ErrorDetail{Field: "id", Message: "debe ser numérico > 0"},
		)
		return
	}

	// Traer la fuente para saber su nombre (y poder limpiar Redis por nombre)
	src, err := h.mgr.repo.GetSourceByID(id)
	if err != nil {
		utils.RespondError(c, http.StatusNotFound, "Fuente no encontrada",
			utils.ErrorDetail{Field: "id", Message: "no existe"},
		)
		return
	}

	// Eliminar en BD
	if err := h.mgr.repo.DeleteSource(c, id); err != nil {
		if errors.Is(err, ErrNotFound) {
			utils.RespondError(c, http.StatusNotFound, "Fuente no encontrada",
				utils.ErrorDetail{Field: "id", Message: "no existe"},
			)
			return
		}
		utils.RespondError(c, http.StatusInternalServerError, "No se pudo eliminar la fuente",
			utils.ErrorDetail{Field: "delete", Message: err.Error()},
		)
		return
	}

	// Limpiar sesiones en Redis (best-effort)
	_ = h.mgr.mem.DeleteByID(c, id)
	if src != nil && src.Name != "" {
		_ = h.mgr.mem.DeleteByName(c, src.Name)
	}

	utils.RespondOK(c, "Fuente eliminada correctamente", map[string]any{
		"id":   id,
		"name": src.Name,
	})
}

// POST /auth/sources/:id/test  → ejecuta login y devuelve headers construidos
func (h *Handlers) TestSource(c *gin.Context) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		utils.RespondError(c, http.StatusBadRequest, "ID inválido",
			utils.ErrorDetail{Field: "id", Message: "debe ser numérico > 0"},
		)
		return
	}
	src, err := h.mgr.repo.GetSourceByID(id)
	if err != nil {
		utils.RespondError(c, http.StatusNotFound, "Fuente no encontrada",
			utils.ErrorDetail{Field: "id", Message: err.Error()},
		)
		return
	}

	var body struct {
		HeadersOverride JSONB             `json:"headers_override"`
		BodyOverride    JSONB             `json:"body_override"`
		HeadersTemplate map[string]string `json:"headers_template"`
		CookieName      string            `json:"cookie_name"`
	}
	_ = c.ShouldBindJSON(&body)

	sv, raw, status, lerr := h.mgr.DoLoginPublic(c, src, body.HeadersOverride, body.BodyOverride)
	h.mgr.repo.Log(src.ID, status, raw, errToStr(lerr))
	if lerr != nil {
		utils.RespondError(c, http.StatusBadGateway, "Error en login de prueba",
			utils.ErrorDetail{Field: "remote_status", Message: strconvI(status)},
			utils.ErrorDetail{Field: "remote_body", Message: safeTruncRaw(raw, 800)},
			utils.ErrorDetail{Field: "error", Message: lerr.Error()},
		)
		return
	}

	token, cookieVal := "", ""
	if sv.Token != nil {
		token = *sv.Token
	}
	if sv.Cookie != nil {
		cookieVal = *sv.Cookie
	}

	// Usa la misma lógica del manager: token + cookie + si parece SAP
	tpl := body.HeadersTemplate
	if len(tpl) == 0 {
		tpl = defaultTemplateFor(token, cookieVal, looksSAPLike(sv.Meta))
		if body.CookieName != "" && (cookieVal != "" || token != "") {
			v := cookieVal
			if v == "" {
				v = token
			}
			tpl["Cookie"] = body.CookieName + "=${cookie}"
			cookieVal = v
		}
	}
	out := map[string]string{}
	vars := map[string]string{"token": token, "cookie": cookieVal, "cookieName": body.CookieName}
	for k, v := range tpl {
		out[k] = expandTemplate(v, vars)
	}

	expStr := "(sin exp)"
	if sv.ExpiresAt != nil {
		expStr = sv.ExpiresAt.Local().Format(time.RFC3339)
	}

	utils.RespondOK(c, "Login de prueba exitoso",
		gin.H{
			"source_id":   src.ID,
			"source_name": src.Name,
			"expires_at":  expStr,
			"headers":     out,
		},
	)
}

// Admin: re-cifrar filas antiguas que están en claro
// POST /admin/auth/reencrypt
func (h *Handlers) AdminReencryptAll(c *gin.Context) {
	n, err := h.mgr.repo.ReencryptAll(c)
	if err != nil {
		utils.RespondError(c, http.StatusBadGateway, "Error re-cifrando filas",
			utils.ErrorDetail{Field: "repo", Message: err.Error()},
		)
		return
	}
	utils.RespondOK(c, "Filas re-cifradas", gin.H{"updated_rows": n})
}

// ------- helpers -------

func toJSONPtr(m map[string]any) *string {
	if m == nil {
		return nil
	}
	b, _ := json.Marshal(m)
	s := string(b)
	return &s
}

func dtoToModel(dto SourceDTO) *AuthSource {
	hRaw, bRaw := toJSONPtr(dto.Headers), toJSONPtr(dto.Body)
	tlsInsec := false
	if dto.TLSInsecure != nil {
		tlsInsec = *dto.TLSInsecure
	}

	return &AuthSource{
		Name: dto.Name, Type: dto.Type, URL: dto.URL,
		Method:     strings.ToUpper(strings.TrimSpace(dto.Method)),
		Path:       dto.Path,
		HeadersRaw: hRaw, BodyRaw: bRaw,
		CookieName: dto.CookieName, TokenField: dto.TokenField,
		ExpiresInSeconds: dto.ExpiresInSeconds,
		TLSInsecure:      tlsInsec, DefaultContentType: dto.DefaultContentType,
	}
}

func strconvI(pi *int) string {
	if pi == nil {
		return ""
	}
	return strconv.Itoa(*pi)
}

func safeTruncRaw(p *string, n int) string {
	if p == nil {
		return ""
	}
	s := *p
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
