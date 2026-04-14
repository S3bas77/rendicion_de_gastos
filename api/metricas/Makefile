# Thanks: https://gist.github.com/mpneuried/0594963ad38e68917ef189b4e6a269db
.PHONY: help up clean logs open fix-permissions

help: ## This help.
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.DEFAULT_GOAL := help

# UID/GID de los contenedores Grafana y Loki (comúnmente 472 y 10001, respectivamente)
LOKI_UID := 10001
GRAFANA_UID := 472

# Determine whether to use "docker-compose" or "docker compose"
DOCKER_COMPOSE := $(shell which docker-compose 2>/dev/null)
ifeq ($(DOCKER_COMPOSE),)
	DOCKER_COMPOSE := $(shell which docker 2>/dev/null)
	DOCKER_COMPOSE_CMD := compose
else
	DOCKER_COMPOSE_CMD := up -d
endif

# --- TAREAS DE GESTIÓN ---

fix-permissions: ## Crea y corrige la propiedad de las carpetas de persistencia para los UID de Loki y Grafana.
	@echo "Creando directorios de persistencia..."
	# CRUCIAL: Crear el directorio si no existe (-p)
	mkdir -p ./loki-data
	mkdir -p ./grafana-plugins
	
	@echo "Corrigiendo permisos para ./loki-data (UID $(LOKI_UID))..."
	sudo chown -R $(LOKI_UID):$(LOKI_UID) ./loki-data
	
	@echo "Corrigiendo permisos para ./grafana-plugins (UID $(GRAFANA_UID))..."
	sudo chown -R $(GRAFANA_UID):$(GRAFANA_UID) ./grafana-plugins
	@echo "Permisos de persistencia ajustados."

up: fix-permissions ## Ejecuta 'fix-permissions' y luego inicia los contenedores en modo detached.
	$(DOCKER_COMPOSE) $(DOCKER_COMPOSE_CMD)

clean: ## Detiene y elimina todos los contenedores
	$(DOCKER_COMPOSE) down

logs: ## Muestra los logs de los contenedores en tiempo real
	$(DOCKER_COMPOSE) logs -f

open: ## Abre la interfaz de Grafana (http://localhost:3001/)
	open http://localhost:3001/
