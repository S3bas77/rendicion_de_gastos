package repository

import (
	"GoTest/internal/modules/adm/domain/models"
	"log"
	"time"

	"github.com/jmoiron/sqlx"
)

// ParametroRepository define los métodos para la base de datos
type ParametroRepository interface {
	GetAll() ([]models.Parametro, error)
	GetByID(id int) (*models.Parametro, error)
	Create(p *models.Parametro) error
}

// parametroRepo implementa ParametroRepository
type parametroRepo struct {
	db *sqlx.DB
}

// NewParametroRepository crea un nuevo repositorio de parámetros
func NewParametroRepository(db *sqlx.DB) ParametroRepository {
	return &parametroRepo{db: db}
}

// GetAll obtiene todos los parámetros de la base de datos
func (r *parametroRepo) GetAll() ([]models.Parametro, error) {
	var parametros []models.Parametro
	query := `SELECT id, nombre, codigo, estado, empresa, fecha_creacion, fecha_modificacion, usuario_modificacion FROM parametros`

	err := r.db.Select(&parametros, query)
	if err != nil {
		log.Printf("❌ Error obteniendo parámetros: %v", err)
		return nil, err
	}

	return parametros, nil
}

// GetByID obtiene un único parámetro por su ID
func (r *parametroRepo) GetByID(id int) (*models.Parametro, error) {
	var parametro models.Parametro
	query := `SELECT id, nombre, codigo, estado, empresa, fecha_creacion, fecha_modificacion, usuario_modificacion FROM parametros WHERE id = $1`

	err := r.db.Get(&parametro, query, id)
	if err != nil {
		log.Printf("❌ Error obteniendo parámetro con ID %d: %v", id, err)
		return nil, err
	}

	return &parametro, nil
}

// Create agrega un nuevo parámetro a la base de datos
func (r *parametroRepo) Create(p *models.Parametro) error {
	query := `INSERT INTO parametros (nombre, codigo, estado, empresa, fecha_creacion, fecha_modificacion, usuario_modificacion) 
              VALUES (:nombre, :codigo, :estado, :empresa, :fecha_creacion, :fecha_modificacion, :usuario_modificacion) RETURNING id`

	p.FechaCreacion = time.Now()
	p.FechaModificacion = time.Now()

	rows, err := r.db.NamedQuery(query, p)
	if err != nil {
		log.Printf("❌ Error al insertar parámetro: %v", err)
		return err
	}
	defer rows.Close()

	if rows.Next() {
		err = rows.Scan(&p.ID)
		if err != nil {
			return err
		}
	}

	return nil
}
