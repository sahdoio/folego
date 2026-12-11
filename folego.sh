#!/usr/bin/env bash
# Fôlego — dev helper. The Bootgly HTTP server needs Linux (pcntl/posix), so it runs in Docker.
#   ./folego.sh start | stop | restart | logs | test | lint | sh | bootgly <args>
set -euo pipefail
cd "$(dirname "$0")"

IMAGE="bootgly/bootgly.kit:1.4.14"
NAME="folego"
PORT="${PORT:-8090}"

run() { docker exec -w /bootgly/projects/Folego "$NAME" "$@"; }

case "${1:-}" in
  start)
    docker rm -f "$NAME" >/dev/null 2>&1 || true
    docker run -d --name "$NAME" \
      -p "$PORT:8090" \
      -v "$PWD:/bootgly/projects/Folego" \
      -v "$PWD/.bootgly/Bootgly.projects.php:/bootgly/projects/Bootgly.projects.php:ro" \
      -v "$PWD/.bootgly/bootgly.Lint.php:/bootgly/projects/bootgly.Lint.php:ro" \
      -v folego-storage:/bootgly/storage \
      "$IMAGE" project Folego start -f >/dev/null
    echo "Fôlego: http://localhost:$PORT  (./folego.sh logs)"
    ;;
  stop)    docker rm -f "$NAME" >/dev/null && echo "stopped" ;;
  restart) "$0" stop || true; "$0" start ;;
  logs)    docker logs -f "$NAME" ;;
  test)    run php ../../bootgly test ;;
  lint)    run php ../../bootgly lint check ;;
  sh)      docker exec -it -w /bootgly/projects/Folego "$NAME" bash ;;
  bootgly) shift; run php ../../bootgly "$@" ;;
  *) echo "usage: $0 start|stop|restart|logs|test|lint|sh|bootgly <args>"; exit 1 ;;
esac
