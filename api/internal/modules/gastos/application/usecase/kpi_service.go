package usecase

import (
	kpi "GoTest/internal/modules/gastos/domain/models"
	"context"
)

type Repository interface {
	FetchResumenTipoKPIGlobal(ctx context.Context, usuarioID *int, flowStates []string) ([]kpi.Item, error)
}

type Service interface {
	GetResumenTipoKPIGlobal(ctx context.Context, p kpi.Params) ([]kpi.Item, error)
}

type service struct{ repo Repository }

func NewKPIService(repo Repository) Service { return &service{repo: repo} }

func (s *service) GetResumenTipoKPIGlobal(ctx context.Context, p kpi.Params) ([]kpi.Item, error) {
	return s.repo.FetchResumenTipoKPIGlobal(ctx, p.UsuarioID, p.FlowStates)
}
