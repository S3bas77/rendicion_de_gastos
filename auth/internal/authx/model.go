package authx

import "time"

type JSONB map[string]any

// auth_sources: headers/body guardan ciphertext AES-GCM (TEXT).
// Headers/Body son derivados (descifrados) y se exponen por JSON.
type AuthSource struct {
	ID     int64  `gorm:"primaryKey;column:id"                 json:"id"`
	Name   string `gorm:"column:name"                          json:"name"`
	Type   string `gorm:"column:type"                          json:"type"`
	URL    string `gorm:"column:url"                           json:"url"`
	Method string `gorm:"column:method"                        json:"method"`
	Path   string `gorm:"column:path"                          json:"path"`

	// Raw en BD (ciphertext). No exponer por JSON.
	HeadersRaw *string `gorm:"column:headers"                       json:"-"`
	BodyRaw    *string `gorm:"column:body"                          json:"-"`

	CookieName         *string   `gorm:"column:cookie_name"                   json:"cookie_name,omitempty"`
	TokenField         *string   `gorm:"column:token_field"                   json:"token_field,omitempty"`
	ExpiresInSeconds   *int      `gorm:"column:expires_in_seconds"            json:"expires_in_seconds,omitempty"`
	TLSInsecure        bool      `gorm:"column:tls_insecure"                  json:"tls_insecure"`
	DefaultContentType *string   `gorm:"column:default_content_type"          json:"default_content_type,omitempty"`
	CreatedAt          time.Time `gorm:"column:created_at"                    json:"created_at"`
	UpdatedAt          time.Time `gorm:"column:updated_at"                    json:"updated_at"`

	// Derivados (descifrados y parseados)
	Headers JSONB `gorm:"-"                                    json:"headers,omitempty"`
	Body    JSONB `gorm:"-"                                    json:"body,omitempty"`
}

func (AuthSource) TableName() string { return "auth_sources" }

type AuthLog struct {
	ID           int64     `gorm:"primaryKey;column:id"     json:"id"`
	SourceID     *int64    `gorm:"column:source_id"         json:"source_id,omitempty"`
	StatusCode   *int      `gorm:"column:status_code"       json:"status_code,omitempty"`
	ResponseBody *string   `gorm:"column:response_body"     json:"response_body,omitempty"`
	ErrorMessage *string   `gorm:"column:error_message"     json:"error_message,omitempty"`
	CreatedAt    time.Time `gorm:"column:created_at"        json:"created_at"`
}

func (AuthLog) TableName() string { return "auth_logs" }

// Valor de sesión guardado en Redis
type SessionValue struct {
	Token     *string    `json:"token,omitempty"`
	Cookie    *string    `json:"cookie,omitempty"`
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	Meta      JSONB      `json:"meta,omitempty"`
}

// Petición para /auth/headers
type HeadersRequest struct {
	ID              *int64 `json:"id"`
	Name            string `json:"name"`
	HeadersOverride JSONB  `json:"headers_override"`
	BodyOverride    JSONB  `json:"body_override"`

	HeadersTemplate map[string]string `json:"headers_template"` // opcional
	StaticHeaders   map[string]string `json:"static_headers"`   // opcional
	CookieName      string            `json:"cookie_name"`      // opcional
}

// Respuesta de /auth/headers
type HeadersResponse struct {
	SourceID   int64             `json:"source_id"`
	SourceName string            `json:"source_name"`
	ExpiresAt  string            `json:"expires_at"`
	Headers    map[string]string `json:"headers"`
	URL        string            `json:"url"`
}
