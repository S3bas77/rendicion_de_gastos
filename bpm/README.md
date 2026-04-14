# Entorno jBPM + Postgres con Docker Compose

Este documento describe cómo instalar y levantar un entorno local de jBPM 7.61.0.Final con Postgres 14 usando Docker Compose, y cómo verificar y ajustar el datasource `jBPMXADS` en WildFly.

---

## 1. Prerrequisitos

Antes de comenzar, asegúrate de tener instalado:

- Docker
- Docker Compose
- Acceso a una terminal con permisos para ejecutar comandos `docker`

---

## 2. Archivo `docker-compose.yml`

Crea un archivo llamado `docker-compose.yml` con el siguiente contenido:

    services:
      jbpm_db:
        image: postgres:14
        container_name: jbpm_db
        restart: always
        environment:
          POSTGRES_DB: bpmdb
          POSTGRES_USER: bpmuser
          POSTGRES_PASSWORD: bpmPass123
        ports:
          - "5436:5432"         # solo para debug desde fuera
        volumes:
          - jbpm_pgdata:/var/lib/postgresql/data
        networks:
          - network_emba

      jbpm:
        image: jboss/jbpm-server-full:7.61.0.Final
        container_name: jbpm_server
        restart: always
        environment:
          # Que el propio jBPM configure Postgres
          JBPM_DB_DRIVER: postgres
          JBPM_DB_HOST: jbpm_db
          JBPM_DB_PORT: 5432
          JBPM_DB_NAME: bpmdb
          JBPM_DB_USER: bpmuser
          JBPM_DB_PASSWORD: bpmPass123

          # JVM básica
          JAVA_OPTS: >-
            -Xms512m -Xmx1024m
            -XX:MetaspaceSize=256m -XX:MaxMetaspaceSize=512m
            -Djava.net.preferIPv4Stack=true
            -Dorg.kie.server.persistence.ds=java:jboss/datasources/jBPMXADS
            -Dorg.kie.server.persistence.dialect=org.hibernate.dialect.PostgreSQLDialect

        ports:
          - "8081:8080"
          - "8002:8001"   # git interno si se necesita
        depends_on:
          - jbpm_db
        networks:
          - network_emba

    volumes:
      jbpm_pgdata: {}

    networks:
      network_emba:
        external: true

---

## 3. Crear la red externa `network_emba`

Como la red se declara como externa, debe existir antes de levantar el stack.

Verificar si la red ya existe:

    docker network ls

Si no existe, crearla:

    docker network create network_emba

---

## 4. Levantar los contenedores

Desde la carpeta donde está el `docker-compose.yml`, ejecutar:

    docker compose up -d

Verificar que ambos contenedores estén levantados:

    docker ps

Deberías ver al menos:

- `jbpm_db`
- `jbpm_server`

---

## 5. Acceder a jBPM

Por defecto, el servidor jBPM quedará publicado en:

Aplicación:

    http://localhost:8081/

Según la imagen, suele ser:

    http://localhost:8081/business-central

Consulta la documentación de tu versión específica si necesitas la ruta exacta de la consola web.

---

## 6. Verificar el datasource creado por la imagen

Con el contenedor `jbpm_server` levantado, entra al `jboss-cli`:

    docker exec -it jbpm_server /opt/jboss/wildfly/bin/jboss-cli.sh --connect

Listar los datasources configurados:

    ls /subsystem=datasources/data-source
    ls /subsystem=datasources/xa-data-source

Identifica el datasource XA que usarás (por ejemplo, `jBPMXADS`).

Probar la conexión del datasource desde `jboss-cli` (ejemplo para `jBPMXADS`):

    /subsystem=datasources/xa-data-source=jBPMXADS:test-connection-in-pool

Si la respuesta es exitosa, la conexión a Postgres está bien configurada.

---

## 7. Probar la conexión de `jBPMXADS` con un solo comando

También puedes probar la conexión directamente desde un comando único:

    docker exec -it jbpm_server \
      /opt/jboss/wildfly/bin/jboss-cli.sh --connect \
      --commands="/subsystem=datasources/xa-data-source=jBPMXADS:test-connection-in-pool"

---

## 8. Activar validación de conexiones en el pool

Es recomendable activar la validación de conexiones para evitar problemas con conexiones inactivas o caídas de la base de datos.

Entrar al `jboss-cli`:

    docker exec -it jbpm_server /opt/jboss/wildfly/bin/jboss-cli.sh --connect

Ejecutar los siguientes comandos:

    /subsystem=datasources/xa-data-source=jBPMXADS:write-attribute(name=check-valid-connection-sql,value="SELECT 1")
    /subsystem=datasources/xa-data-source=jBPMXADS:write-attribute(name=background-validation,value=true)
    /subsystem=datasources/xa-data-source=jBPMXADS:write-attribute(name=background-validation-millis,value=60000)
    /subsystem=datasources/xa-data-source=jBPMXADS:write-attribute(name=min-pool-size,value=5)
    /subsystem=datasources/xa-data-source=jBPMXADS:write-attribute(name=max-pool-size,value=20)
    :reload

El comando `:reload` aplicará los cambios recargando el servidor.

---

## 9. Logs y diagnóstico

Ver logs de jBPM:

    docker logs -f jbpm_server

Ver logs de Postgres:

    docker logs -f jbpm_db

Estos logs son útiles para diagnosticar problemas de conexión, errores de configuración de datasource o credenciales incorrectas.

---

## 10. Detener el entorno

Para detener los contenedores:

    docker compose down

Si quieres además eliminar el volumen de datos de Postgres:

    docker compose down -v

Nota: Eliminar los volúmenes borra la base de datos `bpmdb` y todos sus datos.
