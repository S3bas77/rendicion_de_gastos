package application

import (
	"GoTest/internal/modules/adm/domain/dto"
	"GoTest/internal/modules/adm/domain/models"
	admPort "GoTest/internal/modules/adm/domain/ports"
	"GoTest/internal/modules/masters/domain/ports"
	"GoTest/internal/utils/filter"
	"context"
	"fmt"
)

// DisbursementService maneja la lógica de negocio relacionada con los desembolsos (Disbursement)
type DisbursementService struct {
	repo      ports.DisbursementPort
	solicitud admPort.RequestPort
}

func NewDisbursementService(r ports.DisbursementPort, solicitud admPort.RequestPort) *DisbursementService {
	return &DisbursementService{repo: r, solicitud: solicitud}
}

// Create crea un nuevo desembolso en la base de datos.
func (s *DisbursementService) Create(disbursement *models.Disbursement) error {
	return s.repo.Create(disbursement)
}

// GetByID obtiene un desembolso por su ID.
func (s *DisbursementService) GetByID(id uint) (*models.Disbursement, error) {
	return s.repo.GetByID(id)
}

// UpdateByID actualiza un desembolso existente por su ID.
func (s *DisbursementService) UpdateByID(disbursement *models.Disbursement) error {
	return s.repo.UpdateByID(disbursement)
}

// DeleteByID elimina un desembolso por su ID.
func (s *DisbursementService) DeleteByID(id uint) error {
	return s.repo.DeleteByID(id)
}

// List obtiene todos los desembolsos.
func (s *DisbursementService) List(status string) ([]*models.Disbursement, error) {
	return s.repo.List(status)
}

/*
func (s *DisbursementService) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) (dto.PagedResponse[models.Disbursement], error) {
	requestNumbers := make(map[int]struct{}) // Cambiar a un mapa para evitar duplicados
	//return s.repo.ListAll(ctx, filters, pagination)
	disbursements, cantidad, err := s.repo.ListAll(ctx, filters, pagination)
	if err != nil {
		return dto.PagedResponse[models.Disbursement]{}, fmt.Errorf("error al obtener subflujos: %w", err)
	}

	// Convertir []*models.ExpenseRequest -> []models.ExpenseRequest
	desembolsos := make([]models.Disbursement, len(disbursements))

	for i, ptr := range disbursements {
		if ptr != nil {
			desembolsos[i] = *ptr
			requestNumbers[ptr.ExpenseRequest.ID] = struct{}{}
		}
	}

	requestFilters := []filter.FieldSearch{}
	for number := range requestNumbers {
		requestFilters = append(requestFilters, filter.FieldSearch{Field: "id", Value: number, Type: filter.Integer, Operator: "eq"})
	}

	solicitudes, _, err := s.solicitud.ListAll(ctx, requestFilters, filter.Pagination{PageSize: len(requestNumbers) * 20})
	if err != nil {
		return dto.PagedResponse[models.Disbursement]{}, fmt.Errorf("error al obtener solicitudes: %w", err)
	}

	return dto.PagedResponse[models.Disbursement]{
		Data:         desembolsos,
		TotalRecords: cantidad,
		Page:         pagination.Page,
		PageSize:     pagination.PageSize,
	}, nil
}*/

func (s *DisbursementService) ListAll(ctx context.Context, filters []filter.FieldSearch, pagination filter.Pagination) (dto.PagedResponse[models.Disbursement], error) {
	disbursements, cantidad, err := s.repo.ListAll(ctx, filters, pagination)
	if err != nil {
		return dto.PagedResponse[models.Disbursement]{}, fmt.Errorf("error al obtener desembolsos: %w", err)
	}

	// Copia segura []*T -> []T
	out := make([]models.Disbursement, len(disbursements))
	reqIDs := make(map[int]struct{}, len(disbursements))
	for i, d := range disbursements {
		if d != nil {
			out[i] = *d
			if d.ExpenseRequest.ID > 0 {
				reqIDs[d.ExpenseRequest.ID] = struct{}{}
			}
		}
	}

	// (opcional) si quieres reforzar ExpenseRequest con un fetch masivo:
	if len(reqIDs) > 0 {
		rf := make([]filter.FieldSearch, 0, len(reqIDs))
		for id := range reqIDs {
			rf = append(rf, filter.FieldSearch{Field: "id", Type: filter.Integer, Operator: "eq", Value: id})
		}
		reqs, _, err := s.solicitud.ListAll(ctx, rf,"", filter.Pagination{PageSize: len(reqIDs) * 20})
		if err == nil && len(reqs) > 0 {
			m := make(map[int]models.ExpenseRequest, len(reqs))
			for _, r := range reqs {
				if r != nil {
					m[r.ID] = *r
				}
			}
			for i := range out {
				id := out[i].ExpenseRequest.ID
				if id > 0 {
					if er, ok := m[id]; ok {
						out[i].ExpenseRequest = er
					}
				}
			}
		}
	}

	return dto.PagedResponse[models.Disbursement]{
		Data:         out,
		TotalRecords: cantidad,
		Page:         pagination.Page,
		PageSize:     pagination.PageSize,
	}, nil
}
