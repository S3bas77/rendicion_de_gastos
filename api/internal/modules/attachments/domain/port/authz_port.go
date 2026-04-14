// internal/modules/attachments/application/port/authz_port.go
package port

import "context"

type AuthzPort interface {
	CanUploadToSolicitud(ctx context.Context, userID string, solicitudID string) (bool, error)
	CanReadFromSolicitud(ctx context.Context, userID string, solicitudID string) (bool, error)
}
