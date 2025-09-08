# SLIM Control Plane with Integrated Dashboard

This is the complete SLIM control plane with an integrated operational dashboard for monitoring distributed SLIM infrastructure across AWS regions.

## 🚀 Complete Stack Overview

Since this is part of the `pa-slim-agents` ecosystem, users have access to:

### 🎯 **Control Plane** (This Directory)
- SLIM federation coordinator
- Node registration and management
- Route management and message coordination
- HTTP API (port 8080) and gRPC API (port 50051)

### 🤖 **Data Plane** (From pa-slim-agents)
- Question agents (process incoming queries)
- Answer agents (provide AI-powered responses)
- SLIM protocol communication between agents
- AWS ECS deployment configurations

### 📊 **Dashboard** (Newly Added)
- **`ui/`** - Web dashboard for operational monitoring
- **`dashboard-backend/`** - Go API server correlating control plane + AWS data

## 🚀 Quick Start (Complete Stack)

### Step 1: Start SLIM Control Plane
```bash
# Start the control plane (your existing workflow)
./start-control-plane.sh
# This starts on ports 8080 (HTTP) and 50051 (gRPC)
```

### Step 2: Deploy SLIM Agents (Data Plane)
```bash
# Deploy question and answer agents to AWS ECS
# (Use your existing pa-slim-agents deployment process)

# Or run agents locally for development:
cd ../data-plane
go run cmd/question-agent/main.go &
go run cmd/answer-agent/main.go &
```

### Step 3: Start Dashboard
```bash
# Start dashboard backend
cd dashboard-backend
PORT=8081 go run main.go &

# Serve dashboard UI  
cd ui
python3 -m http.server 8082 &

# Open dashboard
open http://localhost:8082
```

Now you have the complete stack:
- **Control Plane**: localhost:8080 (management)
- **Dashboard Backend**: localhost:8081 (monitoring API)
- **Dashboard UI**: localhost:8082 (visualization)
- **SLIM Agents**: Running on AWS ECS or locally

## 🏗 Architecture Integration

```
┌─────────────────┐    HTTP     ┌──────────────────┐    
│ Dashboard UI    │ ──────────▶ │ Dashboard Backend│ ──┐
│ (Port 8082)     │             │ (Port 8081)      │   │
└─────────────────┘             └──────────────────┘   │
                                                       │
┌─────────────────┐    HTTP     ┌──────────────────┐   │    HTTP
│ slimctl CLI     │ ──────────▶ │ SLIM Control     │ ◀─┘ ──────────▶
│                 │             │ Plane            │               │
└─────────────────┘             │ (Port 8080/50051)│               │
                                └──────────────────┘               │
                                         │                         │
                                         │ SLIM Protocol           │
                                         ▼                         ▼
                                ┌─────────────────────┐    ┌─────────────────────┐
                                │ Question Agents     │    │   AWS ECS API       │
                                │ Answer Agents       │    │ (slim-agents-cluster)│
                                │ (Data Plane)        │    │                     │
                                └─────────────────────┘    └─────────────────────┘
```

## 📊 What the Dashboard Shows

### 🌍 **Global Infrastructure View**
- **Real AWS ECS services** from your `slim-agents-cluster`
- **SLIM protocol nodes** registered with the control plane
- **Geographic distribution** across us-west-2, us-east-1 regions
- **Service correlation** linking AWS deployments to SLIM nodes

### 📈 **Live Operational Data**
- **200+ real logs** from the actual control plane
- **AWS service discovery** showing running question/answer agents
- **Performance metrics** including latency and throughput
- **Cost optimization** insights and resource utilization

### 🔍 **Integration Monitoring**
- **Control plane health** and federation status
- **Agent connectivity** showing which agents are online
- **Message routing** visualization and route management
- **Real-time debugging** for protocol and infrastructure issues

## 🔧 Configuration for pa-slim-agents Environment

### Environment-Specific Configuration

#### Development (Local)
```bash
# Control plane
export CONTROL_PLANE_PORT=8080
export GRPC_PORT=50051

# Dashboard
export DASHBOARD_PORT=8081
export SLIM_CONTROL_PLANE_URL="http://localhost:8080"
export AWS_REGION="us-west-2" 
export AWS_ECS_CLUSTER="slim-agents-cluster"
```

#### Production (AWS)
```bash
# Control plane (your existing setup)
export CONTROL_PLANE_PORT=8080
export GRPC_PORT=50051

# Dashboard connects to your production control plane
export DASHBOARD_PORT=8081
export SLIM_CONTROL_PLANE_URL="http://18.246.241.201:8080"
export SLIM_GRPC_ENDPOINT="18.246.241.201:50051"
export AWS_REGION="us-west-2"
export AWS_ECS_CLUSTER="slim-agents-cluster"
```

## 🚀 Deployment with Existing pa-slim-agents Infrastructure

### Option 1: Add Dashboard to Existing ECS Task
Extend your existing control plane ECS task to include the dashboard:

```json
{
  "containerDefinitions": [
    {
      "name": "slim-control-plane",
      "image": "your-control-plane-image",
      "portMappings": [
        {"containerPort": 8080},
        {"containerPort": 50051}
      ]
    },
    {
      "name": "slim-dashboard",
      "image": "your-dashboard-image", 
      "portMappings": [{"containerPort": 8081}],
      "environment": [
        {"name": "SLIM_CONTROL_PLANE_URL", "value": "http://localhost:8080"},
        {"name": "AWS_ECS_CLUSTER", "value": "slim-agents-cluster"}
      ]
    }
  ]
}
```

### Option 2: Separate Dashboard Service
Deploy dashboard as separate ECS service that connects to your existing infrastructure.

### Option 3: Local Dashboard + Production Control Plane
Run dashboard locally but connect to your production control plane and AWS resources.

## 📁 Integration with pa-slim-agents

This setup integrates perfectly with your existing pa-slim-agents repository:

```
pa-slim-agents/
├── data-plane/              # Your existing SLIM agents
│   ├── question-agent/      # Processes incoming queries
│   ├── answer-agent/        # Provides AI responses
│   └── aws/                 # ECS deployment configs
├── control-plane/           # This directory (enhanced)
│   ├── control-plane/       # Your existing control plane
│   ├── ui/                  # 🆕 Dashboard UI
│   ├── dashboard-backend/   # 🆕 Dashboard API
│   └── slimctl/            # Your existing CLI
└── infrastructure/          # Your existing AWS configs
```

## 🧪 Testing with Real Data

Users with access to pa-slim-agents can test with real data:

### Complete Local Stack
```bash
# 1. Start control plane
./start-control-plane.sh

# 2. Start local agents (from data-plane directory)
cd ../data-plane
go run cmd/question-agent/main.go --control-plane localhost:50051 &
go run cmd/answer-agent/main.go --control-plane localhost:50051 &

# 3. Start dashboard
cd ../control-plane/dashboard-backend
PORT=8081 go run main.go &
cd ../ui && python3 -m http.server 8082 &

# 4. Generate test traffic
curl -X POST http://localhost:46358/api/ask -d '{"question": "What is SLIM?"}'
```

### Production Monitoring
```bash
# Connect dashboard to your live infrastructure
export SLIM_CONTROL_PLANE_URL="http://18.246.241.201:8080"
export AWS_ECS_CLUSTER="slim-agents-cluster"
cd dashboard-backend && go run main.go
```

## 📚 Documentation Structure

For a complete repository, I recommend:

- **README.md** (this file) - Overview and quick start
- **docs/COMPLETE-SETUP.md** - End-to-end deployment with pa-slim-agents
- **docs/DASHBOARD-GUIDE.md** - How to use the dashboard features
- **docs/INTEGRATION.md** - How dashboard integrates with SLIM agents
- **docs/AWS-CONFIGURATION.md** - AWS-specific setup and permissions

This makes the control-plane directory a complete operational package that enhances your existing SLIM infrastructure without disrupting it!