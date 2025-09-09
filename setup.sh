#!/bin/bash

# SLIM Control Plane - One-Command Setup
# This script sets up the complete SLIM monitoring system with AWS world map integration

set -e

echo "🚀 SLIM Control Plane Setup"
echo "=========================="
echo ""

# Check prerequisites
echo "📋 Checking prerequisites..."

# Check Docker
if ! command -v docker &> /dev/null; then
    echo "❌ Docker is required but not installed. Please install Docker first."
    exit 1
fi

# Check Docker Compose
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose is required but not installed. Please install Docker Compose first."
    exit 1
fi

echo "✅ Docker and Docker Compose found"

# Create environment file if it doesn't exist
if [ ! -f .env ]; then
    echo "📝 Creating environment configuration..."
    cp .env.example .env
    echo "✅ Created .env file from example"
    echo "💡 Edit .env file to configure AWS credentials if needed"
else
    echo "✅ Environment file already exists"
fi

# Stop any existing containers
echo "🛑 Stopping any existing SLIM containers..."
docker-compose down 2>/dev/null || true
docker stop slim-control-plane slim-worldmap slim-ui 2>/dev/null || true
docker rm slim-control-plane slim-worldmap slim-ui 2>/dev/null || true

# Build and start services
echo "🏗️  Building SLIM services..."
docker-compose build

echo "🚀 Starting SLIM Control Plane stack..."
docker-compose up -d

echo "⏳ Waiting for services to be ready..."
sleep 10

# Health checks
echo "🏥 Checking service health..."

# Check SLIM Control Plane
for i in {1..30}; do
    if curl -s http://localhost:8080/api/health > /dev/null 2>&1; then
        echo "✅ SLIM Control Plane is healthy (port 8080)"
        break
    else
        if [ $i -eq 30 ]; then
            echo "❌ SLIM Control Plane failed to start"
            docker-compose logs control-plane
            exit 1
        fi
        echo "⏳ Waiting for SLIM Control Plane... ($i/30)"
        sleep 2
    fi
done

# Check World Map Service
WORLDMAP_HEALTHY=false
for i in {1..15}; do
    if curl -s http://localhost:8081/health > /dev/null 2>&1; then
        echo "✅ AWS World Map Service is healthy (port 8081)"
        WORLDMAP_HEALTHY=true
        break
    else
        echo "⏳ Waiting for AWS World Map Service... ($i/15)"
        sleep 2
    fi
done

if [ "$WORLDMAP_HEALTHY" = false ]; then
    echo "⚠️  AWS World Map Service not responding (check AWS credentials)"
    echo "   The system will work without world map visualization"
fi

# Check UI
for i in {1..15}; do
    if curl -s http://localhost:3000 > /dev/null 2>&1; then
        echo "✅ Web UI is ready (port 3000)"
        break
    else
        if [ $i -eq 15 ]; then
            echo "❌ Web UI failed to start"
            docker-compose logs ui
            exit 1
        fi
        echo "⏳ Waiting for Web UI... ($i/15)"
        sleep 2
    fi
done

echo ""
echo "🎉 SLIM Control Plane is ready!"
echo "================================"
echo ""
echo "📊 Access Points:"
echo "   🌐 Web Dashboard:      http://localhost:3000"
echo "   🔧 SLIM Control Plane: http://localhost:8080"
echo "   🗺️  AWS World Map:      http://localhost:8081"
echo ""
echo "🔌 SLIM Ports:"
echo "   📡 Northbound gRPC:    localhost:50051 (management)"
echo "   📡 Southbound gRPC:    localhost:50052 (agent connections)"
echo "   🌐 HTTP API:           localhost:8080  (WebUI + monitoring)"
echo ""
echo "🧪 Test Commands:"
echo "   curl http://localhost:8080/api/health     # SLIM health"
echo "   curl http://localhost:8081/health         # World Map health"
echo "   curl http://localhost:8080/api/nodes      # SLIM agents"
echo "   curl http://localhost:8081/api/worldmap   # AWS world map"
echo ""
echo "📋 View Logs:"
echo "   docker-compose logs -f control-plane     # SLIM logs"
echo "   docker-compose logs -f worldmap-service  # World Map logs"
echo "   docker-compose logs -f ui                # UI logs"
echo ""
echo "🛑 Stop Everything:"
echo "   docker-compose down"
echo ""

if [ "$WORLDMAP_HEALTHY" = true ]; then
    echo "✅ Full stack ready! Your manager can access the world map at http://localhost:3000"
else
    echo "⚠️  World map requires AWS credentials. Set them in .env file and restart:"
    echo "   docker-compose restart worldmap-service"
fi