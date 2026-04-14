package rest

import (
	"encoding/json"
	"net/http"
	"strings"

	"GoTest/internal/modules/adm/application/usecase"
	"GoTest/internal/utils"
)

// GoogleExchange (access_token) godoc
// @Summary     Intercambia access_token de Google por TU JWT (solo usuarios ya registrados)
// @Description Público. Valida el access_token con /userinfo; si el email existe en tu BD, emite TU JWT.
// @Tags        Auth
// @Accept      json
// @Produce     json
// @Param       body body object{access_token=string} true "Access token de Google"
// @Success     200  {object}  utils.SuccessResponse
// @Failure     400  {object}  utils.ErrorResponse
// @Failure     401  {object}  utils.ErrorResponse
// @Failure     403  {object}  utils.ErrorResponse
// @Failure     404  {object}  utils.ErrorResponse
// @Router      /admin/auth/google [post]
func (h *UsuarioHandler) GoogleExchange(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	var req struct {
		AccessToken string `json:"access_token"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		utils.WriteJSONError(w, http.StatusBadRequest, "JSON inválido", nil)
		return
	}
	req.AccessToken = strings.TrimSpace(req.AccessToken)
	if req.AccessToken == "" {
		utils.WriteJSONError(w, http.StatusBadRequest, "Debe enviar access_token", nil)
		return
	}

	ui, err := h.Service.FetchGoogleUserInfo(req.AccessToken)
	if err != nil || ui == nil || ui.Email == "" {
		utils.WriteJSONError(w, http.StatusUnauthorized, "Access token inválido", nil)
		return
	}

	authResp, err := h.Service.LoginExistingGoogleAndIssueToken(ui.Email)
	if err != nil {
		switch err {
		case usecase.ErrGoogleUserNotRegistered:
			utils.WriteJSONError(w, http.StatusNotFound, "Usuario no registrado", nil)
			return
		case usecase.ErrUserInactive:
			utils.WriteJSONError(w, http.StatusForbidden, "Usuario inactivo", nil)
			return
		default:
			utils.WriteJSONError(w, http.StatusBadRequest, err.Error(), nil)
			return
		}
	}

	w.Write(utils.JSONResponse(http.StatusOK, true, "OK", authResp))
}
