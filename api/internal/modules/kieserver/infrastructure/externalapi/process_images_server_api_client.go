package externalapi

import (
	"GoTest/internal/config"
	"GoTest/internal/modules/kieserver/domain/ports"
	//"fmt"
	"log"
)

type ProcessImagesServerAPIClient struct {
	cfg *config.Config
}

func NewProcessImagesServerAPIClient(config *config.Config) ports.ProcessImagesServerAPI {
	return &ProcessImagesServerAPIClient{cfg: config}
}

// GetProcessDefinitionImage implements ports.ProcessImagesServerAPI.
func (c *ProcessImagesServerAPIClient) GetProcessDefinitionImage(containerId string, processId string, apiKey string) ([]byte, error) {
	resp, err := config.DoJSON[[]byte](c.cfg, "GET", "/containers/"+containerId+"/images/processes/instances/"+processId, nil, apiKey)
	if err != nil {
		log.Println("❌ Error:", err)
	} /* else {
		fmt.Printf("✅ Respuesta: %+v\n", resp)
	} */

	return resp, nil
}

// GetProcessInstanceImage implements ports.ProcessImagesServerAPI.
func (c *ProcessImagesServerAPIClient) GetProcessInstanceImage(containerId string, processInstanceId int) ([]byte, error) {
	panic("unimplemented")
}
