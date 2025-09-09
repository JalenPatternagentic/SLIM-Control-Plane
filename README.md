# 🚀 SLIM Control Plane with Enhanced Agent Monitoring

A comprehensive SLIM (Secure Low-Latency Interactive Messaging) control plane with real-time agent monitoring, Cisco-style identification, and optional AWS geographical visualization.

## ✨ Features

### 🎯 **Core SLIM Functionality**
- **Enhanced Agent Monitoring** - Real-time tracking with Cisco IDs, IP addresses, endpoints
- **Live Message Counters** - Track sent/received messages with activity timestamps  
- **Auto-Detection** - Extract agent information from gRPC peer connections
- **Thread-Safe Statistics** - Concurrent message tracking with mutex protection
- **SLIM Standard Compliance** - Compatible with original SLIM architecture

### 🗺️ **AWS World Map Integration** (Optional)
- **Geographic Visualization** - AWS ECS services on interactive world map
- **Multi-Region Support** - Monitor services across us-east-1, us-west-2, etc.
- **Service Discovery** - Auto-detect SLIM services in `slim-agents-cluster`
- **Real-Time Status** - Live AWS ECS service health and deployment status

## 🏗️ Architecture

```
┌─────────────────┐    HTTP     ┌──────────────────┐    gRPC     ┌─────────────────┐
│   Web Dashboard │ ──────────▶ │ SLIM Control     │ ──────────▶ │   SLIM Agents   │
│   (Port 3000)   │             │ Plane (Port 8080)│             │ (Southbound API)│
└─────────────────┘             └──────────────────┘             └─────────────────┘
         │                               │                                │
         │ HTTP                          │ gRPC                          │ Port 50052
         ▼                               ▼                                ▼
┌─────────────────┐    AWS      ┌──────────────────┐    SLIM     ┌─────────────────┐
│ AWS World Map   │ ──────────▶ │   AWS ECS API    │ Protocol    │ Question Agent  │
│ Service (8081)  │             │  (slim-cluster)  │             │ Answer Agent    │
└─────────────────┘             └──────────────────┘             └─────────────────┘
```

## 🚀 Quick Start

### **Option 1: One-Command Setup (Recommended)**

```bash
git clone <repository-url>
cd SLIM-Control-Plane
./setup.sh
```

This automatically:
- ✅ Builds all Docker containers
- ✅ Starts SLIM Control Plane (ports 50051, 50052, 8080)
- ✅ Starts AWS World Map Service (port 8081) 
- ✅ Starts Web Dashboard (port 3000)
- ✅ Runs health checks on all services
- ✅ Shows access URLs and test commands

### **Option 2: Manual Setup**

```bash
# 1. Configure environment
cp .env.example .env
# Edit .env with your AWS credentials (optional for world map)

# 2. Build and start services
docker-compose up --build -d

# 3. Verify services
curl http://localhost:8080/api/health  # SLIM Control Plane
curl http://localhost:8081/health      # AWS World Map (optional)
curl http://localhost:3000             # Web Dashboard
```

## 🌐 Access Points

| Service | URL | Purpose |
|---------|-----|---------|
| **🌐 Web Dashboard** | http://localhost:3000 | Unified interface for all features |
| **🔧 SLIM Control Plane** | http://localhost:8080 | Agent monitoring, message tracking |
| **🗺️ AWS World Map** | http://localhost:8081 | Geographical AWS ECS visualization |

## 🔌 SLIM Protocol Ports

| Port | Service | Description |
|------|---------|-------------|
| **50051** | Northbound gRPC | Management API for control operations |
| **50052** | Southbound gRPC | Agent connections and message tracking |
| **8080** | HTTP API | WebUI backend, registration, monitoring |

## 📊 Enhanced Agent Monitoring

### **Auto-Detection Features**
- **🆔 Cisco IDs**: Auto-generated `CSR-{AGENT_NAME}-001` format
- **🌐 IP Addresses**: Extracted from gRPC peer connections
- **📡 Endpoints**: Auto-detected from connection context
- **📨 Message Tracking**: Real-time sent/received counters
- **⏰ Activity Timestamps**: Last activity tracking

### **Agent Registration Example**
```bash
# Agents automatically register when connecting to port 50052
# Example: question_agent_local → CSR-QUESTION_AGENT_LOCAL-001

# Manual registration via HTTP API
curl -X POST http://localhost:8080/api/register-node \
  -H "Content-Type: application/json" \
  -d '{
    "node_id": "cisco/default/test_agent",
    "cisco_id": "CSR-TEST-001",
    "ip_address": "127.0.0.1",
    "endpoints": ["grpc://localhost:50052"],
    "agent_type": "test_agent",
    "region": "local"
  }'
```

## 🗺️ AWS World Map Setup (Optional)

The world map feature is **completely optional**. SLIM works perfectly without AWS.

### **For World Map Visualization:**

1. **Configure AWS credentials** in `.env`:
```bash
AWS_ACCESS_KEY_ID=your_access_key
AWS_SECRET_ACCESS_KEY=your_secret_key
AWS_REGION=us-west-2
AWS_ECS_CLUSTER_NAME=slim-agents-cluster
```

2. **Restart world map service**:
```bash
docker-compose restart worldmap-service
```

### **Without World Map:**
Set `AWS_ENABLED=false` in `.env` and the system works perfectly with pure SLIM monitoring.

## 🧪 Testing

### **Test SLIM Agent Connectivity**
```bash
# Run test agent
cd tests/agents
python3 test_agent_local.py

# Check if agent appears in dashboard
curl http://localhost:8080/api/nodes
```

### **Test Message Tracking**
```bash
# Connect agents and watch live message counters
curl http://localhost:8080/api/message-stats
```

### **Test World Map (if AWS configured)**
```bash
curl http://localhost:8081/api/worldmap
```

## 📁 Project Structure

```
SLIM-Control-Plane/
├── README.md                    # This comprehensive guide
├── .env.example                 # Environment configuration template
├── docker-compose.yml           # Clean multi-service setup
├── setup.sh                     # One-command setup script
├── 
├── control-plane/               # Core SLIM control plane
│   ├── Dockerfile              # Optimized single Dockerfile
│   ├── control-plane/          # Main Go application
│   ├── common/                 # Shared libraries
│   └── slimctl/               # CLI tool
├── 
├── worldmap-service/           # AWS geographical visualization
│   ├── Dockerfile             # Lightweight service container
│   ├── main.go               # Clean AWS ECS discovery service
│   ├── go.mod                # Dependencies
│   └── go.sum                # Dependency checksums
├── 
├── ui/                        # Web dashboard
│   ├── index.html            # Enhanced monitoring interface
│   ├── app.js               # Hybrid API integration
│   └── Dockerfile           # UI container
├── 
├── proto/                     # Protobuf definitions (clean)
│   ├── controller/v1/        # Controller protocol
│   └── controlplane/v1/     # Control plane protocol
├── 
├── tests/                     # Organized testing
│   ├── test-local.sh         # Local testing script
│   └── agents/              # Test agents
│       └── test_agent_local.py
├── 
├── docs/                      # Advanced documentation
│   ├── ECS_DEPLOYMENT_GUIDE.md
│   ├── LOCAL_TESTING_GUIDE.md
│   └── ...
└── examples/                  # Sample configurations
```

## 🔧 Development

### **Local Development**
```bash
# Start in development mode
docker-compose up --build

# Watch logs
docker-compose logs -f control-plane

# Stop everything
docker-compose down
```

### **Production Deployment**
```bash
# Build production images
docker-compose build

# Deploy to AWS ECS (requires AWS CLI)
./deploy-control-plane-only.sh
```

## 🐛 Troubleshooting

### **SLIM Control Plane Issues**
```bash
# Check control plane logs
docker-compose logs control-plane

# Test direct connection
curl http://localhost:8080/api/health

# Verify ports are open
netstat -an | grep -E "(50051|50052|8080)"
```

### **World Map Issues**
```bash
# Check AWS credentials
docker-compose logs worldmap-service

# Test AWS connectivity
curl http://localhost:8081/health

# Disable world map if needed
# Set AWS_ENABLED=false in .env
```

### **Agent Connection Issues**
```bash
# Check agent connections to southbound API
curl http://localhost:8080/api/nodes

# Test message statistics
curl http://localhost:8080/api/message-stats

# Run test agent
cd tests/agents && python3 test_agent_local.py
```

## 📈 Monitoring

### **Real-Time Features**
- **Live Agent List** - See connected agents with Cisco IDs
- **Message Counters** - Track messages in real-time
- **Activity Timestamps** - Monitor last agent activity
- **Geographic Distribution** - AWS ECS services on world map (optional)

### **Available APIs**

| Endpoint | Service | Description |
|----------|---------|-------------|
| `GET /api/health` | Control Plane | SLIM health status |
| `GET /api/nodes` | Control Plane | Enhanced agent list with message stats |
| `GET /api/message-stats` | Control Plane | Real-time message statistics |
| `POST /api/register-node` | Control Plane | Manual agent registration |
| `GET /api/worldmap` | World Map | AWS ECS geographical visualization |
| `GET /health` | World Map | World map service health |

## 🎯 For Your Manager

### **Demo the World Map**
1. **Start the system**: `./setup.sh`
2. **Configure AWS** (edit `.env` with credentials)
3. **Access dashboard**: http://localhost:3000
4. **Show world map**: Navigate to geographic visualization
5. **Live agent monitoring**: See real-time SLIM agent activity

### **Key Demo Points**
- ✅ **Real-time agent tracking** with Cisco-style IDs
- ✅ **Live message counters** showing activity
- ✅ **Geographic AWS distribution** on interactive world map
- ✅ **Professional interface** with proper SLIM architecture
- ✅ **Production-ready** with Docker containerization

## 🏷️ Version

**Version**: 2.0.0  
**Architecture**: Hybrid SLIM + AWS  
**Status**: Production Ready  
**Last Updated**: 2025-09-09

---

**Quick Commands:**
- 🚀 **Start**: `./setup.sh`
- 🌐 **Dashboard**: http://localhost:3000
- 🛑 **Stop**: `docker-compose down`