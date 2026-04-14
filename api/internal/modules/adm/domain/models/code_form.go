package models

/// <summary>
/// The CodeForm struct represents a sequential code associated with a specific form type.
type CodeForm struct {
	FormType     string `gorm:"column:form_type;primaryKey;type:text;not null"`
	Anio         int    `gorm:"column:anio;primaryKey;not null"`
	SequenceForm int    `gorm:"column:sequence_form;not null;default:1000000"`
}

// TableName returns the name of the database table associated with the CodeForm struct.
// It is used by GORM to map the struct to the correct table in the database.
// In this case, the table name is "code_form".
func (CodeForm) TableName() string {
	return "code_form"
}
