package persistence

import (
	"GoTest/internal/utils/filter"
	"context"

	"gorm.io/gorm"
//	"gorm.io/gorm/logger"
)

type BaseRepository[T any] struct {
	DB *gorm.DB
}

func NewBaseRepository[T any](db *gorm.DB) *BaseRepository[T] {
	return &BaseRepository[T]{DB: db}
}

func (r *BaseRepository[T]) Create(ctx context.Context, obj *T) error {
	return r.DB.WithContext(ctx).Create(obj).Error
}

func (r *BaseRepository[T]) GetByID(ctx context.Context, id uint) (*T, error) {
	var entity T
	if err := r.DB.WithContext(ctx).First(&entity, id).Error; err != nil {
		return nil, err
	}
	return &entity, nil
}

func (r *BaseRepository[T]) Update(ctx context.Context, obj *T) error {
	return r.DB.WithContext(ctx).Save(obj).Error
}

func (r *BaseRepository[T]) SoftDelete(ctx context.Context, id uint) error {
	var entity T
	return r.DB.WithContext(ctx).Model(&entity).Where("id = ?", id).Update("status", "I").Error
}

func (r *BaseRepository[T]) ListAllWithQuery(ctx context.Context, query *gorm.DB, filters []filter.FieldSearch, pagination filter.Pagination) ([]*T, int64, error) {
	var total int64
	var list []*T

	// 1) Filtros relacionales (EXISTS / NOT EXISTS)
	query, filters = filter.ApplyRelationalFilters(query, filters)

	// 2) Filtros normales (EQ/LIKE/GT/LT/IN, etc.)
	query = filter.ApplyFilters(query, filters)

	// (Opcional) ver SQL generado (útil ahora que no devuelve nada):
	// - sube a Info el logger de GORM para ver binds en consola
	//query = query.Session(&gorm.Session{Logger: logger.Default.LogMode(logger.Info)})
	// - dry run: captura SQL y variables
	dry := query.Session(&gorm.Session{DryRun: true})
	_ = filter.ApplyFilters(dry, nil) // noop para mantener simetría
	//logrus.Infof("[SQL-DRYRUN] %s | vars=%v", dry.Statement.SQL.String(), dry.Statement.Vars)

	// 3) Orden
	if pagination.SortBy != "" {
		order := pagination.SortBy
		if pagination.SortDesc {
			order += " desc"
		}
		query = query.Order(order)
	}

	// 4) Paginación
	if pagination.Page <= 0 {
		pagination.Page = 1
	}
	if pagination.PageSize <= 0 {
		pagination.PageSize = 10
	}
	offset := (pagination.Page - 1) * pagination.PageSize

	// 5) Count + datos
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if err := query.Offset(offset).Limit(pagination.PageSize).Find(&list).Error; err != nil {
		return nil, 0, err
	}

	//logrus.Infof("Filters(cleaned): %+v", filters)
	//logrus.Infof("Pagination: page=%d, pageSize=%d, sortBy=%s, sortDesc=%v", pagination.Page, pagination.PageSize, pagination.SortBy, pagination.SortDesc)

	return list, total, nil
}
