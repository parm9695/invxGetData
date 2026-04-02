# Frontend Environment Variable Injection — Deployment Strategy

## Problem

The `frontend/nuxt.config.ts` reads environment variables **at build time**:

```typescript
supabase: {
  url: process.env.SUPABASE_URL || process.env.NUXT_PUBLIC_SUPABASE_URL,
  key: process.env.SUPABASE_ANON_KEY || process.env.NUXT_PUBLIC_SUPABASE_KEY,
},
runtimeConfig: {
  public: {
    apiBase: process.env.NUXT_PUBLIC_API_BASE || 'http://localhost:8080',
  },
}
```

But `deploy/cloudbuild.yaml` tries to inject them as **Cloud Run runtime env vars**:

```yaml
--set-env-vars=SUPABASE_URL=$$SUPABASE_URL,SUPABASE_ANON_KEY=$$SUPABASE_ANON_KEY,NUXT_PUBLIC_API_BASE=$$BACKEND_URL
```

**This doesn't work** because by the time Cloud Run starts the frontend service, the build is already done and the config is already baked into the compiled `.output/`.

---

## Solution: Build-Time Substitution in Cloud Build

### Option A: Cloud Build Substitutions (Recommended)

Cloud Build substitutions are expanded **before** the Docker build, so env vars are available at build time.

#### Step 1: Update `deploy/cloudbuild.yaml`

```yaml
steps:
  # Build frontend with substitutions
  - name: 'gcr.io/cloud-builders/docker'
    args:
      - 'build'
      - '-t'
      - 'asia-southeast1-docker.pkg.dev/$PROJECT_ID/stock/frontend'
      - '-f'
      - 'deploy/Dockerfile.frontend'
      - '--build-arg=SUPABASE_URL=${_SUPABASE_URL}'         # ← Build arg
      - '--build-arg=SUPABASE_ANON_KEY=${_SUPABASE_ANON_KEY}'
      - '--build-arg=BACKEND_URL=${_BACKEND_URL}'
      - '.'

substitutions:
  _SUPABASE_URL: 'https://your-project.supabase.co'
  _SUPABASE_ANON_KEY: 'YOUR_ANON_KEY'
  _BACKEND_URL: 'https://backend-xyz.run.app'
```

#### Step 2: Update `deploy/Dockerfile.frontend`

```dockerfile
FROM node:20-alpine AS builder

# Accept build args
ARG SUPABASE_URL=https://localhost:3000
ARG SUPABASE_ANON_KEY=
ARG BACKEND_URL=http://localhost:8080

WORKDIR /app
COPY frontend/package*.json ./
RUN npm ci

COPY frontend/ .

# Pass env vars to build
ENV SUPABASE_URL=$SUPABASE_URL
ENV SUPABASE_ANON_KEY=$SUPABASE_ANON_KEY
ENV NUXT_PUBLIC_API_BASE=$BACKEND_URL

RUN npm run build

FROM node:20-alpine
WORKDIR /app
COPY --from=builder /app/.output ./
ENV PORT=3000
EXPOSE 3000
CMD ["node", "server/index.mjs"]
```

#### Step 3: Trigger Cloud Build with Substitutions

```bash
gcloud builds submit \
  --config deploy/cloudbuild.yaml \
  --substitutions=_SUPABASE_URL=https://your-project.supabase.co,_SUPABASE_ANON_KEY=eyJh...,_BACKEND_URL=https://backend-xyz.run.app
```

---

## How It Works

```
Cloud Build execution:
  1. Expand substitutions: ${_SUPABASE_URL} → https://your-project.supabase.co
  2. Pass to docker build as --build-arg
  3. Dockerfile sets ENV from ARG
  4. npm run build reads ENV variables
  5. Nuxt.config.ts consumes them at build time
  6. Final image has config baked in
  7. Cloud Run just runs the prebuilt image (no env needed)
```

---

## Alternative: Runtime Config (More Complex)

If you want truly dynamic env vars at runtime (not recommended for this app), you'd need:

1. Move config to a `/api/config` endpoint on backend
2. Frontend calls backend at startup to fetch config
3. More complexity, more requests, slower app startup

**Not recommended** because Supabase config should be baked at build time for security.

---

## Implementation Checklist

- [ ] Update `deploy/Dockerfile.frontend` with ARG directives
- [ ] Update `deploy/cloudbuild.yaml` with `--build-arg` and `substitutions` section
- [ ] Test locally: `docker build --build-arg SUPABASE_URL=... -f deploy/Dockerfile.frontend .`
- [ ] Before Cloud Build, get values from:
  - `SUPABASE_URL` → Supabase Dashboard → Project Settings → API
  - `SUPABASE_ANON_KEY` → same location
  - `BACKEND_URL` → Cloud Run deployment output (after deploying backend)
- [ ] Trigger Cloud Build with real substitutions
- [ ] Verify frontend loads Supabase correctly in Cloud Run

---

## Values You'll Need

| Variable | Where to get it | Example |
|----------|-----------------|---------|
| `_SUPABASE_URL` | Supabase Dashboard → Settings → API | `https://your-project.supabase.co` |
| `_SUPABASE_ANON_KEY` | same location, "Anon key" row | `eyJhbGciOiJIUzI1NiI...` |
| `_BACKEND_URL` | Cloud Run → backend service | `https://backend-xyz.run.app` |

**⚠️ Get BACKEND_URL after deploying the backend service first.**

---

## Deploy Order

1. Deploy backend (Cloud Run service)
2. Get backend URL from Cloud Run console
3. Update `.env` with backend URL
4. Run Cloud Build with substitutions that include new backend URL
5. Frontend will have correct backend reference

---

## Security Note

These values are baked into the frontend image at build time, not passed at runtime. This is intentional:
- Supabase config is public-safe (RLS protects data)
- Backend URL must be known at build time for CORS
- No secrets in frontend build args
