package ports

type ClientePort interface {
	GetClient() (map[string]interface{}, error)
}
