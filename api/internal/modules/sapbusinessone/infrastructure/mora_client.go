package infrastructure

import (
	"GoTest/internal/config"
	"GoTest/internal/config/restclient"
	"GoTest/internal/modules/sapbusinessone/domain/ports"
	"encoding/json"

	"log"
	"net/http"
	"time"
)

type MoraClient struct {
	data string
}

// GetMoraClient implements ports.MoraServicePort.
func (m *MoraClient) GetMoraClient() ([]map[string]interface{}, error) {
	auth := &restclient.BearerTokenAuth{Token: "123"}
	client := restclient.NewClient(auth, 15*time.Second)

	req, err := http.NewRequest("GET", m.data, nil)
	if err != nil {
		log.Println("❌ Error al crear request:", err)
		return nil, err
	}

	resp, err := client.Do(req)
	if err != nil {
		log.Println("❌ Error al hacer la solicitud:", err)
		return nil, err
	}
	defer resp.Body.Close()

	var result []map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		log.Println("❌ Error al decodificar JSON:", err)
		return nil, err
	}

	return result, nil
}


func NewMoraClient() ports.MoraServicePort {
	baseUrl:=config.GlobalConfig.SapBusinessOneBaseUrl
	pathService:=config.GlobalConfig.SapBusinessOneBasePathMora
	data := baseUrl + pathService
	return &MoraClient{data: data}
}
