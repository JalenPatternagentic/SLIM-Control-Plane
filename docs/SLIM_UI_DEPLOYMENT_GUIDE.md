# SLIM Control Plane UI Deployment Guide

## Architecture Overview

The complete SLIM system consists of three main components that work together:

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Web Browser   │    │  Control Plane  │    │   Data Plane    │
│                 │    │                 │    │                 │
│  Dashboard UI   │◄──►│  Management     │◄──►│  Message        │
│  (Port 3000)    │    │  (Ports 50051/  │    │  Forwarding     │
│                 │    │        50052)   │    │  (Ports 46357-  │
│                 │    │                 │    │        46358)   │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## Component Details

### 1. Data Plane (`slim:latest`)
- **Purpose:** Message forwarding and inter-process communication
- **Technology:** Rust binary
- **Size:** 42.6MB
- **Ports:** 46357-46358 (configurable)
- **Function:** Handles actual message routing between applications

### 2. Control Plane (`slim/control-plane:latest`)
- **Purpose:** Centralized management and orchestration
- **Technology:** Go binary with gRPC APIs
- **Size:** 39.1MB
- **Ports:**
  - **50051:** Northbound API (Management/UI)
  - **50052:** Southbound API (Node Registration)
- **Function:** Manages node registration, routing configuration, and system coordination

### 3. Web UI (`slim-ui:latest`)
- **Purpose:** Web-based dashboard for system management
- **Technology:** HTML/CSS/JavaScript with Node.js server
- **Port:** 3000 (configurable)
- **Function:** Provides visual interface for monitoring and managing the SLIM system

## Communication Flow

### 1. UI ↔ Control Plane
```
Web UI (Port 3000) ──HTTP/REST──► Control Plane (Port 50051)
                                   │
                                   │ (gRPC Northbound API)
                                   │
                                   ▼
                              Management Functions:
                              • Node listing
                              • Route configuration
                              • System monitoring
                              • Health checks
```

### 2. Control Plane ↔ Data Plane
```
Control Plane (Port 50052) ──gRPC──► Data Plane Nodes (46357-46358)
                                      │
                                      │ (gRPC Southbound API)
                                      │
                                      ▼
                                 Node Functions:
                                 • Registration
                                 • Configuration updates
                                 • Health reporting
                                 • Route synchronization
```

### 3. Data Plane ↔ Data Plane
```
Data Plane Node A (46357) ──SLIM Protocol──► Data Plane Node B (46358)
                                              │
                                              │ (Message Forwarding)
                                              │
                                              ▼
                                         Application Messages:
                                         • Topic-based routing
                                         • Load balancing
                                         • Failover handling
```

## Deployment Options

### Option 1: Docker Compose (Recommended)
```yaml
version: '3.8'
services:
  control-plane:
    image: slim/control-plane:latest
    ports:
      - "50051:50051"  # Northbound API
      - "50052:50052"  # Southbound API
    environment:
      - LOG_LEVEL=INFO
    healthcheck:
      test: ["CMD", "/control-plane", "--health-check"]
      interval: 30s
      timeout: 10s
      retries: 3

  ui:
    image: slim-ui:latest
    ports:
      - "3000:3000"    # Web UI
    environment:
      - CONTROL_PLANE_URL=http://control-plane:50051
    depends_on:
      - control-plane
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:3000/health"]
      interval: 30s
      timeout: 10s
      retries: 3

  data-plane-1:
    image: slim:latest
    ports:
      - "46357:46357"
    volumes:
      - ./config/node1-config.yaml:/config.yaml
    command: ["/slim", "--config", "/config.yaml"]
    depends_on:
      - control-plane

  data-plane-2:
    image: slim:latest
    ports:
      - "46358:46358"
    volumes:
      - ./config/node2-config.yaml:/config.yaml
    command: ["/slim", "--config", "/config.yaml"]
    depends_on:
      - control-plane
```

### Option 2: Kubernetes Deployment
```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: slim-control-plane
spec:
  replicas: 1
  selector:
    matchLabels:
      app: slim-control-plane
  template:
    metadata:
      labels:
        app: slim-control-plane
    spec:
      containers:
      - name: control-plane
        image: slim/control-plane:latest
        ports:
        - containerPort: 50051
        - containerPort: 50052
---
apiVersion: v1
kind: Service
metadata:
  name: slim-control-plane-service
spec:
  selector:
    app: slim-control-plane
  ports:
  - name: northbound
    port: 50051
    targetPort: 50051
  - name: southbound
    port: 50052
    targetPort: 50052
```

## Configuration

### Control Plane Configuration
```yaml
# config/control-plane-config.yaml
northbound:
  httpHost: 0.0.0.0
  httpPort: 50051
  logging:
    level: INFO

southbound:
  httpHost: 0.0.0.0
  httpPort: 50052
  logging:
    level: INFO
```

### Data Plane Node Configuration
```yaml
# config/node1-config.yaml
server:
  host: 0.0.0.0
  port: 46357

controller:
  endpoint: "http://control-plane:50052"
  node_id: "slim/node-1"

logging:
  level: INFO
```

## API Integration

### UI to Control Plane Communication

The Web UI communicates with the Control Plane through HTTP REST endpoints that proxy to gRPC:

```javascript
// Example API calls from UI
const api = {
  // Get system status
  getSystemStatus: () => fetch('/api/system/status'),
  
  // List registered nodes
  getNodes: () => fetch('/api/nodes'),
  
  // Get route configuration
  getRoutes: () => fetch('/api/routes'),
  
  // Add new route
  addRoute: (route) => fetch('/api/routes', {
    method: 'POST',
    body: JSON.stringify(route)
  })
};
```

### gRPC Service Definitions

The Control Plane exposes these gRPC services:

```protobuf
service ControlPlaneService {
  // Node management
  rpc ListNodes(ListNodesRequest) returns (ListNodesResponse);
  rpc GetNode(GetNodeRequest) returns (GetNodeResponse);
  
  // Route management
  rpc ListRoutes(ListRoutesRequest) returns (ListRoutesResponse);
  rpc AddRoute(AddRouteRequest) returns (AddRouteResponse);
  rpc DeleteRoute(DeleteRouteRequest) returns (DeleteRouteResponse);
  
  // System monitoring
  rpc GetSystemStatus(GetSystemStatusRequest) returns (GetSystemStatusResponse);
  rpc GetMetrics(GetMetricsRequest) returns (GetMetricsResponse);
}
```

## Startup Sequence

1. **Control Plane starts** (ports 50051/50052)
2. **UI starts** and connects to Control Plane (port 3000)
3. **Data Plane nodes start** and register with Control Plane
4. **System is ready** for management through the UI

## Monitoring and Health Checks

### Health Check Endpoints
- **UI:** `http://localhost:3000/health`
- **Control Plane:** gRPC health check service
- **Data Plane:** Node status via Control Plane API

### Metrics Collection
- System metrics available through Control Plane API
- Real-time updates via WebSocket or polling
- Dashboard displays key performance indicators

## Security Considerations

### Network Security
- All components run in isolated containers
- Internal communication uses container networking
- External access only through designated ports

### Authentication (Future Enhancement)
- JWT tokens for UI authentication
- mTLS for gRPC communication
- Role-based access control

## Troubleshooting

### Common Issues
1. **UI can't connect to Control Plane**
   - Check Control Plane is running on port 50051
   - Verify network connectivity between containers

2. **Data Plane nodes not registering**
   - Check Control Plane Southbound API (port 50052)
   - Verify node configuration points to correct endpoint

3. **UI shows "Demo Mode"**
   - Control Plane API is not responding
   - Check logs for connection errors

### Log Locations
- **Control Plane:** Container logs via `docker logs`
- **UI:** Browser console + server logs
- **Data Plane:** Node logs via Control Plane API

## Next Steps

1. **Deploy the system** using docker-compose
2. **Access the UI** at http://localhost:3000
3. **Monitor nodes** registering in the dashboard
4. **Configure routes** through the UI
5. **Scale data plane** by adding more nodes

This architecture provides a complete, production-ready SLIM deployment with full UI management capabilities.