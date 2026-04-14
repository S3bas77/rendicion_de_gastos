package persistence

import (
	"GoTest/internal/modules/masters/domain/models"
	"GoTest/internal/modules/masters/domain/ports"

	"gorm.io/gorm"
)

type ProjectRepository struct {
	db *gorm.DB
}

func NewProjectRepo(db *gorm.DB) ports.ProjectPort {
	return &ProjectRepository{db: db}
}

/* func (r *ProjectRepository) Create(bu *models.Project) error {
	return r.db.Create(bu).Error
} */

/* func (r *ProjectRepository) GetByID(id int) (*models.Project, error) {
	var bu models.Project
	if err := r.db.First(&bu, id).Error; err != nil {
		return nil, err
	}
	return &bu, nil
} */

func (r *ProjectRepository) GetAll() ([]*models.Project, error) {
	var units []*models.Project
	if err := r.db.Where("responsible_id is not null").Find(&units).Error; err != nil {
		return nil, err
	}
	return units, nil
}

/*
func (r *ProjectRepository) Update(bu *models.Project) error {
	project, err := r.GetByID(bu.ID)
	if err != nil {
		return err
	}
	return r.db.Model(project).Omit("date_created").Updates(bu).Error
} */

/* func (r *ProjectRepository) Delete(id int) error {
	return r.db.Delete(&models.Project{}, id).Error
} */

// GetByUClient implements ports.ProjectPort.
func (r *ProjectRepository) GetByUClient(uClient string) ([]*models.Project, error) {
	var proj []*models.Project

	if err := r.db.
		Where("u_clien_code = ? AND u_estado = ? AND u_gasto_reembolsable = ?", uClient, "A", "Si").
		Where("responsible_id IS NOT NULL").
		Find(&proj).Error; err != nil {
		return nil, err
	}

	return proj, nil
}

func (r *ProjectRepository) GetAdministrative(allowedClients []string) ([]*models.Project, error) {
	//log.Println("GetAdministrative called")

	var proj []*models.Project

	if len(allowedClients) == 0 {
		// Si la lista viene vacía, devolvemos vacío sin ir a la BD
		return proj, nil
	}

	if err := r.db.
		Where("u_clien_code IN ?", allowedClients).
		Find(&proj).Error; err != nil {
		return nil, err
	}

	return proj, nil
}
