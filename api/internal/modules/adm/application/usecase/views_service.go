package usecase

import (
	"GoTest/internal/modules/adm/domain/dto"
	"GoTest/internal/modules/adm/domain/models"
	"GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/utils"
	"GoTest/internal/utils/filter"
	"context"
	"fmt"
)

type ViewService struct {
	view ports.ViewsPort
}

func NewViewService(view ports.ViewsPort) *ViewService {
	return &ViewService{view: view}
}

func (v *ViewService) GetBusinessPartners() ([]*models.BusinessPartnersView, utils.Errors) {
	result, err := v.view.GetBusinessPartners()
	if err != nil {
		return nil, utils.Errors{ErrorApp: true, Status: 400, Message: "Error al obtener socios de negocio", Description: err.Error()}
	}
	return result, utils.Errors{}
}

func (v *ViewService) GetBusinessPartnersPaginado(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) (dto.PagedResponse[models.BusinessPartnersView], error) {
	listado, cantidad, err := v.view.ListAll(ctx, filters, pagination)
	if err != nil {
		return dto.PagedResponse[models.BusinessPartnersView]{}, fmt.Errorf("error al obtener BussinesPartener: %w", err)
	}
	usuarios := make([]models.BusinessPartnersView, len(listado))
	for i, ptr := range listado {
		if ptr != nil {
			usuarios[i] = *ptr
		}
	}

	return dto.PagedResponse[models.BusinessPartnersView]{
		Data:         usuarios,
		TotalRecords: cantidad,
		Page:         pagination.Page,
		PageSize:     pagination.PageSize,
	}, nil
}

func (s *ViewService) GetByID(id uint) (*models.BusinessPartnersView, error) {
	return s.view.GetByID(id)
}

func (s *ViewService) GetBySapCode(id string) (*models.BusinessPartnersView, error) {
	return s.view.GetBySapCode(id)
}
