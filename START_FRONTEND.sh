#!/bin/bash

# Start frontend with Vuetify

cd frontend

echo ""
echo "🧹 Cleaning cache..."
rm -rf node_modules .nuxt package-lock.json dist

echo "✅ Cache cleared"
echo ""
echo "📦 Installing Vuetify + dependencies..."
npm install

echo ""
echo "✨ Setup complete!"
echo ""
echo "🚀 Starting frontend on http://localhost:3000"
echo ""

npm run dev
