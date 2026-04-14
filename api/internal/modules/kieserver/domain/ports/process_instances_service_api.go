package ports
import ("GoTest/internal/modules/kieserver/domain/models")
type ProcessInstancesServerAPI interface {
		// Procesos e instancias
		GetProcessInstances(containerId string,page string,pageSize string, apiKey string) (map[string]interface{}, models.Errors)
		AbortProcessInstances(containerId string, processInstanceIds []int) error
		GetChildProcessInstances(containerId string, parentProcessInstanceId int) ([]map[string]interface{}, error)
		StartProcess(containerId, processId string, params map[string]interface{},apiKey string) (int, error)
		StartProcessFromNodes(containerId, processId string, nodes []string) (int, error)
		StartProcessWithCorrelation(containerId, processId, correlationKey string, params map[string]interface{},apiKey string) (int, models.Errors)
		StartProcessFromNodesWithCorrelation(containerId, processId, correlationKey string, nodes []string) (int, error)
		GetProcessInstance(containerId string, processInstanceId int,apiKey string) (map[string]interface{}, error)
		AbortProcessInstance(containerId string, processInstanceId int) error
	
		// Work Items
		GetWorkItem(containerId string, processInstanceId, workItemId int) (map[string]interface{}, error)
		GetWorkItems(containerId string, processInstanceId int) ([]map[string]interface{}, error)
		CompleteWorkItem(containerId string, processInstanceId, workItemId int, results map[string]interface{}) error
		AbortWorkItem(containerId string, processInstanceId, workItemId int) error
	
		// Signals
		SignalProcessInstance(containerId string, processInstanceId int, signalName string, signalData interface{}) error
		SignalProcessInstanceByCorrelationKey(containerId, correlationKey, signalName string, signalData interface{}) error
		SignalMultipleProcessInstances(containerId, signalName string, signalData interface{}) error
		GetAvailableSignals(containerId string, processInstanceId int) ([]string, error)
	
		// Variables
		GetVariable(containerId string, processInstanceId int, varName string) (interface{}, error)
		UpdateVariable(containerId string, processInstanceId int, varName string, value interface{}) error
		GetVariables(containerId string, processInstanceId int,apiKey string) (map[string]interface{}, error)
		UpdateVariables(containerId string, processInstanceId int, variables map[string]interface{}) error
	
		// Variables avanzadas (historial)
		GetVariableInstances(containerId string, processInstanceId int) ([]map[string]interface{}, error)
		GetVariableHistory(containerId string, processInstanceId int, varName string) ([]map[string]interface{}, error)
	
		// Nodos
		GetNodeInstances(containerId string, processInstanceId int) ([]map[string]interface{}, error)
	
		// Definiciones de procesos
		GetProcessDefinitions(containerId string) ([]map[string]interface{}, error)
}
