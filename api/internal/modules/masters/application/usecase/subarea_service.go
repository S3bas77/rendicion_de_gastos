package application

import (

	"GoTest/internal/modules/masters/domain/dto"
	"GoTest/internal/modules/masters/domain/mapper"

	"GoTest/internal/modules/masters/domain/ports"
	"context"
	"fmt"

)

type SubareaService struct {
	repo ports.SubareasPort
}

func NewSubareaService(repo ports.SubareasPort) *SubareaService {
	return &SubareaService{repo: repo}
}

func (s *SubareaService) Create(dto *dto.SubareaDTO) error {
	subarea := mapper.DtoToModelSubarea(dto)
	err := s.repo.Create(subarea)
	if err != nil {
		return fmt.Errorf("Error al crear subárea: %w", err)
	}
	return nil
}

func (s *SubareaService) GetByID(id int) (*dto.SubareaDTO, error) {
	subarea, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("Error al obtener subárea: %w", err)
	}
	dto := mapper.ModelToSubareDto(subarea)
	return dto, nil
}

func (s *SubareaService) GetAll() ([]*dto.SubareaDTO, error) {
	subareas, err := s.repo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("Error al obtener subáreas: %w", err)
	}

	var dtos []*dto.SubareaDTO
	for _, subarea := range subareas {
		dtos = append(dtos, mapper.ModelToSubareDto(subarea))
	}
	return dtos, nil
}


func (s *SubareaService) Update(ctx context.Context, dto *[]dto.SubareaDTO) error {
	for _, item := range *dto {
		if item.Estado != "A" && item.Estado != "I" {
			return fmt.Errorf("Estado inválido: %s", item.Estado)
		}
		subarea := mapper.DtoToModelSubarea(&item)
		err := s.repo.Update(subarea)
		if err != nil {
			return fmt.Errorf("Error al actualizar subárea: %w", err)
		}
	}
	return nil
}

func (s *SubareaService) Delete(id int) error {

	err := s.repo.Delete(id)
	if err != nil {
		return fmt.Errorf("Error al eliminar el subarea: %w", err)
	}

	return nil
}
