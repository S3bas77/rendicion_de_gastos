package usecase

import "GoTest/internal/modules/kieserver/domain/ports"

type TaskInstancesService struct {
	api ports.TaskInstancesServerAPI
}

func NewTaskInstancesService(api ports.TaskInstancesServerAPI) *TaskInstancesService {
	return &TaskInstancesService{api: api}
}

/* func (s *TaskInstancesService) CompleteTask(containerId string, taskInstanceId int) error {
	return s.api.CompleteTask(containerId, taskInstanceId)
}

func (s *TaskInstancesService) DelegateTask(containerId string, taskInstanceId int, targetUser string) error {
	return s.api.DelegateTask(containerId, taskInstanceId, targetUser)
}

func (s *TaskInstancesService) ExitTask(containerId string, taskInstanceId int) error {
	return s.api.ExitTask(containerId, taskInstanceId)
}

func (s *TaskInstancesService) StartTask(containerId string, taskInstanceId int) error {
	return s.api.StartTask(containerId, taskInstanceId)
}

func (s *TaskInstancesService) StopTask(containerId string, taskInstanceId int) error {
	return s.api.StopTask(containerId, taskInstanceId)
}

func (s *TaskInstancesService) SuspendTask(containerId string, taskInstanceId int) error {
	return s.api.SuspendTask(containerId, taskInstanceId)
}

func (s *TaskInstancesService) ResumeTask(containerId string, taskInstanceId int) error {
	return s.api.ResumeTask(containerId, taskInstanceId)
}

func (s *TaskInstancesService) FailTask(containerId string, taskInstanceId int) error {
	return s.api.FailTask(containerId, taskInstanceId)
}

func (s *TaskInstancesService) SkipTask(containerId string, taskInstanceId int) error {
	return s.api.SkipTask(containerId, taskInstanceId)
}

func (s *TaskInstancesService) ReleaseTask(containerId string, taskInstanceId int) error {
	return s.api.ReleaseTask(containerId, taskInstanceId)
}

func (s *TaskInstancesService) ActivateTask(containerId string, taskInstanceId int) error {
	return s.api.ActivateTask(containerId, taskInstanceId)
} */

func (s *TaskInstancesService) UpdateStates(containerId string, taskInstanceId int, status string, apiKey string,body []byte) error {
	return s.api.UpdateStates(containerId, taskInstanceId, status, apiKey,body)
}
func (s *TaskInstancesService) GetTaskInstance(containerId string, taskInstanceId int, apiKey string) (map[string]interface{}, error) {
	return s.api.GetTaskInstance(containerId, taskInstanceId, apiKey)
}
