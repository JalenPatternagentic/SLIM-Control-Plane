#!/bin/bash

# Test SLIM Control Plane locally with new HTTP endpoints
# This builds and runs the control plane locally for testing

set -e

echo "🧪 Setting up local SLIM Control Plane testing environment"
echo "============================================================"

# Step 1: Build the control plane locally
echo "🏗️ Building SLIM Control Plane locally..."
cd control-plane

# Check if we should use Dockerfile.simple or Dockerfile.amd64
if [ -f "Dockerfile.simple" ]; then
    DOCKERFILE="Dockerfile.simple"
elif [ -f "Dockerfile.amd64" ]; then
    DOCKERFILE="Dockerfile.amd64"
else
    DOCKERFILE="Dockerfile"
fi

echo "📦 Using Dockerfile: $DOCKERFILE"
docker build -t slim-control-plane-local:latest -f $DOCKERFILE .

cd ..

# Step 2: Stop any existing local control plane
echo "🛑 Stopping any existing local control plane..."
docker stop slim-control-plane-local 2>/dev/null || true
docker rm slim-control-plane-local 2>/dev/null || true

# Step 3: Run the control plane locally
echo "🚀 Starting SLIM Control Plane locally..."
echo "📡 Ports:"
echo "   - gRPC Northbound: 50051 (management API)"
echo "   - gRPC Southbound: 50052 (agent control channel)"  
echo "   - HTTP API: 8080 (web UI + registration)"

docker run -d \
  --name slim-control-plane-local \
  -p 50051:50051 \
  -p 50052:50052 \
  -p 8080:8080 \
  -e AWS_REGION=us-west-2 \
  -e AWS_ECS_CLUSTER_NAME=slim-agents-cluster \
  slim-control-plane-local:latest

echo "⏳ Waiting for control plane to start..."
sleep 5

# Step 4: Test the health endpoint
echo "🏥 Testing health endpoint..."
for i in {1..10}; do
    if curl -s http://localhost:8080/api/health > /dev/null; then
        echo "✅ Control plane is healthy!"
        break
    else
        echo "⏳ Waiting for control plane... (attempt $i/10)"
        sleep 2
    fi
done

# Step 5: Show status
echo ""
echo "📊 Local Control Plane Status:"
docker ps --filter name=slim-control-plane-local --format "table {{.Names}}\t{{.Status}}\t{{.Ports}}"

echo ""
echo "🧪 Test Endpoints:"
echo "   Health: curl http://localhost:8080/api/health"
echo "   Nodes:  curl http://localhost:8080/api/nodes"
echo "   Register: curl -X POST http://localhost:8080/api/register-node -H 'Content-Type: application/json' -d '{\"node_id\":\"cisco/default/test\",\"endpoint\":\"127.0.0.1:46359\"}'"

echo ""
echo "📋 To view logs:"
echo "   docker logs -f slim-control-plane-local"

echo ""
echo "🛑 To stop:"
echo "   docker stop slim-control-plane-local"

echo ""
echo "✅ Local SLIM Control Plane is ready for testing!"