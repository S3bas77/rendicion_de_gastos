// internal/modules/gastos/application/usecase/proveedor_service.go
package usecase

import (
	"GoTest/internal/modules/gastos/domain/models"
	"GoTest/internal/modules/gastos/domain/ports"
)

// Alias para acortar
type modelProveedor = models.Proveedor

type ProveedorService struct {
	api ports.ProveedorPort
}

func NewProveedorService(api ports.ProveedorPort) *ProveedorService {
	return &ProveedorService{api: api}
}

// CRUD básico
func (s *ProveedorService) Create(obj *modelProveedor) error {
	return s.api.Create(obj)
}

func (s *ProveedorService) Update(obj *modelProveedor) error {
	return s.api.Update(obj)
}

func (s *ProveedorService) GetAll() ([]*modelProveedor, error) {
	return s.api.GetAll()
}

func (s *ProveedorService) GetByID(id uint) (*modelProveedor, error) {
	return s.api.GetByID(id)
}

func (s *ProveedorService) Delete(id uint) error {
	return s.api.Delete(id)
}

func (s *ProveedorService) Exists(id uint) (bool, error) {
	return s.api.Exists(id)
}

// Búsquedas adicionales
func (s *ProveedorService) GetByNIT(nit string) (*modelProveedor, error) {
	return s.api.GetByNIT(nit)
}

func (s *ProveedorService) ExistsByNIT(nit string) (bool, error) {
	return s.api.ExistsByNIT(nit)
}

func (s *ProveedorService) FindByCondition(cond map[string]interface{}) ([]*modelProveedor, error) {
	return s.api.FindByCondition(cond)
}

// Buscar por nombre (case-insensitive, contiene %nombre%)
func (s *ProveedorService) FindByNombre(nombre string) ([]*modelProveedor, error) {
	return s.api.FindByNombre(nombre)
}
