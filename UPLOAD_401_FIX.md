# 401 Unauthorized Upload Fix — Complete Walkthrough

## Problem Fixed ✅

The 401 Unauthorized error when uploading files was caused by the backend's authentication middleware not having access to the `SUPABASE_JWT_SECRET` environment variable.

**Root Cause:**
- Backend's `auth.go` middleware was reading `SUPABASE_JWT_SECRET` from the environment
- The environment variable was not being loaded or passed to the middleware
- JWT validation failed because the secret was empty, causing all tokens to be rejected with 401

## Changes Made

### 1. Backend Configuration (`backend/config/config.go`)
- Added `SupabaseJWTSecret` field to Config struct
- Now reads `SUPABASE_JWT_SECRET` from environment during startup

### 2. Backend Auth Middleware (`backend/api/auth.go`)
- Changed `SupabaseJWTMiddleware()` to accept `jwtSecret` as a parameter
- Removed direct `os.Getenv()` call, now uses dependency injection pattern
- Ensures the secret is passed explicitly from main

### 3. Backend Routes (`backend/api/routes.go`)
- Updated `SetupRouter()` to accept `jwtSecret` parameter
- Passes JWT secret to middleware when initializing routes

### 4. Backend Main (`backend/main.go`)
- Added `.env` file loading support using `godotenv`
- Validates that `SUPABASE_JWT_SECRET` is set before starting server
- Passes JWT secret from config to `SetupRouter()`

### 5. Backend Environment (`backend/.env`)
- Created new `.env` file with:
  - SUPABASE_JWT_SECRET (from your Supabase project)
  - SUPABASE_URL and SUPABASE_SERVICE_ROLE_KEY
  - All other required backend variables

## How to Verify the Fix

### Step 1: Backend Setup ✓

Ensure the backend `.env` file exists with correct credentials:

```bash
# Check backend/.env exists
cat backend/.env | head -15
```

Should show:
```
APP_ENV=development
APP_PORT=8080
SUPABASE_URL=https://dceluzijamwsrzhxiehu.supabase.co
SUPABASE_JWT_SECRET=7Z7BHhlTlwtCotqhCVr98MuVR2Fg7fPioiyN3RtVU7QQ3CY5+u0...
```

### Step 2: Start Backend

```bash
cd backend
go run main.go
```

**Expected output:**
```
Starting server on :8080 (env=development)
```

If you see an error like:
```
SUPABASE_JWT_SECRET environment variable must be set
```

→ Check that `backend/.env` exists and has the JWT_SECRET value

### Step 3: Start Frontend

```bash
cd frontend
npm run dev
```

### Step 4: Test Upload Flow

1. **Login:**
   - Navigate to http://localhost:3000/login
   - Enter any test credentials (signup first if needed)
   - Check browser console: should see successful auth

2. **Upload:**
   - Navigate to http://localhost:3000/upload
   - Drag and drop an Excel file
   - Check browser console for:
     ```
     ✅ Token retrieved: eyJhbGciOiJ...
     🔗 Uploading to: http://localhost:8080/api/upload
     📨 Response status: 200
     ✅ Upload successful: {...}
     ```

3. **Expected Success:**
   - Upload completes without 401 error
   - See ticker detection results
   - "Start Processing" button becomes enabled

## Troubleshooting

### Still Getting 401?

**Check 1: Backend started with correct JWT secret**
```bash
# In backend logs, should see:
# "Starting server on :8080 (env=development)"
# with NO error about missing JWT_SECRET
```

**Check 2: Frontend sending token correctly**
- Open browser DevTools → Network tab
- Upload a file
- Click on the `/api/upload` POST request
- Check "Request Headers" → "Authorization: Bearer eyJ..."
- If missing, token retrieval failed on frontend

**Check 3: Token is valid**
```javascript
// Open browser console and paste:
const { data } = await supabase.auth.getSession()
console.log('Token:', data.session?.access_token)
console.log('Expires at:', data.session?.expires_at)
```

- If null, user is not authenticated → need to login first
- If showing a token, copy first 50 chars and verify it matches browser's Authorization header

**Check 4: JWT Secret mismatch**
- Backend's `SUPABASE_JWT_SECRET` must match your Supabase project
- Find it in: Supabase Dashboard → Project Settings → API → JWT Secret
- Update `backend/.env` if it differs

### Getting 400 (Bad Request)?

This is progress! It means auth passed but file validation failed:
- Check file format (must be `4Q25_*.xlsx` or `INVX_*.xlsx`)
- Check file size (max 50MB)
- Check Excel file is not corrupted

## Environment Variables Reference

**Frontend** (`frontend/.env`):
```
NUXT_PUBLIC_API_BASE=http://localhost:8080
NUXT_PUBLIC_SUPABASE_URL=https://dceluzijamwsrzhxiehu.supabase.co
NUXT_PUBLIC_SUPABASE_KEY=sb_publishable_KQ5ubS_UEgP-...
```

**Backend** (`backend/.env`):
```
SUPABASE_JWT_SECRET=7Z7BHhlTlwtCotqhCVr98MuVR2Fg7...  ← CRITICAL
SUPABASE_URL=https://dceluzijamwsrzhxiehu.supabase.co
SUPABASE_SERVICE_ROLE_KEY=eyJhbGciOiJIUzI1...
```

## What Was Wrong (Before Fix)

```go
// ❌ BEFORE: No way to pass JWT secret
func SupabaseJWTMiddleware() gin.HandlerFunc {
    jwtSecret := os.Getenv("SUPABASE_JWT_SECRET")  // Empty string!
    // ...validates with empty secret → all tokens rejected → 401
}

// ✅ AFTER: JWT secret injected properly
func SupabaseJWTMiddleware(jwtSecret string) gin.HandlerFunc {
    // jwtSecret is passed from main.go with config value
    // ...validates with correct secret → tokens accepted → 200
}
```

## Next Steps

Once upload works:
1. Test job triggering (`/api/jobs/:id/run`)
2. Test real-time progress streaming (`/ws/jobs/:id`)
3. Test email recipients management (`/api/recipients`)
4. Verify Excel file detection and ticker parsing

---

**Questions?** Check browser console for detailed error messages. Each upload/auth attempt logs extensively for debugging.
