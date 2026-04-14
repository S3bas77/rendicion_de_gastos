package application

import (
	"GoTest/internal/logger"
	"GoTest/internal/modules/masters/domain/dto"
	"GoTest/internal/modules/masters/domain/mapper"
	"GoTest/internal/modules/masters/domain/ports"
	"context"
	"fmt"
	"strings"

	"github.com/sirupsen/logrus"
)

type PracticalAreaService struct {
	repo        ports.PracticalAreaPort
	subareaPort ports.SubareasPort
}

func NewPracticalAreaService(repo ports.PracticalAreaPort, subareaPort ports.SubareasPort) *PracticalAreaService {
	return &PracticalAreaService{repo: repo, subareaPort: subareaPort}
}

func (s *PracticalAreaService) Create(dto *dto.PracticalAreaDTO) error {

	area := mapper.DtoToModel(dto)
	err := s.repo.Create(area)
	if err != nil {
		return err
	}
	for i := range dto.Subareas {
		dto.Subareas[i].IDArea = area.ID
		err := s.subareaPort.Create(mapper.DtoToModelSubarea(&dto.Subareas[i]))
		if err != nil {
			return fmt.Errorf("Error al crear subárea: %w", err)
		}
	}
	return nil
}

func (s *PracticalAreaService) GetByID(id int) (*dto.PracticalAreaDTO, error) {
	area, err := s.repo.GetByID(id)
	if err != nil {
		return nil, fmt.Errorf("Error al obtener área práctica: %w", err)
	}
	subareas, err := s.subareaPort.GetAllByAreaID(area.ID)
	if err != nil {
		return nil, fmt.Errorf("Error al obtener subáreas: %w", err)
	}
	dto := mapper.ModelToDTO(area, subareas)
	return dto, nil
}

func (s *PracticalAreaService) GetAll() ([]*dto.PracticalAreaDTO, error) {
	areas, err := s.repo.GetAll()
	if err != nil {
		return nil, fmt.Errorf("Error al obtener áreas prácticas: %w", err)
	}
	var dtos []*dto.PracticalAreaDTO
	for _, area := range areas {
		subareas, err := s.subareaPort.GetAllByAreaID(area.ID)
		if err == nil {
			dtos = append(dtos, mapper.ModelToDTO(area, subareas))
		} else {
			return nil, fmt.Errorf("Error al obtener subáreas: %w", err)
		}
	}
	return dtos, nil
}

func (s *PracticalAreaService) Update(ctx context.Context, dto *dto.PracticalAreaDTO) error {
	_, err := s.repo.GetByID(dto.ID)
	if err != nil {
		return fmt.Errorf("Área práctica no encontrada: %w", err)
	}
	
	if dto.Status != "A" && dto.Status != "I" {
		return fmt.Errorf("Estado inválido: %s", dto.Status)
	}
	area := mapper.DtoToModel(dto)
	err = s.repo.Update(area)
	if err != nil {
		return fmt.Errorf("Error al actualizar área práctica: %w", err)
	}
	subareas, err := s.subareaPort.GetAllByAreaID(area.ID)
	if err != nil {
		return fmt.Errorf("Error al obtener subáreas: %w", err)
	}
	existingSubareaIDs := make(map[int]bool)
	for _, sub := range subareas {
		existingSubareaIDs[sub.ID] = true
	}	
	for i, subDto := range dto.Subareas {
		if subDto.ID != 0 {
			// Actualizar subárea existente
			err := s.subareaPort.Update(mapper.DtoToModelSubarea(&subDto))
			if err != nil {
				return fmt.Errorf("Error al actualizar subárea: %w", err)
			}
			delete(existingSubareaIDs, subDto.ID)
		} else {
			// Crear nueva subárea
			subDto.IDArea = dto.ID

			err := s.subareaPort.Create(mapper.DtoToModelSubarea(&subDto))
			if err != nil {
				logger.Error(ctx, "PracticalAreaService", err, logrus.Fields{"Method": "Update", "Subarea": dto.Subareas[i], "error": err.Error()})
				if strings.Contains(err.Error(), "23505") {
					return fmt.Errorf("La subárea con código TM '%s' ya existe para el área práctica ID %d", dto.Subareas[i].IDSubareaTM, dto.ID)
				}
				return fmt.Errorf("Error al crear subárea: %w", err)
			}
		}
	}
	return nil
}

func (s *PracticalAreaService) Delete(id int) error {
	area, err := s.repo.GetByID(id)
	if err != nil {
		return fmt.Errorf("Area practica no encontrada: %w", err)
	}

	err = s.repo.Delete(id)
	if err != nil {
		return fmt.Errorf("Error al eliminar el área práctica: %w", err)
	}

	subareas, err := s.subareaPort.GetAllByAreaID(area.ID)
	if err != nil {
		return fmt.Errorf("Error al obtener subáreas: %w", err)
	}
	for _, sub := range subareas {
		err := s.subareaPort.Delete(sub.ID)
		if err != nil {
			return fmt.Errorf("Error al eliminar subárea: %w", err)
		}
	}
	return nil
}
