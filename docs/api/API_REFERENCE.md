# SLIM Control Plane API Reference

## 📡 **API Overview**

The SLIM Control Plane provides multiple API interfaces for different use cases:

- **HTTP REST API** (Port 8080) - Web dashboard integration and general access
- **Northbound gRPC** (Port 50051) - Management operations and slimctl integration  
- **Southbound gRPC** (Port 50052) - Agent connections and monitoring

## 🌐 **HTTP REST API (Port 8080)**

### **Base URL**: `http://localhost:8080`

### **Core Endpoints**

#### **Health and Status**

##### `GET /api/health`
Service health check and system status.

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2025-09-10T22:00:00Z",
  "uptime": "2h15m",
  "version": "1.0.0",
  "components": {
    "data_plane": "connected",
    "database": "healthy", 
    "grpc_services": "running"
  }
}
```

##### `GET /api/performance`
Real-time system performance metrics.

**Response:**
```json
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
    "memory": {"percent": "34.1%", "used_mb": 256},
    "goroutines": 45,
    "connections": 8
  },
  "data_plane": {
    "status": "connected",
    "port": 46358,
    "topology_nodes": 2
  }
}
```

#### **Agent Management**

##### `GET /api/nodes`
List all registered agents with monitoring data.

**Response:**
```json
{
  "nodes": [
    {
      "id": "cisco/default/question_agent_local",
      "cisco_id": "CSR-QUESTION_AGENT_LOCAL-001",
      "ip_address": "172.19.0.1",
      "endpoints": ["tcp://172.19.0.1:50052"],
      "agent_type": "question_agent", 
      "status": "CONNECTED",
      "cpu_usage": 2.5,
      "message_count": 1,
      "last_activity": "2025-09-10T22:00:30Z",
      "region": "us-west-2"
    }
  ],
  "total_nodes": 1,
  "data_plane_nodes": 1,
  "aws_enabled": true,
  "architecture": "slim_enhanced"
}
```

##### `POST /api/register-node`
Register a new agent with the Control Plane.

**Request Body:**
```json
{
  "node_id": "cisco/myorg/custom-agent",
  "cisco_id": "CSR-CUSTOM-001",
  "ip_address": "10.0.1.100",
  "endpoints": ["tcp://10.0.1.100:50052"],
  "agent_type": "custom_agent",
  "region": "us-east-1"
}
```

**Response:**
```json
{
  "success": true,
  "node_id": "cisco/myorg/custom-agent",
  "cisco_id": "CSR-CUSTOM-001",
  "registration_time": "2025-09-10T22:00:00Z",
  "message": "Node registered successfully"
}
```

#### **Monitoring and Statistics**

##### `GET /api/message-stats`
Message routing statistics and CPU monitoring data.

**Response:**
```json
{
  "message_stats": {
    "total_messages": 156,
    "messages_per_second": 2.1,
    "average_latency_ms": 12.5,
    "success_rate": 99.8
  },
  "nodes": [
    {
      "id": "cisco/default/question_agent_local",
      "message_count": 78,
      "cpu_usage": 2.5,
      "last_message": "2025-09-10T22:00:30Z",
      "status": "ACTIVE"
    }
  ],
  "cpu_monitoring": {
    "enabled": true,
    "report_interval": "10s",
    "average_cpu": 5.2
  }
}
```

##### `GET /api/worldmap`
AWS infrastructure data for geographic visualization.

**Response:**
```json
{
  "aws_regions": [
    {
      "region": "us-west-2",
      "services": ["ECS", "EC2"],
      "status": "active",
      "coordinates": {"lat": 45.5152, "lng": -122.6784}
    }
  ],
  "ecs_clusters": [
    {
      "name": "slim-agents-cluster",
      "region": "us-west-2", 
      "status": "ACTIVE",
      "service_count": 3,
      "task_count": 8
    }
  ],
  "total_regions": 1,
  "aws_enabled": true
}
```

#### **Logging and Debugging**

##### `GET /api/logs`
Infrastructure logs from various sources.

**Query Parameters:**
- `source` - Log source (`infrastructure`, `control-plane`, `agents`)
- `level` - Log level (`debug`, `info`, `warn`, `error`)
- `limit` - Number of entries (default: 100)

**Response:**
```json
{
  "logs": [
    {
      "timestamp": "2025-09-10T22:00:30Z",
      "level": "info",
      "source": "control-plane",
      "message": "Agent cisco/default/question_agent_local registered",
      "metadata": {"cpu_usage": 2.5}
    }
  ],
  "total": 1,
  "source": "all",
  "level": "all"
}
```

##### `GET /api/live-messages` 
Real-time message feed (WebSocket-compatible).

**Response:**
```json
{
  "messages": [
    {
      "id": "msg-123",
      "timestamp": "2025-09-10T22:00:30Z",
      "from": "cisco/default/question_agent_local", 
      "to": "cisco/default/answer_agent_local",
      "type": "communication",
      "content": "Question: What is the weather?"
    }
  ],
  "cpu_reports": [
    {
      "agent_id": "cisco/default/question_agent_local",
      "cpu_usage": 2.5,
      "timestamp": "2025-09-10T22:00:30Z"
    }
  ]
}
```

---

## 🔧 **gRPC APIs**

### **Northbound gRPC API (Port 50051)**

#### **NodeService**
Management operations for agents and system administration.

```protobuf
service NodeService {
  rpc ListNodes(NodeListRequest) returns (NodeListResponse);
  rpc RegisterNode(RegisterNodeRequest) returns (RegisterNodeResponse);
  rpc UpdateNode(UpdateNodeRequest) returns (UpdateNodeResponse);
  rpc DeleteNode(DeleteNodeRequest) returns (DeleteNodeResponse);
}
```

##### **ListNodes**
```protobuf
message NodeListRequest {
  string filter = 1;          // Optional: filter by agent type
  int32 limit = 2;            // Optional: limit results
}

message NodeListResponse {
  repeated Node nodes = 1;
  int32 total_count = 2;
}

message Node {
  string node_id = 1;
  string cisco_id = 2;
  string ip_address = 3;
  repeated string endpoints = 4;
  string agent_type = 5;
  string status = 6;
  double cpu_usage = 7;
  int32 message_count = 8;
  google.protobuf.Timestamp last_activity = 9;
  string region = 10;
}
```

##### **Example gRPC Call:**
```bash
# Using grpcurl
grpcurl -plaintext localhost:50051 controlplane.v1.NodeService/ListNodes

# Using Go client
client := pb.NewNodeServiceClient(conn)
response, err := client.ListNodes(ctx, &pb.NodeListRequest{})
```

#### **RegistrationService**
Agent registration and authentication.

```protobuf
service RegistrationService {
  rpc RegisterAgent(AgentRegistrationRequest) returns (AgentRegistrationResponse);
  rpc UnregisterAgent(AgentUnregistrationRequest) returns (AgentUnregistrationResponse);
}

message AgentRegistrationRequest {
  string agent_id = 1;
  string agent_type = 2;
  string region = 3;
  map<string, string> metadata = 4;
}

message AgentRegistrationResponse {
  bool success = 1;
  string cisco_id = 2;
  string message = 3;
  google.protobuf.Timestamp registration_time = 4;
}
```

### **Southbound gRPC API (Port 50052)**

#### **ControllerService**
Bidirectional streaming for agent communication and monitoring.

```protobuf
service ControllerService {
  rpc OpenControlChannel(stream ControlMessage) returns (stream ControlMessage);
}

message ControlMessage {
  string message_id = 1;
  oneof payload {
    RegisterNodeRequest register_node_request = 2;
    RegisterNodeResponse register_node_response = 3;
    Ack ack = 4;
    ConfigCommand config_command = 5;
  }
}
```

##### **RegisterNodeRequest**
```protobuf
message RegisterNodeRequest {
  string nodeId = 1;
  string agentType = 2;
  string region = 3;
}

message RegisterNodeResponse {
  bool success = 1;
  string cisco_id = 2;
  string message = 3;
}
```

##### **Example Agent gRPC Usage:**
```python
import grpc
from controller.v1 import controller_pb2, controller_pb2_grpc

# Connect to southbound API
channel = grpc.aio.insecure_channel('localhost:50052')
stub = controller_pb2_grpc.ControllerServiceStub(channel)

# Open bidirectional stream
stream = stub.OpenControlChannel()

# Send registration
message = controller_pb2.ControlMessage(
    message_id=str(uuid.uuid4()),
    register_node_request=controller_pb2.RegisterNodeRequest(
        nodeId="cisco/myorg/my-agent",
        agentType="custom_agent"
    )
)
await stream.write(message)
```

---

## 📊 **Data Models**

### **Node/Agent Model**
```json
{
  "id": "string",                    // Format: org/namespace/agent-name
  "cisco_id": "string",              // Auto-assigned: CSR-TYPE-001
  "ip_address": "string",            // Detected from connection
  "endpoints": ["string"],           // gRPC/HTTP endpoints
  "agent_type": "string",            // Agent classification
  "status": "string",                // CONNECTED, DISCONNECTED, ERROR
  "cpu_usage": "number",             // Current CPU percentage
  "message_count": "number",         // Total messages processed
  "last_activity": "timestamp",      // ISO 8601 timestamp
  "region": "string",                // AWS region or geographic location
  "registration_time": "timestamp",  // When agent first registered
  "metadata": "object"               // Custom agent metadata
}
```

### **Performance Metrics Model**
```json
{
  "system": {
    "uptime": {
      "duration": "string",          // Human readable: "2h15m"
      "percentage": "string",        // Availability: "99.9%"
      "status": "string"             // ACTIVE, DEGRADED, DOWN
    },
    "throughput": {
      "value": "string",             // Messages per second
      "unit": "string",              // "msg/sec"
      "trend": "string"              // "+active", "-declining"
    }
  },
  "resources": {
    "cpu": {
      "percent": "string",           // "15.2%"
      "status": "string"             // NORMAL, HIGH, CRITICAL
    },
    "memory": {
      "percent": "string",           // "34.1%"
      "used_mb": "number"            // Memory usage in MB
    }
  }
}
```

---

## 🔐 **Authentication & Security**

### **API Authentication**
Currently using development mode (no authentication required).

**Production Setup:**
```go
// Add API key authentication
func (s *HTTPAPIServer) authenticateRequest(r *http.Request) bool {
    apiKey := r.Header.Get("X-API-Key")
    return s.validateAPIKey(apiKey)
}
```

### **gRPC Security**
```go
// Production gRPC with TLS
creds := credentials.NewTLS(&tls.Config{InsecureSkipVerify: false})
conn, err := grpc.Dial("control-plane:50051", grpc.WithTransportCredentials(creds))
```

### **CORS Configuration**
```go
// Current CORS settings (development)
c := cors.New(cors.Options{
    AllowedOrigins: []string{"*"},
    AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
    AllowedHeaders: []string{"*"},
})
```

---

## 📝 **Error Handling**

### **HTTP Error Responses**
```json
{
  "error": {
    "code": "AGENT_NOT_FOUND",
    "message": "Agent cisco/myorg/missing-agent not found",
    "timestamp": "2025-09-10T22:00:00Z",
    "request_id": "req-123"
  }
}
```

### **Common Error Codes**
| Code | HTTP Status | Description |
|------|-------------|-------------|
| `AGENT_NOT_FOUND` | 404 | Agent ID not registered |
| `INVALID_REQUEST` | 400 | Malformed request body |
| `REGISTRATION_FAILED` | 500 | Agent registration error |
| `DATA_PLANE_UNAVAILABLE` | 503 | SLIM Data Plane connection failed |
| `MONITORING_DISABLED` | 200 | CPU monitoring not available |

### **gRPC Error Handling**
```go
// Error response format
message ErrorResponse {
  string code = 1;           // Error code
  string message = 2;        // Human-readable message
  map<string, string> details = 3;  // Additional context
}
```

---

## 🔄 **Real-time Updates**

### **WebSocket Support (Planned)**
```javascript
// Connect to real-time updates
const ws = new WebSocket('ws://localhost:8080/api/live');

ws.onmessage = (event) => {
  const data = JSON.parse(event.data);
  
  if (data.type === 'node_update') {
    updateNodeInDashboard(data.node);
  } else if (data.type === 'performance_update') {
    updatePerformanceMetrics(data.metrics);
  }
};
```

### **Polling Strategy (Current)**
```javascript
// Current implementation uses polling
async function pollForUpdates() {
  setInterval(async () => {
    const nodes = await fetch('/api/nodes').then(r => r.json());
    const performance = await fetch('/api/performance').then(r => r.json());
    updateDashboard(nodes, performance);
  }, 5000); // 5-second intervals
}
```

---

## 🎯 **Usage Examples**

### **Python Client**
```python
import aiohttp
import asyncio

class SLIMControlPlaneClient:
    def __init__(self, base_url="http://localhost:8080"):
        self.base_url = base_url
    
    async def get_nodes(self):
        async with aiohttp.ClientSession() as session:
            async with session.get(f"{self.base_url}/api/nodes") as resp:
                return await resp.json()
    
    async def register_node(self, node_data):
        async with aiohttp.ClientSession() as session:
            async with session.post(
                f"{self.base_url}/api/register-node", 
                json=node_data
            ) as resp:
                return await resp.json()

# Usage
client = SLIMControlPlaneClient()
nodes = await client.get_nodes()
print(f"Connected agents: {len(nodes['nodes'])}")
```

### **JavaScript Client**
```javascript
class SLIMControlPlaneAPI {
  constructor(baseURL = 'http://localhost:8080') {
    this.baseURL = baseURL;
  }
  
  async getNodes() {
    const response = await fetch(`${this.baseURL}/api/nodes`);
    return response.json();
  }
  
  async getPerformance() {
    const response = await fetch(`${this.baseURL}/api/performance`);
    return response.json();
  }
  
  async registerNode(nodeData) {
    const response = await fetch(`${this.baseURL}/api/register-node`, {
      method: 'POST',
      headers: {'Content-Type': 'application/json'},
      body: JSON.stringify(nodeData)
    });
    return response.json();
  }
}

// Usage
const api = new SLIMControlPlaneAPI();
const nodes = await api.getNodes();
console.log(`Connected agents: ${nodes.nodes.length}`);
```

### **Go Client**
```go
package main

import (
    "context"
    "encoding/json"
    "fmt"
    "net/http"
)

type ControlPlaneClient struct {
    BaseURL string
    Client  *http.Client
}

func (c *ControlPlaneClient) GetNodes() (*NodesResponse, error) {
    resp, err := c.Client.Get(c.BaseURL + "/api/nodes")
    if err != nil {
        return nil, err
    }
    defer resp.Body.Close()
    
    var nodes NodesResponse
    err = json.NewDecoder(resp.Body).Decode(&nodes)
    return &nodes, err
}

// Usage
client := &ControlPlaneClient{
    BaseURL: "http://localhost:8080",
    Client:  &http.Client{},
}
nodes, err := client.GetNodes()
fmt.Printf("Connected agents: %d\n", len(nodes.Nodes))
```

---

## 📈 **Rate Limiting & Performance**

### **Current Limits**
- **HTTP API**: No rate limiting (development mode)
- **gRPC Connections**: 1000 concurrent streams
- **CPU Monitoring**: 10-second intervals per agent
- **Dashboard Updates**: 5-second polling intervals

### **Production Considerations**
```go
// Rate limiting configuration
type RateLimitConfig struct {
    RequestsPerSecond int `yaml:"requests_per_second"`
    BurstSize        int `yaml:"burst_size"`
    EnableRateLimit  bool `yaml:"enable_rate_limit"`
}
```

### **Performance Tuning**
- **Increase CPU Report Interval**: Reduce from 10s to 30s for large deployments
- **Batch API Requests**: Group multiple operations
- **Cache Responses**: Add Redis for frequently accessed data
- **Connection Pooling**: Configure gRPC connection pools

---

## 🔗 **Integration Examples**

### **Monitoring Integration**
```bash
# Prometheus metrics scraping
curl http://localhost:8080/api/performance | jq '.resources.cpu.percent'

# Grafana dashboard
curl http://localhost:8080/api/message-stats | jq '.message_stats'
```

### **CI/CD Integration**
```bash
# Health check in deployment pipeline
health_status=$(curl -s http://localhost:8080/api/health | jq -r '.status')
if [ "$health_status" = "healthy" ]; then
  echo "✅ Deployment successful"
else
  echo "❌ Deployment failed - unhealthy service"
  exit 1
fi
```

### **Custom Dashboard Integration**
```javascript
// Embed SLIM metrics in custom dashboard
async function getSLIMMetrics() {
  const [nodes, performance] = await Promise.all([
    fetch('http://localhost:8080/api/nodes').then(r => r.json()),
    fetch('http://localhost:8080/api/performance').then(r => r.json())
  ]);
  
  return {
    totalAgents: nodes.nodes.length,
    averageCPU: nodes.nodes.reduce((acc, n) => acc + n.cpu_usage, 0) / nodes.nodes.length,
    systemUptime: performance.system.uptime.duration,
    messageRate: performance.system.throughput.value
  };
}
```

This API reference provides complete documentation for integrating with and extending the SLIM Control Plane system.