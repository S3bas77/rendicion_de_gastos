package mapper
import dto "GoTest/internal/modules/masters/domain/dto"
import "GoTest/internal/modules/masters/domain/models"

func ModelToDTO(area *models.PracticalArea, subareas []*models.Subarea) *dto.PracticalAreaDTO {
	areaDto := &dto.PracticalAreaDTO{
		ID:             area.ID,
		BusinessUnitID: area.BusinessUnitID,
		AreaCode:       area.AreaCode,
		AreaName:       area.AreaName,
		ServiceID:      area.ServiceID,
		Status:         area.Status,
		UserCreated:    area.UserCreated,
		UserUpdated:    area.UserUpdated,
	}
	for _, sub := range subareas {
		subarea := dto.SubareaDTO{
			ID:           sub.ID,
			IDArea:       sub.IDArea,
			IDSubareaSAP: sub.IDSubareaSAP,
			IDSubareaTM:  sub.IDSubareaTM,
			SubareaName:  sub.SubareaName,
			Estado:       sub.Estado,
			UserCreated:  sub.UserCreated,
			UserUpdated:  sub.UserUpdated,
		}

		areaDto.Subareas = append(areaDto.Subareas, subarea)
	}
	return areaDto
}

func DtoToModel(dto *dto.PracticalAreaDTO) *models.PracticalArea {
	area := &models.PracticalArea{
		ID:             dto.ID,
		BusinessUnitID: dto.BusinessUnitID,
		AreaCode:       dto.AreaCode,
		AreaName:       dto.AreaName,
		ServiceID:      dto.ServiceID,
		Status:         dto.Status,
		UserCreated:    dto.UserCreated,
		UserUpdated:    dto.UserUpdated,
	}
	return area
}
func DtoToModelSubarea(dto *dto.SubareaDTO) *models.Subarea {
	return &models.Subarea{
		ID:           dto.ID,
		IDArea:       dto.IDArea,
		IDSubareaSAP: dto.IDSubareaSAP,
		IDSubareaTM:  dto.IDSubareaTM,
		SubareaName:  dto.SubareaName,
		Estado:       dto.Estado,
		UserCreated:  dto.UserCreated,
		UserUpdated:  dto.UserUpdated,
	}
}
func ModelToSubareDto(subarea *models.Subarea) *dto.SubareaDTO {
	return &dto.SubareaDTO{
		ID:           subarea.ID,
		IDArea:       subarea.IDArea,
		IDSubareaSAP: subarea.IDSubareaSAP,
		IDSubareaTM:  subarea.IDSubareaTM,
		SubareaName:  subarea.SubareaName,
		Estado:       subarea.Estado,
		UserCreated:  subarea.UserCreated,
		UserUpdated:  subarea.UserUpdated,
	}

}
