package models

import "time"

// Parametro representa la entidad de la base de datos
type Parametros struct {
	ID          int       `json:"id" db:"id"`
	Grupo       string    `json:"grupo" db:"grupo"`
	Codigo      string    `json:"codigo" db:"codigo"`
	Descripcion string    `json:"descripcion" db:"descripcion"`
	Valor       string    `json:"valor" db:"valor"`
	Tipo        string    `json:"tipo" db:"tipo"`
	Editable    string    `json:"editable" db:"editable"`
	Estado      string    `json:"estado" db:"estado"`
	UserCreated string    `json:"user_created" db:"user_created"`
	DateCreated time.Time `json:"date_created" db:"date_created"`
	UserUpdated string    `json:"user_updated" db:"user_updated"`
	DateUpdated time.Time `json:"date_updated" db:"date_updated"`

	// Nombres descriptivos nuevos
	SettingKey   string `json:"key"           db:"setting_key"`
	SettingValue string `json:"value"         db:"setting_value"`
}
