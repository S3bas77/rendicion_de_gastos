package dto

type UsuarioDTO struct {
	ID             uint   `json:"id"`
	Username       string `json:"username"`
	NombreCompleto string `json:"nombre_completo"`
	Correo         string `json:"correo"`
	Tipo           string `json:"tipo"`
}
