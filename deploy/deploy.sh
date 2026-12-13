#!/bin/sh
set -eu
cd "$(dirname "$0")/.."
: "${DEPLOY_SSH:?set DEPLOY_SSH, e.g. DEPLOY_SSH=\"-i ~/.ssh/key deploy@host\"}"

CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -ldflags='-s -w' -o deploy/nanodiscbot .
COPYFILE_DISABLE=1 tar czf - --no-xattrs -C deploy Dockerfile compose.yaml nanodiscbot | ssh $DEPLOY_SSH '
  set -e
  mkdir -p ~/nanodiscbot && cd ~/nanodiscbot && tar xzf -
  [ -f .env ] || (umask 077; printf "DISCORD_TOKEN=\nDISCORD_CHANNEL_ID=\nGITHUB_WEBHOOK_SECRET=%s\n" "$(openssl rand -hex 32)" >.env)
  docker compose build -q
  if grep -q "^DISCORD_TOKEN=." .env; then docker compose up -d; else echo "built; fill ~/nanodiscbot/.env, then rerun"; fi
'
