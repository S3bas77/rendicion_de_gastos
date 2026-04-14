package dto

import models "GoTest/internal/modules/adm/domain/models"

type UsuarioAsignaciones struct {
	UsuarioID         uint  `json:"usuario_id"`
	GrupoID           uint  `json:"grupo_id"`
	AsignacionesCount int64 `json:"asignaciones_count"`

	//Relaciones
	Usuario *models.Usuario `json:"usuario,omitempty"`
	Grupo   *models.Grupo   `json:"grupo,omitempty"`
}
