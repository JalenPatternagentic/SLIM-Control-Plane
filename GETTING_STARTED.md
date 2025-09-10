# Getting Started with SLIM Control Plane

## 🎯 **What You'll Build**

A complete enterprise-grade SLIM infrastructure with:
- **Real-time agent monitoring** with live CPU dashboards
- **AWS geographic visualization** showing distributed infrastructure  
- **Enterprise asset management** with automatic Cisco ID assignment
- **Professional monitoring dashboards** accessible via web browser

## ⚡ **Quick Start (5 Minutes)**

### **1. Prerequisites Check**
```bash
# Verify you have these installed
docker --version        # Docker 20.10+
docker-compose --version # Docker Compose 2.0+
python3 --version       # Python 3.10+
```

### **2. Clone and Start**
```bash
# Clone the repository
git clone <repository-url>
cd SLIM-Control-Plane

# Start the complete system
docker-compose up --build
```

### **3. Verify System Running**
```bash
# Check all services are healthy (wait 30-60 seconds)
curl http://localhost:8080/api/health    # Control Plane ✅
curl http://localhost:8081/health        # World Map ✅  
curl http://localhost:3000               # Dashboard ✅
```

### **4. Access Dashboards**
Open these URLs in your browser:
- **Main Dashboard**: http://localhost:3000
- **AWS World Map**: http://localhost:8081  
- **API Health**: http://localhost:8080/api/health

---

## 🤖 **Add Live Agents (See Real Data)**

### **Start Sample Agents**
```bash
# Terminal 1: Start question agent
cd pa-slim-agents/agentic_agents
python question_agent_local.py

# Terminal 2: Start answer agent  
cd pa-slim-agents/agentic_agents
python answer_agent_local.py
```

### **Watch Live Monitoring**
- Refresh http://localhost:3000 
- See agents appear with live CPU usage
- Watch real-time performance metrics
- Observe AWS status indicators

---

## 📋 **Step-by-Step Setup Guide**

### **Step 1: Environment Preparation**

#### **Install Docker (if needed)**
```bash
# Ubuntu/Debian
sudo apt-get update
sudo apt-get install docker.io docker-compose-plugin

# macOS  
brew install docker docker-compose

# Windows
# Download Docker Desktop from docker.com
```

#### **Install Python Dependencies (for agents)**
```bash
cd pa-slim-agents
python -m venv venv
source venv/bin/activate  # Linux/Mac
# or: venv\Scripts\activate  # Windows

pip install -r requirements.txt
```

### **Step 2: System Architecture Understanding**

#### **What Gets Started:**
```
docker-compose up --build starts:

┌─ SLIM Data Plane (slim:latest)
│  ├─ Port 46357: PubSub API (agent messaging)
│  └─ Port 46358: Controller API (agent registration)
│
├─ Control Plane (Go application)
│  ├─ Port 50051: Northbound gRPC (management)
│  ├─ Port 50052: Southbound gRPC (agent connections)
│  └─ Port 8080: HTTP API (dashboard data)
│
├─ World Map Service (Node.js)
│  └─ Port 8081: AWS visualization
│
└─ UI Dashboard (Static web server)
   └─ Port 3000: Web interface
```

#### **How Data Flows:**
```
Agents → SLIM Data Plane (messaging) + Control Plane (monitoring)
         ↓
Control Plane → Collects data → Serves to Dashboard
         ↓
Dashboard → Shows real-time metrics to users
```

### **Step 3: Configuration Overview**

#### **Key Configuration Files:**
- **`docker-compose.yml`** - Infrastructure orchestration
- **`config/slim-node-config.yaml`** - SLIM Data Plane settings
- **`control-plane/config/config.yaml`** - Control Plane settings

#### **Environment Variables:**
```bash
# AWS Integration (optional)
AWS_REGION=us-west-2
AWS_ECS_CLUSTER_NAME=your-cluster-name

# Development vs Production
ENVIRONMENT=development  # or 'production'
LOG_LEVEL=info          # debug, info, warn, error
```

### **Step 4: Agent Development Basics**

#### **Minimal Agent Requirements:**
```bash
# For basic SLIM functionality
pip install slim_bindings

# For enhanced monitoring (recommended)
pip install slim_bindings grpcio psutil aiohttp
```

#### **Create Your First Agent:**
```python
# my_first_agent.py
import asyncio
import psutil
import os
from grpc_controller import register_node_with_grpc, send_activity_stats

async def main():
    agent_id = "cisco/myorg/first-agent"
    
    # Register with Control Plane
    await register_node_with_grpc(agent_id, "demo_agent")
    print(f"✅ {agent_id} registered")
    
    # Run with CPU monitoring
    while True:
        cpu = round(psutil.Process().cpu_percent(interval=0.5), 2)
        await send_activity_stats(agent_id, cpu)
        print(f"Agent running - CPU: {cpu}%")
        await asyncio.sleep(10)

if __name__ == "__main__":
    asyncio.run(main())
```

### **Step 5: Verification Checklist**

#### **System Health Check:**
```bash
# 1. All containers running
docker-compose ps

# 2. All services healthy
curl http://localhost:8080/api/health | jq
curl http://localhost:8081/health | jq  
curl http://localhost:3000

# 3. SLIM Data Plane accessible
curl http://localhost:46358/health  # May return 404 but connection works

# 4. Agent registration working
curl http://localhost:8080/api/nodes | jq
```

#### **Expected Results:**
- ✅ 4 containers running (control-plane, worldmap-service, ui, slim-data-plane)
- ✅ All health endpoints return 200 OK
- ✅ Dashboard loads without errors
- ✅ Agents appear in node list after registration

---

## 🎯 **What You Should See**

### **Main Dashboard (localhost:3000)**
- **System Overview**: Uptime, AWS regions, connected nodes
- **Performance Metrics**: CPU usage, message throughput  
- **Node Manager**: Individual agent CPU gauges
- **Real-time Updates**: Data refreshes every 5 seconds

### **AWS World Map (localhost:8081)**
- **Geographic View**: World map with AWS regions
- **Green Indicators**: Active regions with subtle animation
- **Service Health**: ECS cluster status and availability

### **Agent Behavior**
- **Automatic Registration**: Agents appear in dashboard immediately
- **CPU Monitoring**: Real-time CPU usage in circular gauges
- **Cisco ID Assignment**: Auto-generated enterprise asset IDs
- **Status Tracking**: Connection status and last activity timestamps

---

## 🚨 **Common First-Time Issues**

### **"Containers Won't Start"**
```bash
# Solution: Clean Docker state
docker-compose down -v
docker system prune -f
docker-compose up --build
```

### **"Agents Can't Connect"**
```bash
# Solution: Verify network connectivity
docker network ls | grep slim
docker exec -it slim-control-plane-control-plane-1 ping slim-data-plane
```

### **"Dashboard Shows No Data"**
```bash
# Solution: Start agents and wait 30 seconds
cd pa-slim-agents/agentic_agents
python question_agent_local.py &
python answer_agent_local.py &

# Check if agents registered
curl http://localhost:8080/api/nodes | jq '.nodes | length'
```

### **"CPU Monitoring Not Working"**
```bash
# Solution: Install psutil in agent environment
pip install psutil

# Verify psutil works
python -c "import psutil; print(f'CPU: {psutil.cpu_percent()}%')"
```

---

## 📚 **Next Steps**

### **Learn More:**
- **[Architecture Overview](docs/ARCHITECTURE.md)** - Understanding system design
- **[API Reference](docs/API_REFERENCE.md)** - Complete API documentation  
- **[Development Guide](docs/DEVELOPMENT.md)** - Building custom agents
- **[Deployment Guide](docs/DEPLOYMENT.md)** - AWS and production deployment

### **Try These Examples:**
- **[Agent Examples](docs/examples/)** - Different agent patterns
- **[Integration Examples](docs/examples/)** - Third-party system integration
- **[Custom Monitoring](docs/examples/)** - Adding custom metrics

### **Production Deployment:**
- **[AWS ECS Deployment](docs/deployment/AWS_ECS.md)** - Enterprise cloud deployment
- **[Local Production](docs/deployment/LOCAL_PRODUCTION.md)** - Production-like local setup
- **[Security Configuration](docs/deployment/SECURITY.md)** - Security best practices

---

## ✅ **Success Criteria**

You've successfully set up SLIM Control Plane when:

1. ✅ `docker-compose ps` shows 4 healthy containers
2. ✅ http://localhost:3000 shows dashboard with system metrics
3. ✅ http://localhost:8081 shows AWS world map
4. ✅ Starting Python agents makes them appear in the dashboard
5. ✅ Agent CPU usage displays in real-time circular gauges
6. ✅ System uptime and performance metrics are live

**Welcome to enterprise-grade SLIM infrastructure management!**