package states

import "fmt"

const (
	STATE_PENDING Estado = iota
	STATE_ACTIVE
	STATE_COMPLETED
	STATE_ABORTED
	STATE_SUSPENDED
	EDIT
)

// String() es un método especial en Go que se invoca automáticamente
// cuando se intenta imprimir un valor de tipo Estado.
// Devuelve la representación en cadena del valor del enumerado.
func (e Estado) String() string {
	switch e {
	case STATE_PENDING:
		return "STATE_PENDING"
	case STATE_ACTIVE:
		return "STATE_ACTIVE"
	case STATE_COMPLETED:
		return "STATE_COMPLETED"
	case STATE_ABORTED:
		return "STATE_ABORTED"
	case STATE_SUSPENDED:
		return "STATE_SUSPENDED"
	case EDIT:
		return "EDIT"
	default:
		return fmt.Sprintf("Estado desconocido: %d", e)
	}
}

// Función para obtener el nombre del estado a partir de un número (int)
func GetEstadoString(state int) string {
	// Convertimos el int a un tipo Estado
	estado := Estado(state)
	// Llamamos al método String() para obtener el nombre
	return estado.String()
}

func estadosParaContinuar() {

}
