package ports

import "GoTest/internal/modules/adm/domain/models"

// CodigoFormPort defines the interface for managing sequential codes associated with forms.
// It provides methods to create, update, retrieve all codes, and obtain the current sequence number for a given form type.
type CodeFormPort interface {
	Create(user *models.CodeForm) error
	Update(user *models.CodeForm) error
	GetAll() ([]models.CodeForm, error)
	GetSequence(formType string) (int, error)
}
