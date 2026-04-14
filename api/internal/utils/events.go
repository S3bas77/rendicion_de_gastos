// utils/events_filter.go
package utils

import "context"

type eventsFilterKey struct{}

// EventsFilter representa los filtros de eventos que se pasan vía contexto
// para que el repositorio pueda construir el EXISTS(...) sobre
// expense_request_events.
type EventsFilter struct {
	// Compatibilidad: un solo action_event (legacy)
	ActionEvent string `json:"action_event,omitempty"`

	// Nuevo: lista de uno o varios action_event normalizados (minúsculas).
	// Se puede poblar desde un CSV tipo events_action_event__in=completed,observed
	ActionEvents []string `json:"action_events,omitempty"`

	// Nombres de tareas en minúsculas
	TaskNames []string `json:"task_names,omitempty"`

	// Usuario asignado para filtrar eventos (eve.usuario_asignado_id)
	UsuarioAsignadoID *int `json:"usuario_asignado_id,omitempty"`
}

func WithEventsFilter(ctx context.Context, ef *EventsFilter) context.Context {
	return context.WithValue(ctx, eventsFilterKey{}, ef)
}

func EventsFilterFrom(ctx context.Context) (*EventsFilter, bool) {
	ef, ok := ctx.Value(eventsFilterKey{}).(*EventsFilter)
	return ef, ok && ef != nil
}
