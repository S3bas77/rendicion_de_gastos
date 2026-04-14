package ports

import "io"

type FlowRequestPort interface {
	StartRequest(containerId, processId, correlationKey, apiKey string, params map[string]interface{}) (int, error)
	GetRequest(containerId, processInstanceId, apiKey string) (map[string]interface{}, error)
	UpdateTask(containerId, taskInstanceId, status, apiKey, asigned_to string, body io.Reader) error
	UpdateTaskVariables(containerId string, taskInstanceId string, body io.Reader) error
	GetTaskByGroup(groupName, apiKey string) (map[string]interface{}, error)
	GetGroups(containerId, processId, user, password string) (map[string]interface{}, error)
	GetProcessInstanceImage(containerId string, instanceId string, asSVG bool) ([]byte, string, error)
}
