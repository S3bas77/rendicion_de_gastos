# AuthSvc – Servicio genérico de autenticación con sesiones en Redis

Módulo en Go para **centralizar logins** contra servicios externos (REST/GraphQL/etc.), **cachear tokens/sesiones en Redis**, y devolver **headers listos** para consumir otros endpoints.  
Guarda **headers** y **body** cifrados con **AES-GCM** en PostgreSQL y maneja expiración automática (SAP `SessionTimeout`, `expires_in_seconds`, `exp` de JWT).

---

## ✨ Características

- **/auth/headers**: endpoint genérico → devuelve headers finales (p. ej. `Authorization: Bearer ...`, `B1S-Session`, `Cookie`, etc.).
- **Sesiones en Redis**: cache por **ID** y por **name** del `auth_source`. Lock distribuido para evitar thundering herd.
- **Expiración inteligente**: `SessionTimeout` (SAP), `expires_in_seconds` (config), `exp` de JWT o TTL por defecto.
- **Fuentes configurables** (`auth_sources`): URL, método, path, headers/body (JSON), `token_field`, `cookie_name`, `tls_insecure`, `default_content_type`.
- **Cifrado AES-GCM**: `headers` y `body` se guardan **cifrados** (AES-128/192/256) con `AES_SECRET`.
- **CRUD de fuentes** vía API y endpoint de prueba (`/auth/sources/:id/test`).  
- **HTTPS opcional** por `.env`.

---

## 📦 Requisitos

- Go **1.23+**
- PostgreSQL **13+**
- Redis **6+**
- (Opcional) Docker / Docker Compose

---

## 🗄️ Esquema de BD (PostgreSQL)

### Tablas

```sql
CREATE TABLE IF NOT EXISTS public.auth_sources (
  id BIGSERIAL PRIMARY KEY,
  name TEXT NOT NULL UNIQUE,
  type TEXT NOT NULL,
  url TEXT NOT NULL,
  method TEXT NOT NULL,
  path TEXT NOT NULL,

  -- Campos cifrados (AES-GCM) en TEXT (cipher con prefijo enc:v1:...)
  headers TEXT,
  body    TEXT,

  cookie_name TEXT,
  token_field TEXT,
  expires_in_seconds INTEGER,
  tls_insecure BOOLEAN NOT NULL DEFAULT false,
  default_content_type TEXT,
  created_at TIMESTAMP NOT NULL DEFAULT now(),
  updated_at TIMESTAMP NOT NULL DEFAULT now()
);

CREATE OR REPLACE FUNCTION set_updated_at()
RETURNS TRIGGER AS $set_updated_at$
BEGIN
  NEW.updated_at = now();
  RETURN NEW;
END;
$set_updated_at$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trig_auth_sources_updated_at ON public.auth_sources;
CREATE TRIGGER trig_auth_sources_updated_at
BEFORE UPDATE ON public.auth_sources
FOR EACH ROW EXECUTE FUNCTION set_updated_at();

CREATE TABLE IF NOT EXISTS public.auth_logs (
  id BIGSERIAL PRIMARY KEY,
  source_id BIGINT REFERENCES public.auth_sources(id),
  status_code INTEGER,
  response_body TEXT,
  error_message TEXT,
  created_at TIMESTAMP NOT NULL DEFAULT now()
);
```

### Migraciones con Goose

```bash
go install github.com/pressly/goose/v3/cmd/goose@latest
goose -dir ./migrations postgres "$DATABASE_URL" up
```

Incluye un archivo `migrations/20250905171917_create_auth_tables.sql` con el SQL anterior.

---

## 🔐 Variables de entorno (`.env`)

```dotenv
# --- App / HTTP ---
PORT=8080
GIN_MODE=release

# --- Basic Auth del servicio ---
AUTH_BASIC_USER=miusuario
AUTH_BASIC_PASS=misuperclave

# --- PostgreSQL ---
# postgres://USER:PASS@HOST:PORT/DB?sslmode=disable
DATABASE_URL=postgres://admin:admin@db:5432/authdb?sslmode=disable

# --- Redis ---
REDIS_ADDR=redis:6379
REDIS_USERNAME=
REDIS_PASSWORD=TuPasswordSegura123
REDIS_DB=0

# --- HTTPS opcional ---
HTTPS_ENABLED=false
HTTPS_ADDR=:8443
TLS_CERT_FILE=./certs/server.crt
TLS_KEY_FILE=./certs/server.key

# --- Cifrado AES (16/24/32 bytes). Soporta base64: o hex:
AES_SECRET=base64:V3b0l1w3B3r9p8mO8nX4m7q2pZbGg8qQqO3h6p7s9uA=
```

> **No cambies `AES_SECRET`** una vez que hayas creado fuentes, o no podrán descifrarse.  
> Si cambiaste la clave, recrea/actualiza las fuentes o ejecuta `/admin/auth/reencrypt`.

---

## ▶️ Ejecución local

```bash
go mod tidy
go run ./cmd/authsvc

# HTTPS:
HTTPS_ENABLED=true TLS_CERT_FILE=./certs/server.crt TLS_KEY_FILE=./certs/server.key go run ./cmd/authsvc
```

Health:
```
GET /health  -> 200 OK
```

---

## 🐳 Docker / Compose

**Dockerfile** (multi-stage, Go 1.23):

```dockerfile
# --- build ---
FROM golang:1.23-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /authsvc ./cmd/authsvc

# --- runtime ---
FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /authsvc /app/authsvc
COPY certs /app/certs
ENV GIN_MODE=release
CMD ["/app/authsvc"]
```

**docker-compose.yml** mínimo:

```yaml
version: "3.9"
services:
  authsvc:
    build: .
    image: myapps/authsvc:latest
    container_name: authsvc
    env_file: .env
    ports:
      - "8080:8080"
      - "8443:8443"
    networks: [authnet]
    depends_on: [redis]

  redis:
    image: redis:latest
    command: ["redis-server","--requirepass","TuPasswordSegura123"]
    ports: ["6379:6379"]
    networks: [authnet]

networks:
  authnet: { external: true } # o quita 'external' si quieres crearla en este compose
```

> Si DB/Redis están en otro compose, usa una **red externa** compartida y en `DATABASE_URL` apunta al **hostname** del contenedor de Postgres de esa red.

---

## 🔌 Endpoints

> Todos protegidos por **Basic Auth** (`AUTH_BASIC_USER/PASS`), salvo `/health`.

### 1) Obtener headers listos — `POST /auth/headers`

```json
{
  "id": 4,                   // o "name": "SAP Login Prod"
  "headers_override": {},    // opcional
  "body_override": {},       // opcional
  "headers_template": {      // opcional; si no viene, se arma automáticamente
    "Authorization": "Bearer ${token}"
  },
  "static_headers": {        // opcional
    "x-tenant": "acme"
  },
  "cookie_name": "B1SESSION" // opcional; si viene, arma "Cookie: B1SESSION=..."
}
```

**Respuesta**
```json
{
  "source_id": 4,
  "source_name": "SAP Login Prod",
  "expires_at": "2025-09-05T14:33:00-04:00",
  "headers": {
    "B1S-Session": "0385e186-8a5b-11f0-8000-00155d0ab91d"
  }
}
```

### 2) CRUD de fuentes (cifrado automático de `headers/body`)

- `POST   /auth/sources` – crear  
- `GET    /auth/sources?q=&page=&page_size=` – listar  
- `GET    /auth/sources/:id` – obtener (muestra `headers`/`body` **descifrados** como campos derivados)  
- `PUT    /auth/sources/:id` – actualizar  
- `DELETE /auth/sources/:id` – eliminar  

**Ejemplo – crear TM API Token**
```json
{
  "name": "TM API Token",
  "type": "rest",
  "url": "https://apinewtm.com",
  "method": "POST",
  "path": "/api/auth/token",
  "headers": {
    "Accept": "application/json",
    "origin": "https://azure-function.timemanagerweb.com",
    "User-Agent": "Mozilla/5.0 (X11; Linux x86_64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/126.0 Safari/537.36",
    "tenant-name": "pruebas-dos",
    "Content-Type": "application/json"
  },
  "body": {
    "username": "integraciones@emba.bo",
    "password": "t$Imzb4nG@74^"
  },
  "token_field": "token",
  "tls_insecure": false,
  "default_content_type": "application/json"
}
```

**Ejemplo – crear SAP Login Prod**
```json
{
  "name": "SAP Login Prod",
  "type": "rest",
  "url": "https://200.105.166.26:50000",
  "method": "POST",
  "path": "/b1s/v1/Login",
  "headers": { "Accept": "application/json", "Content-Type": "application/json" },
  "body": { "CompanyDB":"SBOEMBASRL", "UserName":"manager", "Password":"Exx4321." },
  "token_field": "SessionId",
  "tls_insecure": true,
  "default_content_type":"application/json"
}
```

### 3) Probar una fuente y ver respuesta cruda — `POST /auth/sources/:id/test`

```json
{
  "headers_template": { "B1S-Session": "${token}" },
  "body_override": { }
}
```

### 4) Admin: re-cifrar registros antiguos — `POST /admin/auth/reencrypt`

Revisa todas las filas y cifra `headers/body` que aún estén en claro. Útil si cambiaste `AES_SECRET` y recreaste datos.

---

## 🧠 Cómo funciona (alto nivel)

- El **Repo** cifra/descifra `headers/body` (DB: `TEXT` con prefijo `enc:v1:...`) y rellena campos derivados `Headers`/`Body` (map JSON).
- El **Manager** arma headers y body **descifrados**, aplica overrides, serializa a JSON y hace la petición de login.
- Busca `token` en `token_field` (path), heurísticas comunes o cookies (`cookie_name`).  
- Calcula la expiración y guarda en **Redis** por ID y por **name**.

**Claves Redis:**
- `auth:session:id:{ID}`
- `auth:session:name:{name}`
- Lock: `auth:lock:id:{ID}`

---

## 🧪 cURL rápidos

**Crear SAP**
```bash
curl -u miusuario:misuperclave -H "Content-Type: application/json" -X POST http://localhost:8080/auth/sources -d '{
  "name":"SAP Login Prod",
  "type":"rest",
  "url":"https://200.105.166.26:50000",
  "method":"POST",
  "path":"/b1s/v1/Login",
  "headers":{"Accept":"application/json","Content-Type":"application/json"},
  "body":{"CompanyDB":"SBOEMBASRL","UserName":"manager","Password":"Exx4321."},
  "token_field":"SessionId",
  "tls_insecure": true,
  "default_content_type":"application/json"
}'
```

**Pedir headers listos**
```bash
curl -u miusuario:misuperclave -H "Content-Type: application/json" -X POST http://localhost:8080/auth/headers -d '{
  "name":"SAP Login Prod",
  "headers_template":{"B1S-Session":"${token}"}
}'
```

---

## 🛡️ Seguridad

- Protege este servicio detrás de tu API Gateway o red interna.
- Mantén `AES_SECRET` seguro y con longitud válida (16/24/32 bytes antes de codificar).
- No registres en logs contraseñas ni tokens en claro (el Repo ya hace *scrub* en logs).

---

## 🧾 Licencia

Privado / Uso interno.

## Crear red publica
docker network create authnet    
