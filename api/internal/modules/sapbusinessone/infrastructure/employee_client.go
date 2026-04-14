package infrastructure

import (
	"GoTest/internal/config"
	"GoTest/internal/config/restclient"
	"GoTest/internal/modules/sapbusinessone/domain/ports"
	"encoding/json"
	"net/http"
	"time"
)

type EmployeeClient struct {
	data string
}

func (m *EmployeeClient) GetEmployee() (map[string]interface{}, error) {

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

func NewEmployeeClient() ports.EmployeePort {
	baseUrl := config.GlobalConfig.SapBusinessOneBaseUrl
	pathService := config.GlobalConfig.SapBusinessOneBasePathEmpleado
	data := baseUrl + pathService

	return &EmployeeClient{data: data}
}
