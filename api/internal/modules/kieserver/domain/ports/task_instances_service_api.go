package ports

type TaskInstancesServerAPI interface {
	/* 	CompleteTask(containerId string, taskInstanceId int) error
	   	DelegateTask(containerId string, taskInstanceId int, targetUser string) error
	   	ExitTask(containerId string, taskInstanceId int) error
	   	StartTask(containerId string, taskInstanceId int) error
	   	StopTask(containerId string, taskInstanceId int) error
	   	SuspendTask(containerId string, taskInstanceId int) error
	   	ResumeTask(containerId string, taskInstanceId int) error
	   	FailTask(containerId string, taskInstanceId int) error
	   	SkipTask(containerId string, taskInstanceId int) error
	   	ReleaseTask(containerId string, taskInstanceId int) error
	   	ActivateTask(containerId string, taskInstanceId int) error
	   	ClaimTask(containerId string, taskInstanceId int) error */
	//ClaimMultipleTasks(taskIds []int) error

	UpdateStates(containerId string, taskInstanceId int, status string, apiKey string,body []byte) error
	GetTaskInstance(containerId string, taskInstanceId int, apiKey string) (map[string]interface{}, error)
}
