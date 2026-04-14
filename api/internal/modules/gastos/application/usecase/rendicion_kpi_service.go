package usecase

import (
	"context"
	"strings"
	"time"

	kpidomain "GoTest/internal/modules/gastos/domain/models"
)

type RendicionRepository interface {
	FetchRendicionKPIResumen(
		ctx context.Context,
		usuarioID *int,
		hoy, desde, hasta *time.Time,
		taskNamesCSV string,
	) (kpidomain.RendicionItem, error)
}

type RendicionService interface {
	GetRendicionKPIResumen(ctx context.Context, p kpidomain.RendicionParams, taskNames []string) (kpidomain.RendicionItem, error)
}

type rendicionService struct {
	repo RendicionRepository
}

func NewRendicionKPIService(repo RendicionRepository) RendicionService {
	return &rendicionService{repo: repo}
}

func (s *rendicionService) GetRendicionKPIResumen(
	ctx context.Context,
	p kpidomain.RendicionParams,
	taskNames []string,
) (kpidomain.RendicionItem, error) {
	var tHoy, tDesde, tHasta *time.Time
	if p.Hoy != nil && *p.Hoy != "" {
		if parsed, err := time.Parse("2006-01-02", *p.Hoy); err == nil {
			tHoy = &parsed
		}
	}

	if p.Desde != nil && *p.Desde != "" {
		if parsed, err := time.Parse("2006-01-02", *p.Desde); err == nil {
			tDesde = &parsed
		}
	}
	if p.Hasta != nil && *p.Hasta != "" {
		if parsed, err := time.Parse("2006-01-02", *p.Hasta); err == nil {
			tHasta = &parsed
		}
	}

	csv := strings.Join(taskNames, ",")
	return s.repo.FetchRendicionKPIResumen(ctx, p.UsuarioID, tHoy, tDesde, tHasta, csv)
}
