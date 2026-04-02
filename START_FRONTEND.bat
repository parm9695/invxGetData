@echo off
REM Start frontend with Vuetify

cd frontend

echo.
echo 🧹 Cleaning cache...
if exist node_modules rmdir /s /q node_modules >nul 2>&1
if exist .nuxt rmdir /s /q .nuxt >nul 2>&1
if exist package-lock.json del /q package-lock.json >nul 2>&1

echo ✅ Cache cleared
echo.
echo 📦 Installing Vuetify + dependencies...
call npm install

echo.
echo ✨ Setup complete!
echo.
echo 🚀 Starting frontend on http://localhost:3000
echo.

npm run dev
