#!/usr/bin/env bash
set -euo pipefail

APP_NAME=${APP_NAME:-hareta}
NETWORK_NAME=${NETWORK_NAME:-my-net}
IMAGE_TAR="${IMAGE_TAR:-${APP_NAME}.tar}"

SCRIPT_DIR="$(cd -- "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
ENV_FILE="${SCRIPT_DIR}/.env"

if [ -f "${ENV_FILE}" ]; then
  set -a
  # shellcheck source=/dev/null
  source "${ENV_FILE}"
  set +a
fi

required_vars=(
  REDIS_GO_REDIS_URI
  MYSQL_GORM_DB_URI
  MAIL_USERNAME
  MAIL_PORT
  MAIL_PASSWORD
  MAIL_HOST
  MAIL_ADDRESS
  JWT_SECRET_KEY
  AWS_REGION
  AWS_DOMAIN
  AWS_BUCKET
  AWS_API_SECRET
  AWS_API_KEY
  VIRTUAL_HOST
  LETSENCRYPT_HOST
)

missing=()
for var in "${required_vars[@]}"; do
  if [ -z "${!var:-}" ]; then
    missing+=("${var}")
  fi
done

if [ "${#missing[@]}" -ne 0 ]; then
  echo "Missing required environment variables: ${missing[*]}" >&2
  echo "Populate deploy/.env (see .env.example) or export the variables before running." >&2
  exit 1
fi

docker rm -f "${APP_NAME}" >/dev/null 2>&1 || true
docker image rm -f "${APP_NAME}" >/dev/null 2>&1 || true

if [ ! -f "${IMAGE_TAR}" ]; then
  echo "Image archive ${IMAGE_TAR} not found" >&2
  exit 1
fi

docker load -i "${IMAGE_TAR}"
rm -f "${IMAGE_TAR}"

docker run -d --name "${APP_NAME}" \
  --network "${NETWORK_NAME}" \
  -e REDIS_GO_REDIS_URI="${REDIS_GO_REDIS_URI}" \
  -e MYSQL_GORM_DB_URI="${MYSQL_GORM_DB_URI}" \
  -e MAIL_USERNAME="${MAIL_USERNAME}" \
  -e MAIL_PORT="${MAIL_PORT}" \
  -e MAIL_PASSWORD="${MAIL_PASSWORD}" \
  -e MAIL_HOST="${MAIL_HOST}" \
  -e MAIL_ADDRESS="${MAIL_ADDRESS}" \
  -e JWT_SECRET_KEY="${JWT_SECRET_KEY}" \
  -e AWS_REGION="${AWS_REGION}" \
  -e AWS_DOMAIN="${AWS_DOMAIN}" \
  -e AWS_BUCKET="${AWS_BUCKET}" \
  -e AWS_API_SECRET="${AWS_API_SECRET}" \
  -e AWS_API_KEY="${AWS_API_KEY}" \
  -p 3000:3000 \
  -e VIRTUAL_HOST="${VIRTUAL_HOST}" \
  -e LETSENCRYPT_HOST="${LETSENCRYPT_HOST}" \
  "${APP_NAME}"
