package models

type EmployeeBusinessUnit struct {
	ID             int    `gorm:"column:id;primaryKey;autoIncrement" json:"id"`
	EmployeeID     int    `gorm:"column:employee_id;not null" json:"employee_id"`
	BusinessUnitID int    `gorm:"column:business_unit_id;not null" json:"business_unit_id"`
	Default        bool   `gorm:"column:default;not null" json:"default"`
	Status         string `gorm:"size:1;not null;default:'A'" json:"status"`
}

func (EmployeeBusinessUnit) TableName() string {
	return "employee_business_units"
}
