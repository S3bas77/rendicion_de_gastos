package ports

type MoraServicePort interface {
	GetMoraClient() ([]map[string]interface{}, error)
}
