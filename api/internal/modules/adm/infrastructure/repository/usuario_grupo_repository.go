package repository

import (
	"GoTest/internal/modules/adm/domain/dto"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"fmt"
	"github.com/pkg/errors"

	"gorm.io/gorm"
)

// Alias de tipo para valor unico
type modelUsuarioGrupo = models.UsuarioGrupo

type usuarioGrupoRepository struct {
	db *gorm.DB
}

func NewUsuarioGrupoRepository(db *gorm.DB) ports.UsuarioGrupoPort {
	return &usuarioGrupoRepository{db: db}
}

func (r *usuarioGrupoRepository) Create(obj *modelUsuarioGrupo) error {
	return r.db.Create(obj).Error
}

func (r *usuarioGrupoRepository) Update(obj *modelUsuarioGrupo) error {
	return r.db.Save(obj).Error
}

func (r *usuarioGrupoRepository) GetAll() ([]*modelUsuarioGrupo, error) {
	var lista []*modelUsuarioGrupo
	if err := r.db.Preload("Usuario").Preload("Grupo").Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *usuarioGrupoRepository) GetByID(id uint) (*modelUsuarioGrupo, error) {
	var obj modelUsuarioGrupo
	if err := r.db.First(&obj, id).Error; err != nil {
		return nil, err
	}
	return &obj, nil
}

func (r *usuarioGrupoRepository) FindByCondition(cond map[string]interface{}) ([]*modelUsuarioGrupo, error) {
	var lista []*modelUsuarioGrupo
	if err := r.db.Where(cond).Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

func (r *usuarioGrupoRepository) Delete(id uint) error {
	return r.db.Delete(&modelUsuarioGrupo{}, id).Error
}

func (r *usuarioGrupoRepository) GetByUserID(id uint, preload bool) ([]*modelUsuarioGrupo, error) {
	var lista []*modelUsuarioGrupo

	query := r.db.Where("usuario_id = ?", id)

	if preload {
		query = query.Preload("Usuario").Preload("Grupo")
	}

	if err := query.Find(&lista).Error; err != nil {
		return nil, err
	}
	return lista, nil
}

// GetByUserAndGroup obtiene un registro usuario-grupo filtrando por usuario y grupo.
// Si preload es true, incluye las relaciones asociadas (Usuario, Grupo).
func (r *usuarioGrupoRepository) GetByUserAndGroup(userID, groupID uint, preload bool) (*modelUsuarioGrupo, error) {
	var result modelUsuarioGrupo

	query := r.db.Model(&modelUsuarioGrupo{}).
		Where("usuario_id = ? AND grupo_id = ?", userID, groupID)

	if preload {
		query = query.Preload("Usuario").Preload("Grupo")
	}

	if err := query.First(&result).Error; err != nil {
		// Si no se encuentra, retornamos nil sin error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		// Si hay otro tipo de error, lo propagamos
		return nil, fmt.Errorf("error retrieving usuario_grupo for userID=%d, groupID=%d: %w", userID, groupID, err)
	}

	return &result, nil
}

func (r *usuarioGrupoRepository) DeleteByUserID(id uint) error {
	return r.db.
		Where("usuario_id = ?", id).
		Delete(&modelUsuarioGrupo{}).
		Error
}

func (r *usuarioGrupoRepository) Exists(id uint) (bool, error) {
	var count int64
	err := r.db.Model(&modelUsuarioGrupo{}).Where("id = ?", id).Count(&count).Error
	return count > 0, err
}

// Método para obtener el usuario con menos asignaciones
// Crear una estructura intermedia para capturar los resultados
type UsuarioAsignaciones struct {
	UsuarioID         uint  `json:"usuario_id"`
	GrupoID           uint  `json:"grupo_id"`
	AsignacionesCount int64 `json:"asignaciones_count"`
}

// Obtener el usuario con menos asignaciones para un grupo
// Obtener el usuario con menos asignaciones para un grupo
func (r *usuarioGrupoRepository) GetUsuarioConMenosAsignacionesBackup(grupoID uint) (*dto.UsuarioAsignaciones, error) {
	var result dto.UsuarioAsignaciones

	// Ejecutar la consulta SQL con Preload
	err := r.db.Table("expense_requests er").
		Select("g.usuario_id, g.grupo_id, COUNT(er.id) as asignaciones_count").
		Joins("INNER JOIN usuario_grupo g ON er.usuario_asignado_id = g.usuario_id").
		Where("g.grupo_id = ?", grupoID).
		Group("g.usuario_id, g.grupo_id").
		Order("asignaciones_count ASC").
		Limit(1).
		Preload("Usuario"). // Preload de la relación Usuario
		Preload("Grupo").   // Preload de la relación Grupo
		Find(&result).Error // Usamos Find() en lugar de Scan()

	// Si hubo un error en la consulta, lo retornamos
	if err != nil {
		return nil, err
	}

	// Si no encontramos un usuario con asignaciones, buscamos usuarios que pertenezcan al grupo
	if result.Usuario == nil {
		err = r.db.Table("usuario_grupo g").
			Select("g.usuario_id, g.grupo_id").
			Where("g.grupo_id = ?", grupoID).
			Where("estado = ?", "A").
			Preload("Usuario"). // Preload de la relación Usuario
			Preload("Grupo").   // Preload de la relación Grupo
			Limit(1).           // Limitamos a 1, si quieres más puedes quitar este límite
			Find(&result).Error

		// Si hubo un error en la segunda consulta, lo retornamos
		if err != nil {
			return nil, err
		}
	}

	if result.Usuario != nil {
		result.Usuario.Pass = ""
	}

	return &result, nil
}

func (r *usuarioGrupoRepository) GetUsuarioConMenosAsignaciones(grupoID uint) (*dto.UsuarioAsignaciones, error) {
	var res dto.UsuarioAsignaciones

	err := r.db.Transaction(func(tx *gorm.DB) error {
		// Serializa la selección dentro del grupo
		if err := tx.Exec(`SELECT pg_advisory_xact_lock(?)`, int64(grupoID)).Error; err != nil {
			return err
		}

		// Selección del candidato
		sub := tx.Table("usuario_grupo AS ug").
			Select(`
                ug.usuario_id,
                ug.grupo_id,
                COUNT(er.id) AS asignaciones_count,
                COALESCE(MAX(er.date_created), to_timestamp(0)) AS last_assigned_at`).
			Joins(`JOIN grupos AS g ON g.id = ug.grupo_id AND g.estado = 'A'`).
			Joins(`JOIN usuario AS u ON u.id = ug.usuario_id AND u.estado = 'A'`).
			Joins(`LEFT JOIN expense_requests AS er
                     ON er.usuario_asignado_id = ug.usuario_id
                    AND er.group_id = ug.grupo_id
                    AND er.status = 'A'`).
			Where("ug.grupo_id = ? AND ug.estado = 'A'", grupoID).
			Group("ug.usuario_id, ug.grupo_id").
			Order("asignaciones_count ASC, last_assigned_at ASC").
			Limit(1)

		if err := sub.Scan(&res).Error; err != nil {
			return err
		}
		if res.UsuarioID == 0 {
			return fmt.Errorf("no hay usuarios activos en el grupo %d", grupoID)
		}

		// Preload de detalles
		if err := tx.Table("usuario_grupo").
			Where("usuario_id = ? AND grupo_id = ?", res.UsuarioID, res.GrupoID).
			Preload("Usuario").
			Preload("Grupo").
			Take(&res).Error; err != nil {
			return err
		}

		return nil
	})
	if err != nil {
		return nil, err
	}

	if res.Usuario != nil {
		res.Usuario.Pass = ""
	}
	return &res, nil
}
