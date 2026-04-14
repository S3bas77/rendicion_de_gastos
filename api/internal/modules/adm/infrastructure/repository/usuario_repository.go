package repository

import (
	"GoTest/internal/modules/adm/domain/dto"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	masterRepo "GoTest/internal/modules/masters/infrastructure/repository"
	"GoTest/internal/utils/filter"
	"context"
	"errors"
	"fmt"

	"strings"
	"time"

	"gorm.io/gorm"
)

// Alias de tipo para valor unico
type modelUsuario = models.Usuario

type usuarioRepository struct {
	base masterRepo.BaseRepository[models.Usuario]
	db   *gorm.DB
}

// GetUsuario implements ports.UsuarioPort.
func (r *usuarioRepository) GetUsuario(ctx context.Context, filters []filter.FieldSearch) (*models.Usuario, error) {
	query := r.db.WithContext(ctx).Model(&models.Usuario{})
	// Preloads normales
	// Aplicás el mismo flow de filtros + paginación
	lista, cantidad, err := r.base.ListAllWithQuery(ctx, query, filters, filter.Pagination{Page: 1, PageSize: 1, SortBy: "date_created", SortDesc: true})
	if err != nil {
		return nil, err
	}
	if cantidad != 0 {
		return lista[0], err
	}
	return nil, fmt.Errorf("Usuario no Encontrado: %v", filters)
}

func NewUsuarioRepository(db *gorm.DB) ports.UsuarioPort {
	return &usuarioRepository{
		base: *masterRepo.NewBaseRepository[models.Usuario](db),
		db:   db}
}

func (r *usuarioRepository) Create(obj *modelUsuario) error {
	return r.db.Create(obj).Error
}

func (r *usuarioRepository) Update(obj *modelUsuario) error {
	// Antes: return r.db.Save(obj).Error
	return r.db.Model(&models.Usuario{ID: obj.ID}).
		Omit("pass").
		Updates(obj).Error
}

func (r *usuarioRepository) UpdatePassword(obj *modelUsuario) error {
	return r.db.Save(obj).Error
}

func (r *usuarioRepository) GetAll() ([]*modelUsuario, error) {
	var lista []*modelUsuario
	if err := r.db.Preload("Employee").Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *usuarioRepository) GetByID(id uint) (*modelUsuario, error) {

	//var obj modelUsuario

	/* 	if err := r.db.First(&obj, id).Error; err != nil {
		return nil, err
	} */

	var u models.Usuario
	err := r.db.
		Preload("UsuarioGrupo").
		Preload("UsuarioGrupo.Grupo").
		Preload("Employee").
		Preload("Customer").
		Where("id = ?", id).
		First(&u).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil

}

func (r *usuarioRepository) GetDTOByEmail(email string) (*dto.UsuarioDTO, error) {
	var obj dto.UsuarioDTO
	if err := r.db.
		Model(&models.Usuario{}).
		Where("correo = ?", email).
		First(&obj).
		Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

func (r *usuarioRepository) FindByCondition(cond map[string]interface{}) ([]*modelUsuario, error) {
	var lista []*modelUsuario
	if err := r.db.Where(cond).Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *usuarioRepository) Delete(id uint) error {
	return r.db.Delete(&modelUsuario{}, id).Error
}

func (r *usuarioRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&modelUsuario{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

func (r *usuarioRepository) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) ([]*models.Usuario, int64, error) {
	query := r.db.WithContext(ctx).Model(&models.Usuario{})
	// Preloads normales
	// Aplicás el mismo flow de filtros + paginación
	return r.base.ListAllWithQuery(ctx, query, filters, pagination)

}

func (r *usuarioRepository) GetByUserName(username string) (*models.Usuario, error) {
	un := strings.TrimSpace(strings.ToLower(username))
	if un == "" {
		return nil, fmt.Errorf("username vacío")
	}

	var u models.Usuario
	err := r.db.
		Preload("UsuarioGrupo").
		Preload("UsuarioGrupo.Grupo").
		Preload("Employee").
		Preload("Customer").
		Where("LOWER(username) = ?", un).
		First(&u).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// Ya está bien; dejo versión homogénea por estilo
// repo
func (r *usuarioRepository) GetByEmail(email string) (*models.Usuario, error) {
	em := strings.TrimSpace(strings.ToLower(email))
	if em == "" {
		return nil, fmt.Errorf("email vacío")
	}

	var u models.Usuario
	err := r.db.
		Preload("Employee").
		Where("LOWER(correo) = ?", em).
		First(&u).Error

	if errors.Is(err, gorm.ErrRecordNotFound) {
		// devolvemos (nil, nil) o devolvemos el mismo gorm.ErrRecordNotFound,
		// depende de cómo quieras manejarlo arriba.
		// Si quieres que el service distinga, puedes devolver nil, nil.
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *usuarioRepository) GetUsuariosPorGrupo(grupoID int, businessUnitID int) ([]*models.Usuario, error) {
	var usuarios []*models.Usuario
	err := r.db.
		Table("usuario u").
		Joins("INNER JOIN usuario_grupo ug ON ug.usuario_id = u.id").
		Where("ug.grupo_id = ?", grupoID).
		Where("u.estado = ?", "A").
		//Where("u.business_unit_id = ?", businessUnitID).
		Find(&usuarios).Error

	if err != nil {
		return nil, err
	}
	return usuarios, nil
}

func (r *usuarioRepository) GetUsuarioPorGrupo(usuarioID int, grupoID int) (*models.Usuario, error) {
	var usuario models.Usuario

	// Realizamos la consulta para verificar si el usuario está en el grupo
	err := r.db.
		Table("usuario u").
		Joins("INNER JOIN usuario_grupo ug ON ug.usuario_id = u.id").
		Where("ug.grupo_id = ?", grupoID). // Verificar que el grupo sea el correcto
		Where("u.id = ?", usuarioID).      // Buscar al usuario por su ID
		Where("u.estado = ?", "A").        // Verificar que el usuario esté activo
		//Preload("Grupo").                  // Si es necesario, también precargamos el grupo
		First(&usuario).Error // Usamos First() ya que esperamos un solo resultado

	// Si no se encuentra el usuario o hubo un error, lo retornamos
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("usuario no encontrado o no pertenece al grupo")
		}
		return nil, err
	}

	return &usuario, nil
}

func (r *usuarioRepository) SetPassword(userID int, hashed string, mustChange bool) error {
	return r.db.Model(&models.Usuario{}).
		Where("id = ?", userID).
		Updates(map[string]any{
			"pass":                 hashed,
			"must_change_password": mustChange,
			"date_updated":         time.Now(),
			"user_updated":         "system",
		}).Error
}

// NUEVO: GetBySapCode
func (r *usuarioRepository) GetBySapCode(code string) (*models.Usuario, error) {
	clean := strings.TrimSpace(code)
	if clean == "" {
		return nil, fmt.Errorf("sap code vacío")
	}
	var u models.Usuario
	err := r.db.
		Preload("Employee").
		Preload("Customer").
		Where("sap_codigo_empleado = ?", clean).
		First(&u).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

// NUEVO: ExistsBySapCode con exclusión opcional por ID
func (r *usuarioRepository) ExistsBySapCode(code string, excludeID uint) (bool, error) {
	clean := strings.TrimSpace(code)
	if clean == "" {
		return false, nil
	}
	q := r.db.Model(&models.Usuario{}).Where("sap_codigo_empleado = ?", clean)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID)
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}

// ExistsByUserCodeSap con exclusión opcional por ID
func (r *usuarioRepository) ExistsByUserCodeSap(code string, excludeID uint) (bool, error) {
	clean := strings.TrimSpace(code)
	if clean == "" {
		return false, nil
	}
	q := r.db.Model(&models.Usuario{}).Where("user_code_sap = ?", clean)
	if excludeID > 0 {
		q = q.Where("id <> ?", excludeID) // Excluye el usuario actual si estamos editando
	}
	var count int64
	if err := q.Count(&count).Error; err != nil {
		return false, err
	}
	return count > 0, nil
}
