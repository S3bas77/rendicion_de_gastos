package ports

type EmployeePort interface {
	GetEmployee() (map[string]interface{}, error)
}
