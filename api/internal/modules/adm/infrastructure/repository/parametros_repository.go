package repository

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"

	"gorm.io/gorm"
)

// Alias de tipo para facilitar el manejo del modelo
type modelParametros = models.Parametros

type parametrosRepository struct {
	db *gorm.DB
}

// NewParametroRepository inicializa el repositorio y devuelve una instancia
func NewParametrosRepository(db *gorm.DB) ports.ParametrosPort {
	return &parametrosRepository{db: db}
}

// Create inserta un nuevo parámetro en la base de datos
func (r *parametrosRepository) Create(obj *modelParametros) error {
	return r.db.Create(obj).Error
}

// Update actualiza un parámetro existente
func (r *parametrosRepository) Update(obj *modelParametros) error {
	return r.db.Save(obj).Error
}

// GetAll obtiene todos los parámetros
func (r *parametrosRepository) GetAll() ([]*modelParametros, error) {
	var lista []*modelParametros
	if err := r.db.Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

// GetByID busca un parámetro por su ID
func (r *parametrosRepository) GetByID(id uint) (*modelParametros, error) {
	var obj modelParametros
	if err := r.db.First(&obj, id).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

// GetByCodigo busca un parámetro por su código único
func (r *parametrosRepository) GetByCodigo(codigo string) (*modelParametros, error) {
	var obj modelParametros
	if err := r.db.Where("codigo = ?", codigo).First(&obj).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

// FindByGrupo obtiene parámetros filtrando por grupo
func (r *parametrosRepository) FindByGrupo(grupo string) ([]*modelParametros, error) {
	var lista []*modelParametros
	if err := r.db.Where("grupo = ?", grupo).Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

// Delete elimina un parámetro por su ID
func (r *parametrosRepository) Delete(id uint) error {
	return r.db.Delete(&modelParametros{}, id).Error
}

// Exists verifica si un parámetro existe en la base de datos
func (r *parametrosRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&modelParametros{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}
