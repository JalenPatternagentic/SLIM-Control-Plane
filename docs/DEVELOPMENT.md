# Development Guide

## 🎯 **Development Overview**

This guide covers how to contribute to, extend, and customize the SLIM Control Plane system.

## 🏗️ **Development Environment Setup**

### **Prerequisites**
```bash
# Required tools
go version          # Go 1.21+
node --version      # Node.js 18+
python3 --version   # Python 3.10+
docker --version    # Docker 20.10+

# Development tools
git --version       # Git for version control
make --version      # Make for build automation (optional)
```

### **Repository Setup**
```bash
# Clone and setup
git clone <repository-url>
cd SLIM-Control-Plane

# Setup development branches
git checkout -b feature/my-enhancement
git checkout -b hotfix/bug-fix

# Install development dependencies
make install-dev  # If Makefile exists
# or manual setup below
```

### **Component Development Setup**

#### **Control Plane (Go) Development**
```bash
cd control-plane

# Install Go dependencies
go mod tidy
go mod download

# Install development tools
go install golang.org/x/tools/cmd/goimports@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# Verify setup
go build ./...
go test ./...
```

#### **UI Development (Node.js)**
```bash
cd ui

# Install dependencies
npm install

# Install development tools
npm install -g nodemon
npm install -g live-server

# Setup hot-reload
npm run dev  # If available in package.json
```

#### **World Map Service Development**
```bash
cd worldmap-service

# Install dependencies
npm install

# Install AWS CLI for testing
curl "https://awscli.amazonaws.com/awscli-exe-linux-x86_64.zip" -o "awscliv2.zip"
unzip awscliv2.zip && sudo ./aws/install
```

#### **Agent Development Environment**
```bash
cd pa-slim-agents

# Setup virtual environment
python3 -m venv dev-venv
source dev-venv/bin/activate

# Install development dependencies
pip install -r requirements.txt
pip install pytest black flake8 mypy  # Development tools
pip install grpcio psutil aiohttp     # SLIM Control Plane integration
```

---

## 🔄 **Development Workflow**

### **Hot-Reload Development**

#### **Control Plane Development**
```bash
# Terminal 1: Start dependencies
docker-compose up slim-data-plane worldmap-service ui

# Terminal 2: Run Control Plane locally
cd control-plane
export LOG_LEVEL=debug
export DATA_PLANE_URL=http://localhost:46358
go run main.go

# Changes to Go code require restart
# Use air for hot-reload: go install github.com/cosmtrek/air@latest
air  # Auto-restarts on file changes
```

#### **UI Development**
```bash
# Terminal 1: Start backend services
docker-compose up control-plane worldmap-service slim-data-plane

# Terminal 2: Run UI with hot-reload
cd ui
npm install
nodemon server.js  # Auto-restarts on changes

# Or use live-server for frontend-only changes
live-server --port=3000 --proxy=/api:http://localhost:8080
```

#### **Agent Development**
```bash
# Edit agent code and run directly
cd pa-slim-agents/agentic_agents
python my_agent.py

# Use ipython for interactive development
ipython
> import asyncio
> from grpc_controller import register_node_with_grpc
> await register_node_with_grpc("test-agent", "dev")
```

### **Testing Workflow**

#### **Unit Testing**
```bash
# Go tests
cd control-plane
go test ./... -v
go test ./internal/services/... -cover

# Python tests  
cd pa-slim-agents
python -m pytest tests/ -v

# Node.js tests
cd ui
npm test

cd worldmap-service
npm test
```

#### **Integration Testing**
```bash
# Start test environment
docker-compose -f docker-compose.test.yml up --build

# Run integration tests
go test ./tests/integration/... -v

# Test agent connectivity
python tests/test_agent_integration.py

# Test API endpoints
python tests/test_api_integration.py
```

#### **End-to-End Testing**
```bash
# Full system test
./scripts/e2e-test.sh

# Manual E2E verification
docker-compose up --build -d
sleep 60
curl http://localhost:8080/api/health
python pa-slim-agents/agentic_agents/question_agent_local.py &
sleep 10
curl http://localhost:8080/api/nodes | jq '.total_nodes'
```

---

## 🔧 **Component Architecture**

### **Control Plane Structure**
```
control-plane/
├── main.go                          # Entry point
├── internal/
│   ├── config/                      # Configuration management
│   ├── db/                          # In-memory database
│   ├── services/
│   │   ├── httpapi/                 # HTTP REST API server
│   │   ├── nbapiservice/            # Northbound gRPC service
│   │   └── sbapiservice/            # Southbound gRPC service
│   └── models/                      # Data models
├── common/
│   └── proto/                       # Generated protobuf code
└── config/
    └── config.yaml                  # Service configuration
```

#### **Adding New HTTP Endpoints**
```go
// internal/services/httpapi/server.go
func (s *HTTPAPIServer) RegisterRoutes() {
    s.router.HandleFunc("/api/custom-endpoint", s.handleCustomEndpoint).Methods("GET")
}

func (s *HTTPAPIServer) handleCustomEndpoint(w http.ResponseWriter, r *http.Request) {
    data := map[string]interface{}{
        "custom_data": "value",
        "timestamp": time.Now(),
    }
    s.writeJSON(w, data)
}
```

#### **Adding New gRPC Services**
```go
// internal/services/nbapiservice/custom_service.go
func (s *NBAPIService) CustomOperation(ctx context.Context, req *pb.CustomRequest) (*pb.CustomResponse, error) {
    // Implementation
    return &pb.CustomResponse{
        Success: true,
        Data:    "custom response",
    }, nil
}
```

### **UI Component Structure**
```
ui/
├── server.js                        # Express server
├── index-complete.html              # Main dashboard
├── app.js                           # JavaScript logic
├── styles.css                       # Styles
└── assets/                          # Static assets
```

#### **Adding Dashboard Components**
```javascript
// app.js - Add new dashboard section
function createCustomWidget() {
    return `
        <div class="metric-card">
            <div class="metric-label">Custom Metric</div>
            <div class="metric-value" id="custom-metric">--</div>
        </div>
    `;
}

// Update function
async function updateCustomMetric() {
    const response = await fetch('/api/custom-endpoint');
    const data = await response.json();
    document.getElementById('custom-metric').textContent = data.custom_data;
}
```

### **Agent Development Patterns**

#### **Basic Agent Template**
```python
# templates/basic_agent.py
import asyncio
import psutil
import os
from grpc_controller import register_node_with_grpc, send_activity_stats

class BasicAgent:
    def __init__(self, agent_id, agent_type):
        self.agent_id = agent_id
        self.agent_type = agent_type
        self.running = False
        
    async def setup(self):
        """Override: Agent-specific setup"""
        pass
        
    async def process_task(self):
        """Override: Main agent logic"""
        print(f"💭 {self.agent_id}: Processing...")
        await asyncio.sleep(5)
        
    async def cleanup(self):
        """Override: Agent-specific cleanup"""
        pass
        
    def get_cpu_usage(self):
        process = psutil.Process(os.getpid())
        return round(process.cpu_percent(interval=0.5), 2)
    
    async def run(self):
        # Registration
        success = await register_node_with_grpc(self.agent_id, self.agent_type)
        if not success:
            return
            
        await self.setup()
        self.running = True
        
        # Background CPU monitoring
        async def cpu_task():
            while self.running:
                cpu = self.get_cpu_usage()
                await send_activity_stats(self.agent_id, cpu)
                await asyncio.sleep(10)
        
        # Main processing
        async def main_task():
            while self.running:
                await self.process_task()
        
        try:
            await asyncio.gather(cpu_task(), main_task())
        finally:
            await self.cleanup()
```

#### **Advanced Agent with SLIM Messaging**
```python
# templates/slim_agent.py  
import slim_bindings
from basic_agent import BasicAgent

class SLIMAgent(BasicAgent):
    def __init__(self, agent_id, agent_type):
        super().__init__(agent_id, agent_type)
        self.slim_connection = None
        
    async def setup(self):
        # Connect to SLIM Data Plane
        self.slim_connection = await slim_bindings.connect("localhost:46358")
        print("✅ Connected to SLIM Data Plane")
        
    async def send_slim_message(self, target_id, message):
        if self.slim_connection:
            return await self.slim_connection.send_message(target_id, message)
        return False
        
    async def process_task(self):
        # Send message via SLIM Data Plane
        await self.send_slim_message("cisco/default/answer_agent", "Hello from SLIM")
        await asyncio.sleep(10)
```

---

## 🔌 **Extension Points**

### **Adding Custom Metrics**

#### **Control Plane Extension**
```go
// internal/services/httpapi/metrics.go
type CustomMetrics struct {
    DatabaseConnections int     `json:"db_connections"`
    CacheHitRate       float64 `json:"cache_hit_rate"`
    QueueDepth         int     `json:"queue_depth"`
    CustomCounter      int64   `json:"custom_counter"`
}

func (s *HTTPAPIServer) handleCustomMetrics(w http.ResponseWriter, r *http.Request) {
    metrics := CustomMetrics{
        DatabaseConnections: s.getDBConnectionCount(),
        CacheHitRate:       s.getCacheHitRate(),
        QueueDepth:         s.getQueueDepth(),
        CustomCounter:      s.getCustomCounter(),
    }
    s.writeJSON(w, metrics)
}
```

#### **Agent Metric Reporting**
```python
# Extended agent with custom metrics
async def send_custom_metrics(self):
    custom_data = {
        "memory_usage": psutil.virtual_memory().percent,
        "disk_usage": psutil.disk_usage('/').percent,
        "network_io": psutil.net_io_counters()._asdict(),
        "custom_business_metric": self.calculate_business_metric()
    }
    
    # Send via HTTP API
    async with aiohttp.ClientSession() as session:
        await session.post("http://localhost:8080/api/custom-metrics", json=custom_data)
```

### **Adding New Services**

#### **Microservice Template**
```yaml
# docker-compose.yml - Add new service
services:
  custom-service:
    build: ./custom-service
    ports:
      - "9000:9000"
    environment:
      - CONTROL_PLANE_URL=http://control-plane:8080
    networks:
      - slim-network
    depends_on:
      - control-plane
```

#### **Service Implementation**
```go
// custom-service/main.go
package main

import (
    "encoding/json"
    "net/http"
    "log"
)

type CustomService struct {
    controlPlaneURL string
}

func (s *CustomService) handleCustom(w http.ResponseWriter, r *http.Request) {
    // Get data from Control Plane
    resp, err := http.Get(s.controlPlaneURL + "/api/nodes")
    if err != nil {
        http.Error(w, err.Error(), 500)
        return
    }
    
    // Process and return custom response
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(map[string]string{"status": "custom service running"})
}

func main() {
    service := &CustomService{controlPlaneURL: "http://control-plane:8080"}
    
    http.HandleFunc("/health", service.handleCustom)
    log.Println("Custom service starting on :9000")
    log.Fatal(http.ListenAndServe(":9000", nil))
}
```

---

## 🧪 **Testing Strategies**

### **Unit Testing**

#### **Go Testing**
```go
// internal/services/httpapi/server_test.go
func TestHealthEndpoint(t *testing.T) {
    server := NewHTTPAPIServer(":8080", mockDB)
    
    req := httptest.NewRequest("GET", "/api/health", nil)
    w := httptest.NewRecorder()
    
    server.handleHealth(w, req)
    
    assert.Equal(t, 200, w.Code)
    
    var response map[string]interface{}
    json.Unmarshal(w.Body.Bytes(), &response)
    assert.Equal(t, "healthy", response["status"])
}
```

#### **Python Testing**
```python
# tests/test_agent.py
import pytest
import asyncio
from grpc_controller import register_node_with_grpc

@pytest.mark.asyncio
async def test_agent_registration():
    # Mock Control Plane should be running
    result = await register_node_with_grpc("test-agent", "test")
    assert result == True

@pytest.mark.asyncio  
async def test_cpu_monitoring():
    import psutil
    cpu = psutil.cpu_percent(interval=1)
    assert 0 <= cpu <= 100
```

### **Integration Testing**

#### **API Integration Tests**
```python
# tests/test_api_integration.py
import pytest
import aiohttp

class TestAPIIntegration:
    @pytest.fixture
    async def client(self):
        return aiohttp.ClientSession()
    
    async def test_health_endpoint(self, client):
        async with client.get("http://localhost:8080/api/health") as resp:
            assert resp.status == 200
            data = await resp.json()
            assert data["status"] == "healthy"
    
    async def test_nodes_endpoint(self, client):
        async with client.get("http://localhost:8080/api/nodes") as resp:
            assert resp.status == 200
            data = await resp.json()
            assert "nodes" in data
            assert "total_nodes" in data
```

#### **gRPC Testing**
```go
// tests/grpc_test.go
func TestNodeServiceListNodes(t *testing.T) {
    conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
    require.NoError(t, err)
    defer conn.Close()
    
    client := pb.NewNodeServiceClient(conn)
    resp, err := client.ListNodes(context.Background(), &pb.NodeListRequest{})
    
    require.NoError(t, err)
    assert.NotNil(t, resp.Nodes)
}
```

---

## 📊 **Adding New Features**

### **Adding Agent Types**

#### **1. Update Protocol Definitions**
```protobuf
// proto/controller/v1/controller.proto
enum AgentType {
  UNKNOWN_AGENT = 0;
  QUESTION_AGENT = 1;
  ANSWER_AGENT = 2;
  CUSTOM_AGENT = 3;
  MONITORING_AGENT = 4;    // New agent type
}
```

#### **2. Update Control Plane**
```go
// internal/models/node.go
const (
    AgentTypeQuestion   = "question_agent"
    AgentTypeAnswer     = "answer_agent"  
    AgentTypeCustom     = "custom_agent"
    AgentTypeMonitoring = "monitoring_agent"  // New type
)

func ValidateAgentType(agentType string) bool {
    validTypes := []string{
        AgentTypeQuestion, AgentTypeAnswer, 
        AgentTypeCustom, AgentTypeMonitoring,
    }
    // validation logic
}
```

#### **3. Create Agent Implementation**
```python
# pa-slim-agents/agentic_agents/monitoring_agent.py
from basic_agent import BasicAgent

class MonitoringAgent(BasicAgent):
    def __init__(self, agent_id):
        super().__init__(agent_id, "monitoring_agent")
        
    async def process_task(self):
        # Monitoring-specific logic
        system_metrics = self.collect_system_metrics()
        await self.report_metrics(system_metrics)
        await asyncio.sleep(30)
        
    def collect_system_metrics(self):
        return {
            "cpu": psutil.cpu_percent(),
            "memory": psutil.virtual_memory().percent,
            "disk": psutil.disk_usage('/').percent
        }
```

### **Adding Dashboard Widgets**

#### **1. Create Widget Component**
```javascript
// ui/widgets/custom-widget.js
class CustomWidget {
    constructor(containerId) {
        this.container = document.getElementById(containerId);
        this.init();
    }
    
    init() {
        this.container.innerHTML = `
            <div class="widget-header">Custom Metrics</div>
            <div class="widget-content">
                <div class="metric-item">
                    <span class="metric-label">Custom Value:</span>
                    <span class="metric-value" id="custom-value">--</span>
                </div>
            </div>
        `;
    }
    
    async update() {
        try {
            const response = await fetch('/api/custom-metrics');
            const data = await response.json();
            document.getElementById('custom-value').textContent = data.custom_counter;
        } catch (error) {
            console.error('Widget update failed:', error);
        }
    }
}
```

#### **2. Integrate Widget**
```html
<!-- ui/index-complete.html -->
<div class="dashboard-section">
    <div id="custom-widget-container"></div>
</div>

<script>
    const customWidget = new CustomWidget('custom-widget-container');
    
    // Update with other widgets
    setInterval(() => {
        customWidget.update();
    }, 5000);
</script>
```

---

## 🔀 **Protocol Extensions**

### **Adding New Message Types**

#### **1. Extend Protocol Buffer**
```protobuf
// proto/controller/v1/controller.proto
message ControlMessage {
  string message_id = 1;
  oneof payload {
    RegisterNodeRequest register_node_request = 2;
    RegisterNodeResponse register_node_response = 3;
    Ack ack = 4;
    ConfigCommand config_command = 5;
    CustomCommand custom_command = 6;      // New message type
  }
}

message CustomCommand {
  string command_type = 1;
  string target_node = 2;
  map<string, string> parameters = 3;
}
```

#### **2. Regenerate Protobuf Code**
```bash
# Regenerate Go code
cd control-plane
protoc --go_out=. --go-grpc_out=. proto/controller/v1/*.proto

# Regenerate Python code  
cd pa-slim-agents/agentic_agents
protoc --python_out=. --grpc_python_out=. controller/v1/*.proto
```

#### **3. Implement Message Handling**
```go
// internal/services/sbapiservice/message_handler.go
func (s *SBAPIService) handleControlMessage(msg *pb.ControlMessage) error {
    switch payload := msg.Payload.(type) {
    case *pb.ControlMessage_CustomCommand:
        return s.handleCustomCommand(payload.CustomCommand)
    // ... other cases
    }
}

func (s *SBAPIService) handleCustomCommand(cmd *pb.CustomCommand) error {
    log.Printf("Received custom command: %s for %s", cmd.CommandType, cmd.TargetNode)
    // Implementation
    return nil
}
```

---

## 🚀 **Build and Deployment**

### **Build Scripts**

#### **Makefile**
```makefile
# Makefile
.PHONY: build test clean install-dev

build:
	docker-compose build

test:
	cd control-plane && go test ./...
	cd pa-slim-agents && python -m pytest tests/
	cd ui && npm test

clean:
	docker-compose down -v
	docker system prune -f

install-dev:
	cd control-plane && go mod tidy
	cd ui && npm install
	cd worldmap-service && npm install
	cd pa-slim-agents && pip install -r requirements.txt

run-dev:
	docker-compose up --build

lint:
	cd control-plane && golangci-lint run
	cd pa-slim-agents && flake8 agentic_agents/
	cd ui && npx eslint app.js
```

#### **Build Script**
```bash
#!/bin/bash
# scripts/build.sh
echo "🏗️ Building SLIM Control Plane..."

# Build Go components
echo "Building Control Plane..."
cd control-plane
go mod tidy
go build -o ../bin/control-plane main.go
cd ..

# Build UI
echo "Building UI..."
cd ui
npm install
npm run build  # If build script exists
cd ..

# Build Docker images
echo "Building Docker images..."
docker-compose build

echo "✅ Build complete"
```

### **CI/CD Pipeline**

#### **GitHub Actions Example**
```yaml
# .github/workflows/ci.yml
name: CI/CD Pipeline

on:
  push:
    branches: [main, develop]
  pull_request:
    branches: [main]

jobs:
  test:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v3
    
    - name: Setup Go
      uses: actions/setup-go@v3
      with:
        go-version: 1.21
        
    - name: Setup Node.js
      uses: actions/setup-node@v3
      with:
        node-version: 18
        
    - name: Setup Python
      uses: actions/setup-python@v3
      with:
        python-version: 3.11
        
    - name: Test Control Plane
      run: |
        cd control-plane
        go test ./...
        
    - name: Test UI
      run: |
        cd ui
        npm install
        npm test
        
    - name: Test Agents
      run: |
        cd pa-slim-agents
        pip install -r requirements.txt
        python -m pytest tests/
        
    - name: Integration Test
      run: |
        docker-compose up --build -d
        sleep 60
        ./scripts/integration-test.sh
        docker-compose down
```

---

## 📝 **Code Standards**

### **Go Standards**
```bash
# Formatting
gofmt -w .
goimports -w .

# Linting  
golangci-lint run

# Testing
go test ./... -race -cover
```

### **Python Standards**
```bash
# Formatting
black agentic_agents/
isort agentic_agents/

# Linting
flake8 agentic_agents/
mypy agentic_agents/

# Testing
pytest tests/ -v --cov=agentic_agents
```

### **JavaScript Standards**
```bash
# Formatting and linting
npx prettier --write app.js
npx eslint app.js --fix

# Testing
npm test
```

---

## 🔗 **Contribution Workflow**

### **Development Process**
1. **Fork Repository**: Create your own fork
2. **Create Feature Branch**: `git checkout -b feature/my-feature`
3. **Develop and Test**: Follow testing guidelines above
4. **Document Changes**: Update relevant documentation
5. **Submit PR**: Create pull request with description

### **Pull Request Guidelines**
```markdown
## PR Template

### Description
Brief description of changes made.

### Type of Change
- [ ] Bug fix
- [ ] New feature  
- [ ] Breaking change
- [ ] Documentation update

### Testing
- [ ] Unit tests pass
- [ ] Integration tests pass
- [ ] Manual testing completed

### Documentation
- [ ] README updated if needed
- [ ] API docs updated if needed
- [ ] Architecture docs updated if needed

### Checklist
- [ ] Code follows style guidelines
- [ ] Self-review completed
- [ ] No commented-out code
- [ ] No debug print statements
```

### **Code Review Checklist**
- ✅ **Functionality**: Does the code work as intended?
- ✅ **Performance**: Are there any performance implications?
- ✅ **Security**: Are there any security concerns?
- ✅ **Maintainability**: Is the code easy to understand and maintain?
- ✅ **Testing**: Are there adequate tests?
- ✅ **Documentation**: Is the code properly documented?

---

## 🎯 **Advanced Development Topics**

### **Performance Optimization**
```go
// Connection pooling for gRPC
type ConnectionPool struct {
    connections chan *grpc.ClientConn
    maxSize     int
}

func (p *ConnectionPool) Get() *grpc.ClientConn {
    select {
    case conn := <-p.connections:
        return conn
    default:
        return p.createConnection()
    }
}
```

### **Monitoring Integration**
```go
// Prometheus metrics
var (
    httpRequestsTotal = prometheus.NewCounterVec(
        prometheus.CounterOpts{Name: "http_requests_total"},
        []string{"method", "endpoint", "status"},
    )
    
    agentConnections = prometheus.NewGauge(
        prometheus.GaugeOpts{Name: "agent_connections_total"},
    )
)
```

### **Security Enhancements**
```go
// JWT authentication
func (s *HTTPAPIServer) authenticateJWT(next http.HandlerFunc) http.HandlerFunc {
    return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        tokenString := r.Header.Get("Authorization")
        token, err := jwt.Parse(tokenString, keyFunc)
        if err != nil {
            http.Error(w, "Unauthorized", 401)
            return
        }
        next.ServeHTTP(w, r)
    })
}
```

This development guide provides the foundation for extending and contributing to the SLIM Control Plane system with professional development practices.