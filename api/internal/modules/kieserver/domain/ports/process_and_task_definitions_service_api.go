package ports

type ProcessAndTaskDefinitionsServiceAPI interface {
	// Obtener todos los actores y grupos involucrados en un proceso
	GetProcessActorsAndGroups(containerId, processId string) ([]map[string]interface{}, error)

	// Obtener todas las tareas de servicio (service tasks) definidas en el proceso
	GetServiceTasks(containerId, processId string) ([]map[string]interface{}, error)

	// Obtener todas las variables de proceso definidas
	GetProcessVariablesDefinitions(containerId, processId string,apikey string) (map[string]interface{}, error)

	// Obtener los subprocesos definidos en un proceso
	GetSubProcesses(containerId, processId string) ([]map[string]interface{}, error)

	// Obtener información de proceso (entidad principal + tasks)
	GetProcessDefinitionInfo(containerId, processId string,apikey string) (map[string]interface{}, error)

	// Obtener todas las tareas de usuario (user tasks) definidas en el proceso
	GetUserTasksDefinitions(containerId, processId string,apikey string) (map[string]interface{}, error)

	// Obtener variables de entrada de una tarea de usuario específica
	GetUserTaskInputMappings(containerId, processId, taskName string) (map[string]interface{}, error)

	// Obtener variables de salida de una tarea de usuario específica
	GetUserTaskOutputMappings(containerId, processId, taskName string) (map[string]interface{}, error)
}