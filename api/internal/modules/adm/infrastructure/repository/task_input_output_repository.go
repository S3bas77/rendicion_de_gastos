package repository

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"
)

type taskInputOutputRepository struct {
	db *gorm.DB
}

func NewTaskInputOutputRepository(db *gorm.DB) ports.TaskInputOutputPort {
	return &taskInputOutputRepository{db: db}
}
func (r *taskInputOutputRepository) GetByID(id uint) (*models.TaskInputsOutputs, error) {
	var c models.TaskInputsOutputs
	if err := r.db.First(&c, id).Error; err != nil {
		return nil, err
	}
	return &c, nil
}
func (r *taskInputOutputRepository) GetAll(condition map[string]interface{}) ([]models.TaskInputsOutputs, error) {
	var list []models.TaskInputsOutputs
	err := r.db.Where(condition).Find(&list).Error
	return list, err
}

func (r *taskInputOutputRepository) GetByProcessId(condition map[string]interface{}) ([]models.TaskInputsOutputs, error) {
	var list []models.TaskInputsOutputs
	err := r.db.Where(condition).Find(&list).Error
	return list, err
}
func (r *taskInputOutputRepository) GetByTaskNameProcessId(condition map[string]interface{}) ([]models.TaskInputsOutputs, error) {

	var list []models.TaskInputsOutputs
	err := r.db.Where(condition).Find(&list).Error
	return list, err

	/* 	query := `SELECT id, label_name, associated_name, task_name, process_id, direction, var_name, var_type, var_order, active
	   	          FROM task_inputs_outputs
	   	          WHERE process_id = $1 AND task_name = $2 AND active = true`

	   	err := r.db.Select(&list, query, processId, taskName)
	   	if err != nil {
	   		log.Printf("❌ Error obteniendo task_inputs_outputs para process_id %s: %v", processId, err)
	   		return nil, err
	   	}

	   	return list, nil */
}

func (r *taskInputOutputRepository) Create(p *models.TaskInputsOutputs) error {
	err := r.db.Create(p).Error
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			// Código 23505 = unique_violation
			if pgErr.Code == "23505" {
				fmt.Printf("duplicado: ya existe un grupo con ese valor único (%s)\n", pgErr.ConstraintName)
			}
		}

	}
	return nil
}

func (r *taskInputOutputRepository) Update(p *models.TaskInputsOutputs) error {
	return r.db.Save(p).Error
}

// Exists implements ports.TaskInputOutputPort.
func (r *taskInputOutputRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&models.TaskInputsOutputs{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}
