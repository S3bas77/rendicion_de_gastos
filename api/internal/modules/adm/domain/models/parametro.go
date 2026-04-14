package models

import "time"

// Parametro representa la entidad de la base de datos
type Parametro struct {
	ID                  int       `json:"id" db:"id"`
	Nombre              string    `json:"nombre" db:"nombre"`
	Codigo              string    `json:"codigo" db:"codigo"`
	Estado              bool      `json:"estado" db:"estado"`
	Empresa             string    `json:"empresa" db:"empresa"`
	FechaCreacion       time.Time `json:"fecha_creacion" db:"fecha_creacion"`
	FechaModificacion   time.Time `json:"fecha_modificacion" db:"fecha_modificacion"`
	UsuarioModificacion string    `json:"usuario_modificacion" db:"usuario_modificacion"`
}
