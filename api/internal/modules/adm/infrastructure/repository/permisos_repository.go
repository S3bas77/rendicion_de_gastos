package repository

import (
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"fmt"

	"gorm.io/gorm"
)

// Alias de tipo para valor unico
type modelPermiso = models.Permiso

type permisoRepository struct {
	db *gorm.DB
}

func NewPermisoRepository(db *gorm.DB) ports.PermisoPort {
	return &permisoRepository{db: db}
}

func (r *permisoRepository) Create(obj *modelPermiso) error {
	return r.db.Create(obj).Error
}

func (r *permisoRepository) Update(obj *modelPermiso) error {
	return r.db.Save(obj).Error
}

func (r *permisoRepository) GetAll() ([]*modelPermiso, error) {
	var lista []*modelPermiso
	if err := r.db.Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *permisoRepository) GetByID(id uint) (*modelPermiso, error) {
	var obj modelPermiso
	if err := r.db.First(&obj, id).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}
func (r *permisoRepository) GetByUserName(username string) (*modelPermiso, error) {
	var obj modelPermiso
	if err := r.db.First(&obj, username).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

func (r *permisoRepository) FindByCondition(cond map[string]interface{}) ([]*modelPermiso, error) {
	var lista []*modelPermiso
	if err := r.db.Where(cond).Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *permisoRepository) Delete(id uint) error {
	return r.db.Delete(&modelPermiso{}, id).Error
}

func (r *permisoRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&modelPermiso{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// GetPermisos obtiene todos los permisos asignados a un usuario, usando consultas por lotes.
func (r *permisoRepository) GetPermisos(username string) ([]*models.Permiso, error) {
	// 1. Obtener ID del usuario
	var user models.Usuario
	if err := r.db.
		Model(&models.Usuario{}).
		Select("id").
		Where("username = ?", username).
		Take(&user).Error; err != nil {
		return nil, fmt.Errorf("usuario no encontrado: %w", err)
	}

	// 2. IDs de grupos a los que pertenece el usuario
	var grupoIDs []int
	if err := r.db.
		Model(&models.UsuarioGrupo{}).
		Where("usuario_id = ?", user.ID).
		Pluck("grupo_id", &grupoIDs).Error; err != nil {
		return nil, fmt.Errorf("error obteniendo grupos: %w", err)
	}
	if len(grupoIDs) == 0 {
		return nil, nil
	}

	// 3. IDs de roles para esos grupos
	var roleIDs []int
	if err := r.db.
		Model(&models.GrupoRol{}).
		Where("grupo_id IN ?", grupoIDs).
		Pluck("rol_id", &roleIDs).Error; err != nil {
		return nil, fmt.Errorf("error obteniendo roles: %w", err)
	}
	if len(roleIDs) == 0 {
		return nil, nil
	}

	// 4. IDs de permisos para esos roles
	var permisoIDs []int
	if err := r.db.
		Model(&models.RolPermiso{}).
		Where("rol_id IN ?", roleIDs).
		Pluck("permiso_id", &permisoIDs).Error; err != nil {
		return nil, fmt.Errorf("error obteniendo IDs de permisos: %w", err)
	}
	if len(permisoIDs) == 0 {
		return nil, nil
	}

	// 5. Cargar permisos únicos
	var permisos []models.Permiso
	if err := r.db.
		Where("id IN ?", permisoIDs).
		Find(&permisos).Error; err != nil {
		return nil, fmt.Errorf("error obteniendo permisos: %w", err)
	}

	// Convertir slice de valores a slice de punteros
	result := make([]*models.Permiso, len(permisos))
	for i := range permisos {
		result[i] = &permisos[i]
	}
	return result, nil
}
