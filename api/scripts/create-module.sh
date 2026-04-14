#!/bin/bash

# Verifica que se haya proporcionado un nombre de módulo
if [ -z "$1" ]; then
  echo "Usage: $0 <module_name>"
  exit 1
fi

MODULE_NAME=$1

# Ubicación del script
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"

# Suponiendo que estás en /scripts y el proyecto raíz es una carpeta arriba
PROJECT_ROOT="$(cd "$SCRIPT_DIR/.." && pwd)"
BASE_PATH="$PROJECT_ROOT/internal/modules/$MODULE_NAME"

# Crea la estructura de carpetas
mkdir -p "$BASE_PATH/domain/models"
mkdir -p "$BASE_PATH/domain/ports"
mkdir -p "$BASE_PATH/application"
mkdir -p "$BASE_PATH/usecase"
mkdir -p "$BASE_PATH/infrastructure"
mkdir -p "$BASE_PATH/interface"

echo "✅ Module '$MODULE_NAME' created successfully at:"
echo "   $BASE_PATH"
