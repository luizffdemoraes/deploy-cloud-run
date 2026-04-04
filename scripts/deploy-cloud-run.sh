#!/usr/bin/env bash
# Deploy no Cloud Run usando WEATHER_API_KEY do arquivo .env ou do ambiente.
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

# Ambiente da máquina tem prioridade; só então tenta .env
if [[ -z "${WEATHER_API_KEY:-}" ]] && [[ -f .env ]]; then
	set -a
	# shellcheck disable=SC1091
	source .env
	set +a
fi

if [[ -z "${WEATHER_API_KEY:-}" ]]; then
	echo "Erro: defina WEATHER_API_KEY no ambiente (ex.: export no ~/.bashrc) ou no arquivo .env (veja .env.example)." >&2
	exit 1
fi

: "${GCP_PROJECT_ID:=spartan-concord-475421-g8}"
: "${GCP_REGION:=southamerica-east1}"
: "${CLOUD_RUN_SERVICE:=cep-clima}"

gcloud config set project "$GCP_PROJECT_ID" >/dev/null

exec gcloud run deploy "$CLOUD_RUN_SERVICE" \
	--source . \
	--region "$GCP_REGION" \
	--project "$GCP_PROJECT_ID" \
	--allow-unauthenticated \
	--set-env-vars "WEATHER_API_KEY=${WEATHER_API_KEY}" \
	"$@"
