#!/bin/bash
set -e

echo "🔄 Running migrations..."
go run ./scripts/migrate.go

echo "🚀 Starting server..."
go run ./cmd/server/main.go