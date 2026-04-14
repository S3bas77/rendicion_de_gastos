package repository

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"fmt"
	"time"

	"gorm.io/gorm"
)

// CodigoFormRepository provides methods to interact with the database for operations
// related to "CodigoForm" entities. It uses a GORM database connection to perform
// CRUD operations and encapsulates all database access logic for CodigoForm.
type CodigoFormRepository struct {
	db *gorm.DB
}

// NewCodigoFormRepository creates a new instance of CodigoFormRepository that implements the ports.CodigoFormPort interface.
// It takes a GORM database connection as a parameter and returns the repository.
//
// Parameters:
//   - db: a pointer to a gorm.DB instance representing the database connection.
//
// Returns:
//   - ports.CodigoFormPort: an implementation of the CodigoFormPort interface.
func NewCodigoFormRepository(db *gorm.DB) ports.CodeFormPort {
	return &CodigoFormRepository{db: db}
}

// GetSequence retrieves the current sequence number for a given form type.
// It executes a raw SQL query to call the code_form function and returns the sequence number.
func (r *CodigoFormRepository) GetSequence(formType string) (int, error) {
	var sequence int
	anio := time.Now().Year()

	err := r.db.Raw("SELECT get_code_form_seq(?, ?)", formType, anio).
		Scan(&sequence).Error
	if err != nil {
		return 0, fmt.Errorf("error obtaining sequence: %w", err)
	}
	return sequence, nil
}

// Create inserts a new CodigoSecuencial record into the database.
// It returns an error if the operation fails.
func (r *CodigoFormRepository) Create(seq *models.CodeForm) error {
	return r.db.Create(seq).Error
}

// GetAll retrieves all CodigoSecuencial records from the database.
// It returns a slice of CodigoSecuencial and an error if the operation fails.
func (r *CodigoFormRepository) GetAll() ([]models.CodeForm, error) {
	var seq []models.CodeForm
	err := r.db.Find(&seq).Error
	return seq, err
}

// Update updates the given CodigoSecuencial record in the database.
// It saves the changes made to the seq object and returns an error if the operation fails.
//
// Parameters:
//   - seq: A pointer to the CodigoSecuencial model to be updated.
//
// Returns:
//   - error: An error if the update operation fails, otherwise nil.
func (r *CodigoFormRepository) Update(seq *models.CodeForm) error {
	return r.db.Save(seq).Error
}
