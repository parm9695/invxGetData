# ⚡ Quick Start Frontend (30 seconds)

## 1️⃣ Setup .env.local

Create `frontend/.env.local`:

```env
NUXT_PUBLIC_API_BASE=http://localhost:8080
SUPABASE_URL=https://dceluzijamwsrzhxiehu.supabase.co
SUPABASE_ANON_KEY=eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJpc3MiOiJzdXBhYmFzZSIsInJlZiI6ImRjZWx1emlqYW13c3J6aHhpZWh1Iiwicm9sZSI6ImFub24iLCJpYXQiOjE3NzQ5MzE0MjAsImV4cCI6MjA5MDUwNzQyMH0.SFeg5JyP24K07HDRvQRkIGkAI-M4hUrdfGUjpsyXIQw
```

✅ These values are in `.env.example` already

---

## 2️⃣ Install & Run

**Windows (Command Prompt):**
```cmd
cd frontend
npm install
npm run dev
```

**Mac/Linux (Terminal):**
```bash
cd frontend
npm install
npm run dev
```

**Or use the script:**
```bash
# Windows: double-click RUN_FRONTEND.bat
# Mac/Linux: bash RUN_FRONTEND.sh
```

---

## 3️⃣ Open Browser

👉 **http://localhost:3000**

---

## That's It! ✨

You should see:
- Login page (if not authenticated)
- Dashboard after login
- Upload, settings, job history available

---

## Troubleshooting

| Issue | Fix |
|-------|-----|
| `npm: command not found` | Install Node.js from nodejs.org |
| Port 3000 in use | Run: `npm run dev -- --port 3001` |
| Can't login | Check SUPABASE_URL & SUPABASE_ANON_KEY in .env.local |
| API errors (CORS) | Make sure backend is running on :8080 |

---

## Available Commands

```bash
npm run dev        # Start dev server (:3000)
npm run build      # Build for production
npm run preview    # Test production build
npm run generate   # Generate static site
```

---

📖 **Full guide:** See `FRONTEND_SETUP.md`
