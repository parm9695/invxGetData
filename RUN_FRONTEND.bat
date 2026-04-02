@echo off
REM 🚀 Quick start script for frontend (Windows)

cd frontend

echo.
echo 📦 Installing dependencies...
echo.
call npm install

echo.
echo ✅ Setup complete!
echo.
echo 🌐 Starting frontend on http://localhost:3000
echo.
echo ⚠️  Before running, make sure you have frontend\.env.local configured:
echo    NUXT_PUBLIC_API_BASE=http://localhost:8080
echo    SUPABASE_URL=https://...
echo    SUPABASE_ANON_KEY=eyJ...
echo.
echo Press any key to continue...
pause

npm run dev
