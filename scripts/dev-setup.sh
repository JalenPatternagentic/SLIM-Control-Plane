#!/bin/bash

# SLIM Control Plane Development Setup Script
# Sets up local development environment

set -e

echo "🚀 Setting up SLIM Control Plane development environment..."

# Check prerequisites
echo "📋 Checking prerequisites..."

# Check Docker
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is required but not installed"
    echo "   Please install Docker: https://docs.docker.com/get-docker/"
    exit 1
fi

# Check Docker Compose
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose is required but not installed"
    echo "   Please install Docker Compose: https://docs.docker.com/compose/install/"
    exit 1
fi

# Check Python
if ! command -v python3 &> /dev/null; then
    echo "❌ Python 3 is required but not installed"
    echo "   Please install Python 3: https://www.python.org/downloads/"
    exit 1
fi

# Check Node.js
if ! command -v node &> /dev/null; then
    echo "❌ Node.js is required but not installed"
    echo "   Please install Node.js: https://nodejs.org/"
    exit 1
fi

# Check Go
if ! command -v go &> /dev/null; then
    echo "❌ Go is required but not installed"
    echo "   Please install Go: https://golang.org/doc/install"
    exit 1
fi

echo "✅ All prerequisites found!"

# Install Python dependencies
echo "🐍 Installing Python dependencies for agents..."
pip3 install grpcio aiohttp psutil requests

# Install Node.js dependencies
echo "📦 Installing Node.js dependencies for UI..."
cd ui && npm install && cd ..

# Build Go components
echo "🔨 Building Go components..."
cd control-plane && go mod tidy && cd ..
cd worldmap-service && go mod tidy && cd ..

# Setup environment
echo "⚙️  Setting up environment..."
if [ ! -f .env ]; then
    cp .env.example .env
    echo "✅ Created .env file from template"
fi

# Verify SLIM Data Plane
echo "🔍 Checking for SLIM Data Plane..."
if ! docker images | grep -q "slim:latest"; then
    echo "⚠️  SLIM Data Plane (slim:latest) not found"
    echo "   Please build or pull the SLIM Data Plane Docker image"
    echo "   Refer to GETTING_STARTED.md for instructions"
else
    echo "✅ SLIM Data Plane image found"
fi

echo ""
echo "🎉 Development environment setup complete!"
echo ""
echo "Next steps:"
echo "1. Start the system: make docker-run"
echo "2. Open dashboard: http://localhost:8080"
echo "3. Start agents: make start-agents"
echo ""
echo "For detailed instructions, see GETTING_STARTED.md"