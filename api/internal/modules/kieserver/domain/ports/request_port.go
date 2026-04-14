package ports

import "io"

type RequestPort interface {
	StartRequest(containerId, processId, correlationKey, apiKey string, params map[string]interface{}) (int, error)
	GetRequest(containerId, processInstanceId, apiKey string) (map[string]interface{}, error)
	UpdateTask(containerId, taskInstanceId, status, apiKey string, body io.Reader) error
	GetTaskByGroup(groupName, apiKey string) (map[string]interface{}, error)
}
