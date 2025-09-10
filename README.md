# SLIM Control Plane - Enterprise-Grade Distributed Agent Management

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
[![Docker](https://img.shields.io/badge/Docker-Enabled-blue.svg)](https://www.docker.com/)
[![AWS](https://img.shields.io/badge/AWS-ECS%20Ready-orange.svg)](https://aws.amazon.com/ecs/)
[![gRPC](https://img.shields.io/badge/gRPC-Enabled-lightgrey.svg)](https://grpc.io/)

**SLIM Control Plane** extends the standard SLIM protocol with enterprise monitoring, real-time performance dashboards, and comprehensive AWS integration for production-ready distributed agent management.

## ⚡ **Quick Start (5 Minutes)**

```bash
# 1. Start the complete system
git clone <repository-url>
cd SLIM-Control-Plane
docker-compose up --build

# 2. Verify services (wait 60 seconds)
curl http://localhost:8080/api/health    # Control Plane ✅
curl http://localhost:3000               # Dashboard ✅

# 3. Start live agents with monitoring
cd pa-slim-agents/agentic_agents
python question_agent_local.py          # Terminal 1
python answer_agent_local.py            # Terminal 2

# 4. View real-time monitoring
open http://localhost:3000               # Main Dashboard
open http://localhost:8081               # AWS World Map
```

## 📚 **Documentation**

### **📖 Start Here**
- **[🚀 Getting Started](GETTING_STARTED.md)** - Complete 5-minute setup guide
- **[🏗️ Architecture](docs/ARCHITECTURE.md)** - System design and component relationships
- **[🔧 What Control Plane Does](CONTROL_PLANE_EXPLANATION_FOR_DEMO.md)** - Clear explanation of functionality

### **🤖 Agent Development**
- **[📦 Agent Dependencies](AGENT_DEPENDENCIES_SIMPLE.md)** - What you need to create agents
- **[🔄 Integrating Existing Agents](docs/examples/INTEGRATING_EXISTING_AGENTS.md)** - Add monitoring to your agents
- **[📝 Agent Requirements](NEW_AGENT_REQUIREMENTS.md)** - Creating new agents from scratch

### **🚀 Deployment & Operations**
- **[💻 Local Development](docs/deployment/LOCAL_SETUP.md)** - Detailed development setup
- **[☁️ AWS Deployment](docs/deployment/AWS_DEPLOYMENT.md)** - Production ECS deployment
- **[🛠️ Troubleshooting](docs/TROUBLESHOOTING.md)** - Common issues and solutions

### **📡 Technical Reference**
- **[🔌 API Reference](docs/api/API_REFERENCE.md)** - Complete HTTP and gRPC API documentation
- **[💻 Development Guide](docs/DEVELOPMENT.md)** - Contributing and extending the system
- **[🔍 Protocol Analysis](PROTOCOL_COMPLIANCE_ANALYSIS.md)** - SLIM protocol compliance details

## 📋 **Table of Contents**

- [What This System Provides](#-what-this-system-provides)
- [Architecture Overview](#-architecture-overview)
- [Quick Demo](#-quick-demo)
- [Agent Integration](#-agent-integration)
- [Deployment Options](#-deployment-options)
- [API Access](#-api-access)
- [Enterprise Features](#-enterprise-features)

## 🏗️ Architecture Overview

SLIM implements a **layered architecture** with the SLIM Server as the foundational data plane and the Control Plane as the management layer:

```
┌─────────────────────────────────────────────────────────────────┐
│                   SLIM Control Plane (Management Layer)         │
├─────────────────────────────────────────────────────────────────┤
│  📡 Northbound API (gRPC :50051)  │  🌐 HTTP API (:8080)       │
│     • Management Interface         │     • Web Dashboard          │
│     • slimctl Operations          │     • REST Endpoints        │
│     • Enterprise Asset Mgmt       │     • Real-time Monitoring   │
├─────────────────────────────────────────────────────────────────┤
│  📥 Southbound API (gRPC :50052)  │  🗺️ World Map (:8081)      │
│     • Agent Registration          │     • AWS Infrastructure     │
│     • CPU Monitoring              │     • Geographic Visualization│
│     • Performance Tracking        │     • ECS Cluster Monitoring │
└─────────────────────────────────────────────────────────────────┘
                              │ Management Layer
                              ▼
┌─────────────────────────────────────────────────────────────────┐
│              🚀 SLIM Server (Foundational Data Plane)          │
├─────────────────────────────────────────────────────────────────┤
│  📬 PubSub API (:46357)           │  🎮 Controller API (:46358) │
│     • Message Publishing          │     • Agent Discovery        │
│     • Topic Subscriptions         │     • Message Routing        │
│     • Cross-Region Messaging      │     • Connection Management  │
│     • High-Performance Transport  │     • Network Topology       │
└─────────────────────────────────────────────────────────────────┘
                              │ Data Plane Foundation
                    ┌─────────┴─────────┐
                    │                   │
            ┌───────▼────────┐  ┌──────▼────────┐
            │  Question Agent │  │  Answer Agent  │
            │  🤖 CPU: X.X%   │  │  🤖 CPU: Y.Y%  │
            │  cisco/qa/001   │  │  cisco/ans/002 │
            │  Port: 46358    │  │  Port: 46358   │
            └────────────────┘  └───────────────┘
```

### Architecture Layers

#### 1. **SLIM Server (Data Plane Foundation)**
The core messaging infrastructure that handles actual message routing and network communication.

| Component | Port | Purpose | Technology |
|-----------|------|---------|------------|
| **SLIM Server** | 46357/46358 | **Core message routing, PubSub, agent discovery** | **SLIM Protocol, Rust** |
| **PubSub API** | 46357 | Message publishing and topic subscriptions | SLIM Protocol |
| **Controller API** | 46358 | Agent registration, topology management | SLIM Protocol |

#### 2. **Control Plane (Management Layer)**
Management and monitoring layer built on top of the SLIM Server foundation.

| Component | Port | Purpose | Technology |
|-----------|------|---------|------------|
| **Control Plane** | 50051/50052/8080 | Agent management, monitoring, enterprise features | Go, gRPC, HTTP |
| **World Map Service** | 8081 | AWS infrastructure visualization | Node.js, AWS SDK |
| **Web Dashboard** | 3000+ | Real-time monitoring, CPU gauges | HTML5, SVG, JavaScript |

#### 3. **Agent Layer**
Python/Go agents that connect to both the SLIM Server (for messaging) and Control Plane (for monitoring).

**📖 For detailed agent development requirements, see [SLIM_AGENT_DEPENDENCIES.md](SLIM_AGENT_DEPENDENCIES.md)**

## ✨ Features

### 🎯 **Core Capabilities**
- **Real-time Agent Management** - gRPC-based agent registration and monitoring
- **Enterprise Asset Tracking** - Auto-assigned Cisco IDs for asset management
- **Live CPU Monitoring** - Per-agent CPU usage with visual gauges
- **Message Routing** - High-performance message passing between agents
- **AWS Integration** - ECS cluster monitoring and geographical visualization

### 📊 **Visual Monitoring**
- **CPU Usage Dashboard** - Live CPU monitoring with progress bars and circular gauges
- **Interactive World Map** - AWS regions with green flashing indicators
- **Real-time Performance Metrics** - System uptime, message throughput, gRPC latency
- **Live Message Tracking** - Separated communication vs monitoring messages
- **Comprehensive Logging** - Multi-source log aggregation and filtering

### 🔧 **Developer Experience**
- **One-Command Deployment** - `docker-compose up` starts everything
- **Hot-Reload Development** - Changes reflected immediately
- **Comprehensive APIs** - REST and gRPC endpoints for all functionality
- **Multi-Environment Support** - Local, Docker, Kubernetes, AWS ECS
- **Third-Party Integration** - Extensible agent registration system

## 💻 Local Development

### Prerequisites
- Docker & Docker Compose
- Go 1.21+ (for local development)
- Python 3.10+ (for agent development)
- Node.js 18+ (for UI development)

### Environment Setup

1. **Clone Repository**
```bash
git clone <repository-url>
cd SLIM-Control-Plane
```

2. **Start Infrastructure**
```bash
# Start all services
docker-compose up --build

# Or start individual components
docker-compose up slim-control-plane    # Core control plane
docker-compose up slim-worldmap         # AWS visualization  
docker-compose up slim-ui-default       # Web dashboard
```

3. **Verify Services**
```bash
# Health checks
curl http://localhost:8080/api/health         # Control Plane
curl http://localhost:8081/health             # World Map
curl http://localhost:3000                    # Dashboard
```

### Development Workflow

#### Backend Development (Go)
```bash
cd control-plane
go mod tidy
go run main.go                 # Local development
go test ./...                  # Run tests
```

#### Agent Development (Python)
```bash
cd pa-slim-agents
python -m venv venv
source venv/bin/activate
pip install -r requirements.txt

# Run sample agents
cd agentic_agents
python question_agent_local.py    # Question agent with CPU monitoring
python answer_agent_local.py      # Answer agent with CPU monitoring
python demo_third_party_node.py   # Third-party integration example
```

#### Frontend Development (JavaScript)
```bash
cd ui
npm install
npm run dev                    # Hot-reload development
npm run build                  # Production build
```

## ☁️ AWS Deployment

### ECS Deployment
```bash
# Build and push images
docker build -t your-registry/slim-control-plane:latest ./control-plane
docker build -t your-registry/slim-worldmap:latest ./worldmap-service  
docker build -t your-registry/slim-ui:latest ./ui

docker push your-registry/slim-control-plane:latest
docker push your-registry/slim-worldmap:latest
docker push your-registry/slim-ui:latest
```

### ECS Task Definition
```json
{
  "family": "slim-control-plane",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "1024",
  "memory": "2048",
  "containerDefinitions": [
    {
      "name": "control-plane",
      "image": "your-registry/slim-control-plane:latest",
      "portMappings": [
        {"containerPort": 8080, "protocol": "tcp"},
        {"containerPort": 50051, "protocol": "tcp"},
        {"containerPort": 50052, "protocol": "tcp"}
      ],
      "environment": [
        {"name": "AWS_REGION", "value": "us-west-2"},
        {"name": "AWS_ECS_CLUSTER_NAME", "value": "slim-agents-cluster"}
      ],
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/slim-control-plane",
          "awslogs-region": "us-west-2"
        }
      }
    }
  ]
}
```

### Load Balancer Configuration
```yaml
# Application Load Balancer
Resources:
  SlimALB:
    Type: AWS::ElasticLoadBalancingV2::LoadBalancer
    Properties:
      Type: application
      Scheme: internet-facing
      SecurityGroups: [!Ref SlimSecurityGroup]
      Subnets: [!Ref PublicSubnet1, !Ref PublicSubnet2]
      
  SlimTargetGroup:
    Type: AWS::ElasticLoadBalancingV2::TargetGroup
    Properties:
      Port: 8080
      Protocol: HTTP
      TargetType: ip
      VpcId: !Ref VPC
      HealthCheckPath: /api/health
```

## 🔧 SLIM Server Requirements

### Understanding the Foundation

**IMPORTANT**: The SLIM Server (`slim:latest`) is the foundational data plane that must be running before agents can communicate. Our setup includes:

1. **SLIM Server Container** - The core messaging infrastructure (ports 46357/46358)
2. **Control Plane** - Management layer built on top (ports 50051/50052/8080)
3. **Agents** - Connect to both SLIM Server (messaging) and Control Plane (monitoring)

### SLIM Server Configuration
```yaml
# In docker-compose.yml
slim-data-plane:
  image: slim:latest                    # Core SLIM Server from ECR
  ports:
    - "46357:46357"                     # PubSub API
    - "46358:46358"                     # Controller API  
  command: ["/slim", "--config", "/config/config.yaml"]
  volumes:
    - ./config/slim-node-config.yaml:/config/config.yaml:ro
  healthcheck:
    test: ["CMD-SHELL", "wget --no-verbose --tries=1 --spider http://localhost:46358/health || exit 1"]
    interval: 30s
```

### How Components Interact
```
Agents → SLIM Server (Data Plane)
├── Port 46357: PubSub API (message publishing/subscribing)
├── Port 46358: Controller API (registration, discovery, routing)
└── Protocol: SLIM native protocol

Agents → Control Plane (Management)  
├── Port 50052: Southbound gRPC (registration, CPU monitoring)
├── Port 8080: HTTP API (REST registration, health checks)
└── Protocol: gRPC + HTTP REST

Control Plane → SLIM Server
├── Port 46358: Query agent discovery and topology
└── Purpose: Management layer reads from foundational data plane
```

**📖 For detailed agent dependencies, see [SLIM_AGENT_DEPENDENCIES.md](SLIM_AGENT_DEPENDENCIES.md)**

## 📡 API Documentation

### HTTP REST API (Port 8080)

#### Core Endpoints
```bash
# Health and Status
GET  /api/health              # Service health check
GET  /api/nodes               # List all registered agents
GET  /api/performance         # Real-time performance metrics
GET  /api/message-stats       # Communication statistics

# Agent Management  
POST /api/register-node       # Register new agent
GET  /api/worldmap           # AWS infrastructure data

# Monitoring
GET  /api/logs               # Infrastructure logs
GET  /api/control-plane-logs # Control plane logs
GET  /api/hybrid-logs        # Combined log sources
GET  /api/live-messages      # Real-time message feed
```

#### Example API Responses
```javascript
// GET /api/nodes
{
  "nodes": [
    {
      "id": "cisco/default/answer_agent_local",
      "cisco_id": "CSR-ANSWER_AGENT_LOCAL-001",
      "ip_address": "172.19.0.1", 
      "agent_type": "answer_agent",
      "status": "CONNECTED",
      "cpu_usage": 2.5,
      "message_count": 1,
      "last_activity": "2025-09-10T20:10:30Z"
    }
  ],
  "total": 1,
  "data_plane_nodes": 1,
  "aws_enabled": true,
  "architecture": "slim_standard"
}

// GET /api/performance
{
  "system": {
    "uptime": {
      "duration": "2h15m",
      "percentage": "99.9%",
      "status": "ACTIVE"
    },
    "throughput": {
      "value": "12.3",
      "unit": "msg/sec",
      "trend": "+active"
    }
  },
  "resources": {
    "cpu": {"percent": "15.2%", "status": "NORMAL"},
    "memory": {"percent": "34.1%", "used_mb": 256}
  }
}
```

### gRPC API (Ports 50051/50052)

#### Northbound API (50051) - Management
```protobuf
service NodeService {
  rpc ListNodes(NodeListRequest) returns (NodeListResponse);
  rpc RegisterNode(RegisterNodeRequest) returns (RegisterNodeResponse);
  rpc UpdateNode(UpdateNodeRequest) returns (UpdateNodeResponse);
}

service RegistrationService {
  rpc RegisterAgent(AgentRegistrationRequest) returns (AgentRegistrationResponse);
}
```

#### Southbound API (50052) - Agent Communication
```protobuf
service ControllerService {
  rpc OpenControlChannel(stream ControlMessage) returns (stream ControlMessage);
}

message ControlMessage {
  string message_id = 1;
  oneof payload {
    RegisterNodeRequest register_node_request = 2;
    Ack ack = 3;
    // CPU monitoring and activity stats handled separately
  }
}
```

## 🤖 Agent Development

### Python Agent Template
```python
# Example: my_agent.py
import asyncio
import psutil
from grpc_controller import register_node_with_grpc, send_activity_stats

class MyAgent:
    def __init__(self, agent_id, agent_type):
        self.agent_id = agent_id
        self.agent_type = agent_type
        
    def get_cpu_usage(self):
        """Get current CPU usage using psutil"""
        process = psutil.Process()
        return round(process.cpu_percent(interval=0.5), 2)
    
    async def run(self):
        # Register with Control Plane
        success = await register_node_with_grpc(
            self.agent_id, self.agent_type
        )
        
        if not success:
            print("❌ Failed to register with Control Plane")
            return
            
        print(f"✅ Agent {self.agent_id} registered successfully")
        
        # Background CPU monitoring
        async def cpu_monitoring():
            while True:
                cpu_usage = self.get_cpu_usage()
                await send_activity_stats(self.agent_id, cpu_usage)
                await asyncio.sleep(10)  # Report every 10 seconds
        
        # Start monitoring task
        cpu_task = asyncio.create_task(cpu_monitoring())
        
        try:
            # Your agent logic here
            while True:
                await self.process_messages()
                await asyncio.sleep(1)
        finally:
            cpu_task.cancel()

# Usage
if __name__ == "__main__":
    agent = MyAgent("cisco/my-org/my-agent", "custom_agent")
    asyncio.run(agent.run())
```

### Go Agent Template
```go
// Example: my_agent.go
package main

import (
    "context"
    "log"
    "time"
    
    "google.golang.org/grpc"
    controllerapi "github.com/agntcy/slim/control-plane/common/proto/controller/v1"
)

type MyAgent struct {
    nodeID   string
    agentType string
    conn     *grpc.ClientConn
    stream   controllerapi.ControllerService_OpenControlChannelClient
}

func (a *MyAgent) Connect() error {
    conn, err := grpc.Dial("localhost:50052", grpc.WithInsecure())
    if err != nil {
        return err
    }
    
    a.conn = conn
    client := controllerapi.NewControllerServiceClient(conn)
    
    stream, err := client.OpenControlChannel(context.Background())
    if err != nil {
        return err
    }
    
    a.stream = stream
    
    // Register with Control Plane
    regMsg := &controllerapi.ControlMessage{
        MessageId: uuid.New().String(),
        Payload: &controllerapi.ControlMessage_RegisterNodeRequest{
            RegisterNodeRequest: &controllerapi.RegisterNodeRequest{
                NodeId: a.nodeID,
            },
        },
    }
    
    return stream.Send(regMsg)
}

func (a *MyAgent) StartCPUMonitoring() {
    go func() {
        for {
            // Get CPU usage and send to Control Plane
            cpuUsage := getCPUUsage()
            a.sendActivityStats(cpuUsage)
            time.Sleep(10 * time.Second)
        }
    }()
}
```

## 🔍 Monitoring & Observability

### Dashboard Features

#### Main Dashboard (`http://localhost:3000`)
- **AWS Regions**: Live count from ECS clusters
- **Connected Nodes**: Real-time agent connections  
- **CPU Usage**: Average CPU with progress bar
- **Message Statistics**: Communication metrics (CPU reports separated)
- **AWS Status**: Integration health monitoring

#### Node Manager
- **Individual CPU Gauges**: Circular SVG indicators per agent
- **Enterprise Asset IDs**: Auto-assigned Cisco IDs
- **Connection Details**: IP addresses, endpoints, regions
- **Activity Tracking**: Last activity, message counts
- **Real-time Updates**: 5-second refresh cycles

#### World Map
- **AWS ECS Visualization**: Geographic service distribution
- **Green Flashing Nodes**: Active regions with subtle animation
- **Clickable Regions**: Detailed service information
- **Health Indicators**: Service status and availability

### Performance Monitoring
```bash
# Real-time metrics
curl http://localhost:8080/api/performance | jq

# CPU monitoring data
curl http://localhost:8080/api/message-stats | jq '.nodes[] | {id, cpu_usage}'

# System health
curl http://localhost:8080/api/health | jq
```

## 🛠️ Configuration

### Environment Variables
```bash
# Control Plane
AWS_REGION=us-west-2
AWS_ECS_CLUSTER_NAME=slim-agents-cluster
NB_API_LOG_LEVEL=info
SB_API_LOG_LEVEL=info
DATA_PLANE_URL=http://slim-data-plane:46358

# World Map Service
PORT=8081
SLIM_CONTROL_PLANE_URL=http://control-plane:8080

# UI Dashboard
CONTROL_PLANE_URL=http://control-plane:8080
WORLDMAP_API_URL=http://worldmap-service:8081
```

### Docker Configuration
```yaml
# docker-compose.yml - Core services
version: '3.8'
services:
  control-plane:
    build: ./control-plane
    ports: ["50051:50051", "50052:50052", "8080:8080"]
    environment: [AWS_REGION, AWS_ECS_CLUSTER_NAME]
    
  worldmap-service:
    build: ./worldmap-service
    ports: ["8081:8081"]
    
  ui:
    build: ./ui
    ports: ["3000:3000"]
```

## 🔐 Security

### Enterprise Asset Management
- **Auto-assigned Cisco IDs**: `CSR-AGENT_TYPE-001` format
- **IP Address Tracking**: Automatic detection from gRPC connections
- **Access Control**: gRPC-based authentication
- **Audit Logging**: Comprehensive request/response logging

### Network Security
```yaml
# Security Groups (AWS)
SecurityGroup:
  Type: AWS::EC2::SecurityGroup
  Properties:
    SecurityGroupIngress:
    - IpProtocol: tcp
      FromPort: 8080
      ToPort: 8080
      CidrIp: 10.0.0.0/8        # Internal only
    - IpProtocol: tcp  
      FromPort: 50051
      ToPort: 50052
      CidrIp: 10.0.0.0/8        # gRPC internal
```

## 📚 Advanced Topics

### Third-Party Integration
```python
# Custom organization integration
class ThirdPartyAgent:
    def __init__(self):
        # Custom cisco_id assignment
        self.cisco_id = "MYORG-CUSTOM-NODE-001"
        
    async def register(self):
        # HTTP registration for third-party systems
        response = await aiohttp.post("http://control-plane:8080/api/register-node", 
            json={
                "node_id": "myorg/agents/custom-agent",
                "cisco_id": self.cisco_id,
                "ip_address": "10.0.1.50", 
                "endpoints": ["tcp://10.0.1.50:46358"],
                "agent_type": "custom_agent",
                "region": "us-east-1"
            })
```

### Custom Metrics
```go
// Add custom metrics to Control Plane
type CustomMetrics struct {
    DatabaseConnections int     `json:"db_connections"`
    CacheHitRate       float64 `json:"cache_hit_rate"`
    QueueDepth         int     `json:"queue_depth"`
}

func (s *HTTPAPIServer) handleCustomMetrics(w http.ResponseWriter, r *http.Request) {
    metrics := CustomMetrics{
        DatabaseConnections: getDBConnectionCount(),
        CacheHitRate:       getCacheHitRate(),
        QueueDepth:         getQueueDepth(),
    }
    s.writeJSON(w, metrics)
}
```

## 🚀 Production Deployment

### High Availability Setup
```yaml
# HA Control Plane (3 replicas)
apiVersion: apps/v1
kind: Deployment
metadata:
  name: slim-control-plane-ha
spec:
  replicas: 3
  strategy:
    type: RollingUpdate
    rollingUpdate:
      maxUnavailable: 1
      maxSurge: 1
```

### Monitoring Stack
```yaml
# Prometheus monitoring
apiVersion: monitoring.coreos.com/v1
kind: ServiceMonitor
metadata:
  name: slim-control-plane
spec:
  selector:
    matchLabels:
      app: slim-control-plane
  endpoints:
  - port: http
    path: /metrics
    interval: 30s
```

## 🐛 Troubleshooting

### Common Issues

#### 1. Agent Connection Issues
```bash
# Check gRPC connectivity
grpcurl -plaintext localhost:50052 list
grpcurl -plaintext localhost:50051 controlplane.v1.NodeService/ListNodes

# Verify agent registration
curl http://localhost:8080/api/nodes | jq '.nodes[] | {id, status}'
```

#### 2. CPU Monitoring Not Working
```bash
# Check psutil installation
pip show psutil

# Verify CPU data in backend
curl http://localhost:8080/api/message-stats | jq '.nodes[] | {id, cpu_usage}'

# Check agent logs
docker logs slim-question-agent --tail 20
```

#### 3. AWS Integration Issues
```bash
# Check AWS credentials
aws sts get-caller-identity

# Verify ECS access
aws ecs list-clusters

# Test world map service
curl http://localhost:8081/api/worldmap | jq
```

## 📈 Performance Tuning

### Optimization Guidelines
- **CPU Monitoring Frequency**: Adjust from 10s to 30s for lower overhead
- **Message Buffer Sizes**: Increase for high-throughput scenarios
- **Connection Pooling**: Configure gRPC connection pools
- **Log Retention**: Set appropriate log rotation policies

### Scaling Configuration
```yaml
# Horizontal Pod Autoscaler
apiVersion: autoscaling/v2
kind: HorizontalPodAutoscaler
metadata:
  name: slim-control-plane-hpa
spec:
  scaleTargetRef:
    apiVersion: apps/v1
    kind: Deployment
    name: slim-control-plane
  minReplicas: 2
  maxReplicas: 10
  metrics:
  - type: Resource
    resource:
      name: cpu
      target:
        type: Utilization
        averageUtilization: 70
```

## 🤝 Contributing

### Development Setup
1. Fork the repository
2. Create feature branch: `git checkout -b feature/amazing-feature`
3. Run tests: `make test`
4. Commit changes: `git commit -m 'Add amazing feature'`
5. Push branch: `git push origin feature/amazing-feature`
6. Open Pull Request

### Code Standards
- **Go**: Follow `gofmt` and `golint` standards
- **Python**: Follow PEP 8 with `black` formatting
- **JavaScript**: Use ESLint with Prettier
- **Docker**: Multi-stage builds for optimization

## 📜 License

This project is licensed under the Apache License 2.0 - see the [LICENSE](LICENSE) file for details.

## 🔗 Links

- [Architecture Deep Dive](docs/ARCHITECTURE.md)
- [API Reference](docs/API.md)
- [Deployment Guide](docs/DEPLOYMENT.md)
- [Agent Development Guide](docs/AGENTS.md)
- [Monitoring Guide](docs/MONITORING.md)

---

**SLIM Control Plane** - Built for enterprise-scale distributed agent management with real-time monitoring and comprehensive AWS integration.