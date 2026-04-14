package externalapi

import (
	"GoTest/internal/config"
	"GoTest/internal/config/restclient"
	"GoTest/internal/modules/kieserver/domain/models"
	"GoTest/internal/modules/kieserver/domain/ports"
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/sirupsen/logrus"
)

type ProcessQueriesServerAPIClient struct {
	//	cfg *config.Config
	baseUrl string
}

func NewProcessQueriesServerAPIClient() ports.ProcessQueriesServerAPI {
	baseUrl := config.GlobalConfig.KiesBaseUrl + config.GlobalConfig.KieQueries
	return &ProcessQueriesServerAPIClient{baseUrl: baseUrl}
	//	return &ProcessQueriesServerAPIClient{cfg: config}
}

func (k *ProcessQueriesServerAPIClient) GetTasksInstancesPotOwners(status string, apiKey string) (map[string]interface{}, error) {
	/* url := "/queries/tasks/instances/pot-owners?status=" + status + "&user=" + apiKey
	log.Println("users: ", url)
	resp, err := config.DoJSON[map[string]interface{}](k.cfg, "GET", url, nil, apiKey)
	if err != nil {
		log.Println("❌ Error:", err)
	} else {
		fmt.Printf("✅ Respuesta: %+v\n", resp)
	}

	return resp, nil */
	url := k.baseUrl + "/tasks/instances/pot-owners?status=" + status + "&user=" + apiKey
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

// GetAllProcessDefinitions implements ports.ProcessQueriesServerAPI.
func (k *ProcessQueriesServerAPIClient) GetAllProcessDefinitions(apiKey string) (map[string]interface{}, error) {
	/* 	resp, err := config.DoJSON[map[string]interface{}](k.cfg, "GET", "/queries/processes/definitions", nil, apiKey)
	   	if err != nil {
	   		log.Println("❌ Error:", err)
	   	} else {
	   		fmt.Printf("✅ Respuesta: %+v\n", resp)
	   	}

	   	return resp, nil */
	url := k.baseUrl + "/processes/definitions"
	auth := &restclient.BasicAuth{Username: config.GlobalConfig.KieserverUser, Password: config.GlobalConfig.KieserverPass}
	client := restclient.NewClient(auth, config.GlobalConfig.KieTimeout)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetAllProcessDefinitions",
			"url":      url,
			"response": "Error en la solicitud",
		}).Error("Error response")
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetAllProcessDefinitions",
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
		"func":     "GetAllProcessDefinitions",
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

// GetProcessInstances implements ports.ProcessQueriesServerAPI.
func (k *ProcessQueriesServerAPIClient) GetProcessInstances(filter models.ProcessQueryFilter, apiKey string) (map[string]interface{}, error) {
	/* url := "/queries/processes/instances?status=" + filter.Status
	resp, err := config.DoJSON[map[string]interface{}](k.cfg, "GET", url, nil, apiKey)
	if err != nil {
		log.Println("❌ Error:", err)
	} else {
		fmt.Printf("✅ Respuesta: %+v\n", resp)
	}
	log.Println("Url", url)
	return resp, nil */

	url := k.baseUrl + "/processes/instances?status=" + filter.Status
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
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetProcessInstances",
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
		"func":     "GetProcessInstances",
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

// GetTasksInstancesAdmins implements ports.ProcessQueriesServerAPI.
func (k *ProcessQueriesServerAPIClient) GetTasksInstancesAdmins(status string, apiKey string) (map[string]interface{}, error) {
	/* 	statuses := strings.Split(status, ",")

	   	params := url.Values{}
	   	for _, status := range statuses {
	   		params.Add("status", status)
	   	}
	   	url := "/queries/tasks/instances/admins?" + params.Encode()
	   	resp, err := config.DoJSON[map[string]interface{}](k.cfg, "GET", url, nil, apiKey)
	   	if err != nil {
	   		log.Println("❌ Error:", err)
	   	} else {
	   		fmt.Printf("✅ Respuesta: %+v\n", resp)
	   	}

	   	return resp, nil */
	statuses := strings.Split(status, ",")

	params := url.Values{}
	for _, status := range statuses {
		params.Add("status", status)
	}
	url := k.baseUrl + "/tasks/instances/admins?" + params.Encode()
	auth := &restclient.BasicAuth{Username: config.GlobalConfig.KieserverUser, Password: config.GlobalConfig.KieserverPass}
	client := restclient.NewClient(auth, config.GlobalConfig.KieTimeout)
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetTasksInstancesAdmins",
			"url":      url,
			"response": "Error en la solicitud",
		}).Error("Error response")
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		logrus.WithFields(logrus.Fields{
			"module":   "kieserver",
			"func":     "GetTasksInstancesAdmins",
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
		"func":     "GetTasksInstancesAdmins",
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
