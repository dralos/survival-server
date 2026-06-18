#!/bin/bash
# Quick start script for local development

set -e

echo "🎮 Survival Server - Quick Start"
echo "================================="
echo ""

# Check Docker
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is not installed. Please install Docker first."
    exit 1
fi

# Check Docker Compose
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose is not installed. Please install Docker Compose first."
    exit 1
fi

# Check Go
if ! command -v go &> /dev/null; then
    echo "⚠️  Go is not installed. You can still run with Docker, but local dev will be limited."
else
    echo "✅ Go is installed"
fi

echo ""
echo "Starting services with Docker Compose..."
cd docker
docker-compose up -d

echo ""
echo "⏳ Waiting for services to be ready..."
sleep 5

echo ""
echo "✅ Services started!"
echo ""
echo "Next steps:"
echo "1. In another terminal, run: go run ./cmd/server/main.go"
echo "2. Or build: go build -o bin/server ./cmd/server/main.go"
echo "3. Server will be available at ws://localhost:8080"
echo ""
echo "To stop services: cd docker && docker-compose down"
echo ""
echo "📚 Read README.md for more information"
