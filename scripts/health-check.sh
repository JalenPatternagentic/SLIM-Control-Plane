#!/bin/bash

# SLIM Control Plane Health Check Script
# Verifies system components are running correctly

set -e

echo "🔍 SLIM Control Plane Health Check"
echo "=================================="

# Function to check if a service is responding
check_service() {
    local name="$1"
    local url="$2"
    local timeout="$3"
    
    echo -n "Checking $name... "
    
    if curl -s --max-time $timeout "$url" > /dev/null 2>&1; then
        echo "✅ OK"
        return 0
    else
        echo "❌ FAILED"
        return 1
    fi
}

# Function to check if port is listening
check_port() {
    local name="$1"
    local port="$2"
    
    echo -n "Checking $name (port $port)... "
    
    if nc -z localhost $port 2>/dev/null; then
        echo "✅ OK"
        return 0
    else
        echo "❌ FAILED"
        return 1
    fi
}

HEALTH_STATUS=0

echo ""
echo "🐳 Docker Services:"
echo "-------------------"

# Check Docker containers
if docker-compose ps | grep -q "Up"; then
    echo "✅ Docker Compose services are running"
else
    echo "❌ Docker Compose services not running"
    echo "   Run: docker-compose up"
    HEALTH_STATUS=1
fi

echo ""
echo "🌐 Service Endpoints:"
echo "--------------------"

# Check Control Plane HTTP API
check_service "Control Plane HTTP API" "http://localhost:8080/api/health" 5 || HEALTH_STATUS=1

# Check Control Plane gRPC
check_port "Control Plane gRPC" 50051 || HEALTH_STATUS=1

# Check Web Dashboard
check_service "Web Dashboard" "http://localhost:8080" 5 || HEALTH_STATUS=1

# Check World Map Service
check_service "World Map Service" "http://localhost:3001/health" 5 || HEALTH_STATUS=1

# Check SLIM Data Plane
check_port "SLIM Data Plane (46357)" 46357 || HEALTH_STATUS=1
check_port "SLIM Data Plane (46358)" 46358 || HEALTH_STATUS=1

echo ""
echo "🤖 Agent Connectivity:"
echo "---------------------"

# Check if agents are connected
AGENT_COUNT=$(curl -s http://localhost:8080/api/nodes | jq '.nodes | length' 2>/dev/null || echo "0")
echo "Connected agents: $AGENT_COUNT"

if [ "$AGENT_COUNT" -gt 0 ]; then
    echo "✅ Agents are connected"
else
    echo "⚠️  No agents connected"
    echo "   Start agents with: make start-agents"
fi

echo ""
echo "📊 System Status:"
echo "----------------"

if [ $HEALTH_STATUS -eq 0 ]; then
    echo "✅ All systems operational!"
    echo ""
    echo "🎯 Access Points:"
    echo "  • Dashboard: http://localhost:8080"
    echo "  • Control Plane API: http://localhost:8080/api"
    echo "  • World Map: http://localhost:3001"
    echo ""
    echo "🤖 To start demo agents:"
    echo "  make start-agents"
else
    echo "❌ Health check failed!"
    echo ""
    echo "🔧 Troubleshooting:"
    echo "  1. Ensure Docker is running"
    echo "  2. Start services: docker-compose up"
    echo "  3. Check logs: docker-compose logs"
    echo "  4. See docs/TROUBLESHOOTING.md for more help"
    exit 1
fi