# ---------- build ----------
FROM golang:1.23-alpine AS build
WORKDIR /src
RUN apk add --no-cache git ca-certificates

# deps cache
COPY go.mod go.sum ./
RUN go mod download

# código
COPY . .

# build estático (sin CGO)
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/authsvc ./cmd/authsvc

# ---------- runtime ----------
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=build /out/authsvc /app/authsvc

# certificados para HTTPS del servicio (si los usas)
VOLUME ["/certs"]

# puertos (HTTP y HTTPS opcional)
EXPOSE 8080 8443

ENV GIN_MODE=release
ENTRYPOINT ["/app/authsvc"]
