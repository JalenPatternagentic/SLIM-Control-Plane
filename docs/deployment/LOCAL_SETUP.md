# Local Development Setup

## 🎯 **Complete Local Setup Guide**

This guide walks you through setting up the entire SLIM Control Plane system on your local machine.

## ⚡ **Quick Setup (5 Minutes)**

### **1. Prerequisites**
```bash
# Required
docker --version         # Docker 20.10+
docker-compose --version # Docker Compose 2.0+
python3 --version        # Python 3.10+

# Optional (for development)
go version              # Go 1.21+
node --version          # Node.js 18+
```

### **2. Clone and Start**
```bash
git clone <repository-url>
cd SLIM-Control-Plane
docker-compose up --build
```

### **3. Verify Everything Works**
```bash
# Wait 60 seconds for all services to start, then check:
curl http://localhost:8080/api/health    # Control Plane ✅
curl http://localhost:8081/health        # World Map ✅
curl http://localhost:3000               # Dashboard ✅
open http://localhost:3000               # View dashboard
```

---

## 🔧 **Detailed Setup Process**

### **Step 1: System Requirements**

#### **Hardware Requirements:**
- **CPU**: 2+ cores recommended
- **RAM**: 4GB+ available
- **Disk**: 2GB+ free space
- **Network**: Internet access for Docker images

#### **Software Requirements:**
```bash
# Docker and Docker Compose
sudo apt-get install docker.io docker-compose-plugin  # Ubuntu
brew install docker docker-compose                    # macOS

# Python (for agents)
sudo apt-get install python3 python3-pip python3-venv # Ubuntu
brew install python3                                   # macOS

# Git (for cloning)
sudo apt-get install git                              # Ubuntu
brew install git                                      # macOS
```

### **Step 2: Project Setup**

#### **Clone Repository:**
```bash
git clone <repository-url>
cd SLIM-Control-Plane

# Verify project structure
ls -la
# Should see: control-plane/, ui/, worldmap-service/, docker-compose.yml, etc.
```

#### **Check Docker Configuration:**
```bash
# Verify Docker is running
docker info

# Check docker-compose file
docker-compose config --quiet
echo "✅ Docker Compose configuration valid"
```

### **Step 3: Infrastructure Startup**

#### **Start All Services:**
```bash
# Build and start all containers
docker-compose up --build

# Alternative: Start in background
docker-compose up --build -d

# Check container status
docker-compose ps
```

#### **Expected Container Status:**
```
NAME                              STATE    PORTS
slim-control-plane-control-plane-1    Up    0.0.0.0:50051-50052->50051-50052/tcp, 0.0.0.0:8080->8080/tcp
slim-control-plane-worldmap-service-1 Up    0.0.0.0:8081->8081/tcp
slim-control-plane-ui-1               Up    0.0.0.0:3000->3000/tcp
slim-control-plane-slim-data-plane-1  Up    0.0.0.0:46357-46358->46357-46358/tcp
```

#### **Service Health Verification:**
```bash
# Test each service endpoint
echo "Testing Control Plane..."
curl -s http://localhost:8080/api/health | jq '.status'

echo "Testing World Map..."
curl -s http://localhost:8081/health | jq '.status'

echo "Testing Dashboard..."
curl -s -o /dev/null -w "%{http_code}" http://localhost:3000

echo "Testing SLIM Data Plane..."
curl -s -o /dev/null -w "%{http_code}" http://localhost:46358/health
```

### **Step 4: Agent Environment Setup**

#### **Python Agent Environment:**
```bash
# Navigate to agent directory
cd pa-slim-agents

# Create virtual environment
python3 -m venv venv
source venv/bin/activate  # Linux/Mac
# venv\Scripts\activate   # Windows

# Install dependencies
pip install -r requirements.txt

# Additional dependencies for monitoring
pip install grpcio psutil aiohttp

# Verify installation
python -c "import grpc, psutil, aiohttp; print('✅ Agent dependencies installed')"
```

#### **Test Agent Connection:**
```bash
# Run quick connection test
cd agentic_agents
python -c "
import asyncio
from grpc_controller import register_node_with_grpc

async def test():
    result = await register_node_with_grpc('test-agent', 'test')
    print(f'✅ gRPC connection: {result}')

asyncio.run(test())
"
```

### **Step 5: Start Live Agents**

#### **Run Sample Agents:**
```bash
# Terminal 1: Question Agent
cd pa-slim-agents/agentic_agents
python question_agent_local.py

# Terminal 2: Answer Agent (new terminal)
cd pa-slim-agents/agentic_agents  
python answer_agent_local.py
```

#### **Verify Agents Registered:**
```bash
# Check agents appear in Control Plane
curl http://localhost:8080/api/nodes | jq '.nodes[] | {id, status, cpu_usage}'

# Expected output:
# {
#   "id": "cisco/default/question_agent_local",
#   "status": "CONNECTED", 
#   "cpu_usage": 2.5
# }
```

---

## 🌐 **Access Points**

### **Web Interfaces:**
| Service | URL | Purpose |
|---------|-----|---------|
| **Main Dashboard** | http://localhost:3000 | System overview, CPU monitoring |
| **AWS World Map** | http://localhost:8081 | Geographic infrastructure view |
| **Control Plane API** | http://localhost:8080/api/health | API health and documentation |

### **API Endpoints:**
| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/api/health` | GET | Service health status |
| `/api/nodes` | GET | List all registered agents |
| `/api/performance` | GET | System performance metrics |
| `/api/message-stats` | GET | Message and CPU statistics |
| `/api/register-node` | POST | Register new agent |

### **gRPC Services:**
| Service | Port | Purpose |
|---------|------|---------|
| **Northbound API** | 50051 | Management operations |
| **Southbound API** | 50052 | Agent connections |

---

## 🔍 **Verification Steps**

### **1. Infrastructure Health**
```bash
# All containers should be running
docker-compose ps | grep Up | wc -l
# Should return: 4

# All health checks should pass
curl -s http://localhost:8080/api/health | jq '.status' # "healthy"
curl -s http://localhost:8081/health | jq '.status'    # "healthy"
```

### **2. Dashboard Functionality**
- ✅ **Main Dashboard**: Shows system metrics, uptime, AWS status
- ✅ **Node Manager**: Empty initially, populates when agents connect
- ✅ **Performance Metrics**: Shows real Control Plane data
- ✅ **No JavaScript Errors**: Check browser console

### **3. Agent Integration**
```bash
# Start an agent and verify it appears
python pa-slim-agents/agentic_agents/question_agent_local.py &
sleep 10

# Check agent registered
curl http://localhost:8080/api/nodes | jq '.nodes | length'
# Should return: 1 (or more)

# Check CPU monitoring
curl http://localhost:8080/api/message-stats | jq '.nodes[0].cpu_usage'
# Should return: a number (e.g., 2.5)
```

### **4. Real-time Updates**
- ✅ **Dashboard Updates**: Metrics refresh every 5 seconds
- ✅ **CPU Monitoring**: Agent CPU usage updates in real-time
- ✅ **AWS Indicators**: Green flashing on world map when enabled
- ✅ **Uptime Counter**: Duration increases continuously

---

## 🛠️ **Development Mode**

### **Hot-Reload Development**

#### **Control Plane (Go) Development:**
```bash
# Stop Docker Control Plane
docker-compose stop control-plane

# Run locally for development
cd control-plane
go mod tidy
go run main.go

# In another terminal, restart other services
docker-compose up worldmap-service ui slim-data-plane
```

#### **UI Development:**
```bash
# Stop Docker UI
docker-compose stop ui

# Run UI with hot-reload
cd ui
npm install
npm run dev  # If package.json has dev script
# or: node server.js

# Access at http://localhost:3000
```

#### **World Map Development:**
```bash
# Stop Docker World Map
docker-compose stop worldmap-service

# Run locally
cd worldmap-service
npm install
npm start

# Access at http://localhost:8081
```

### **Development Environment Variables:**
```bash
# Create .env file for development
cat > .env << EOF
ENVIRONMENT=development
LOG_LEVEL=debug
AWS_REGION=us-west-2
AWS_ECS_CLUSTER_NAME=dev-cluster
DATA_PLANE_URL=http://localhost:46358
CONTROL_PLANE_URL=http://localhost:8080
EOF
```

---

## 🐛 **Common Setup Issues**

### **"Port Already in Use"**
```bash
# Check what's using the ports
lsof -i :3000 -i :8080 -i :8081 -i :50051 -i :50052 -i :46357 -i :46358

# Kill conflicting processes
sudo kill -9 $(lsof -t -i:3000)  # Replace 3000 with conflicting port

# Restart with clean state
docker-compose down -v
docker-compose up --build
```

### **"Docker Permission Denied"**
```bash
# Add user to docker group
sudo usermod -aG docker $USER
newgrp docker

# Test Docker access
docker run hello-world
```

### **"Services Not Responding"**
```bash
# Check Docker logs
docker-compose logs control-plane
docker-compose logs worldmap-service
docker-compose logs ui
docker-compose logs slim-data-plane

# Restart specific service
docker-compose restart control-plane
```

### **"Python Agents Won't Connect"**
```bash
# Verify agent dependencies
cd pa-slim-agents
source venv/bin/activate
pip install grpcio psutil aiohttp

# Test gRPC connection
python -c "
import grpc
channel = grpc.insecure_channel('localhost:50052')
print('✅ gRPC connection successful')
"
```

---

## ✅ **Success Verification**

### **Complete System Check:**
```bash
#!/bin/bash
echo "🔍 SLIM Control Plane Health Check"

# 1. Container status
echo "📦 Container Status:"
docker-compose ps

# 2. Service health
echo "🏥 Service Health:"
curl -s http://localhost:8080/api/health | jq '.status'
curl -s http://localhost:8081/health | jq '.status'

# 3. Dashboard access
echo "🌐 Dashboard Access:"
curl -s -o /dev/null -w "Dashboard: %{http_code}\n" http://localhost:3000

# 4. Agent connectivity
echo "🤖 Agent Connectivity:"
curl -s http://localhost:8080/api/nodes | jq '.total_nodes'

echo "✅ Setup verification complete"
```

### **What Success Looks Like:**
- ✅ **4 containers running** without restart loops
- ✅ **All health endpoints** return "healthy"
- ✅ **Dashboard loads** without JavaScript errors
- ✅ **Agent registration** working (nodes API returns data)
- ✅ **Real-time updates** happening (uptime counter increasing)

### **Ready for Development:**
Once verification passes, you can:
- ✅ **Create custom agents** using provided templates
- ✅ **Modify dashboards** with real-time data updates
- ✅ **Extend APIs** with additional functionality
- ✅ **Deploy to AWS** using production guides

**Your local SLIM Control Plane is ready for development and demonstration.**