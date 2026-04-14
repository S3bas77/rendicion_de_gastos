// internal/modules/masters/domain/ports/reference_centers_port.go
package ports

import (
	"GoTest/internal/modules/masters/domain/models"
	"context"
)

type ReferenceCentersPort interface {
	Create(rc *models.ReferenceCenter) error
	GetByID(id int) (*models.ReferenceCenter, error)
	GetAll() ([]*models.ReferenceCenter, error)
	Update(rc *models.ReferenceCenter) error
	Delete(id int) error

	GetByCode(ctx context.Context, code string) (*models.ReferenceCenter, error)
}
