#!/bin/bash

# Configuration
INDEXER_BIN="./indexer_bin"
API_BIN="./api_bin"

# 1. Clean up stale processes
echo "🧹 Cleaning up existing services..."
# Kill by ports
lsof -ti :8080,5173 | xargs kill -9 2>/dev/null || true
# Exhaustive nuclear cleanup
pkill -9 -f "go run cmd" 2>/dev/null || true
pkill -9 -f "indexer_bin" 2>/dev/null || true
pkill -9 -f "api_bin" 2>/dev/null || true
pkill -9 -f "vite" 2>/dev/null || true
pkill -9 -f "chain-indexer" 2>/dev/null || true
# Clean up any leftover main processes
killall -9 main 2>/dev/null || true
sleep 1

# 2. Start PostgreSQL via Docker
echo "🐘 Starting PostgreSQL via Docker..."
docker-compose up -d db

# Wait for DB to be ready
echo "⏳ Waiting for database to be ready..."
until docker exec indexer_db pg_isready -U user -d indexer > /dev/null 2>&1; do
  sleep 1
done

# 3. Initialize/Update Database Schema
echo "📝 Initializing database..."
# Use local psql to avoid file path issues in container
PGPASSWORD=password psql -h localhost -U user -d indexer -f schema.sql > /dev/null

# 4. Build Binaries
echo "🏗️ Building backend binaries..."
go build -o $INDEXER_BIN cmd/indexer/main.go
go build -o $API_BIN cmd/api/main.go

# 5. Start Backend Services
echo "🚀 Starting Backend Services..."
$INDEXER_BIN > indexer.log 2>&1 &
INDEXER_PID=$!

$API_BIN > api.log 2>&1 &
API_PID=$!

# 6. Start Frontend
echo "🌐 Starting Frontend..."
cd frontend
if [ ! -d "node_modules" ]; then
    npm install > /dev/null
fi
npm run dev &
FRONTEND_PID=$!
cd ..

echo "✨ All services are running!"
echo "📡 Indexer log: tail -f indexer.log"
echo "📡 API log: tail -f api.log"
echo "💻 Frontend: http://localhost:5173"

# Cleanup background processes on exit
cleanup() {
    echo ""
    echo "🛑 Shutting down all services..."
    kill -9 $INDEXER_PID $API_PID $FRONTEND_PID 2>/dev/null
    pkill -9 -f "indexer_bin" 2>/dev/null
    pkill -9 -f "api_bin" 2>/dev/null
    pkill -9 -f "vite" 2>/dev/null
    echo "✅ Cleaned up."
    exit
}

trap cleanup INT TERM
wait
