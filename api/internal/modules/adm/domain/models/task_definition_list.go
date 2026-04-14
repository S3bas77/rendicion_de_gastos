package models

type TaskDefinitionList struct {
	Tasks []TaskDefinition `json:"task"`
}

type TaskDefinition struct {
	AssociatedEntities  []string          `json:"associatedEntities"`
	TaskInputMappings   map[string]string `json:"taskInputMappings"`
	TaskOutputMappings  map[string]string `json:"taskOutputMappings"`
	TaskID              string            `json:"task-id"`
	TaskName            string            `json:"task-name"`
	TaskPriority        int               `json:"task-priority"`
	TaskComment         string            `json:"task-comment"`
	TaskCreatedBy       string            `json:"task-created-by"`
	TaskSkippable       bool              `json:"task-skippable"`
	TaskFormName        string            `json:"task-form-name"`
}
type VariableSet struct {
	Variables map[string]string `json:"variables"`
	Tasks     []TaskDefinition    `json:"tasks"`
}

type VariableDefinition struct {
	Variables map[string]string `json:"variables"`
}