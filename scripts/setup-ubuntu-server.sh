#!/usr/bin/env bash
#
# setup-ubuntu-server.sh — подготовка свежего Ubuntu-сервера для деплоя go_buffalo_guestbook.
#
# Запуск на сервере (нужен root):
#   sudo bash scripts/setup-ubuntu-server.sh
#
# Полная установка (настройка + git clone + docker compose up):
#   sudo GIT_REPO=https://github.com/you/go_buffalo_guestbook.git \
#        POSTGRES_PASSWORD='...' \
#        SESSION_SECRET="$(openssl rand -hex 64)" \
#        bash scripts/setup-ubuntu-server.sh --deploy
#
set -euo pipefail

readonly SCRIPT_NAME="${0##*/}"
readonly DEFAULT_APP_DIR="/opt/guestbook"
readonly DEFAULT_APP_PORT="3000"
readonly DEFAULT_POSTGRES_USER="guestbook"
readonly DEFAULT_POSTGRES_DB="go_buffalo_guestbook_production"

APP_DIR="${APP_DIR:-$DEFAULT_APP_DIR}"
APP_PORT="${APP_PORT:-$DEFAULT_APP_PORT}"
POSTGRES_USER="${POSTGRES_USER:-$DEFAULT_POSTGRES_USER}"
POSTGRES_DB="${POSTGRES_DB:-$DEFAULT_POSTGRES_DB}"
GIT_VERSION="${GIT_VERSION:-main}"

WITH_UFW=true
DO_DEPLOY=false
SKIP_CLONE=false
DOCKER_USER=""
GIT_REPO="${GIT_REPO:-}"
POSTGRES_PASSWORD="${POSTGRES_PASSWORD:-}"
SESSION_SECRET="${SESSION_SECRET:-}"

log() {
  printf '[%s] %s\n' "$SCRIPT_NAME" "$*"
}

die() {
  log "ERROR: $*" >&2
  exit 1
}

usage() {
  cat <<'EOF'
Подготовка Ubuntu-сервера для деплоя go_buffalo_guestbook (Docker Compose).

Использование:
  sudo bash scripts/setup-ubuntu-server.sh [опции]

Опции:
  --no-ufw                  Не настраивать UFW
  --app-dir PATH            Каталог приложения (по умолчанию /opt/guestbook)
  --docker-user USER        Добавить пользователя в группу docker
  --deploy                  Клонировать репозиторий и запустить docker compose
  --skip-clone              Не клонировать репозиторий (код уже в --app-dir; для CI)
  -h, --help                Показать эту справку

Переменные окружения (для --deploy):
  GIT_REPO                  URL Git-репозитория (обязательно без --skip-clone)
  POSTGRES_PASSWORD         Пароль PostgreSQL (обязательно)
  SESSION_SECRET            Секрет сессий, 64+ байт hex/base64 (обязательно)
  GIT_VERSION               Ветка или тег (по умолчанию main)
  APP_PORT                  Порт приложения (по умолчанию 3000)

Примеры:
  # Только подготовка сервера (Docker, UFW)
  sudo bash scripts/setup-ubuntu-server.sh

  # Настройка + первый деплой
  sudo GIT_REPO=https://github.com/you/go_buffalo_guestbook.git \
       POSTGRES_PASSWORD='strong-password' \
       SESSION_SECRET="$(openssl rand -hex 64)" \
       bash scripts/setup-ubuntu-server.sh --deploy

Альтернатива: Ansible в каталоге ansible/ (см. ansible/README.md).
EOF
}

parse_args() {
  while [[ $# -gt 0 ]]; do
    case "$1" in
      --no-ufw)
        WITH_UFW=false
        shift
        ;;
      --app-dir)
        [[ $# -ge 2 ]] || die "опция --app-dir требует аргумент"
        APP_DIR="$2"
        shift 2
        ;;
      --docker-user)
        [[ $# -ge 2 ]] || die "опция --docker-user требует аргумент"
        DOCKER_USER="$2"
        shift 2
        ;;
      --deploy)
        DO_DEPLOY=true
        shift
        ;;
      --skip-clone)
        SKIP_CLONE=true
        shift
        ;;
      -h|--help)
        usage
        exit 0
        ;;
      *)
        die "неизвестный аргумент: $1 (используйте --help)"
        ;;
    esac
  done
}

require_root() {
  [[ "${EUID:-$(id -u)}" -eq 0 ]] || die "запустите скрипт от root: sudo bash $SCRIPT_NAME"
}

check_ubuntu() {
  [[ -f /etc/os-release ]] || die "скрипт предназначен для Ubuntu"

  # shellcheck disable=SC1091
  source /etc/os-release
  [[ "${ID:-}" == "ubuntu" ]] || die "поддерживается только Ubuntu (обнаружено: ${ID:-unknown})"

  case "${VERSION_ID:-}" in
    22.04|24.04)
      log "Ubuntu ${VERSION_ID} (${VERSION_CODENAME:-})"
      ;;
    *)
      log "предупреждение: протестировано на Ubuntu 22.04/24.04, у вас ${VERSION_ID:-unknown}"
      ;;
  esac
}

apt_install() {
  log "обновление apt-кэша"
  export DEBIAN_FRONTEND=noninteractive
  apt-get update -qq
  apt-get install -y --no-install-recommends "$@"
}

install_base_packages() {
  log "установка базовых пакетов"
  apt_install ca-certificates curl git gnupg
}

install_docker() {
  if command -v docker >/dev/null 2>&1 && docker compose version >/dev/null 2>&1; then
    log "Docker уже установлен: $(docker --version), $(docker compose version)"
    return 0
  fi

  log "установка Docker Engine и Compose plugin"

  install -m 0755 -d /etc/apt/keyrings
  curl -fsSL https://download.docker.com/linux/ubuntu/gpg -o /etc/apt/keyrings/docker.asc
  chmod a+r /etc/apt/keyrings/docker.asc

  local arch codename
  arch="$(dpkg --print-architecture)"
  # shellcheck disable=SC1091
  source /etc/os-release
  codename="${VERSION_CODENAME:?не удалось определить кодовое имя Ubuntu}"

  cat > /etc/apt/sources.list.d/docker.list <<EOF
deb [arch=${arch} signed-by=/etc/apt/keyrings/docker.asc] https://download.docker.com/linux/ubuntu ${codename} stable
EOF

  apt-get update -qq
  apt-get install -y --no-install-recommends \
    docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

  systemctl enable --now docker
  log "Docker установлен: $(docker --version)"
}

add_docker_user() {
  local user="${DOCKER_USER:-${SUDO_USER:-}}"
  [[ -n "$user" && "$user" != "root" ]] || return 0

  if id -nG "$user" | grep -qw docker; then
    log "пользователь ${user} уже в группе docker"
  else
    log "добавление ${user} в группу docker"
    usermod -aG docker "$user"
    log "перелогиньтесь как ${user}, чтобы использовать docker без sudo"
  fi
}

configure_ufw() {
  [[ "$WITH_UFW" == true ]] || return 0

  if ! command -v ufw >/dev/null 2>&1; then
    log "установка ufw"
    apt_install ufw
  fi

  log "настройка UFW (22, ${APP_PORT})"
  ufw --force reset >/dev/null
  ufw default deny incoming
  ufw default allow outgoing
  ufw allow 22/tcp comment 'SSH'
  ufw allow "${APP_PORT}/tcp" comment 'guestbook app'
  ufw --force enable
  ufw status verbose
}

prepare_app_directory() {
  log "создание каталога приложения: ${APP_DIR}"
  mkdir -p "${APP_DIR}/data/postgres"
  chown -R root:root "${APP_DIR}"
  chmod 0755 "${APP_DIR}"
  chown 999:999 "${APP_DIR}/data/postgres"
  chmod 0700 "${APP_DIR}/data/postgres"
}

write_env_file() {
  local env_file="${APP_DIR}/.env"
  log "запись ${env_file}"
  cat > "$env_file" <<EOF
POSTGRES_USER=${POSTGRES_USER}
POSTGRES_PASSWORD=${POSTGRES_PASSWORD}
POSTGRES_DB=${POSTGRES_DB}
PORT=${APP_PORT}
SESSION_SECRET=${SESSION_SECRET}
EOF
  chmod 0600 "$env_file"
}

validate_deploy_vars() {
  if [[ "$SKIP_CLONE" != true ]]; then
    [[ -n "$GIT_REPO" ]] || die "для --deploy задайте GIT_REPO (или используйте --skip-clone)"
  fi
  [[ -n "$POSTGRES_PASSWORD" ]] || die "для --deploy задайте POSTGRES_PASSWORD"
  [[ -n "$SESSION_SECRET" ]] || die "для --deploy задайте SESSION_SECRET (openssl rand -hex 64)"
  [[ ${#SESSION_SECRET} -ge 32 ]] || die "SESSION_SECRET слишком короткий (нужно 64+ байт hex)"
}

clone_or_update_repo() {
  if [[ -d "${APP_DIR}/.git" ]]; then
    log "обновление репозитория в ${APP_DIR}"
    git -C "$APP_DIR" fetch --all --prune
    git -C "$APP_DIR" checkout "$GIT_VERSION"
    git -C "$APP_DIR" pull --ff-only origin "$GIT_VERSION" 2>/dev/null || \
      git -C "$APP_DIR" reset --hard "origin/${GIT_VERSION}"
  else
    log "клонирование ${GIT_REPO} -> ${APP_DIR}"
    rm -rf "${APP_DIR:?}"/*
    git clone --branch "$GIT_VERSION" --depth 1 "$GIT_REPO" "$APP_DIR"
  fi
}

deploy_application() {
  validate_deploy_vars
  prepare_app_directory
  if [[ "$SKIP_CLONE" == true ]]; then
    [[ -f "${APP_DIR}/docker-compose.yml" ]] || die "в ${APP_DIR} нет docker-compose.yml (--skip-clone)"
    log "используется код в ${APP_DIR} (--skip-clone)"
  else
    clone_or_update_repo
  fi
  write_env_file

  log "сборка и запуск docker compose"
  cd "$APP_DIR"
  export COMPOSE_PROJECT_NAME="${COMPOSE_PROJECT_NAME:-go_buffalo_guestbook}"
  docker compose build --pull
  docker compose up -d --remove-orphans

  log "ожидание готовности контейнеров"
  local i
  for i in $(seq 1 30); do
    if docker compose ps --status running 2>/dev/null | grep -q "app"; then
      if curl -fsS "http://127.0.0.1:${APP_PORT}/" >/dev/null 2>&1; then
        log "приложение отвечает на порту ${APP_PORT}"
        return 0
      fi
    fi
    sleep 2
  done

  log "предупреждение: приложение ещё не отвечает; проверьте: docker compose -f ${APP_DIR}/docker-compose.yml ps"
}

print_next_steps() {
  cat <<EOF

=== Готово ===

Каталог приложения: ${APP_DIR}

Проверка:
  docker compose -f ${APP_DIR}/docker-compose.yml ps
  curl -I http://127.0.0.1:${APP_PORT}/

EOF

  if [[ "$DO_DEPLOY" != true ]]; then
    cat <<EOF
Следующий шаг — деплой приложения:
  1. Склонируйте репозиторий в ${APP_DIR}
  2. Создайте ${APP_DIR}/.env (см. docker-compose.yml)
  3. docker compose -f ${APP_DIR}/docker-compose.yml up -d --build

Или повторите запуск с --deploy и переменными GIT_REPO, POSTGRES_PASSWORD, SESSION_SECRET.

EOF
  fi
}

main() {
  parse_args "$@"
  require_root
  check_ubuntu

  install_base_packages
  install_docker
  add_docker_user
  configure_ufw

  if [[ "$DO_DEPLOY" == true ]]; then
    deploy_application
  else
    prepare_app_directory
  fi

  print_next_steps
}

main "$@"
