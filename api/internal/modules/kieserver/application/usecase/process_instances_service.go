package usecase

import (
	"GoTest/internal/modules/kieserver/domain/models"
	"GoTest/internal/modules/kieserver/domain/ports"
)

type ProcessInstancesService struct {
	api ports.ProcessInstancesServerAPI
}

func NewProcessInstancesService(api ports.ProcessInstancesServerAPI) *ProcessInstancesService {
	return &ProcessInstancesService{api: api}
}

func (s *ProcessInstancesService) GetProcessInstances(containerId string,page string,pageSize string, apiKey string) (map[string]interface{}, models.Errors) {
	return s.api.GetProcessInstances(containerId,page,pageSize,apiKey)
}

func (s *ProcessInstancesService) AbortProcessInstances(containerId string, processInstanceIds []int) error {
	return s.api.AbortProcessInstances(containerId, processInstanceIds)
}

func (s *ProcessInstancesService) GetChildProcessInstances(containerId string, parentProcessInstanceId int) ([]map[string]interface{}, error) {
	return s.api.GetChildProcessInstances(containerId, parentProcessInstanceId)
}

func (s *ProcessInstancesService) StartProcess(containerId, processId string, params map[string]interface{}, apiKey string) (int, error) {
	return s.api.StartProcess(containerId, processId, params, apiKey)
}

func (s *ProcessInstancesService) StartProcessFromNodes(containerId, processId string, nodes []string) (int, error) {
	return s.api.StartProcessFromNodes(containerId, processId, nodes)
}

func (s *ProcessInstancesService) StartProcessWithCorrelation(containerId, processId, correlationKey string, params map[string]interface{},apiKey string) (int, models.Errors) {
	return s.api.StartProcessWithCorrelation(containerId, processId, correlationKey, params,apiKey)
}

func (s *ProcessInstancesService) StartProcessFromNodesWithCorrelation(containerId, processId, correlationKey string, nodes []string) (int, error) {
	return s.api.StartProcessFromNodesWithCorrelation(containerId, processId, correlationKey, nodes)
}

func (s *ProcessInstancesService) GetProcessInstance(containerId string, processInstanceId int,apiKey string) (map[string]interface{}, error) {
	return s.api.GetProcessInstance(containerId, processInstanceId,apiKey)
}

func (s *ProcessInstancesService) AbortProcessInstance(containerId string, processInstanceId int) error {
	return s.api.AbortProcessInstance(containerId, processInstanceId)
}

func (s *ProcessInstancesService) GetWorkItem(containerId string, processInstanceId, workItemId int) (map[string]interface{}, error) {
	return s.api.GetWorkItem(containerId, processInstanceId, workItemId)
}

func (s *ProcessInstancesService) GetWorkItems(containerId string, processInstanceId int) ([]map[string]interface{}, error) {
	return s.api.GetWorkItems(containerId, processInstanceId)
}

func (s *ProcessInstancesService) CompleteWorkItem(containerId string, processInstanceId, workItemId int, results map[string]interface{}) error {
	return s.api.CompleteWorkItem(containerId, processInstanceId, workItemId, results)
}

func (s *ProcessInstancesService) AbortWorkItem(containerId string, processInstanceId, workItemId int) error {
	return s.api.AbortWorkItem(containerId, processInstanceId, workItemId)
}

func (s *ProcessInstancesService) SignalProcessInstance(containerId string, processInstanceId int, signalName string, signalData interface{}) error {
	return s.api.SignalProcessInstance(containerId, processInstanceId, signalName, signalData)
}

func (s *ProcessInstancesService) SignalProcessInstanceByCorrelationKey(containerId, correlationKey, signalName string, signalData interface{}) error {
	return s.api.SignalProcessInstanceByCorrelationKey(containerId, correlationKey, signalName, signalData)
}

func (s *ProcessInstancesService) SignalMultipleProcessInstances(containerId, signalName string, signalData interface{}) error {
	return s.api.SignalMultipleProcessInstances(containerId, signalName, signalData)
}

func (s *ProcessInstancesService) GetAvailableSignals(containerId string, processInstanceId int) ([]string, error) {
	return s.api.GetAvailableSignals(containerId, processInstanceId)
}

func (s *ProcessInstancesService) GetVariable(containerId string, processInstanceId int, varName string) (interface{}, error) {
	return s.api.GetVariable(containerId, processInstanceId, varName)
}

func (s *ProcessInstancesService) UpdateVariable(containerId string, processInstanceId int, varName string, value interface{}) error {
	return s.api.UpdateVariable(containerId, processInstanceId, varName, value)
}

func (s *ProcessInstancesService) GetVariables(containerId string, processInstanceId int,apiKey string) (map[string]interface{}, error) {
	return s.api.GetVariables(containerId, processInstanceId,apiKey)
}

func (s *ProcessInstancesService) UpdateVariables(containerId string, processInstanceId int, variables map[string]interface{}) error {
	return s.api.UpdateVariables(containerId, processInstanceId, variables)
}

func (s *ProcessInstancesService) GetVariableInstances(containerId string, processInstanceId int) ([]map[string]interface{}, error) {
	return s.api.GetVariableInstances(containerId, processInstanceId)
}

func (s *ProcessInstancesService) GetVariableHistory(containerId string, processInstanceId int, varName string) ([]map[string]interface{}, error) {
	return s.api.GetVariableHistory(containerId, processInstanceId, varName)
}

func (s *ProcessInstancesService) GetNodeInstances(containerId string, processInstanceId int) ([]map[string]interface{}, error) {
	return s.api.GetNodeInstances(containerId, processInstanceId)
}

func (s *ProcessInstancesService) GetProcessDefinitions(containerId string) ([]map[string]interface{}, error) {
	return s.api.GetProcessDefinitions(containerId)
}
