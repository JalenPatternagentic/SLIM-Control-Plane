# SLIM Agent Dependencies & Development Guide

This guide covers everything needed to develop and deploy SLIM agents with CPU monitoring and Control Plane integration.

## 🛠️ Core Dependencies

### Python Agents (Recommended)

#### Required Packages
```bash
pip install grpcio==1.74.0          # gRPC communication with Control Plane
pip install grpcio-tools==1.74.0    # Protocol buffer compilation tools
pip install psutil==7.0.0           # CPU monitoring and system metrics
pip install asyncio                  # Async/await support for concurrent operations
pip install aiohttp==3.12.15        # HTTP client for REST API registration
```

#### Optional Packages
```bash
pip install openai==1.106.1         # For AI-powered agents (OpenAI/Claude integration)
pip install python-dotenv==1.1.1    # Environment variable management
pip install requests==2.32.5        # Alternative HTTP client
pip install protobuf==6.32.0        # Protocol buffer runtime
```

#### SLIM-Specific Dependencies
```bash
pip install slim_bindings==0.4.1    # SLIM protocol bindings (if using SLIM messaging)
```

### Go Agents (Alternative)

#### Required Modules
```go
// go.mod
module my-slim-agent

go 1.21

require (
    google.golang.org/grpc v1.74.0
    google.golang.org/protobuf v1.32.0
    github.com/shirou/gopsutil/v3 v3.24.1  // CPU monitoring
    github.com/google/uuid v1.6.0         // UUID generation
)
```

## 📦 Installation Methods

### Method 1: Virtual Environment (Recommended)
```bash
# Create isolated environment
python3 -m venv slim-agent-env
source slim-agent-env/bin/activate

# Install all dependencies
pip install grpcio grpcio-tools psutil aiohttp openai

# Verify installation
python -c "import grpc, psutil, aiohttp; print('✅ All dependencies installed')"
```

### Method 2: Requirements File
```bash
# Create requirements.txt
cat > requirements.txt << EOF
grpcio==1.74.0
grpcio-tools==1.74.0
psutil==7.0.0
aiohttp==3.12.15
asyncio
openai==1.106.1
python-dotenv==1.1.1
slim_bindings==0.4.1
EOF

# Install from file
pip install -r requirements.txt
```

### Method 3: Docker Agent Development
```dockerfile
# Dockerfile for SLIM agent
FROM python:3.11-slim

# Install system dependencies
RUN apt-get update && apt-get install -y \
    gcc \
    && rm -rf /var/lib/apt/lists/*

# Install Python dependencies
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Copy agent code
COPY . /app
WORKDIR /app

# Set environment
ENV SLIM_CONTROL_PLANE_HOST=control-plane
ENV SLIM_CONTROL_PLANE_PORT=50052
ENV SLIM_DATA_PLANE_HOST=slim-data-plane  
ENV SLIM_DATA_PLANE_PORT=46358

CMD ["python", "my_agent.py"]
```

## 🏗️ Agent Architecture Requirements

### 1. **Dual Connectivity Model**
SLIM agents connect to both layers of the architecture:

```python
class SlimAgent:
    def __init__(self):
        # SLIM Server connection (Data Plane) - Core messaging
        self.slim_server_host = "localhost:46358"     # Message routing
        self.slim_pubsub_host = "localhost:46357"     # PubSub operations
        
        # Control Plane connection - Management & monitoring  
        self.control_plane_host = "localhost:50052"   # Agent registration
        self.control_plane_api = "localhost:8080"     # HTTP registration
```

### 2. **Required Integration Points**

#### gRPC Control Plane Registration
```python
from grpc_controller import register_node_with_grpc, send_activity_stats

async def register_with_control_plane(agent_id, agent_type):
    """Register with SLIM Control Plane for monitoring"""
    success = await register_node_with_grpc(agent_id, agent_type)
    return success
```

#### SLIM Server Messaging (via slim_bindings)
```python
import slim_bindings

def connect_to_slim_server():
    """Connect to SLIM Server for message routing"""
    # Connect to SLIM data plane for actual message passing
    connection = slim_bindings.connect("localhost:46358")
    return connection
```

#### CPU Monitoring Integration
```python
import psutil
import asyncio

def get_agent_cpu_usage():
    """Get current agent CPU usage for Control Plane monitoring"""
    try:
        process = psutil.Process(os.getpid())
        return round(process.cpu_percent(interval=0.5), 2)
    except Exception:
        return 0.0

async def periodic_cpu_reporting(agent_id):
    """Report CPU usage to Control Plane every 10 seconds"""
    while True:
        cpu_usage = get_agent_cpu_usage()
        await send_activity_stats(agent_id, cpu_usage)
        await asyncio.sleep(10)
```

## 🚀 Complete Agent Template

### Minimal SLIM Agent
```python
#!/usr/bin/env python3
"""
Minimal SLIM Agent with Control Plane integration and CPU monitoring
"""
import asyncio
import os
import psutil
from grpc_controller import register_node_with_grpc, send_activity_stats

class MinimalSlimAgent:
    def __init__(self, agent_id, agent_type="custom_agent"):
        self.agent_id = agent_id
        self.agent_type = agent_type
        self.running = False
        
    def get_cpu_usage(self):
        """Get current CPU usage"""
        try:
            process = psutil.Process(os.getpid())
            return round(process.cpu_percent(interval=0.5), 2)
        except Exception as e:
            print(f"⚠️ CPU monitoring error: {e}")
            return 0.0
    
    async def register_with_control_plane(self):
        """Register with SLIM Control Plane"""
        print(f"🔗 Registering {self.agent_id} with Control Plane...")
        success = await register_node_with_grpc(self.agent_id, self.agent_type)
        
        if success:
            print(f"✅ {self.agent_id} registered successfully")
            return True
        else:
            print(f"❌ Failed to register {self.agent_id}")
            return False
    
    async def cpu_monitoring_task(self):
        """Background CPU monitoring for Control Plane"""
        while self.running:
            try:
                cpu_usage = self.get_cpu_usage()
                await send_activity_stats(self.agent_id, cpu_usage)
                print(f"📊 CPU Report: {cpu_usage}%")
                await asyncio.sleep(10)  # Report every 10 seconds
            except Exception as e:
                print(f"⚠️ CPU reporting error: {e}")
                await asyncio.sleep(10)
    
    async def agent_logic(self):
        """Your custom agent logic goes here"""
        while self.running:
            # TODO: Implement your agent's core functionality
            # Example: process messages, make decisions, etc.
            print(f"💭 {self.agent_id}: Processing tasks...")
            await asyncio.sleep(5)
    
    async def run(self):
        """Main agent execution"""
        # Register with Control Plane
        if not await self.register_with_control_plane():
            return
        
        self.running = True
        
        # Start background tasks
        cpu_task = asyncio.create_task(self.cpu_monitoring_task())
        logic_task = asyncio.create_task(self.agent_logic())
        
        try:
            print(f"🚀 {self.agent_id} running...")
            await asyncio.gather(cpu_task, logic_task)
        except KeyboardInterrupt:
            print(f"🛑 {self.agent_id} shutting down...")
        finally:
            self.running = False
            cpu_task.cancel()
            logic_task.cancel()

# Usage
if __name__ == "__main__":
    # Create and run agent
    agent = MinimalSlimAgent("cisco/myorg/my-agent", "custom_agent")
    asyncio.run(agent.run())
```

### Advanced SLIM Agent with Message Routing
```python
#!/usr/bin/env python3
"""
Advanced SLIM Agent with SLIM Server messaging and Control Plane monitoring
"""
import asyncio
import slim_bindings
from minimal_agent import MinimalSlimAgent

class AdvancedSlimAgent(MinimalSlimAgent):
    def __init__(self, agent_id, agent_type="advanced_agent"):
        super().__init__(agent_id, agent_type)
        self.slim_connection = None
        
    async def connect_to_slim_server(self):
        """Connect to SLIM Server for message routing"""
        try:
            # Connect to SLIM data plane (ports 46357/46358)
            self.slim_connection = slim_bindings.connect("localhost:46358")
            print("✅ Connected to SLIM Server for message routing")
            return True
        except Exception as e:
            print(f"❌ Failed to connect to SLIM Server: {e}")
            return False
    
    async def send_message(self, destination_id, message_content):
        """Send message via SLIM Server"""
        if not self.slim_connection:
            print("❌ No SLIM Server connection")
            return False
            
        try:
            # Use SLIM protocol for message routing
            result = self.slim_connection.send_message(destination_id, message_content)
            print(f"📤 Message sent to {destination_id}: {message_content[:50]}...")
            return result
        except Exception as e:
            print(f"❌ Message send failed: {e}")
            return False
    
    async def agent_logic(self):
        """Enhanced agent logic with messaging"""
        # Connect to SLIM Server
        if not await self.connect_to_slim_server():
            print("❌ Cannot start agent without SLIM Server connection")
            return
            
        while self.running:
            # Example: Send periodic messages to other agents
            await self.send_message("cisco/default/answer_agent", "Health check")
            
            # TODO: Implement your messaging logic
            await asyncio.sleep(30)

# Usage
if __name__ == "__main__":
    agent = AdvancedSlimAgent("cisco/myorg/advanced-agent", "advanced_agent")
    asyncio.run(agent.run())
```

## 🔧 Environment Configuration

### Environment Variables
```bash
# SLIM Server (Data Plane) Connection
SLIM_DATA_PLANE_HOST=localhost          # SLIM Server host
SLIM_DATA_PLANE_PORT=46358              # SLIM Controller API port
SLIM_PUBSUB_PORT=46357                  # SLIM PubSub API port

# Control Plane Connection
SLIM_CONTROL_PLANE_HOST=localhost       # Control Plane host
SLIM_CONTROL_PLANE_PORT=50052           # Southbound gRPC port
SLIM_CONTROL_PLANE_HTTP=8080            # HTTP API port

# Agent Configuration
AGENT_ID=cisco/myorg/my-agent           # Unique agent identifier
AGENT_TYPE=custom_agent                 # Agent type classification
AGENT_REGION=us-west-2                  # Geographic region
CPU_REPORT_INTERVAL=10                  # CPU monitoring frequency (seconds)

# Optional: AI Integration
OPENAI_API_KEY=your-openai-key          # For AI-powered agents
ANTHROPIC_API_KEY=your-anthropic-key    # For Claude integration
```

### .env File Template
```bash
# Copy to .env in your agent directory
SLIM_DATA_PLANE_HOST=localhost
SLIM_DATA_PLANE_PORT=46358
SLIM_CONTROL_PLANE_HOST=localhost
SLIM_CONTROL_PLANE_PORT=50052
AGENT_ID=cisco/myorg/my-agent
AGENT_TYPE=custom_agent
AGENT_REGION=us-west-2
CPU_REPORT_INTERVAL=10
```

## 🐳 Docker Agent Development

### Agent Dockerfile
```dockerfile
FROM python:3.11-slim

# Install system dependencies for psutil and gRPC
RUN apt-get update && apt-get install -y \
    gcc \
    g++ \
    && rm -rf /var/lib/apt/lists/*

# Set working directory
WORKDIR /app

# Copy requirements first (Docker layer caching)
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Copy agent code
COPY . .

# Environment defaults
ENV SLIM_CONTROL_PLANE_HOST=control-plane
ENV SLIM_CONTROL_PLANE_PORT=50052
ENV SLIM_DATA_PLANE_HOST=slim-data-plane
ENV SLIM_DATA_PLANE_PORT=46358

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s \
  CMD python -c "import psutil; print('OK')" || exit 1

# Run agent
CMD ["python", "my_agent.py"]
```

### Docker Compose Integration
```yaml
# Add to docker-compose.yml
services:
  my-custom-agent:
    build:
      context: ./my-agent
      dockerfile: Dockerfile
    container_name: my-slim-agent
    environment:
      - SLIM_CONTROL_PLANE_HOST=control-plane
      - SLIM_CONTROL_PLANE_PORT=50052
      - SLIM_DATA_PLANE_HOST=slim-data-plane
      - SLIM_DATA_PLANE_PORT=46358
      - AGENT_ID=cisco/myorg/my-agent
      - AGENT_TYPE=custom_agent
    networks:
      - slim-network
    depends_on:
      - control-plane
      - slim-data-plane
    restart: unless-stopped
```

## 🔗 Required Network Architecture

### Connection Matrix
```
Agent → SLIM Server (Data Plane)
├── Port 46357: PubSub API (message publishing/subscribing)
├── Port 46358: Controller API (registration, discovery)
└── Protocol: SLIM native protocol

Agent → Control Plane (Management)  
├── Port 50052: Southbound gRPC (registration, CPU monitoring)
├── Port 8080: HTTP API (REST registration, health checks)
└── Protocol: gRPC + HTTP REST
```

### Network Requirements
- **Internal Network**: All components must be on same Docker network
- **DNS Resolution**: Agents must resolve `control-plane`, `slim-data-plane` hostnames
- **Port Accessibility**: Agents need access to all required ports
- **Bidirectional gRPC**: Control Plane maintains persistent connections to agents

## 🖥️ CPU Monitoring Implementation

### CPU Monitoring Standards
```python
import psutil
import os

def get_agent_cpu_usage():
    """Standard CPU monitoring for SLIM agents"""
    try:
        # Get current process CPU usage
        process = psutil.Process(os.getpid())
        cpu_percent = process.cpu_percent(interval=0.5)
        return round(cpu_percent, 2)
    except psutil.NoSuchProcess:
        return 0.0
    except Exception as e:
        print(f"⚠️ CPU monitoring error: {e}")
        return 0.0

def get_system_metrics():
    """Optional: Get broader system metrics"""
    try:
        return {
            "cpu_percent": psutil.cpu_percent(interval=1),
            "memory_percent": psutil.virtual_memory().percent,
            "disk_usage": psutil.disk_usage('/').percent,
            "network_io": psutil.net_io_counters()._asdict()
        }
    except Exception:
        return {}
```

### CPU Reporting Protocol
```python
async def send_cpu_stats(agent_id, cpu_usage):
    """Send CPU stats to Control Plane (separated from communication messages)"""
    try:
        # Use gRPC controller for CPU monitoring
        success = await send_activity_stats(agent_id, cpu_usage)
        if success:
            print(f"📊 CPU Report: {cpu_usage}% → Control Plane")
        return success
    except Exception as e:
        print(f"❌ CPU reporting failed: {e}")
        return False
```

## 🌐 Third-Party Integration

### HTTP Registration (No SLIM bindings required)
```python
import aiohttp
import json

async def register_third_party_agent(agent_info):
    """Register third-party agent via HTTP API"""
    registration_data = {
        "node_id": agent_info["id"],
        "cisco_id": "",  # Auto-assigned by Control Plane
        "ip_address": agent_info["ip"],
        "endpoints": agent_info["endpoints"],
        "agent_type": agent_info["type"],
        "region": agent_info["region"]
    }
    
    async with aiohttp.ClientSession() as session:
        async with session.post(
            "http://localhost:8080/api/register-node",
            json=registration_data
        ) as response:
            if response.status == 200:
                result = await response.json()
                print(f"✅ Registered: {result['cisco_id']}")
                return result
            else:
                print(f"❌ Registration failed: {response.status}")
                return None
```

### Enterprise Asset Management
```python
def generate_enterprise_cisco_id(org, agent_type, instance_id):
    """Generate enterprise-compatible Cisco ID"""
    # Format: ORG-TYPE-INSTANCE
    return f"{org.upper()}-{agent_type.upper()}-{instance_id:03d}"

# Example usage
cisco_id = generate_enterprise_cisco_id("ACME", "MONITOR", 1)
# Result: "ACME-MONITOR-001"
```

## 🔍 Development Debugging

### Connection Testing
```python
async def test_connectivity():
    """Test all required connections"""
    tests = []
    
    # Test Control Plane HTTP API
    try:
        async with aiohttp.ClientSession() as session:
            async with session.get("http://localhost:8080/api/health") as resp:
                tests.append(f"✅ Control Plane HTTP: {resp.status}")
    except Exception as e:
        tests.append(f"❌ Control Plane HTTP: {e}")
    
    # Test gRPC registration
    try:
        success = await register_node_with_grpc("test-agent", "test")
        tests.append(f"✅ gRPC Registration: {success}")
    except Exception as e:
        tests.append(f"❌ gRPC Registration: {e}")
    
    # Test CPU monitoring
    try:
        cpu = get_agent_cpu_usage()
        tests.append(f"✅ CPU Monitoring: {cpu}%")
    except Exception as e:
        tests.append(f"❌ CPU Monitoring: {e}")
    
    print("\n🔍 Connectivity Test Results:")
    for test in tests:
        print(f"  {test}")
```

### Common Issues & Solutions

#### 1. **"No module named 'grpc'"**
```bash
# Solution: Install gRPC
pip install grpcio grpcio-tools
```

#### 2. **"No module named 'psutil'"**  
```bash
# Solution: Install psutil
pip install psutil

# On some systems, you may need:
sudo apt-get install python3-dev
pip install psutil
```

#### 3. **"No module named 'slim_bindings'"**
```bash
# Solution: Use agents from pa-slim-agents directory
cd pa-slim-agents/agentic_agents
source .venv/bin/activate  # Use existing environment
python my_agent.py
```

#### 4. **"Connection refused" errors**
```bash
# Solution: Verify SLIM infrastructure is running
docker-compose ps  # Check all containers running
curl http://localhost:8080/api/health  # Test Control Plane
curl http://localhost:46358/health     # Test SLIM Server
```

## 📚 Additional Resources

### Protocol Documentation
- **SLIM Protocol**: See `proto/` directory for protocol definitions
- **gRPC Services**: Control Plane API definitions in `proto/controlplane/v1/`
- **HTTP API**: OpenAPI specification in `docs/api.yaml`

### Example Agents
- **Question Agent**: `pa-slim-agents/agentic_agents/question_agent_local.py`
- **Answer Agent**: `pa-slim-agents/agentic_agents/answer_agent_local.py`  
- **Demo Agent**: `pa-slim-agents/agentic_agents/demo_third_party_node.py`
- **Test Agent**: `pa-slim-agents/agentic_agents/test_agent_local.py`

### Development Tools
```bash
# Protocol compilation
protoc --python_out=. --grpc_python_out=. proto/controlplane/v1/*.proto

# gRPC testing
grpcurl -plaintext localhost:50052 list
grpcurl -plaintext localhost:50051 controlplane.v1.NodeService/ListNodes

# HTTP API testing  
curl http://localhost:8080/api/nodes | jq
curl http://localhost:8080/api/message-stats | jq
```

---

**🎯 Key Takeaway**: SLIM agents require **dual connectivity** - connection to both the SLIM Server (for messaging) and Control Plane (for management/monitoring). The dependencies above support both integration points.