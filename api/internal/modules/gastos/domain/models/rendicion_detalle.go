package models

import (
	mastersmodels "GoTest/internal/modules/masters/domain/models"
	"time"
)

type RendicionDetalle struct {
	ID                  int `gorm:"column:id;primaryKey;autoIncrement" json:"id" db:"id"`
	RendicionCabeceraID int `gorm:"column:rendicion_cabecera_id"       json:"rendicion_cabecera_id" db:"rendicion_cabecera_id"`

	// Proveedor (opcional)
	ProveedorID *int                    `gorm:"column:proveedor_id" json:"proveedor_id,omitempty" db:"proveedor_id"`
	Proveedor   *mastersmodels.Supplier `gorm:"foreignKey:ProveedorID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"proveedor,omitempty"`

	// Subcategoría (opcional)  <<< CAMBIO AQUÍ
	GastoSubcategoriaID *int               `gorm:"column:gasto_subcategoria_id" json:"gasto_subcategoria_id,omitempty" db:"gasto_subcategoria_id"`
	GastoSubcategoria   *GastoSubcategoria `gorm:"foreignKey:GastoSubcategoriaID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:SET NULL" json:"gasto_subcategoria,omitempty"`

	RespaldoTipo              *string   `gorm:"column:respaldo_tipo;type:varchar(50)"               json:"respaldo_tipo,omitempty" db:"respaldo_tipo"`
	RespaldoFecha             time.Time `gorm:"column:respaldo_fecha"                                json:"respaldo_fecha" db:"respaldo_fecha"`
	RespaldoConcepto          *string   `gorm:"column:respaldo_concepto;type:varchar(50)"            json:"respaldo_concepto,omitempty" db:"respaldo_concepto"`
	RespaldoNumeroFactura     *string   `gorm:"column:respaldo_numero_factura;type:varchar(50)"      json:"respaldo_numero_factura,omitempty" db:"respaldo_numero_factura"`
	RespaldoNumeroRecibo      *string   `gorm:"column:respaldo_numero_recibo;type:varchar(50)"       json:"respaldo_numero_recibo,omitempty" db:"respaldo_numero_recibo"`
	RespaldoNumeroTransaccion *string   `gorm:"column:respaldo_numero_transaccion;type:varchar(50)"  json:"respaldo_numero_transaccion,omitempty" db:"respaldo_numero_transaccion"`
	RespaldoImporte           float64   `gorm:"column:respaldo_importe;type:numeric(10,2);not null"  json:"respaldo_importe" db:"respaldo_importe"`
	RespaldoObservacion       *string   `gorm:"column:respaldo_observacion;type:varchar(555)"        json:"respaldo_observacion,omitempty" db:"respaldo_observacion"`

	// Nuevos campos que agregaste antes
	RespaldoRazonSocial        *string `gorm:"column:respaldo_razon_social;type:varchar(200)"       json:"respaldo_razon_social,omitempty" db:"respaldo_razon_social"`
	RespaldoNIT                *string `gorm:"column:respaldo_nit;type:varchar(30)"                  json:"respaldo_nit,omitempty" db:"respaldo_nit"`
	RespaldoCodigoAlfanumerico *string `gorm:"column:respaldo_codigo_alfanumerico;type:varchar(50)"  json:"respaldo_codigo_alfanumerico,omitempty" db:"respaldo_codigo_alfanumerico"`

	DocFisico *string `gorm:"column:doc_fisico;type:varchar(50)" json:"doc_fisico,omitempty" db:"doc_fisico"`
	// Campo Impuesto
	Impuesto *string `gorm:"column:impuesto;type:varchar(50)" json:"impuesto,omitempty" db:"impuesto"`

	ParentTipo *string `gorm:"column:parent_tipo;type:varchar(50)" json:"parent_tipo,omitempty" db:"parent_tipo"`

	// NUEVO: cuenta de destino y posición principal
	CuentaDestino     *string `json:"cuenta_destino" gorm:"column:cuenta_destino"`
	PosicionPrincipal *string `json:"posicion_principal" gorm:"column:posicion_principal"`

	Status         string    `gorm:"column:status;type:char(1);not null;default:'A'"  json:"status" db:"status"`
	UserCreated    *string   `gorm:"column:user_created;type:varchar(50)"             json:"user_created,omitempty" db:"user_created"`
	DateCreated    time.Time `gorm:"column:date_created;autoCreateTime"               json:"date_created" db:"date_created"`
	UserUpdated    *string   `gorm:"column:user_updated;type:varchar(50)"             json:"user_updated,omitempty" db:"user_updated"`
	DateUpdated    time.Time `gorm:"column:date_updated;autoUpdateTime"               json:"date_updated" db:"date_updated"`
	CodeProject    *string   `gorm:"column:code_project;type:varchar(50)" json:"code_project,omitempty" db:"code_project"`
	CodeRegion     *string   `gorm:"column:code_region;type:varchar(10)" json:"code_region,omitempty" db:"code_region"`
	CodeArea       *string   `gorm:"column:code_area;type:varchar(10)" json:"code_area,omitempty" db:"code_area"`
	CodeCenterCost *string   `gorm:"column:code_center_cost;type:varchar(60)" json:"code_center_cost,omitempty" db:"code_center_cost"`
}

func (RendicionDetalle) TableName() string { return "rendicion_detalle" }
