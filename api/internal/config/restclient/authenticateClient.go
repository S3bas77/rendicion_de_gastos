package restclient

import (
	"net/http"

)

type Authenticator interface {
	Authorize(req *http.Request)
}

type BearerTokenAuth struct {
	Token string
}
type BasicAuth struct {
	Username string
	Password string
}
type APIKeyAuth struct {
	HeaderName string
	Key        string
}
type NoAuth struct{}

func (a *BearerTokenAuth) Authorize(req *http.Request) {
	req.Header.Set("Authorization", "Bearer "+a.Token)
}

func (a *BasicAuth) Authorize(req *http.Request) {
	req.SetBasicAuth(a.Username, a.Password)
}

func (a *APIKeyAuth) Authorize(req *http.Request) {
	req.Header.Set(a.HeaderName, a.Key)
}

func (a *NoAuth) Authorize(req *http.Request) {
	// No hace nada
}
