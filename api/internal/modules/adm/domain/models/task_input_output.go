package models

type TaskInputsOutputs struct {
	ID             int    `gorm:"id"`
	LabelName      string `gorm:"label_name"`
	AssociatedName string `gorm:"associated_name"`
	TaskName       string `gorm:"task_name"`
	ProcessID      string `gorm:"process_id"`
	Direction      string `gorm:"direction"`
	VarName        string `gorm:"var_name"`
	VarType        string `gorm:"var_type"`
	VarOrder       int    `gorm:"var_order"`
	Active         bool   `gorm:"active"`
}
