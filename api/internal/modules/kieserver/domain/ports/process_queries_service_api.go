package ports

import "GoTest/internal/modules/kieserver/domain/models"

type ProcessQueriesServerAPI interface {
	GetTasksInstancesPotOwners(status string,apiKey string) (map[string]interface{}, error)
	GetTasksInstancesAdmins(status string, apiKey string) (map[string]interface{}, error)
	GetAllProcessDefinitions(apiKey string) (map[string]interface{}, error)
	GetProcessInstances(filter models.ProcessQueryFilter,apiKey string) (map[string]interface{}, error)
}
