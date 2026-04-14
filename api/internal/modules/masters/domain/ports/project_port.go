package ports

import (
	"GoTest/internal/modules/masters/domain/models"
)

type ProjectPort interface {
	//Create(bu *models.Project) error
	//GetByID(id int) (*models.Project, error)
	GetByUClient(uClient string) ([]*models.Project, error)
	GetAll() ([]*models.Project, error)
	GetAdministrative(allowedClients []string) ([]*models.Project, error)
	//Update(bu *models.Project) error
	//Delete(id int) error
}
