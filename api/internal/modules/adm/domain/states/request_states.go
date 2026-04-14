package states

type TaskStatus string

const (
	TaskClaimed   TaskStatus = "claimed"
	TaskDelegated TaskStatus = "delegated"
	TaskCompleted TaskStatus = "completed"
	TaskStarted   TaskStatus = "started"
	TaskExited    TaskStatus = "exited"
	TaskStopped   TaskStatus = "stopped"
	TaskSuspended TaskStatus = "suspended"
	TaskResumed   TaskStatus = "resumed"
	TaskFailed    TaskStatus = "failed"
	TaskSkipped   TaskStatus = "skipped"
	TaskReleased  TaskStatus = "released"
	TaskActivated TaskStatus = "activated"
	TaskForwarded TaskStatus = "forwarded"
	TaskNominated TaskStatus = "nominated"
)

type ActionStatus string

const (
	Approved ActionStatus = "approved"
	Observed ActionStatus = "observed"
	Rejected ActionStatus = "rejected"
)

func GetNextState(currentState, action string) string {
	switch currentState {
	case "initial":
		return "pending"
	case "pending":
		return "processing"
	case "processing":
		return "completed"
	case "completed":
		return "archived"
	default:
		return "unknown"
	}
}

// Define un nuevo tipo llamado 'Estado' con un tipo subyacente de 'int'.
type Estado int
