#!/bin/sh

echo "⏳ Esperando a la DB..."
until nc -z db 5432; do
  sleep 1
done

echo "✅ Iniciando API..."
exec /app/api