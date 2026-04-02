# Worker Deployment Architecture — Cloud Run Jobs (Recommended)

## Problem

The current `Dockerfile.worker` is a Celery long-running worker:

```dockerfile
CMD ["celery", "-A", "main", "worker", "--loglevel=info", "--concurrency=5"]
```

**This is incompatible with Cloud Run service**, which is designed for:
- HTTP request-response lifecycle
- Automatic scaling based on request throughput
- Container termination after request handling

A Celery worker violates this model — it runs indefinitely, listening for tasks from Redis queue.

---

## Available Options

| Option | Pros | Cons |
|--------|------|------|
| **Cloud Run Service** (current) | Easy to deploy, serverless | ❌ **Not suitable** — requires HTTP server + handles termination badly |
| **Cloud Run Jobs** | True async task runner, VPC support, cheaper | Requires job scheduling (Cloud Scheduler or backend triggers) |
| **GKE** | Most flexible, traditional k8s | More expensive, operational overhead |
| **Compute Engine VM** | Simple setup, long-running | Less elastic, ongoing costs |

---

## Recommended: Cloud Run Jobs

### Why Cloud Run Jobs?

1. **Designed for long-running batch tasks** — unlike Service, Jobs run to completion
2. **VPC Connector support** — can access private Redis and Supabase
3. **Lower cost** — pay only for execution time, not idle resources
4. **Simple orchestration** — triggered via:
   - Cloud Scheduler (cron-like)
   - Backend API call
   - Manual trigger
5. **No HTTP port required** — task runs and exits cleanly

### Architecture

```
Backend API (Cloud Run Service)
  ├─ POST /api/jobs/{id}/run
  │   └─ Enqueues task to Redis Celery broker
  │
Backend triggers Cloud Run Job
  └─ Worker container starts → Celery consumer reads from Redis
     → Scrapes data → Writes results
     → Container exits (automatic)
```

### Implementation Steps

#### Step 1: Update Dockerfile.worker

The existing `Dockerfile.worker` is already correct:

```dockerfile
FROM python:3.12-slim
WORKDIR /app
COPY workers/requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY workers/ .
CMD ["celery", "-A", "main", "worker", "--loglevel=info", "--concurrency=5"]
```

This Dockerfile is suitable for Cloud Run Jobs as-is.

#### Step 2: Deploy as Cloud Run Job (not Service)

Instead of:
```bash
gcloud run deploy worker --image=... # ❌ Wrong
```

Use:
```bash
gcloud run jobs create worker \
  --image=asia-southeast1-docker.pkg.dev/PROJECT_ID/stock/worker \
  --region=asia-southeast1 \
  --vpc-connector=stock-connector \
  --set-env-vars=MAX_CONCURRENT_SCRAPERS=5,SCRAPER_DELAY_SECONDS=1.5 \
  --set-secrets=REDIS_URL=REDIS_URL:latest,... \
  --parallelism=1 \
  --task-timeout=3600s
```

#### Step 3: Trigger Job from Backend

In your Go backend, add an endpoint that triggers the job:

```go
// backend/api/jobs.go

func RunScraperJob(c *gin.Context) {
  // Backend already queued task to Redis
  // Now trigger the worker job to consume tasks
  
  resp, err := http.Post(
    fmt.Sprintf("https://run.googleapis.com/apis/run.googleapis.com/v1/projects/%s/locations/%s/jobs/%s:run",
      projectID, region, "worker"),
    "application/json",
    nil,
  )
  if err != nil {
    c.JSON(500, gin.H{"error": "failed to trigger worker"})
    return
  }
  c.JSON(202, gin.H{"message": "job triggered", "status_code": resp.StatusCode})
}
```

Or use Cloud Scheduler for automatic monthly runs (Mode 1):

```bash
gcloud scheduler jobs create app-engine monthly-stock-scrape \
  --schedule="0 1 1 * *" \
  --http-method=POST \
  --uri="https://run.googleapis.com/apis/run.googleapis.com/v1/projects/PROJECT_ID/locations/asia-southeast1/jobs/worker:run" \
  --oidc-service-account-email=PROJECT_ID-compute@developer.gserviceaccount.com
```

#### Step 4: Update cloudbuild.yaml

Replace the `gcloud run deploy worker` with `gcloud run jobs create`:

```yaml
# Deploy worker as Cloud Run Job
- name: 'gcr.io/cloud-builders/gcloud'
  args:
    - run
    - jobs
    - create
    - worker
    - --image=asia-southeast1-docker.pkg.dev/$PROJECT_ID/stock/worker
    - --region=asia-southeast1
    - --vpc-connector=stock-connector
    - --set-secrets=SUPABASE_URL=SUPABASE_URL:latest,...
    - --parallelism=1
    - --task-timeout=3600s
    - || true
```

---

## pg_cron Trigger (Mode 1: Auto Monthly)

Instead of pg_cron calling the backend HTTP endpoint, it can trigger the Cloud Run Job directly:

```sql
-- In Supabase SQL Editor

-- First, enable net extension
CREATE EXTENSION IF NOT EXISTS net;

-- Then schedule monthly job trigger
-- ⚠️ Replace PROJECT_ID, REGION, SERVICE_ACCOUNT_EMAIL
SELECT cron.schedule(
  'monthly-worker-trigger',
  '0 1 1 * *',  -- 1st of month, 01:00 UTC
  $$SELECT net.http_post(
      url := 'https://run.googleapis.com/apis/run.googleapis.com/v1/projects/PROJECT_ID/locations/asia-southeast1/jobs/worker:run',
      headers := '{"Authorization": "Bearer <SERVICE_ACCOUNT_TOKEN>"}'::jsonb
  )$$
);
```

**Note:** This requires a service account token with `run.jobs.run` permission. Better approach: use Cloud Scheduler instead.

---

## Cost Comparison

### Cloud Run Service (current, unsuitable)
- Always running: ~$15/month (minimum)
- Scales up for requests

### Cloud Run Jobs (recommended)
- Pay-per-execution model
- ~5 min scrape job × 1/month = 5 min/month = **~$0.001-0.01/month**
- Much cheaper for infrequent tasks

### GKE or VM
- Higher operational overhead
- Suitable if you need continuous processing

---

## Summary

| Step | Action |
|------|--------|
| 1 | ✅ Dockerfile.worker is already correct |
| 2 | Update `deploy/cloudbuild.yaml` — use `gcloud run jobs create` instead of `gcloud run deploy` |
| 3 | Update `deploy/gcp/setup.sh` — document job creation |
| 4 | Backend: add endpoint to trigger job or use Cloud Scheduler |
| 5 | Update `CRON_SECRET` validation to accept job trigger tokens |
| 6 | Test: Manual trigger → verify job runs → check Redis consumption |

---

## Next: Implementation Checklist

- [ ] Review and approve Cloud Run Jobs approach
- [ ] Update `deploy/cloudbuild.yaml`
- [ ] Update `deploy/gcp/setup.sh` with job creation
- [ ] Add backend endpoint for job triggering
- [ ] Test locally with mocked Cloud Run API
- [ ] Deploy and verify end-to-end

**Decision by:** User approval
