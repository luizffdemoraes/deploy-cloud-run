#!/usr/bin/env bash
# Remove o serviço Cloud Run (destroy). Não exige WEATHER_API_KEY.
# Uso: ./scripts/destroy-cloud-run.sh [--quiet]
# Variáveis opcionais: GCP_PROJECT_ID, GCP_REGION, CLOUD_RUN_SERVICE (mesmos padrões do deploy).
set -euo pipefail

ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$ROOT"

: "${GCP_PROJECT_ID:=spartan-concord-475421-g8}"
: "${GCP_REGION:=southamerica-east1}"
: "${CLOUD_RUN_SERVICE:=cep-clima}"

gcloud config set project "$GCP_PROJECT_ID" >/dev/null

exec gcloud run services delete "$CLOUD_RUN_SERVICE" \
	--region "$GCP_REGION" \
	--project "$GCP_PROJECT_ID" \
	"$@"
