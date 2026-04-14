package repository

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type processVariableRepo struct {
	db *gorm.DB
}

func NewProcessVariableRepository(db *gorm.DB) ports.SyncProcessVariablesPort {
	return &processVariableRepo{db: db}
}

func (r *processVariableRepo) GetAll(condition map[string]interface{}) ([]models.ProcessVariable, error) {
	var variables []models.ProcessVariable
	err := r.db.Where(condition).Find(&variables).Error
	return variables, err
}

func (r *processVariableRepo) GetByProcessId(condition map[string]interface{}) ([]models.ProcessVariable, error) {
	var variable []models.ProcessVariable
	err := r.db.Where(condition).Find(&variable).Error
	return variable, err
}

func (r *processVariableRepo) Create(p *models.ProcessVariable) error {
	
	 err := r.db.Create(p).Error
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			// Código 23505 = unique_violation
			if pgErr.Code == "23505" {
				fmt.Printf("duplicado: ya existe un grupo con ese valor único (%s)\n", pgErr.ConstraintName)
			}
		}
	//	return err
	}
	return nil
}
func (r *processVariableRepo) Update(p *models.ProcessVariable) error {
	return r.db.Save(p).Error
}
