package ports

type ProcessImagesServerAPI interface {
		// Obtener imagen del diagrama de un proceso definido (por processId)
		GetProcessDefinitionImage(containerId, processId string, apiKey string) ([]byte, error)

		// Obtener imagen del diagrama de una instancia de proceso (con anotaciones) (por processInstanceId)
		GetProcessInstanceImage(containerId string, processInstanceId int) ([]byte, error)
}
