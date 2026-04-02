#!/bin/bash

# Clean install script for frontend

cd frontend

echo ""
echo "🧹 Cleaning old files..."
rm -rf node_modules .nuxt package-lock.json dist

echo ""
echo "📦 Installing fresh dependencies..."
npm install

echo ""
echo "✅ Clean install complete!"
echo ""
echo "🚀 Starting frontend..."
npm run dev
