package externalapi

import (
	"GoTest/internal/config"
	"GoTest/internal/config/restclient"
	"GoTest/internal/modules/kieserver/domain/ports"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"github.com/sirupsen/logrus"
)

type ProcessAndTaskDefinitionsServerAPIClient struct {
	baseUrl string
}

func NewProcessAndTaskDefinitionsServerAPIClient() ports.ProcessAndTaskDefinitionsServiceAPI {
	baseUrl := config.GlobalConfig.KiesBaseUrl + config.GlobalConfig.KieContainer
	return &ProcessAndTaskDefinitionsServerAPIClient{baseUrl: baseUrl}
}

// GetProcessActorsAndGroups implements ports.ProcessAndTaskDefinitionsServiceAPI.
func (c *ProcessAndTaskDefinitionsServerAPIClient) GetProcessActorsAndGroups(containerId string, processId string) ([]map[string]interface{}, error) {
	panic("unimplemented")
}

func (c *ProcessAndTaskDefinitionsServerAPIClient) GetProcessDefinitionInfo(containerId string, processId string, apiKey string) (map[string]interface{}, error) {
	/* 	resp, err := config.DoJSON[map[string]interface{}](c.cfg, "GET", "/containers/"+containerId+"/processes/definitions/"+processId+"/tasks/users", nil, apiKey)
	   	if err != nil {
	   		log.Println("❌ Error:", err)
	   	} else {
	   		fmt.Printf("✅ Respuesta: %+v\n", resp)
	   	}

	   	return resp, nil */
	url := c.baseUrl + containerId + "/processes/definitions/" + processId + "/tasks/users"
	auth := &restclient.BasicAuth{Username: config.GlobalConfig.KieserverUser, Password: config.GlobalConfig.KieserverPass}
	client := restclient.NewClient(auth, 5*time.Second)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {

		return nil, err
	}
	defer resp.Body.Close()
	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {

		return nil, err
	}
	logrus.WithFields(logrus.Fields{
		"module":   "kieserver",
		"func":     "GetProcessDefinitionInfo",
		"url":      url,
		"response": result,
	}).Info("Successful response")
	return result, nil
}

func (c *ProcessAndTaskDefinitionsServerAPIClient) GetProcessVariablesDefinitions(containerId string, processId string, apiKey string) (map[string]interface{}, error) {
	url := c.baseUrl + containerId + "/processes/definitions/" + processId + "/variables"

	auth := &restclient.BasicAuth{Username: config.GlobalConfig.KieserverUser, Password: config.GlobalConfig.KieserverPass}
	client := restclient.NewClient(auth, 5*time.Second)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	resp.Body = io.NopCloser(bytes.NewBuffer(body))

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	logrus.WithFields(logrus.Fields{
		"module":   "kieserver",
		"func":     "GetProcessVariablesDefinitions",
		"url":      url,
		"response": result,
	}).Info("Successful response")
	return result, nil
}

// GetServiceTasks implements ports.ProcessAndTaskDefinitionsServiceAPI.
func (c *ProcessAndTaskDefinitionsServerAPIClient) GetServiceTasks(containerId string, processId string) ([]map[string]interface{}, error) {
	panic("unimplemented")
}

// GetSubProcesses implements ports.ProcessAndTaskDefinitionsServiceAPI.
func (c *ProcessAndTaskDefinitionsServerAPIClient) GetSubProcesses(containerId string, processId string) ([]map[string]interface{}, error) {
	panic("unimplemented")
}

// GetUserTaskInputMappings implements ports.ProcessAndTaskDefinitionsServiceAPI.
func (c *ProcessAndTaskDefinitionsServerAPIClient) GetUserTaskInputMappings(containerId string, processId string, taskName string) (map[string]interface{}, error) {
	panic("unimplemented")
}

// GetUserTaskOutputMappings implements ports.ProcessAndTaskDefinitionsServiceAPI.
func (c *ProcessAndTaskDefinitionsServerAPIClient) GetUserTaskOutputMappings(containerId string, processId string, taskName string) (map[string]interface{}, error) {
	panic("unimplemented")
}

// GetUserTasksDefinitions implements ports.ProcessAndTaskDefinitionsServiceAPI.
func (c *ProcessAndTaskDefinitionsServerAPIClient) GetUserTasksDefinitions(containerId string, processId string, apiKey string) (map[string]interface{}, error) {
	/* resp, err := config.DoJSON[map[string]interface{}](c.cfg, "GET", "/containers/"+containerId+"/processes/definitions/"+processId+"/tasks/users", nil, apiKey)

	if err != nil {
		log.Println("❌ Error:", err)
	} else {
		fmt.Printf("✅ Respuesta: %+v\n", resp)
	}

	return resp, nil */

	url := c.baseUrl + containerId + "/processes/definitions/" + processId + "/tasks/users"
	auth := &restclient.BasicAuth{Username: config.GlobalConfig.KieserverUser, Password: config.GlobalConfig.KieserverPass}
	client := restclient.NewClient(auth, 5*time.Second)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetProcessDefinitionInfo",
			"url":      url,
			"response": "Error en la solicitud",
		}).Error("Error response")
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetProcessDefinitionInfo",
			"url":      url,
			"response": resp.Status,
		}).Error("Error response")
		return nil, err
	}
	//logger.Log.Info(resp.StatusCode)
	//logger.Log.Info(resp.Status)
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	logrus.WithFields(logrus.Fields{
		"module":   "kieserver",
		"func":     "GetProcessDefinitionInfo",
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
