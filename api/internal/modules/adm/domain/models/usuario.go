package models

import (
	"GoTest/internal/modules/masters/domain/models"
	"time"
)

// Usuario representa la tabla "usuario" en la base de datos.
type Usuario struct {
	ID                 int        `gorm:"column:id;primaryKey;autoIncrement" json:"id" db:"id"`
	Tipo               string     `gorm:"column:tipo;type:varchar(50);not null;default:'system'" json:"tipo" db:"tipo"`
	SapCodigoEmpleado  *string    `gorm:"column:sap_codigo_empleado;type:varchar(255)" json:"sap_codigo_empleado,omitempty" db:"sap_codigo_empleado"`
	Username           string     `gorm:"column:username;type:varchar(255);not null;unique" json:"username" db:"username"`
	Pass               string     `gorm:"column:pass;type:varchar(655);not null" json:"pass" db:"pass"`
	NombreCompleto     string     `gorm:"column:nombre_completo;type:varchar(255);" json:"nombre_completo" db:"nombre_completo"`
	Correo             string     `gorm:"column:correo;type:varchar(255);not null;unique" json:"correo" db:"correo"`
	FechaValidez       time.Time  `gorm:"column:fecha_validez;not null;default:CURRENT_TIMESTAMP" json:"fecha_validez" db:"fecha_validez"`
	UltimoInicio       *time.Time `gorm:"column:ultimo_inicio" json:"ultimo_inicio,omitempty" db:"ultimo_inicio"`
	Estado             string     `gorm:"column:estado;type:char(1);not null;default:'A'" json:"estado" db:"estado"`
	UserCreated        string     `gorm:"column:user_created;type:varchar(255);not null" json:"user_created" db:"user_created"`
	DateCreated        time.Time  `gorm:"column:date_created;autoCreateTime" json:"date_created" db:"date_created"`
	UserUpdated        *string    `gorm:"column:user_updated;type:varchar(255)" json:"user_updated,omitempty" db:"user_updated"`
	DateUpdated        time.Time  `gorm:"column:date_updated;autoUpdateTime" json:"date_updated" db:"date_updated"`
	BusinessUnitID     int        `gorm:"column:business_unit_id" json:"business_unit_id"`
	MustChangePassword bool       `gorm:"column:must_change_password;type:boolean;not null;default:true" json:"must_change_password" db:"must_change_password"`

	UserCodeSap string `gorm:"column:user_code_sap;type:varchar(50)" json:"user_code_sap,omitempty" db:"user_code_sap"`
	// ----- Relación -----
	// Usuario.SapCodigoEmpleado -> Employee.EmployeeSAPCode
	Employee *models.Employee    `gorm:"foreignKey:SapCodigoEmpleado;references:EmployeeSAPCode" json:"employee,omitempty"`
	Customer *models.SapCustomer `gorm:"foreignKey:SapCodigoEmpleado;references:CustomerSAPCode" json:"cliente,omitempty"`

	//auxiliares
	UsuarioGrupo []*UsuarioGrupo `gorm:"foreignKey:UsuarioID;references:ID" json:"usuario_grupo,omitempty"`
}

// TableName especifica el nombre de la tabla para GORM.
func (Usuario) TableName() string {
	return "usuario"
}
