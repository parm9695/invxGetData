#!/bin/bash
# Upload secrets to GCP Secret Manager from .env
# Usage: source .env && bash deploy/gcp/secrets.sh
#
# REQUIRED secrets (all must be set in .env before running):
# - SUPABASE_URL (from Supabase Dashboard)
# - SUPABASE_SERVICE_ROLE_KEY (from Supabase Dashboard → Settings → API)
# - SUPABASE_JWT_SECRET (from Supabase Dashboard → Settings → API)
# - REDIS_URL (from 'gcloud redis instances describe stock-cache')
# - GCS_BUCKET_NAME (thai-stock-research-files)
# - CRON_SECRET (generate with: openssl rand -hex 32)
# - RESEND_API_KEY (from https://resend.com → API Keys)
# - EMAIL_FROM (your sender email, must be verified in Resend)
#
set -euo pipefail

PROJECT_ID="${GCP_PROJECT_ID:?Set GCP_PROJECT_ID}"

echo "==> Uploading secrets to GCP Secret Manager for project: $PROJECT_ID"
echo ""

create_secret() {
  local name="$1"
  local value="$2"
  if [[ -z "$value" ]]; then
    echo "SKIP $name (empty)"
    return
  fi
  echo -n "$value" | gcloud secrets create "$name" \
    --project="$PROJECT_ID" \
    --data-file=- \
    --replication-policy=automatic 2>/dev/null || \
  echo -n "$value" | gcloud secrets versions add "$name" \
    --project="$PROJECT_ID" \
    --data-file=-
  echo "OK $name"
}

create_secret "SUPABASE_URL"              "${SUPABASE_URL:-}"
create_secret "SUPABASE_SERVICE_ROLE_KEY" "${SUPABASE_SERVICE_ROLE_KEY:-}"
create_secret "SUPABASE_JWT_SECRET"       "${SUPABASE_JWT_SECRET:-}"
create_secret "REDIS_URL"                 "${REDIS_URL:-}"
create_secret "GCS_BUCKET_NAME"           "${GCS_BUCKET_NAME:-}"
create_secret "CRON_SECRET"               "${CRON_SECRET:-}"
create_secret "RESEND_API_KEY"            "${RESEND_API_KEY:-}"
create_secret "EMAIL_FROM"                "${EMAIL_FROM:-}"

echo ""
echo "==> All secrets uploaded successfully"
echo ""
echo "⚠️  NEXT STEPS:"
echo "1. Verify all secrets were created:"
echo "   gcloud secrets list --project=$PROJECT_ID"
echo ""
echo "2. Update cloudbuild.yaml deployment args to reference these secrets"
echo ""
echo "3. Deploy services:"
echo "   gcloud builds submit --config deploy/cloudbuild.yaml"
