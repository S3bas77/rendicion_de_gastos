package infrastructure

import (
	"GoTest/internal/config"
	"GoTest/internal/config/restclient"
	"GoTest/internal/modules/sapbusinessone/domain/ports"
	"encoding/json"
	//"log"
	"net/http"
	"time"
)

type ClienteClient struct {
	data string
}

// GetClient implements ports.ClientePort.
func (m *ClienteClient) GetClient() (map[string]interface{}, error) {

	auth := &restclient.BearerTokenAuth{Token: "123"}
	client := restclient.NewClient(auth, 5*time.Second)

	req, _ := http.NewRequest("GET", m.data, nil)

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return result, nil
}

func NewClienteClient() ports.ClientePort {
	baseUrl := config.GlobalConfig.SapBusinessOneBaseUrl
	pathService := config.GlobalConfig.SapBusinessOneBasePathCliente
	data := baseUrl + pathService

	return &ClienteClient{data: data}
}
