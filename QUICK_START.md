# Quick Start — 5-Step Deployment

**⏱️ Total time: ~1 hour (mostly waiting for provisioning)**

---

## Step 1: Prepare Local Environment (10 min)

```bash
# Copy env template
cp .env.example .env

# Edit and fill in:
# - Supabase: URL, ANON_KEY, SERVICE_ROLE_KEY, JWT_SECRET
# - GCP: PROJECT_ID
# - Resend: API_KEY, EMAIL_FROM
# - Generate CRON_SECRET: openssl rand -hex 32
nano .env

# Verify no leaks
grep -E "eyJhbGciOiJIUzI1NiI|re_[A-Za-z0-9]{20,}" .env.example  # ← Should be empty
```

---

## Step 2: Provision GCP Infrastructure (15 min)

```bash
# Set your project ID
export GCP_PROJECT_ID="your-project-id"

# Create infrastructure (Redis, GCS, VPC, Artifact Registry)
bash deploy/gcp/setup.sh

# Get Redis internal IP
gcloud redis instances describe stock-cache --region asia-southeast1 | grep "host:"

# Update .env with Redis URL
# REDIS_URL=redis://10.x.x.x:6379/0
nano .env
```

---

## Step 3: Upload Secrets to GCP (5 min)

```bash
# Load env and upload to Secret Manager
source .env
bash deploy/gcp/secrets.sh

# Verify
gcloud secrets list
```

---

## Step 4: Deploy Services (20 min)

```bash
# Build and push images to Artifact Registry
# Deploy backend (service) + worker (job) + frontend (service)
gcloud builds submit --config deploy/cloudbuild.yaml

# Get backend URL
gcloud run services describe backend --region asia-southeast1 | grep URL
# Example: https://backend-xyz.run.app

# Redeploy frontend with backend URL
gcloud builds submit \
  --config deploy/cloudbuild.yaml \
  --substitutions=_SUPABASE_URL=https://your-project.supabase.co,_SUPABASE_ANON_KEY=YOUR_KEY,_BACKEND_URL=https://backend-xyz.run.app
```

---

## Step 5: Schedule Monthly Jobs in Supabase (5 min)

Open: https://app.supabase.com → Your Project → SQL Editor

```sql
-- Enable extensions
CREATE EXTENSION IF NOT EXISTS pg_cron;
CREATE EXTENSION IF NOT EXISTS net;

-- Schedule monthly auto-run (1st of month, 01:00 UTC)
SELECT cron.schedule(
  'monthly-stock-update',
  '0 1 1 * *',
  $$SELECT net.http_post(
      url := 'https://BACKEND_URL/api/jobs/auto-run',
      headers := '{"Authorization": "Bearer CRON_SECRET"}'::jsonb
  )$$
);

-- Verify
SELECT * FROM cron.job;
```

Replace:
- `BACKEND_URL` with your Cloud Run backend URL (from Step 4)
- `CRON_SECRET` with value from `.env`

---

## Verify It Works (5 min)

```bash
# Manual job trigger
BACKEND_URL="https://backend-xyz.run.app"
curl -X POST $BACKEND_URL/api/jobs/run \
  -H "Authorization: Bearer $(gcloud auth print-access-token)" \
  -H "Content-Type: application/json" \
  -d '{"file_type": "4q25"}'

# Check worker logs
gcloud run jobs logs read worker --region asia-southeast1 --limit 50

# Check backend logs
gcloud run services logs read backend --region asia-southeast1 --limit 50

# Verify email was sent
# (In Supabase SQL Editor)
SELECT * FROM email_log ORDER BY sent_at DESC LIMIT 5;
```

---

## Now: Initialize Git & Push

```bash
git init
git add .
git commit -m "Thai Stock Research System — initial deployment"
git remote add origin https://github.com/YOUR_ORG/thai-stock-research.git
git push -u origin main
```

**⚠️ IMPORTANT:** `.env` will NOT be committed (it's in `.gitignore`)

---

## Troubleshooting

| Problem | Check |
|---------|-------|
| Frontend blank page | Browser console → SUPABASE_URL mismatch |
| Backend 500 errors | Check Redis connectivity, JWT secret, GCS access |
| Worker job stuck | Verify VPC connector exists, job has `--vpc-connector` flag |
| Emails not sent | Verify Resend API key, EMAIL_FROM verified domain, email_log |
| pg_cron never fires | Check: pg_cron extension enabled, net extension enabled |

---

## Documentation Files

📖 **Read These In Order:**

1. **`GCP_SETUP_SUMMARY.md`** — Overview of what's been fixed & blockers
2. **`DEPLOYMENT_RUNBOOK.md`** — Detailed step-by-step with all phases
3. **`WORKER_DEPLOYMENT_ARCHITECTURE.md`** — Why Cloud Run Jobs (technical)
4. **`FRONTEND_ENV_INJECTION.md`** — How frontend gets Supabase config (technical)

---

## Key URLs & Commands

```bash
# GCP Console
https://console.cloud.google.com/run?project=YOUR_PROJECT_ID

# Supabase Dashboard
https://app.supabase.com

# View deployed services
gcloud run services list --region asia-southeast1

# View worker job
gcloud run jobs describe worker --region asia-southeast1

# Stream backend logs
gcloud run services logs read backend --region asia-southeast1 -f

# Stream worker logs
gcloud run jobs logs read worker --region asia-southeast1 -f
```

---

## Success Checklist

- [ ] `.env` has all values filled
- [ ] `.env` is NOT in git (`git status` doesn't show it)
- [ ] Infrastructure created (`gcloud redis instances list`)
- [ ] Secrets uploaded (`gcloud secrets list` shows 8 secrets)
- [ ] Frontend service deployed
- [ ] Backend service deployed
- [ ] Worker job created
- [ ] pg_cron schedule created in Supabase
- [ ] Manual job trigger works
- [ ] Emails received in inbox
- [ ] Code pushed to git

---

**Done! 🎉**

Your system is ready for production. Monthly reports will run automatically on the 1st of each month at 01:00 UTC.

Need help? See the detailed docs:
- Full deployment guide → `DEPLOYMENT_RUNBOOK.md`
- Architecture decisions → `WORKER_DEPLOYMENT_ARCHITECTURE.md`, `FRONTEND_ENV_INJECTION.md`
