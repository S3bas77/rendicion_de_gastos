package dto

import models "GoTest/internal/modules/adm/domain/models"

type ValidationResponse struct {
	Valid        bool          `json:"valid"`
	Observations []string      `json:"observations"`
	Aprobadores  []Aprobadores `json:"aprobadores"`
}

type Aprobadores struct {
	TaskName     string          `json:"task_name"`
	KeepAssignee bool            `json:"keep_assignee"`
	Aprobador    *models.Usuario `json:"aprobador"`
	Grupo        *models.Grupo   `json:"grupo"`
}
