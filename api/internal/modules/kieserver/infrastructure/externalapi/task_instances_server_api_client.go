package externalapi

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/kieserver/domain/ports"
	"bytes"
	"fmt"
	"log"
	"strconv"
)

type TaskInstancesServerAPIClient struct {
	cfg *config.Config
}

func NewTaskInstancesServerAPIClient(config *config.Config) ports.TaskInstancesServerAPI {
	return &TaskInstancesServerAPIClient{
		cfg: config,
	}
}

// UpdateTasks implements ports.TaskInstancesServerAPI.
func (c *TaskInstancesServerAPIClient) UpdateStates(containerId string, taskInstanceId int, status string, apiKey string, body []byte) error {
	url := "/containers/" + containerId + "/tasks/" + strconv.Itoa(taskInstanceId) + "/states/" + status
	

	if status == "completed" {

		resp, err := config.DoJSON[map[string]interface{}](c.cfg, "PUT", url, bytes.NewReader(body), apiKey)
		if err != nil {
			log.Println("❌ Errorssss:", err)
		} else {
			fmt.Printf("✅ Respuesta: %+v\n", resp)
		}
		return err
	} else {
		resp, err := config.DoJSON[map[string]interface{}](c.cfg, "PUT", url, nil, apiKey)
		if err != nil {
			log.Println("❌ Errorssss:", err)
		} else {
			fmt.Printf("✅ Respuesta: %+v\n", resp)
		}
		return err
	}

}

// GetTaskInstance implements ports.TaskInstancesServerAPI.
func (c *TaskInstancesServerAPIClient) GetTaskInstance(containerId string, taskInstanceId int, apiKey string) (map[string]interface{}, error) {
	resp, err := config.DoJSON[map[string]interface{}](c.cfg, "GET", "/containers/"+containerId+"/tasks/"+strconv.Itoa(taskInstanceId), nil, apiKey)
	if err != nil {
		log.Println("❌ Errorssss:", err)
	} else {
		fmt.Printf("✅ Respuesta: %+v\n", resp)
	}
	return resp, nil
}
