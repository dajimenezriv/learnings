#!/usr/bin/env bash
set -euo pipefail

env_file=${1:-.env}
secret() { aws --profile ministack secretsmanager get-secret-value --secret-id "$1" --query SecretString --output text; }

db=$(secret learnings/db)
auth=$(secret learnings/auth)

set_key() {
  touch "$env_file"
  {
    grep -v "^$1=" "$env_file" || true
    echo "$1=$2"
  } >"$env_file.tmp"
  mv "$env_file.tmp" "$env_file"
}

set_key DATABASE_URL "$(jq -r '"postgres://\(.username):\(.password)@\(.host):\(.port)/\(.dbname)?sslmode=disable"' <<<"$db")"
set_key AUTH_ISSUER "$(jq -r .issuer <<<"$auth")"
# The secret holds the in-cluster address (ministack:4566); from the laptop it's localhost.
set_key AUTH_JWKS_URL "$(jq -r '.jwks_url | sub("//ministack:"; "//localhost:")' <<<"$auth")"
echo "updated $env_file"
