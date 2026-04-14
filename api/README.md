## API en Go con PostgreSQL, RabbitMQ y Docker

GoTest es una API desarrollada en **Go** que utiliza **PostgreSQL** como base de datos, **RabbitMQ** para la gestión de colas de mensajes y **Docker** para la infraestructura. Además, se manejan migraciones automáticas con **Goose** y una arquitectura basada en **Clean Architecture**.

### Prerrequisitos

Antes de continuar, asegúrate de tener instalados los siguientes componentes:

### **Go (Golang)**

-   Descarga la versión oficial desde [golang.org](https://go.dev/dl/)

-   Verifica la instalación con:

```sh
go version
```

### 🐳 **Docker y Docker Compose**

-   Descarga e instala **Docker Desktop** desde [docker.com](https://www.docker.com/products/docker-desktop/)

-   En Linux, instala Docker y Compose ejecutando:

```sh
sudo apt update && sudo  apt  install  -y  docker-ce  docker-ce-cli  containerd.io  docker-compose-plugin
```

-   Verifica la instalación con:

```sh
docker --version
docker compose version
```

## 🚀 Instalación y Configuración


### ✅ Instalar dependencias en Go

```sh
go  mod  tidy
```

### ✅ Configurar el archivo `.env`

Revisar si existe el archivo el archivo `.env` en la raíz del proyecto con la siguiente configuración:

```env
# Configuración de la base de datos
DB_HOST=db
DB_PORT=5432
DB_USER=admin
DB_PASSWORD=admin
DB_NAME=gotestdb

# Configuración de correo SMTP
EMAIL_HOST=mail.myapps.bo
EMAIL_PORT=465
EMAIL_USER=noreply@myapps.bo
EMAIL_PASSWORD=password
EMAIL_FROM=noreply@myapps.bo

# Configuración de RabbitMQ
RABBITMQ_HOST=rabbitmq
RABBITMQ_PORT=5672
RABBITMQ_USER=admin
RABBITMQ_PASSWORD=admin
```

> **Nota:** Puedes modificar estos valores según tu entorno.

### ➕ Crear migración para una nueva tabla (Bash)

Asegúrate de tener Go instalado (go version).
```sh
go install github.com/pressly/goose/v3/cmd/goose@latest
```
Para generar un stub de migración para cualquier tabla ejecute:

```sh
goose -dir migrations postgres "$DB_DSN" create create_table_{{name}} sql
```

Este comando creará un archivo en `migrations/` con prefijo de timestamp y sufijo `_create_table_{{name}}.sql`, el cual podrás completar con el DDL necesario, debe tener instlado goose con `go install github.com/pressly/goose/v3/cmd/goose@latest`

## 🏗️ Levantar el Proyecto con Docker

Ejecuta el siguiente comando para iniciar los contenedores:

```sh
docker-compose  up  --build
```

✅ Esto hará lo siguiente:

-   Levanta **PostgreSQL** (`db`).
-   Ejecuta las **migraciones** automáticamente (`migrate`).
-   Inicia la **API en Go** (`app`).
-   Levanta el **Worker de RabbitMQ** (`worker`).

### 📄 Documentación Swagger

Para generar y ver la documentación de la API:

```
 swag init -g cmd/api/main.go
```

```
http://localhost:9092/swagger/index.html
```

## 🛠️ Administración de Contenedores

### 🔥 Detener y eliminar los contenedores

```sh
docker-compose  down
```

### 🚮 Limpiar imágenes y volúmenes (opcional)

```sh
docker  system  prune  -af
docker  volume  prune  -f
```

## 🛠️ Desarrollo y Debugging

Si deseas ejecutar la API sin Docker, usa:

```sh
go  run  cmd/api/main.go
```

Para ejecutar el **worker de RabbitMQ** manualmente:

```sh
go  run  cmd/worker/worker.go
```

## 📌 Mejoras Implementadas

✅ Uso de **Viper** para la configuración.
✅ Implementación de **RabbitMQ** con un **worker** separado.
✅ Uso de **Goose** para migraciones automáticas.
✅ Arquitectura basada en **Clean Architecture**.
✅ Loggeo estructurado con **Logrus**.
✅ Documentación con **Swagger**.

## Configuración de certificado Minio
# 1) Instalar CA local (una sola vez por máquina)
mkcert -install

# 2) Emitir cert para estos nombres (SAN): localhost, 127.0.0.1, ::1, minio
mkcert localhost 127.0.0.1 ::1 minio
# genera p.ej.: localhost+3.pem y localhost+3-key.pem

New-Item -ItemType Directory -Force -Path .\minio\certs | Out-Null
Copy-Item .\localhost+3.pem      .\minio\certs\public.crt  -Force
Copy-Item .\localhost+3-key.pem  .\minio\certs\private.key -Force


## Configuracion git, para merge .env
1. Crear o Editar en rama develop y master
    .gitattributes

2. Agrega exactamente esta línea:
    .env merge=ours

3. Configurar el merge driver (una sola vez por repo) en rama master
    git config --local merge.ours.driver true

4. verificar 
    git config --get merge.ours.driver
    Debe mostrar true

5. Realizar merge develop -> master
    validar si no hubo cambios
    
6. Realizar esta configuracion por cada repositorio clonado