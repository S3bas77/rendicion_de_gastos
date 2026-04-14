package externalapi

import (
	"GoTest/internal/config"
	"GoTest/internal/config/restclient"
	"GoTest/internal/modules/kieserver/domain/models"
	"GoTest/internal/modules/kieserver/domain/ports"
	"bytes"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"

	"github.com/sirupsen/logrus"
)

type ProcessInstancesServerAPIClient struct {
	//cfg *config.Config
	baseUrl string
}

func NewProcessInstancesServerAPIClient() ports.ProcessInstancesServerAPI {
	//return &ProcessInstancesServerAPIClient{cfg: config}
	baseUrl := config.GlobalConfig.KiesBaseUrl + config.GlobalConfig.KieContainer
	return &ProcessInstancesServerAPIClient{baseUrl: baseUrl}
}

// AbortProcessInstance implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) AbortProcessInstance(containerId string, processInstanceId int) error {
	panic("unimplemented")
}

// AbortProcessInstances implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) AbortProcessInstances(containerId string, processInstanceIds []int) error {
	panic("unimplemented")
}

// AbortWorkItem implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) AbortWorkItem(containerId string, processInstanceId int, workItemId int) error {
	panic("unimplemented")
}

// CompleteWorkItem implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) CompleteWorkItem(containerId string, processInstanceId int, workItemId int, results map[string]interface{}) error {
	panic("unimplemented")
}

// GetAvailableSignals implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) GetAvailableSignals(containerId string, processInstanceId int) ([]string, error) {
	panic("unimplemented")
}

// GetChildProcessInstances implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) GetChildProcessInstances(containerId string, parentProcessInstanceId int) ([]map[string]interface{}, error) {
	panic("unimplemented")
}

// GetNodeInstances implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) GetNodeInstances(containerId string, processInstanceId int) ([]map[string]interface{}, error) {
	panic("unimplemented")
}

// GetProcessDefinitions implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) GetProcessDefinitions(containerId string) ([]map[string]interface{}, error) {
	panic("unimplemented")
}

// GetProcessInstance implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) GetProcessInstance(containerId string, processInstanceId int, apiKey string) (map[string]interface{}, error) {
	/* 	url := "/containers/" + containerId + "/processes/instances/" + strconv.Itoa(processInstanceId)
	   	resp, err := config.DoJSON[map[string]interface{}](c.cfg, "GET", url, nil, apiKey)
	   	if err != nil {
	   		log.Println("❌ Error:", err)
	   	} else {
	   		fmt.Printf("✅ Respuesta: %+v\n", resp)
	   	}

	   	return resp, nil */
	url := c.baseUrl + "/" + containerId + "/processes/instances/" + strconv.Itoa(processInstanceId)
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

	return result, nil
}

// GetProcessInstances implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) GetProcessInstances(containerId string, page string, pageSize string, apiKey string) (map[string]interface{}, models.Errors) {
	params := url.Values{}
	params.Add("page", page)
	params.Add("pageSize", pageSize)

	url := c.baseUrl + "/" + containerId + "/processes/instances?" + params.Encode()
	auth := &restclient.BasicAuth{Username: config.GlobalConfig.KieserverUser, Password: config.GlobalConfig.KieserverPass}
	client := restclient.NewClient(auth, config.GlobalConfig.KieTimeout)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetProcessInstances",
			"url":      url,
			"response": "Error en la solicitud",
		}).Error("Error response")
		return nil, models.Errors{Type: "external", Status: resp.StatusCode, Message: resp.Status, Description: "Error en la solicitud"}
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, models.Errors{Type: "external", Status: resp.StatusCode, Message: resp.Status, Description: err.Error()}
	}
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetProcessInstances",
			"url":      url,
			"response": string(body),
		}).Error("Respuesta no satisfactoria kieserver")
		return nil, models.Errors{Type: "external", Status: resp.StatusCode, Message: resp.Status, Description: string(body)}
	}

	logrus.WithFields(logrus.Fields{
		"module":   "kieserver",
		"func":     "GetProcessInstances",
		"url":      url,
		"response": string(body),
	}).Info("Successful response")

	resp.Body = io.NopCloser(bytes.NewBuffer(body))

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, models.Errors{Type: "external", Status: resp.StatusCode, Message: "Respuesta no valida"}
	}

	totalRecord := result["process-instance"]
	log.Println("---------", totalRecord)
	var intvalue int
	if arr, ok := totalRecord.([]interface{}); ok {
		intvalue = len(arr)
		log.Println(intvalue)
	} else {
		log.Println("process-instance is not a slice")
	}
	return result, models.Errors{Status: resp.StatusCode, Message: "Success"}
}

// GetVariable implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) GetVariable(containerId string, processInstanceId int, varName string) (interface{}, error) {
	panic("unimplemented")
}

// GetVariableHistory implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) GetVariableHistory(containerId string, processInstanceId int, varName string) ([]map[string]interface{}, error) {
	panic("unimplemented")
}

// GetVariableInstances implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) GetVariableInstances(containerId string, processInstanceId int) ([]map[string]interface{}, error) {
	panic("unimplemented")
}

// GetVariables implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) GetVariables(containerId string, processInstanceId int, apiKey string) (map[string]interface{}, error) {
	/* resp, err := config.DoJSON[map[string]interface{}](c.cfg, "GET", "/containers/"+containerId+"/processes/instances/"+strconv.Itoa(processInstanceId)+"/variables", nil, apiKey)
	if err != nil {
		log.Println("❌ Error:", err)
	} else {
		fmt.Printf("✅ Respuesta: %+v\n", resp)
	}

	return resp, nil */
	url := c.baseUrl + containerId + "/processes/instances/" + strconv.Itoa(processInstanceId) + "/variables"
	auth := &restclient.BasicAuth{Username: config.GlobalConfig.KieserverUser, Password: config.GlobalConfig.KieserverPass}
	client := restclient.NewClient(auth, config.GlobalConfig.KieTimeout)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "StartProcess",
			"url":      url,
			"response": "Error en la solicitud",
		}).Error("Error response")
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "StartProcess",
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
		"func":     "StartProcess",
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

// GetWorkItem implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) GetWorkItem(containerId string, processInstanceId int, workItemId int) (map[string]interface{}, error) {
	panic("unimplemented")
}

// GetWorkItems implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) GetWorkItems(containerId string, processInstanceId int) ([]map[string]interface{}, error) {
	panic("unimplemented")
}

// SignalMultipleProcessInstances implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) SignalMultipleProcessInstances(containerId string, signalName string, signalData interface{}) error {
	panic("unimplemented")
}

// SignalProcessInstance implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) SignalProcessInstance(containerId string, processInstanceId int, signalName string, signalData interface{}) error {
	panic("unimplemented")
}

// SignalProcessInstanceByCorrelationKey implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) SignalProcessInstanceByCorrelationKey(containerId string, correlationKey string, signalName string, signalData interface{}) error {
	panic("unimplemented")
}

// StartProcessFromNodes implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) StartProcessFromNodes(containerId string, processId string, nodes []string) (int, error) {
	panic("unimplemented")
}

// StartProcessFromNodesWithCorrelation implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) StartProcessFromNodesWithCorrelation(containerId string, processId string, correlationKey string, nodes []string) (int, error) {
	panic("unimplemented")
}

// StartProcessWithCorrelation implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) StartProcessWithCorrelation(containerId string, processId string, correlationKey string, params map[string]interface{}, apiKey string) (int, models.Errors) {
	url := c.baseUrl + "/" + containerId + "/processes/" + processId + "/instances/correlation/" + correlationKey
	var requestBody io.Reader
	if params != nil {
		jsonData, err := json.Marshal(params)
		if err != nil {
			return 0, models.Errors{Type: "internal", Status: 400, Message: "Request body no valido"}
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
		return 0, models.Errors{Type: "external", Status: 500, Message: "Error en la solicitud"}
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
		return 0, models.Errors{Type: "external", Status: resp.StatusCode, Message: resp.Status, Description: string(body)}
	}

	if err != nil {
		return 0, models.Errors{Type: "external", Status: resp.StatusCode, Message: "Respuesta no valida"}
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
		return 0, models.Errors{Type: "external", Status: resp.StatusCode, Message: "Respuesta no valida"}
	}

	return result, models.Errors{Status: resp.StatusCode, Message: "Success"}
}

// UpdateVariable implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) UpdateVariable(containerId string, processInstanceId int, varName string, value interface{}) error {
	panic("unimplemented")
}

// UpdateVariables implements ports.ProcessInstancesServerAPI.
func (c *ProcessInstancesServerAPIClient) UpdateVariables(containerId string, processInstanceId int, variables map[string]interface{}) error {
	panic("unimplemented")
}

func (c *ProcessInstancesServerAPIClient) StartProcess(containerId, processId string, params map[string]interface{}, apiKey string) (int, error) {
	/* resp, err := config.DoJSON[int](c.cfg, "POST", "/containers/"+containerId+"/processes/"+processId+"/instances", params, apiKey)
	if err != nil {
		log.Println("❌ Error:", err)
	} else {
		fmt.Printf("✅ Respuesta: %+v\n", resp)
	}

	return resp, nil */
	url := c.baseUrl + "/" + containerId + "/processes/" + processId + "/instances"
	auth := &restclient.BasicAuth{Username: config.GlobalConfig.KieserverUser, Password: config.GlobalConfig.KieserverPass}
	client := restclient.NewClient(auth, config.GlobalConfig.KieTimeout)
	var requestBody io.Reader
	if params != nil {
		jsonData, err := json.Marshal(params)
		if err != nil {
			return 0, err
		}
		requestBody = bytes.NewBuffer(jsonData)
	}
	req, _ := http.NewRequest("POST", url, requestBody)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "StartProcess",
			"url":      url,
			"response": "Error en la solicitud",
		}).Error("Error response")
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "StartProcess",
			"url":      url,
			"response": resp.Status,
		}).Error("Error response")
		return 0, err
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}
	logrus.WithFields(logrus.Fields{
		"module":   "kieserver",
		"func":     "StartProcess",
		"url":      url,
		"response": string(body),
	}).Info("Successful response")

	resp.Body = io.NopCloser(bytes.NewBuffer(body))

	var result int
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	return result, nil
}
