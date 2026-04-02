#!/bin/bash
# GCP setup script — run once to provision infrastructure
set -euo pipefail

PROJECT_ID="${GCP_PROJECT_ID:?Set GCP_PROJECT_ID}"
REGION="asia-southeast1"
BUCKET="thai-stock-research-files"
REDIS_INSTANCE="stock-cache"
REPO="stock"

echo "==> Setting project $PROJECT_ID"
gcloud config set project "$PROJECT_ID"

echo "==> Enabling APIs"
gcloud services enable \
  run.googleapis.com \
  redis.googleapis.com \
  storage.googleapis.com \
  secretmanager.googleapis.com \
  cloudbuild.googleapis.com \
  artifactregistry.googleapis.com \
  vpcaccess.googleapis.com \
  compute.googleapis.com

echo "==> Creating Artifact Registry repository"
gcloud artifacts repositories create "$REPO" \
  --repository-format=docker \
  --location="$REGION" \
  --description="Thai Stock Research Docker images" || true

echo "==> Creating GCS bucket"
gsutil mb -l "$REGION" "gs://$BUCKET" || true
gsutil cp /dev/null "gs://$BUCKET/input/.keep"
gsutil cp /dev/null "gs://$BUCKET/latest/.keep"

echo "==> Creating Memorystore Redis instance"
gcloud redis instances create "$REDIS_INSTANCE" \
  --size=1 \
  --region="$REGION" \
  --tier=basic || true

echo "==> Creating Serverless VPC Access Connector for Cloud Run → Redis"
NETWORK="default"
gcloud compute networks vpc-access connectors create stock-connector \
  --network "$NETWORK" \
  --region "$REGION" \
  --min-instances 2 \
  --max-instances 10 || true

echo "==> Setup complete"
echo ""
echo "⚠️  MANUAL STEPS REQUIRED:"
echo "1. Run: deploy/gcp/secrets.sh"
echo "2. Update deploy/cloudbuild.yaml with --vpc-connector=stock-connector for backend + worker"
echo "3. Get Redis private IP and set REDIS_URL in Secret Manager"
echo ""
echo "To get Redis internal IP:"
echo "  gcloud redis instances describe $REDIS_INSTANCE --region $REGION"
echo "Look for 'host' field under 'primaryEndpoint' — use redis://[IP]:6379/0"
