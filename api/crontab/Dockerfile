FROM alpine:3.18

# ✅ Crear usuario no-root
#RUN adduser -D appuser

# Establecer el directorio de trabajo
WORKDIR /app

# Instalar tini, crond, curl y cliente de PostgreSQL
RUN apk update && \
    apk add --no-cache tini curl postgresql-client && \
    echo "=== Versiones instaladas ===" && \
    tini --version && \
    curl --version && \
    psql --version && \
    crond -V || echo "crond no tiene opción -V, pero está instalado"

# Crear el directorio de logs para cron
RUN mkdir -p /var/log/cron

# --- 2️⃣ Instalar zona horaria (tzdata) en capa separada ---
RUN apk add --no-cache tzdata
ENV TZ=America/La_Paz
ENV PGPASSWORD=admin
# Configurar tareas cron
# Configurar tareas cron
RUN echo "0 5 * * * date '+\%Y-\%m-\%d \%H:\%M:\%S' >> /var/log/cron/cron.log && curl --location --request POST 'http://rest_rendicion_gastos:9092/api/v1/admin/send-expiration-notification' >> /var/log/cron/cron.log 2>&1" > /etc/crontabs/root && \
    echo "0 0 * * * date '+\%Y-\%m-\%d \%H:\%M:\%S' >> /var/log/cron/cron.log && psql -h db -U admin -d gotestdb -c \"CALL update_event_statuses();\" >> /var/log/cron/cron.log 2>&1" >> /etc/crontabs/root && \
    echo "10 * * * * date '+\%Y-\%m-\%d \%H:\%M:\%S' >> /var/log/cron/cron.log && psql -h db -U admin -d gotestdb -c \"CALL public.sp_sync_bp_clients_full();\" >> /var/log/cron/cron.log 2>&1" >> /etc/crontabs/root && \
    echo "10 * * * * date '+\%Y-\%m-\%d \%H:\%M:\%S' >> /var/log/cron/cron.log && psql -h db -U admin -d gotestdb -c \"CALL public.sp_sync_bp_suppliers_full();\" >> /var/log/cron/cron.log 2>&1" >> /etc/crontabs/root && \
    echo "10 * * * * date '+\%Y-\%m-\%d \%H:\%M:\%S' >> /var/log/cron/cron.log && psql -h db -U admin -d gotestdb -c \"CALL public.sp_sync_projects_full();\" >> /var/log/cron/cron.log 2>&1" >> /etc/crontabs/root && \
    echo "10 * * * * date '+\%Y-\%m-\%d \%H:\%M:\%S' >> /var/log/cron/cron.log && psql -h db -U admin -d gotestdb -c \"CALL public.sp_sync_bp_employees_full();\" >> /var/log/cron/cron.log 2>&1" >> /etc/crontabs/root && \ 
    echo "11 * * * * date '+\%Y-\%m-\%d \%H:\%M:\%S' >> /var/log/cron/cron.log && psql -h db -U admin -d gotestdb -c \"CALL public.sp_sync_mora_to_sap_customers();\" >> /var/log/cron/cron.log 2>&1" >> /etc/crontabs/root


# Usar tini como entrypoint para manejar señales correctamente
ENTRYPOINT ["/sbin/tini", "--"]

# Ejecutar cron en primer plano
CMD ["crond", "-f", "-l", "2"]


# ✅ Cambiar a usuario no-root
#USER appuser
