package infrastructure

import (
	"GoTest/internal/config"
	"GoTest/internal/config/restclient"
	"GoTest/internal/modules/kieserver/domain/ports"
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/sirupsen/logrus"
)

type RequestClient struct {
	baseUrl        string
	baseUrlQueries string
}

func NewRequestClient() ports.RequestPort {
	baseUrl := config.GlobalConfig.KiesBaseUrl + config.GlobalConfig.KieContainer
	baseUrlQueries := config.GlobalConfig.KiesBaseUrl + config.GlobalConfig.KieQueries
	return &RequestClient{baseUrl: baseUrl, baseUrlQueries: baseUrlQueries}
}
func (r *RequestClient) StartRequest(containerId string, processId string, correlationKey string, apiKey string, params map[string]interface{}) (int, error) {
	log.Println("##### Iniciando instancia request........")
	url := r.baseUrl + "/" + containerId + "/processes/" + processId + "/instances/correlation/" + correlationKey
	var requestBody io.Reader
	if params != nil {
		jsonData, err := json.Marshal(params)
		if err != nil {
			return 0, err
		}
		requestBody = bytes.NewBuffer(jsonData)
	}

	auth := &restclient.BasicAuth{Username: config.GlobalConfig.KieserverUser, Password: config.GlobalConfig.KieserverPass}
	client := restclient.NewClient(auth, config.GlobalConfig.KieTimeout)
	req, _ := http.NewRequest("POST", url, requestBody)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "StartProcessWithCorrelation",
			"url":      url,
			"response": "Error en la solicitud",
		}).Error("Error response")
		return 0, err
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "StartProcessWithCorrelation",
			"url":      url,
			"response": string(body),
		}).Error("Respuesta no satisfactoria kieserver")
		return 0, errors.New(string(body))
	}

	if err != nil {
		return 0, err
	}
	logrus.WithFields(logrus.Fields{
		"module":   "kieserver",
		"func":     "StartProcessWithCorrelation",
		"url":      url,
		"response": string(body),
	}).Info("Successful response")

	resp.Body = io.NopCloser(bytes.NewBuffer(body))

	var result int
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}
	log.Println("##### Instancia: " + strconv.Itoa(result) + " iniciada........")
	return result, nil
}

func (r *RequestClient) GetRequest(containerId string, processInstanceId string, apiKey string) (map[string]interface{}, error) {
	log.Println("##### Obteniendo datos de instancia: " + processInstanceId + "........")
	url := r.baseUrl + "/" + containerId + "/processes/instances/" + processInstanceId
	auth := &restclient.BasicAuth{Username: config.GlobalConfig.KieserverUser, Password: config.GlobalConfig.KieserverPass}
	client := restclient.NewClient(auth, config.GlobalConfig.KieTimeout)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetProcessInstance",
			"url":      url,
			"response": "Error en la solicitud",
		}).Error("Error response")
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetProcessInstance",
			"url":      url,
			"response": resp.Status,
		}).Error("Error response")
		return nil, err
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	logrus.WithFields(logrus.Fields{
		"module":   "kieserver",
		"func":     "GetProcessInstance",
		"url":      url,
		"response": string(body),
	}).Info("Successful response")

	resp.Body = io.NopCloser(bytes.NewBuffer(body))

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	log.Println("##### Datos de instancia: " + processInstanceId + " obtenidos correctamente........")
	return result, nil
}

func (r *RequestClient) UpdateTask(containerId string, taskInstanceId string, status string, apiKey string, body io.Reader) error {
	log.Println("##### Actualizando estado de tarea: " + taskInstanceId + " ........")
	url := r.baseUrl + "/" + containerId + "/tasks/" + taskInstanceId + "/states/" + status
	auth := &restclient.BasicAuth{Username: config.GlobalConfig.KieserverUser, Password: config.GlobalConfig.KieserverPass}
	client := restclient.NewClient(auth, config.GlobalConfig.KieTimeout)

	req, _ := http.NewRequest("PUT", url, body)
	log.Printf("url: %v", url)
	log.Printf("body:  %v", body)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "StartProcessWithCorrelation",
			"url":      url,
			"response": "Error en la solicitud",
		}).Error("Error response")
		return err
	}
	defer resp.Body.Close()
	responsebody, err := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "StartProcessWithCorrelation",
			"url":      url,
			"response": string(responsebody),
		}).Error("Respuesta no satisfactoria kieserver")
		return err
	}

	if err != nil {
		return err
	}
	logrus.WithFields(logrus.Fields{
		"module":   "kieserver",
		"func":     "StartProcessWithCorrelation",
		"url":      url,
		"response": string(responsebody),
	}).Info("Successful response")
	log.Println("##### Estado de tarea: " + taskInstanceId + " actualizada ........")
	return nil
}

func (r *RequestClient) GetTaskByGroup(groupName string, apiKey string) (map[string]interface{}, error) {
	url := r.baseUrlQueries + "/tasks/instances/pot-owners?status=Ready&groups=" + groupName
	auth := &restclient.BasicAuth{Username: config.GlobalConfig.KieserverUser, Password: config.GlobalConfig.KieserverPass}
	client := restclient.NewClient(auth, config.GlobalConfig.KieTimeout)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetTasksInstancesPotOwners",
			"url":      url,
			"response": "Error en la solicitud",
		}).Error("Error response")
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetTasksInstancesPotOwners",
			"url":      url,
			"response": resp.Status,
		}).Error("Error response")
		return nil, err
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	logrus.WithFields(logrus.Fields{
		"module":   "kieserver",
		"func":     "GetTasksInstancesPotOwners",
		"url":      url,
		"response": string(body),
	}).Info("Successful response")

	resp.Body = io.NopCloser(bytes.NewBuffer(body))

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}
