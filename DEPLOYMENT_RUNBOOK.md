# Deployment Runbook — Thai Stock Research System

> Complete step-by-step guide for deploying to GCP

---

## Pre-Deployment Checklist

- [ ] All secrets sanitized in `.env.example` (placeholders only)
- [ ] `.gitignore` includes `node_modules/`, `.localdata/`, `.env`, local tools
- [ ] `.dockerignore` created
- [ ] Supabase project set up with all tables and RLS
- [ ] GCP project created
- [ ] Your workstation has: `gcloud`, `git`

---

## Phase 1: Prepare .env (Local)

### Step 1.1: Copy template

```bash
cp .env.example .env
```

### Step 1.2: Fill in all secrets

Edit `.env` and provide real values:

```bash
# ────────────────── Supabase ──────────────────
SUPABASE_URL=https://your-project.supabase.co
SUPABASE_ANON_KEY=eyJhbGciOiJIUzI1NiI...
SUPABASE_SERVICE_ROLE_KEY=eyJhbGciOiJIUzI1NiI...
SUPABASE_JWT_SECRET=YOUR_JWT_SECRET_HERE

# ────────────────── GCP ──────────────────
GCP_PROJECT_ID=your-gcp-project-id
GCS_BUCKET_NAME=thai-stock-research-files

# ────────────────── Redis (fill after Step 2.2) ──────────────────
REDIS_URL=redis://10.x.x.x:6379/0  # Get from: gcloud redis instances describe stock-cache

# ────────────────── Email ──────────────────
RESEND_API_KEY=re_YOUR_API_KEY_HERE
EMAIL_FROM=stock-report@your-domain.com

# ────────────────── Security ──────────────────
CRON_SECRET=$(openssl rand -hex 32)
SET_SESSION_COOKIE=  # Fill manually later if needed

# ────────────────── App ──────────────────
APP_ENV=production
APP_PORT=8080
```

### Step 1.3: Verify no leaks

```bash
grep -E "eyJhbGciOiJIUzI1NiI|re_[A-Za-z0-9]{20,}" .env.example  # Should be empty
grep -E "eyJhbGciOiJIUzI1NiI|re_[A-Za-z0-9]{20,}" .env        # Should show your keys only
```

---

## Phase 2: GCP Infrastructure Setup

### Step 2.1: Initialize GCP

```bash
export GCP_PROJECT_ID="your-gcp-project-id"
gcloud config set project "$GCP_PROJECT_ID"

# Enable required APIs
gcloud services enable \
  run.googleapis.com \
  redis.googleapis.com \
  storage.googleapis.com \
  secretmanager.googleapis.com \
  cloudbuild.googleapis.com \
  artifactregistry.googleapis.com \
  vpcaccess.googleapis.com \
  compute.googleapis.com
```

### Step 2.2: Run infrastructure setup

```bash
bash deploy/gcp/setup.sh
```

This creates:
- Artifact Registry (for Docker images)
- GCS bucket
- Memorystore Redis
- VPC Access Connector

### Step 2.3: Get Redis internal IP

```bash
gcloud redis instances describe stock-cache --region asia-southeast1 | grep "host:"
# Copy the IP address
```

Update `.env`:
```bash
REDIS_URL=redis://10.x.x.x:6379/0
```

---

## Phase 3: Upload Secrets to GCP Secret Manager

### Step 3.1: Source .env and upload

```bash
source .env
bash deploy/gcp/secrets.sh
```

Verify all secrets uploaded:
```bash
gcloud secrets list
```

Expected output:
```
CRON_SECRET
EMAIL_FROM
GCS_BUCKET_NAME
REDIS_URL
RESEND_API_KEY
SUPABASE_JWT_SECRET
SUPABASE_SERVICE_ROLE_KEY
SUPABASE_URL
```

---

## Phase 4: Deploy Services

### Step 4.1: Configure Cloud Build substitutions

Edit `deploy/cloudbuild.yaml` to set your project ID:

```bash
# Option A: Set via environment
export CLOUDBUILD_PROJECT_ID="$GCP_PROJECT_ID"

# Option B: Edit deploy/cloudbuild.yaml manually
# Change `$PROJECT_ID` placeholders if not using gcloud
```

### Step 4.2: Submit build for frontend, backend, worker

```bash
gcloud builds submit \
  --config deploy/cloudbuild.yaml \
  --substitutions=_SUPABASE_URL=https://your-project.supabase.co,_SUPABASE_ANON_KEY=YOUR_KEY,_BACKEND_URL=PENDING
```

⚠️ **Note:** Deploy in 2 passes because backend URL is needed for frontend:

**Pass 1: Deploy backend first**
```bash
# Edit deploy/cloudbuild.yaml temporarily to comment out frontend build
# Then run:
gcloud builds submit --config deploy/cloudbuild.yaml
```

Get backend URL:
```bash
gcloud run services list --region asia-southeast1 | grep backend
# Copy the service URL
```

**Pass 2: Deploy frontend with backend URL**
```bash
gcloud builds submit \
  --config deploy/cloudbuild.yaml \
  --substitutions=_SUPABASE_URL=https://your-project.supabase.co,_SUPABASE_ANON_KEY=eyJ...,_BACKEND_URL=https://backend-xyz.run.app
```

### Step 4.3: Verify deployments

```bash
# Frontend
gcloud run services describe frontend --region asia-southeast1

# Backend
gcloud run services describe backend --region asia-southeast1

# Worker job
gcloud run jobs describe worker --region asia-southeast1
```

---

## Phase 5: Configure Supabase pg_cron (Mode 1: Auto Monthly)

### Step 5.1: Get your backend URL

```bash
gcloud run services describe backend --region asia-southeast1 | grep URL
```

Copy the URL (e.g., `https://backend-xyz.run.app`)

### Step 5.2: Open Supabase SQL Editor

Visit: https://app.supabase.com → Your Project → SQL Editor

### Step 5.3: Run pg_cron schedule

```sql
-- Enable extensions
CREATE EXTENSION IF NOT EXISTS pg_cron;
CREATE EXTENSION IF NOT EXISTS net;

-- Schedule monthly auto-run
SELECT cron.schedule(
  'monthly-stock-update',
  '0 1 1 * *',  -- 1st of month, 01:00 UTC
  $$SELECT net.http_post(
      url := 'https://BACKEND_URL/api/jobs/auto-run',
      headers := '{"Authorization": "Bearer CRON_SECRET"}'::jsonb
  )$$
);
```

Replace:
- `BACKEND_URL` with your Cloud Run backend URL
- `CRON_SECRET` with the value from `.env`

### Step 5.4: Verify schedule

```sql
SELECT * FROM cron.job;
```

You should see `monthly-stock-update` listed.

---

## Phase 6: Test End-to-End

### Step 6.1: Manual Job Trigger (Mode 2)

```bash
curl -X POST https://backend-xyz.run.app/api/jobs/run \
  -H "Authorization: Bearer $(gcloud auth print-access-token)" \
  -H "Content-Type: application/json" \
  -d '{"file_type": "4q25"}'
```

Expected: `202 Accepted` with job ID

### Step 6.2: Monitor Job Progress

```bash
# Check worker job logs
gcloud run jobs logs read worker --region asia-southeast1

# Check backend logs
gcloud run services logs read backend --region asia-southeast1

# Check Redis queue
# (via Supabase if you have a monitoring dashboard)
```

### Step 6.3: Verify Email Sending

After job completes, check that emails were sent:

```sql
SELECT * FROM email_log ORDER BY sent_at DESC LIMIT 5;
```

---

## Phase 7: Final Checks & Cleanup

### Step 7.1: Verify no secrets leaked

```bash
# Check git status (should not show .env)
git status | grep -E "\.env|secret"

# Should output nothing
```

### Step 7.2: Set up monitoring

Create Cloud Run alerting for:
- Backend error rate
- Backend latency
- Worker job failures

```bash
gcloud monitoring dashboards create --config-from-file=deploy/gcp/monitoring.yaml  # (optional)
```

### Step 7.3: Test monthly schedule

Add a test entry to `cron.job` to run in 5 minutes:

```sql
-- Quick test (uncomment when needed)
-- SELECT cron.schedule(
--   'test-stock-update',
--   '*/5 * * * *',
--   $$SELECT net.http_post(
--       url := 'https://[BACKEND_URL]/api/jobs/auto-run',
--       headers := '{"Authorization": "Bearer [CRON_SECRET]"}'::jsonb
--   )$$
-- );
```

Wait 5 minutes, check logs, then cancel:

```sql
SELECT cron.unschedule('test-stock-update');
```

---

## Rollback Procedure

If something goes wrong:

### Rollback Frontend
```bash
gcloud run deploy frontend \
  --image=asia-southeast1-docker.pkg.dev/$GCP_PROJECT_ID/stock/frontend:PREVIOUS_TAG \
  --region asia-southeast1
```

### Rollback Backend
```bash
gcloud run deploy backend \
  --image=asia-southeast1-docker.pkg.dev/$GCP_PROJECT_ID/stock/backend:PREVIOUS_TAG \
  --region asia-southeast1
```

### Check Deployment History
```bash
gcloud run revisions list --service=frontend --region asia-southeast1
```

---

## Common Issues & Fixes

| Issue | Solution |
|-------|----------|
| **Frontend shows blank page** | Check browser console for SUPABASE_URL mismatch |
| **Backend 500 errors** | Check: Redis connectivity, Supabase JWT secret, GCS bucket access |
| **Worker job never starts** | Verify VPC connector is created and job has correct --vpc-connector flag |
| **Emails not sent** | Check Resend API key, EMAIL_FROM domain verified, email_log table |
| **pg_cron never fires** | Check: pg_cron extension enabled, net extension enabled, schedule syntax |

---

## Monitoring & Maintenance

### Weekly
- [ ] Check Cloud Run error rates
- [ ] Verify pg_cron execution status

### Monthly
- [ ] Check email delivery logs
- [ ] Review stock_cache data for anomalies
- [ ] Verify backend performance metrics

### Quarterly
- [ ] Update dependencies (backend Go, frontend Node)
- [ ] Review and rotate secrets if needed
- [ ] Test disaster recovery procedure

---

## Support Resources

- Supabase Docs: https://supabase.com/docs
- GCP Cloud Run Docs: https://cloud.google.com/run/docs
- Redis Documentation: https://redis.io/docs
- Resend Email: https://resend.com/docs

---

## Next: Git Setup & Push

Once everything is deployed and tested:

```bash
git init
git add .
git commit -m "Initial commit: Thai Stock Research System setup"
git remote add origin https://github.com/YOUR_ORG/thai-stock-research.git
git push -u origin main
```

**Ensure .env is never committed** (already in `.gitignore`)
