@echo off
REM Clean install script for frontend

cd frontend

echo.
echo 🧹 Cleaning old files...
rmdir /s /q node_modules >nul 2>&1
rmdir /s /q .nuxt >nul 2>&1
del /q package-lock.json >nul 2>&1
del /q dist >nul 2>&1

echo.
echo 📦 Installing fresh dependencies...
call npm install

echo.
echo ✅ Clean install complete!
echo.
echo 🚀 Starting frontend...
call npm run dev
