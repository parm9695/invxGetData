# 401 Unauthorized Error — Root Cause & Complete Fix

## Summary
Fixed the "POST http://localhost:8080/api/upload 401 (Unauthorized)" error by ensuring the backend properly loads and uses the SUPABASE_JWT_SECRET for token validation.

## Files Changed

### 1. `backend/config/config.go`
**What:** Added JWT secret to backend configuration
```go
type Config struct {
    // ... existing fields ...
    SupabaseJWTSecret string  // ← NEW
}

func Load() *Config {
    return &Config{
        // ...
        SupabaseJWTSecret: os.Getenv("SUPABASE_JWT_SECRET"),  // ← NEW
    }
}
```

### 2. `backend/api/auth.go`
**What:** Changed middleware to accept JWT secret as parameter instead of reading environment directly
```go
// ❌ BEFORE:
func SupabaseJWTMiddleware() gin.HandlerFunc {
    jwtSecret := os.Getenv("SUPABASE_JWT_SECRET")  // Empty if not set!
    // ... validation code ...
}

// ✅ AFTER:
func SupabaseJWTMiddleware(jwtSecret string) gin.HandlerFunc {
    return func(c *gin.Context) {
        // ... validation code using passed jwtSecret ...
    }
}
```

### 3. `backend/api/routes.go`
**What:** Updated to pass JWT secret from config to middleware
```go
// ❌ BEFORE:
func SetupRouter(q *queue.Client, supabase *sb.Client) *gin.Engine {
    auth := r.Group("/api", SupabaseJWTMiddleware())

// ✅ AFTER:
func SetupRouter(q *queue.Client, supabase *sb.Client, jwtSecret string) *gin.Engine {
    auth := r.Group("/api", SupabaseJWTMiddleware(jwtSecret))
```

### 4. `backend/main.go`
**What:**
- Added `.env` file loading with godotenv
- Added validation that JWT secret is set
- Pass JWT secret from config to router
```go
// ✅ NEW:
godotenv.Load(".env")      // Load from backend/.env
godotenv.Load("../.env")   // Fallback to root .env

// ✅ NEW: Validation
if cfg.SupabaseJWTSecret == "" {
    log.Fatalf("SUPABASE_JWT_SECRET environment variable must be set")
}

// ✅ UPDATED: Pass secret to router
router := api.SetupRouter(q, supabase, cfg.SupabaseJWTSecret)
```

### 5. `backend/go.mod`
**What:** Added godotenv dependency for .env file loading
```
github.com/joho/godotenv v1.5.1  // ← NEW
```

### 6. `backend/.env` (NEW FILE)
**What:** Created environment configuration for backend
```env
SUPABASE_JWT_SECRET=7Z7BHhlTlwtCotqhCVr98MuVR2Fg7fPioiyN3RtVU7QQ3CY5+u0...
SUPABASE_URL=https://dceluzijamwsrzhxiehu.supabase.co
SUPABASE_SERVICE_ROLE_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...
```

### 7. `frontend/nuxt.config.ts`
**What:** Cleaned up old Vuetify references, confirmed Bootstrap 5 setup
- Removed `vuetify/styles` CSS import
- Removed Vuetify transpile config
- Kept Bootstrap 5 and Material Symbols

## How the Fix Works

### Before (Broken):
```
User Upload → Frontend gets JWT token → Adds "Bearer {token}" header
    ↓
Backend receives request with Authorization header
    ↓
auth.go tries to read SUPABASE_JWT_SECRET from environment
    ↓
⚠️  Empty string returned (env var not set)
    ↓
JWT validation fails: token signed with real Supabase secret, validated with empty string
    ↓
❌ 401 Unauthorized response
```

### After (Fixed):
```
User Upload → Frontend gets JWT token → Adds "Bearer {token}" header
    ↓
Backend starts up, loads backend/.env
    ↓
Config loads SUPABASE_JWT_SECRET from environment
    ↓
main.go passes JWT secret to SetupRouter() as parameter
    ↓
SetupRouter() passes secret to SupabaseJWTMiddleware(jwtSecret)
    ↓
auth.go receives jwtSecret parameter
    ↓
JWT validation uses actual Supabase secret
    ↓
✅ Token verified successfully, request proceeds to /api/upload
```

## Testing the Fix

### Quick Test:
```bash
# 1. Start backend
cd backend
go run main.go
# Should see: "Starting server on :8080"

# 2. Start frontend
cd ../frontend
npm run dev

# 3. Login and try upload
# Should see: "✅ Upload successful"
```

### Full Verification:
See `UPLOAD_401_FIX.md` for detailed troubleshooting steps.

## Key Points

1. **JWT Secret Critical:** The backend MUST have `SUPABASE_JWT_SECRET` set to match your Supabase project's signing secret
2. **Dependency Injection:** JWT secret is now properly injected through function parameters, not read from environment
3. **.env Loading:** Backend now loads from `backend/.env` first, then `../.env` as fallback
4. **Clear Errors:** If JWT secret is missing, backend now fails immediately with clear error message

## Environment Variable Locations

| Variable | Set In | Purpose |
|----------|--------|---------|
| NUXT_PUBLIC_SUPABASE_URL | `frontend/.env` | Frontend connects to Supabase |
| NUXT_PUBLIC_SUPABASE_KEY | `frontend/.env` | Frontend auth (publishable key) |
| SUPABASE_JWT_SECRET | `backend/.env` | Backend validates JWT tokens ← **CRITICAL** |
| SUPABASE_SERVICE_ROLE_KEY | `backend/.env` | Backend admin operations |

## Next Actions

If still having issues:
1. Verify `backend/.env` exists and has correct JWT_SECRET
2. Check backend startup logs for "SUPABASE_JWT_SECRET environment variable must be set" error
3. Compare JWT_SECRET in `backend/.env` against Supabase Dashboard → Project Settings → API
4. Check browser console for token retrieval logs when uploading

---

**Before:** 401 error on every upload due to missing JWT secret in backend
**After:** Backend properly validates tokens using Supabase secret, uploads work ✅
