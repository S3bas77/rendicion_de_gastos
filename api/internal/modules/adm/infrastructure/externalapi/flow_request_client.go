package infrastructure

import (
	"GoTest/internal/config"
	"GoTest/internal/config/restclient"
	"GoTest/internal/modules/adm/domain/ports"
	"fmt"

	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"

	"github.com/sirupsen/logrus"
)

type FlowRequestClient struct {
	baseUrl        string
	baseUrlQueries string
}

func NewFlowRequestClient() ports.FlowRequestPort {
	baseUrl := config.GlobalConfig.KiesBaseUrl + config.GlobalConfig.KieContainer
	baseUrlQueries := config.GlobalConfig.KiesBaseUrl + config.GlobalConfig.KieQueries
	return &FlowRequestClient{baseUrl: baseUrl, baseUrlQueries: baseUrlQueries}
}
func (r *FlowRequestClient) StartRequest(containerId string, processId string, correlationKey string, apiKey string, params map[string]interface{}) (int, error) {
	log.Println("##### Iniciando instancia flow........")
	//url := r.baseUrl + "/" + containerId + "/processes/" + processId + "/instances/correlation/" + correlationKey
	url := r.baseUrl + "/" + containerId + "/processes/" + processId + "/instances"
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
	/*log.Println("url: ", url)
	  log.Println("apiKey: ", auth.Username)
	  log.Println("password: ", auth.Password)
	  log.Println("requestBody: ", requestBody)*/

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

		if resp.StatusCode == 401 {
			return 0, errors.New("Unauthorized: Verifica las credenciales de kieserver")
		}
		if resp.StatusCode == 409 {
			return 0, errors.New("Conflict: La instancia ya existe o hay un error de correlación")

		}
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

func (r *FlowRequestClient) GetRequest(containerId string, processInstanceId string, apiKey string) (map[string]interface{}, error) {
	url := r.baseUrl + "/" + containerId + "/processes/instances/" + processInstanceId + "?withVars=true"
	log.Println("##### Obteniendo instancia: ", url)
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
		"module":              "kieserver",
		"func":                "GetRequest",
		"url":                 url,
		"process-instance-id": processInstanceId,
	}).Info("Successful response")

	resp.Body = io.NopCloser(bytes.NewBuffer(body))

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return result, nil
}

func (r *FlowRequestClient) UpdateTask(containerId string, taskInstanceId string, status, apiKey, asigned_to string, body io.Reader) error {
	url := r.baseUrl + "/" + containerId + "/tasks/" + taskInstanceId + "/states/" + status
	if status == "delegated" {
		url = r.baseUrl + "/" + containerId + "/tasks/" + taskInstanceId + "/states/" + status + "?targetUser=" + asigned_to
	}
	auth := &restclient.BasicAuth{Username: config.GlobalConfig.KieserverUser, Password: config.GlobalConfig.KieserverPass}
	client := restclient.NewClient(auth, config.GlobalConfig.KieTimeout)

	req, _ := http.NewRequest("PUT", url, body)
	log.Printf("url: %v", url)
	log.Printf("body:  %v", body)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		if resp.StatusCode == 401 {
			return errors.New("Unauthorized: Verifica las credenciales de kieserver")
		}
		if resp.StatusCode == 403 {
			return errors.New("Prohibido: No tiene los permsisos para delegar")

		}
		logrus.WithFields(logrus.Fields{
			"module":         "kieserver",
			"func":           "UpdateTask",
			"url":            url,
			"taskInstanceId": taskInstanceId,
			"status":         status,
		}).Error("Error response")
		return err
	}
	defer resp.Body.Close()
	responsebody, err := io.ReadAll(resp.Body)
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		logrus.WithFields(logrus.Fields{
			"module":         "kieserver",
			"func":           "UpdateTask",
			"url":            url,
			"taskInstanceId": taskInstanceId,
			"status":         status,
		}).Error("Respuesta no satisfactoria kieserver")
		return fmt.Errorf("kieserver respondió con código %d: %s", resp.StatusCode, string(responsebody))
	}

	if err != nil {
		return err
	}
	logrus.WithFields(logrus.Fields{
		"module":         "kieserver",
		"func":           "UpdateTask",
		"url":            url,
		"taskInstanceId": taskInstanceId,
		"status":         status,
	}).Info("Successful response")

	return nil
}

func (r *FlowRequestClient) UpdateTaskVariables(containerId string, taskInstanceId string, body io.Reader) error {
	url := r.baseUrl + "/" + containerId + "/processes/instances/" + taskInstanceId + "/variables"

	auth := &restclient.BasicAuth{
		Username: config.GlobalConfig.KieserverUser,
		Password: config.GlobalConfig.KieserverPass,
	}
	client := restclient.NewClient(auth, config.GlobalConfig.KieTimeout)

	req, _ := http.NewRequest("POST", url, body)
	log.Printf("url: %v", url)
	log.Printf("body: %v", body)
	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("error de conexión al kieserver: %v", err)
	}
	defer resp.Body.Close()

	responseBody, _ := io.ReadAll(resp.Body)

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		logrus.WithFields(logrus.Fields{
			"module":         "kieserver",
			"func":           "UpdateTaskVariables",
			"url":            url,
			"taskInstanceId": taskInstanceId,
		}).Error("Respuesta no satisfactoria de kieserver")
		return fmt.Errorf("kieserver respondió con código %d: %s", resp.StatusCode, string(responseBody))
	}

	logrus.WithFields(logrus.Fields{
		"module":         "kieserver",
		"func":           "UpdateTaskVariables",
		"url":            url,
		"taskInstanceId": taskInstanceId,
	}).Info("Variables actualizadas correctamente")

	return nil
}

func (r *FlowRequestClient) GetTaskByGroup(groupName string, apiKey string) (map[string]interface{}, error) {
	url := r.baseUrlQueries + "/tasks/instances/pot-owners?status=Ready&groups=" + groupName
	auth := &restclient.BasicAuth{Username: config.GlobalConfig.KieserverUser, Password: config.GlobalConfig.KieserverPass}
	client := restclient.NewClient(auth, config.GlobalConfig.KieTimeout)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetTaskByGroup",
			"url":      url,
			"response": "Error en la solicitud",
		}).Error("Error response")
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetTaskByGroup",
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
		"func":     "GetTaskByGroup",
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

// GetGroups implements ports.FlowRequestPort.
func (r *FlowRequestClient) GetGroups(containerId, processId, user, password string) (map[string]interface{}, error) {
	url := r.baseUrl + "/" + containerId + "/processes/definitions/" + processId + "/entities"
	auth := &restclient.BasicAuth{Username: user, Password: password}
	client := restclient.NewClient(auth, config.GlobalConfig.KieTimeout)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetGroups",
			"url":      url,
			"response": "Error en la solicitud",
		}).Error("Error response")
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetGroups",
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
		"func":     "GetGroups",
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

// Obtiene la imagen del diagrama de una instancia (PNG o SVG)
func (r *FlowRequestClient) GetProcessInstanceImage(containerId string, instanceId string, asSVG bool) ([]byte, string, error) {
	// baseUrl típico: http://localhost:8080/kie-server/services/rest/server/containers
	url := r.baseUrl + "/" + containerId + "/images/processes/instances/" + instanceId

	// Autenticación (igual que en tus otros métodos)
	auth := &restclient.BasicAuth{Username: config.GlobalConfig.KieserverUser, Password: config.GlobalConfig.KieserverPass}
	client := restclient.NewClient(auth, config.GlobalConfig.KieTimeout)

	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Accept", "*/*")
	// Pedimos PNG por defecto, o SVG si se requiere

	resp, err := client.Do(req)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module": "kieserver", "func": "GetProcessInstanceImage",
			"url": url, "response": "Error en la solicitud",
		}).Error("Error response")
		return nil, "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		// Muchos KIE devuelven 200 con la imagen; si no, loguea el status
		logrus.WithFields(logrus.Fields{
			"module": "kieserver", "func": "GetProcessInstanceImage",
			"url": url, "response": resp.Status,
		}).Error("Error status")
		return nil, "", fmt.Errorf("kie-server status: %s", resp.Status)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, "", err
	}

	// Content-Type real desde el servidor (útil si no estabas seguro)
	ctype := resp.Header.Get("Content-Type") // "image/png" o "image/svg+xml"

	/* 	logrus.WithFields(logrus.Fields{
		"module": "kieserver", "func": "GetProcessInstanceImage",
		"url": url, "content_type": ctype, "size_bytes": len(data),
	}).Info("Successful response") */

	return data, ctype, nil
}
