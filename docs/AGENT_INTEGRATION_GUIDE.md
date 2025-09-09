# SLIM Agent Integration Guide

**Enterprise SLIM Control Plane Integration Documentation**

---

## Overview

This guide provides comprehensive instructions for integrating custom agents with the SLIM (Secure Low-Latency Interactive Messaging) Control Plane's enhanced monitoring system. Integration enables automatic agent discovery, real-time performance tracking, and enterprise-grade operational visibility.

## Integration Benefits

### Automated Agent Discovery
- **Cisco-Style Identification**: Auto-generated identifiers following `CSR-{AGENT}-001` format
- **Network Topology Mapping**: Automatic IP address and endpoint detection
- **Service Classification**: Intelligent agent type categorization

### Real-Time Monitoring
- **Live Message Tracking**: Thread-safe message counters with sub-second precision
- **Activity Timestamping**: Comprehensive last-seen and registration tracking
- **Performance Metrics**: Latency, throughput, and connection health monitoring

### Enterprise Dashboard Integration
- **Professional Interface**: Real-time visualization in centralized operations dashboard
- **Geographic Distribution**: Integration with AWS world map visualization
- **Operational Intelligence**: Historical trends and performance analytics

---

## Architecture Requirements

### Network Connectivity
**Primary Endpoint**: SLIM Control Plane Southbound gRPC API
- **Port**: 50052
- **Protocol**: gRPC with Protocol Buffers
- **Security**: TLS optional for development, required for production

### Communication Pattern
```
Agent → gRPC Connection → Control Plane Southbound (50052) → Enhanced Monitoring Database → Web Dashboard (3000)
```

### Message Flow
1. **Initial Registration**: Agent connects and sends node registration
2. **Activity Updates**: Periodic heartbeat messages for live tracking  
3. **Auto-Detection**: Control plane extracts metadata from gRPC peer context
4. **Dashboard Display**: Real-time updates in monitoring interface

---

## Dependencies

### Python Environment
```bash
# Core gRPC dependencies
pip install grpcio>=1.50.0 grpcio-tools>=1.50.0

# Protocol buffer support
pip install protobuf>=4.21.0

# Async runtime
pip install asyncio

# Optional: Enhanced logging
pip install structlog
```

### Go Environment
```go
// go.mod dependencies
module your-agent

go 1.21

require (
    google.golang.org/grpc v1.58.0
    google.golang.org/protobuf v1.31.0
    github.com/agntcy/slim/control-plane/common v0.0.0
)
```

### Node.js Environment
```json
{
  "dependencies": {
    "@grpc/grpc-js": "^1.9.0",
    "@grpc/proto-loader": "^0.7.0",
    "protobufjs": "^7.2.0"
  }
}
```

---

## Implementation Patterns

### Registration Protocol
All agents must implement the following registration sequence:

1. **Establish gRPC Connection** to southbound API (port 50052)
2. **Send Initial Registration** using `SaveNode` RPC call
3. **Maintain Connection** with periodic activity updates
4. **Handle Reconnection** for resilient operation

### Enhanced Metadata Extraction
The control plane automatically extracts:

- **IP Address**: From gRPC peer connection context
- **Cisco Identifier**: Generated using `CSR-{PARSED_AGENT_NAME}-001` pattern
- **Agent Classification**: Derived from node identifier patterns
- **Endpoint Information**: Connection details and port mapping

### Message Counter Integration
Each gRPC call to the southbound API increments the agent's message counter:
- **Registration Message**: Initial connection (+1)
- **Activity Updates**: Periodic heartbeats (+1 each)
- **Custom Messages**: Application-specific communications (+1 each)

---

## Code Examples

### Python Implementation
```python
import asyncio
import grpc
import logging
from datetime import datetime
from typing import Optional

class EnterpriseAgent:
    """Enterprise-grade SLIM agent with enhanced monitoring"""
    
    def __init__(self, agent_config: dict):
        self.node_id = agent_config['node_id']
        self.control_plane_endpoint = agent_config.get('control_plane', 'localhost:50052')
        self.update_interval = agent_config.get('update_interval', 30)
        
        # Enterprise logging
        logging.basicConfig(level=logging.INFO, 
                          format='%(asctime)s [%(levelname)s] %(name)s: %(message)s')
        self.logger = logging.getLogger(f'SLIM.Agent.{self.node_id}')
        
        # Connection management
        self.channel: Optional[grpc.aio.Channel] = None
        self.connected = False
        self.message_count = 0
        
    async def initialize(self):
        """Initialize agent and connect to control plane"""
        self.logger.info(f"Initializing enterprise agent: {self.node_id}")
        
        # Establish control plane connection
        await self._connect_to_control_plane()
        
        # Register for enhanced monitoring
        await self._register_with_monitoring()
        
        # Start maintenance tasks
        asyncio.create_task(self._maintenance_loop())
        
        self.logger.info("Agent initialization complete")
        
    async def _connect_to_control_plane(self):
        """Establish gRPC connection to control plane southbound API"""
        try:
            self.channel = grpc.aio.insecure_channel(self.control_plane_endpoint)
            await asyncio.wait_for(self.channel.channel_ready(), timeout=10.0)
            
            # Create service stub (implement with actual protobuf)
            # self.control_plane_stub = controlplane_pb2_grpc.SouthboundAPIStub(self.channel)
            
            self.connected = True
            self.logger.info(f"Connected to control plane: {self.control_plane_endpoint}")
            
        except Exception as e:
            self.logger.error(f"Control plane connection failed: {e}")
            raise
            
    async def _register_with_monitoring(self):
        """Register with enhanced monitoring system"""
        # Implementation will use actual protobuf messages
        # This results in automatic:
        # - Cisco ID generation (CSR-{AGENT}-001)
        # - IP address extraction from gRPC peer
        # - Dashboard entry creation
        
        self.message_count += 1
        self.logger.info("Registered with enhanced monitoring system")
        
    async def _maintenance_loop(self):
        """Periodic maintenance and activity reporting"""
        while self.connected:
            try:
                await asyncio.sleep(self.update_interval)
                
                # Send activity heartbeat
                # await self.control_plane_stub.SaveNode(activity_message)
                
                self.message_count += 1
                self.logger.debug(f"Activity update sent (total messages: {self.message_count})")
                
            except Exception as e:
                self.logger.warning(f"Maintenance loop error: {e}")
                
    async def shutdown(self):
        """Graceful shutdown with control plane notification"""
        self.logger.info("Initiating graceful shutdown")
        self.connected = False
        
        if self.channel:
            await self.channel.close()
            
        self.logger.info("Shutdown complete")

# Enterprise agent configuration
AGENT_CONFIG = {
    'node_id': 'cisco/enterprise/production_agent',
    'control_plane': 'localhost:50052',
    'update_interval': 30
}

async def main():
    agent = EnterpriseAgent(AGENT_CONFIG)
    await agent.initialize()
    
    # Custom agent logic implementation
    try:
        while agent.connected:
            await asyncio.sleep(1)
    except KeyboardInterrupt:
        await agent.shutdown()

if __name__ == "__main__":
    asyncio.run(main())
```

### Go Implementation
```go
package main

import (
    "context"
    "log"
    "time"
    
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
)

type EnterpriseAgent struct {
    nodeID           string
    controlPlaneAddr string
    conn             *grpc.ClientConn
    connected        bool
    messageCount     int64
}

func NewEnterpriseAgent(nodeID, controlPlaneAddr string) *EnterpriseAgent {
    return &EnterpriseAgent{
        nodeID:           nodeID,
        controlPlaneAddr: controlPlaneAddr,
        messageCount:     0,
    }
}

func (a *EnterpriseAgent) Initialize() error {
    log.Printf("Initializing enterprise agent: %s", a.nodeID)
    
    // Connect to control plane southbound API
    conn, err := grpc.Dial(a.controlPlaneAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
        return err
    }
    
    a.conn = conn
    a.connected = true
    
    // Register with enhanced monitoring
    if err := a.registerWithMonitoring(); err != nil {
        return err
    }
    
    // Start maintenance routines
    go a.maintenanceLoop()
    
    log.Printf("Agent initialization complete")
    return nil
}

func (a *EnterpriseAgent) registerWithMonitoring() error {
    // Implementation with actual protobuf client
    // Results in automatic enhanced monitoring features
    
    a.messageCount++
    log.Printf("Registered with enhanced monitoring (message count: %d)", a.messageCount)
    return nil
}

func (a *EnterpriseAgent) maintenanceLoop() {
    ticker := time.NewTicker(30 * time.Second)
    defer ticker.Stop()
    
    for range ticker.C {
        if !a.connected {
            break
        }
        
        // Send activity update
        a.messageCount++
        log.Printf("Activity update sent (total: %d)", a.messageCount)
    }
}

func (a *EnterpriseAgent) Shutdown() {
    log.Printf("Shutting down agent: %s", a.nodeID)
    a.connected = false
    
    if a.conn != nil {
        a.conn.Close()
    }
    
    log.Printf("Shutdown complete")
}

func main() {
    agent := NewEnterpriseAgent("cisco/enterprise/production_agent", "localhost:50052")
    
    if err := agent.Initialize(); err != nil {
        log.Fatalf("Agent initialization failed: %v", err)
    }
    defer agent.Shutdown()
    
    // Keep agent running
    select {}
}
```

---

## Production Deployment

### Container Configuration
```dockerfile
FROM python:3.11-slim

WORKDIR /app

# Install dependencies
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

# Copy agent code
COPY . .

# Production configuration
ENV SLIM_CONTROL_PLANE=production-control-plane:50052
ENV AGENT_LOG_LEVEL=INFO
ENV AGENT_UPDATE_INTERVAL=30

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
  CMD python3 health_check.py || exit 1

# Run agent
CMD ["python3", "agent.py"]
```

### Environment Configuration
```bash
# Production environment variables
SLIM_CONTROL_PLANE_ENDPOINT=your-control-plane:50052
AGENT_NODE_ID=cisco/production/your_agent
AGENT_TYPE=your_agent_type
AGENT_REGION=us-west-2
LOG_LEVEL=INFO
UPDATE_INTERVAL=30
```

---

## Monitoring Integration

### Dashboard Visibility
Once integrated, agents appear in the monitoring dashboard with:

- **Enterprise Identification**: `CSR-{AGENT_TYPE}-001` format
- **Network Information**: Auto-detected IP addresses and ports
- **Performance Metrics**: Real-time message throughput and latency
- **Operational Status**: Connection health and activity indicators

### API Endpoints
Monitor your agents via REST API:

```bash
# List all connected agents
GET http://localhost:8080/api/nodes

# Get message statistics
GET http://localhost:8080/api/message-stats

# Agent registration endpoint
POST http://localhost:8080/api/register-node
```

---

## Support and Troubleshooting

### Common Integration Issues

**Connection Refused**: Verify control plane is running on port 50052
```bash
curl http://localhost:8080/api/health
netstat -an | grep 50052
```

**Agent Not Visible**: Check gRPC connection and registration success
```bash
docker logs your-agent-container
curl http://localhost:8080/api/nodes
```

**Message Counter Not Updating**: Ensure periodic updates are being sent
```bash
curl http://localhost:8080/api/message-stats
```

### Enterprise Support
For enterprise deployments and advanced integration scenarios, refer to the comprehensive documentation in the [`control-plane/`](../control-plane/) directory.

---

**Document Version**: 2.0  
**Last Updated**: 2025-09-09  
**Compatibility**: SLIM Control Plane v2.0+