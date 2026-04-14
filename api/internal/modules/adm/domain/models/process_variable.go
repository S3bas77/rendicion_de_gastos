package models

// ProcessVariable representa la estructura de la tabla process_variable
type ProcessVariable struct {
    ID       int    `gorm:"id"`
    LabelName string `gorm:"label_name"`
    ProcessId string `gorm:"process_id"` 
    VarName  string `gorm:"var_name"`
    VarType  string `gorm:"var_type"`
    VarOrder int    `gorm:"var_order"`
    Active   bool   `gorm:"active"`
}
func (ProcessVariable) TableName() string {
    return "process_variable"
}