package models

import "time"

// Project representa la entidad de proyectos extraída del JSON de Service Layer
type Project struct {
	ID                 int64      `gorm:"column:id;primaryKey;autoIncrement"`
	Code               string     `gorm:"column:code;not null"`
	Name               *string    `gorm:"column:name"`
	ValidFrom          *time.Time `gorm:"column:valid_from"`
	ValidTo            *time.Time `gorm:"column:valid_to"`
	Active             *string    `gorm:"column:active"`
	UReembol           *string    `gorm:"column:u_reembol"`
	UFactur            *string    `gorm:"column:u_factur"`
	UMonedaTarifa      *string    `gorm:"column:u_moneda_tarifa"`
	UTarPlana          *float64   `gorm:"column:u_tar_plana"`
	UIdioma            *string    `gorm:"column:u_idioma"`
	UY                 *string    `gorm:"column:u_y"`
	UMontoFijo         *float64   `gorm:"column:u_monto_fijo"`
	UComentarios       *string    `gorm:"column:u_comentarios"`
	UEstado            *string    `gorm:"column:u_estado"`
	UClienCode         *string    `gorm:"column:u_clien_code"`
	UClienNom          *string    `gorm:"column:u_clien_nom"`
	UFormaCobro        *string    `gorm:"column:u_forma_cobro"`
	UFechaCreacionP    *time.Time `gorm:"column:u_fecha_creacion_p"`
	UAreaProyecto      *string    `gorm:"column:u_area_proyecto"`
	UAreaProyectoC     *string    `gorm:"column:u_area_proyecto_code"`
	UAbogadoEncargado  *string    `gorm:"column:u_abogado_encargado"`
	UTarifa            *float64   `gorm:"column:u_tarifa"`
	UHorasRetainer     *float64   `gorm:"column:u_horas_retainer"`
	URegional          *string    `gorm:"column:u_regional"`
	UEmbaidtm          *string    `gorm:"column:u_embaidtm"`
	UGastoReembolsable *string    `gorm:"column:u_gasto_reembolsable"`
	UIncluyeIVA        *string    `gorm:"column:u_incluye_iva"`
	UMonedaProyecto    *string    `gorm:"column:u_moneda_proyecto"`
	USocResponsable    *string    `gorm:"column:u_soc_responsable"`
	UTipoHonorario     *string    `gorm:"column:u_tipo_honorario"`
	UCodAnterior       *int32     `gorm:"column:u_cod_anterior"`
	USucursal          *string    `gorm:"column:u_sucursal"`
	SyncUpdatedAt      time.Time  `gorm:"column:sync_updated_at;autoUpdateTime;not null"`
	CompanyDB          *string    `gorm:"column:company_db"`
	ResponsibleID      *int32     `gorm:"column:responsible_id"`
	Issuer             *string    `gorm:"column:issuer"`
	IdSubareaTM       *string    `gorm:"column:id_subarea_tm"`
	SubareaDescription *string    `gorm:"column:subarea_description"`
}

func (Project) TableName() string {
	return "projects"
}
