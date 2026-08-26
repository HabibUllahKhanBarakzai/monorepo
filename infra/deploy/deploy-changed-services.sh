#!/usr/bin/env bash
set -Eeuo pipefail

readonly DEPLOY_ROOT=/opt/preloved
readonly COMPOSE_FILE="${DEPLOY_ROOT}/docker-compose.prod.yaml"
readonly ENV_FILE="${DEPLOY_ROOT}/.env"

if (( $# < 2 )); then
  echo "usage: $0 <git-sha> <api|web|operations> [...]" >&2
  exit 64
fi

readonly image_tag=$1
shift
readonly -a services=("$@")

if [[ ! ${image_tag} =~ ^[0-9a-f]{40}$ ]]; then
  echo "refusing invalid image tag: ${image_tag}" >&2
  exit 65
fi

for service in "${services[@]}"; do
  case "${service}" in
    api|web|operations) ;;
    *)
      echo "refusing unknown service: ${service}" >&2
      exit 65
      ;;
  esac
done

if [[ ! -f ${ENV_FILE} ]]; then
  echo "${ENV_FILE} is missing; provision it before the first deploy" >&2
  exit 66
fi

install -m 0644 /tmp/docker-compose.prod.yaml "${COMPOSE_FILE}"
install -m 0644 /tmp/Caddyfile "${DEPLOY_ROOT}/Caddyfile"

set_env_value() {
  local key=$1
  local value=$2

  if grep -q "^${key}=" "${ENV_FILE}"; then
    sed -i "s/^${key}=.*/${key}=${value}/" "${ENV_FILE}"
  else
    printf '\n%s=%s\n' "${key}" "${value}" >> "${ENV_FILE}"
  fi
}

for service in "${services[@]}"; do
  case "${service}" in
    api) set_env_value API_IMAGE_TAG "${image_tag}" ;;
    web) set_env_value WEB_IMAGE_TAG "${image_tag}" ;;
    operations) set_env_value OPERATIONS_IMAGE_TAG "${image_tag}" ;;
  esac
done

cd "${DEPLOY_ROOT}"
docker compose --file "${COMPOSE_FILE}" config --quiet
docker compose --file "${COMPOSE_FILE}" pull "${services[@]}"

# Caddy is included so a route/config change takes effect in the same deploy.
# Compose reuses unchanged dependency containers and recreates only services
# whose image or configuration changed.
docker compose --file "${COMPOSE_FILE}" up --detach --remove-orphans "${services[@]}" caddy
docker compose --file "${COMPOSE_FILE}" exec --no-TTY caddy \
  caddy reload --config /etc/caddy/Caddyfile --adapter caddyfile

for service in "${services[@]}"; do
  container_id=$(docker compose --file "${COMPOSE_FILE}" ps --quiet "${service}")
  if [[ -z ${container_id} ]] || [[ $(docker inspect --format '{{.State.Status}}' "${container_id}") != running ]]; then
    docker compose --file "${COMPOSE_FILE}" ps
    echo "${service} did not reach the running state" >&2
    exit 1
  fi
done

docker image prune --force --filter 'until=168h'
docker compose --file "${COMPOSE_FILE}" ps
