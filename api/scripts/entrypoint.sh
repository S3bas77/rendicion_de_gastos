#!/bin/sh

CERT_DIR=/app/certs
CRT_FILE=$CERT_DIR/server.crt
KEY_FILE=$CERT_DIR/server.key

# Si no existen los certificados, se generan automáticamente
if [ ! -f "$CRT_FILE" ] || [ ! -f "$KEY_FILE" ]; then
    echo "Generando certificados autofirmados..."
    mkdir -p $CERT_DIR
    openssl req -x509 -nodes -days 365 \
        -newkey rsa:2048 \
        -subj "/C=ES/ST=Estado/L=Localidad/O=MiEmpresa/CN=localhost" \
        -keyout $KEY_FILE \
        -out $CRT_FILE
fi

# Ejecuta el comando que se le pase al contenedor
exec "$@"
