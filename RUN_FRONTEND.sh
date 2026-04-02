#!/bin/bash

# 🚀 Quick start script for frontend

cd "$(dirname "$0")/frontend"

echo "📦 Installing dependencies..."
npm install

echo ""
echo "✅ Setup complete!"
echo ""
echo "🌐 Starting frontend on http://localhost:3000"
echo ""
echo "⚠️  Before running, make sure you have .env.local configured:"
echo "   NUXT_PUBLIC_API_BASE=http://localhost:8080"
echo "   SUPABASE_URL=https://..."
echo "   SUPABASE_ANON_KEY=eyJ..."
echo ""

npm run dev
