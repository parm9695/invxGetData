# 🚀 Frontend Setup & Local Development

## Quick Start (3 steps)

```bash
cd frontend
npm install
npm run dev
```

Then open: **http://localhost:3000**

---

## Prerequisites

- **Node.js 18+** (check: `node --version`)
- **npm** (check: `npm --version`)
- **.env file** configured (see below)

---

## Step 1: Install Dependencies

```bash
cd frontend
npm install
```

This installs:
- **Nuxt 3** — Vue framework
- **@nuxt/ui** — UI component library
- **@nuxtjs/supabase** — Supabase integration
- **@pinia/nuxt** — State management
- All other dependencies from package.json

⏱️ Takes ~2-3 minutes on first install

---

## Step 2: Configure Environment

Create or update `.env.local` in the `frontend/` directory:

```bash
# frontend/.env.local
NUXT_PUBLIC_API_BASE=http://localhost:8080
SUPABASE_URL=https://your-project.supabase.co
SUPABASE_ANON_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.YOUR_ANON_KEY_HERE
```

**Get values from:**
- `SUPABASE_URL` + `SUPABASE_ANON_KEY` → Supabase Dashboard → Project Settings → API
- `NUXT_PUBLIC_API_BASE` → Backend running locally (default: http://localhost:8080)

---

## Step 3: Start Development Server

```bash
npm run dev
```

**Expected output:**
```
> nuxt dev

  ➜  Local:    http://localhost:3000/
  ➜  press h for help
```

Open **http://localhost:3000** in your browser

---

## Pages & Routes

| URL | Component | Purpose |
|-----|-----------|---------|
| `/` | `pages/index.vue` | Dashboard (redirects to /login if not auth) |
| `/login` | `pages/login.vue` | Supabase auth (email/password) |
| `/upload` | `pages/upload.vue` | Upload Excel + confirm tickers |
| `/jobs/[id]` | `pages/jobs/[id].vue` | Job progress (real-time SSE) |
| `/settings` | `pages/settings/index.vue` | Email recipients management |

---

## How It Works

### Authentication (Supabase)
```typescript
// frontend/composables/useAuth.ts
const { user, signIn, signOut, getToken } = useAuth()

// Sign in
await signIn('user@example.com', 'password')

// Get JWT token for API calls
const token = await getToken()
```

### API Calls
```typescript
// All requests include Authorization header
fetch('http://localhost:8080/api/upload', {
  method: 'POST',
  headers: { Authorization: `Bearer ${token}` },
  body: form
})
```

### Real-Time Progress (EventSource)
```typescript
// frontend/composables/useJobStream.ts
const es = new EventSource(
  `http://localhost:8080/ws/jobs/${jobId}?token=${token}`
)

es.onmessage = (event) => {
  const job = JSON.parse(event.data)
  console.log(`Progress: ${job.done}/${job.total}`)
}
```

---

## Available Commands

```bash
# Development server (http://localhost:3000)
npm run dev

# Build for production
npm run build

# Preview production build
npm run preview

# Generate static site
npm run generate

# Run tests (if configured)
npm test
```

---

## File Structure

```
frontend/
├── app.vue                 # Root layout
├── nuxt.config.ts          # Nuxt config
├── package.json            # Dependencies
│
├── pages/                  # Route pages
│   ├── index.vue           # Dashboard
│   ├── login.vue           # Auth
│   ├── upload.vue          # Upload & ticker confirm
│   ├── jobs/
│   │   ├── index.vue       # Job history
│   │   └── [id].vue        # Job progress
│   └── settings/
│       └── index.vue       # Email recipients
│
├── components/             # Reusable components
│   ├── UploadZone.vue
│   ├── StockTickerList.vue
│   ├── JobProgressBar.vue
│   └── ResultsTable.vue
│
├── composables/            # Composition functions
│   ├── useAuth.ts          # Supabase auth
│   ├── useUpload.ts        # File upload
│   ├── useJobStream.ts     # SSE progress
│   └── ...
│
├── stores/                 # Pinia state
│   ├── jobs.ts
│   └── auth.ts
│
└── middleware/             # Route guards
    └── auth.ts
```

---

## Debugging

### Enable Vue DevTools
```bash
# In nuxt.config.ts
export default defineNuxtConfig({
  devtools: { enabled: true }  # Default in dev
})
```

Then open: **http://localhost:3000/__nuxt_devtools**

### Check Network Requests
1. Open DevTools (F12)
2. Go to **Network** tab
3. Upload file / start job
4. Watch requests to `http://localhost:8080/api/...`

### Check Supabase Auth
```typescript
// In browser console
const { $supabase } = useNuxtApp()
await $supabase.auth.getSession()  // See JWT token
```

---

## Common Issues

### Error: Cannot find module '@nuxt/ui'
```bash
rm -rf node_modules
npm install
```

### Port 3000 already in use
```bash
# Run on different port
npm run dev -- --port 3001
```

### CORS errors when uploading
Make sure backend is running:
```bash
cd backend
go run main.go  # Should run on :8080
```

Check `NUXT_PUBLIC_API_BASE` in `.env.local` matches backend URL

### "Invalid Supabase credentials"
- Verify `SUPABASE_URL` and `SUPABASE_ANON_KEY` in `.env.local`
- They should match your Supabase project
- Check they're in the correct format (URL starts with https://, key is long JWT)

### Login not working
- Check Supabase Auth is enabled
- Verify user exists in Supabase Auth panel
- Check browser console for error messages

---

## Local Development Setup (Full Stack)

If you want to test the complete flow locally:

### Terminal 1: Backend
```bash
cd backend
go run main.go
# Should print: Starting server on :8080
```

### Terminal 2: Frontend
```bash
cd frontend
npm run dev
# Should print: Local: http://localhost:3000/
```

### Terminal 3: Redis
```bash
docker-compose up -d redis
# Or: redis-server
```

### Terminal 4: Python Worker
```bash
cd workers
pip install -r requirements.txt
celery -A main worker --loglevel=info --concurrency=5
# Should print: [*] Connected to redis://localhost:6379/0
```

Then:
1. Open http://localhost:3000
2. Sign up/login
3. Upload Excel file
4. Watch job progress
5. Download updated file

---

## Environment Variables Reference

| Variable | Where | Purpose |
|----------|-------|---------|
| `NUXT_PUBLIC_API_BASE` | frontend/.env.local | Backend URL for API calls |
| `SUPABASE_URL` | frontend/.env.local | Supabase project URL |
| `SUPABASE_ANON_KEY` | frontend/.env.local | Public key for frontend (RLS-protected) |

💡 **Tip:** The `NUXT_PUBLIC_*` prefix makes these variables accessible in the browser

---

## Performance Tips

1. **Use Devtools** to profile components
2. **Lazy load** components if needed
3. **Optimize images** before upload
4. **Monitor network** in DevTools

---

## Production Build

```bash
npm run build          # Creates .output directory
npm run preview        # Test production build locally
```

Deploy with:
- Vercel (one-click)
- Netlify (one-click)
- Cloud Run (container)
- Any static hosting

---

## 📚 Resources

- **Nuxt 3 Docs:** https://nuxt.com/docs
- **Vue 3 Docs:** https://vuejs.org/guide/introduction.html
- **Supabase Docs:** https://supabase.io/docs
- **Pinia Docs:** https://pinia.vuejs.org/
- **Nuxt UI:** https://ui.nuxt.com/

---

## Quick Checklist

- [ ] Node.js 18+ installed
- [ ] npm installed
- [ ] .env.local created with correct values
- [ ] Backend running (or will run later)
- [ ] `npm install` complete
- [ ] `npm run dev` running
- [ ] http://localhost:3000 opens
- [ ] Can login with Supabase credentials
