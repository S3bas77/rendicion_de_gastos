#!/bin/sh
set -e

log(){ printf '%s %s\n' "$(date -u +%FT%TZ)" "$*"; }

BUCKET="adjuntos"
POLICY_NAME="policy-adjuntos"
POLICY_FILE="/etc/minio/policy-adjuntos.json"
APP_USER="${APP_USER:-appuser}"
APP_PASS="${APP_PASS:-appsecret123}"

# Toma de .env; quita espacios tras comas
CORS_ORIGINS_RAW="${CORS_ORIGINS:-http://localhost:8080,https://localhost:4443}"
CORS_ORIGINS="$(printf '%s' "$CORS_ORIGINS_RAW" | tr -d '[:space:]')"

#ALIAS_URL="https://minio:9000"
ALIAS_URL="${ALIAS_URL:-http://minio:9000}"
# MC="mc --insecure"   # <— clave con cert self-signed
MC="mc"

wait_ready () {
  i=0
  until $MC alias set mio "$ALIAS_URL" "$MINIO_ROOT_USER" "$MINIO_ROOT_PASSWORD" >/dev/null 2>&1 \
    && $MC admin info mio >/dev/null 2>&1; do
    i=$((i+1))
    [ "$i" -gt 120 ] && { log "❌ MinIO no respondió"; exit 2; }
    sleep 1
  done
}

log "⏳ esperando MinIO ..."
wait_ready
log "✅ MinIO ready"

log "🪣 Bucket '${BUCKET}'"
$MC mb "mio/${BUCKET}" || true

log "🔒 Política '${POLICY_NAME}'"
if [ -f "$POLICY_FILE" ]; then
  $MC admin policy create mio "${POLICY_NAME}" "$POLICY_FILE" || true
else
  log "ℹ️  ${POLICY_FILE} no encontrado, creando política mínima inline"
  cat >/tmp/policy.json <<EOF
{
  "Version": "2012-10-17",
  "Statement": [
    { "Effect": "Allow",
      "Action": ["s3:ListBucket"],
      "Resource": ["arn:aws:s3:::${BUCKET}"]
    },
    { "Effect": "Allow",
      "Action": ["s3:PutObject","s3:GetObject","s3:DeleteObject"],
      "Resource": ["arn:aws:s3:::${BUCKET}/*"]
    }
  ]
}
EOF
  $MC admin policy create mio "${POLICY_NAME}" /tmp/policy.json || true
fi

log "👤 Usuario '${APP_USER}'"
$MC admin user info mio "${APP_USER}" >/dev/null 2>&1 || $MC admin user add mio "${APP_USER}" "${APP_PASS}"

log "🪪 Adjuntar política a '${APP_USER}'"
$MC admin policy attach mio "${POLICY_NAME}" --user "${APP_USER}"

log "🌐 CORS global (api.cors_allow_origin='${CORS_ORIGINS}')"
set +e
$MC admin config set mio api "cors_allow_origin=${CORS_ORIGINS}"
CFG_RC=$?
set -e
if [ "$CFG_RC" -ne 0 ]; then
  log "⚠️  Falló 'config set'. Reseteando 'api'…"
  $MC admin config reset mio api
  $MC admin config set mio api "cors_allow_origin=${CORS_ORIGINS}"
fi

log "🔁 Reiniciando MinIO…"
$MC admin service restart mio

log "⏳ esperando MinIO tras restart…"
sleep 2
wait_ready
log "✅ CORS aplicado y MinIO listo"
log "✅ MinIO inicializado"
