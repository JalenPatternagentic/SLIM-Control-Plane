# SLIM Control Plane Documentation

## 📚 **Documentation Index**

Welcome to the SLIM Control Plane documentation. This directory contains comprehensive guides for understanding, deploying, and extending the system.

## 🚀 **Getting Started**

### **New to SLIM Control Plane?**
1. **[Getting Started Guide](../GETTING_STARTED.md)** - 5-minute setup and first run
2. **[Architecture Overview](ARCHITECTURE.md)** - Understand the system design
3. **[Local Setup](deployment/LOCAL_SETUP.md)** - Detailed local development setup

### **Quick Reference**
- **[Control Plane Explanation](../CONTROL_PLANE_EXPLANATION_FOR_DEMO.md)** - What the Control Plane actually does
- **[Agent Dependencies](../AGENT_DEPENDENCIES_SIMPLE.md)** - What you need to create agents

---

## 🏗️ **Architecture & Design**

### **Core Documentation**
- **[System Architecture](ARCHITECTURE.md)** - Complete system design and component relationships
- **[Protocol Compliance](../PROTOCOL_COMPLIANCE_ANALYSIS.md)** - SLIM protocol adherence analysis

### **Understanding the System**
```
📖 Start Here → ARCHITECTURE.md
              ↓
🚀 Setup     → deployment/LOCAL_SETUP.md  
              ↓
🤖 Agents    → examples/INTEGRATING_EXISTING_AGENTS.md
              ↓
📡 APIs      → api/API_REFERENCE.md
```

---

## 🚀 **Deployment Guides**

### **Environment Setup**
- **[Local Development](deployment/LOCAL_SETUP.md)** - Complete local setup with Docker
- **[AWS Production](deployment/AWS_DEPLOYMENT.md)** - Enterprise AWS ECS deployment
- **[Production Configuration](deployment/PRODUCTION_CONFIG.md)** *(Coming Soon)*

### **Deployment Decision Tree**
```
Development/Demo → deployment/LOCAL_SETUP.md
                ↓
Production AWS  → deployment/AWS_DEPLOYMENT.md  
                ↓
Custom Deploy   → DEVELOPMENT.md
```

---

## 📡 **API Documentation**

### **Complete API Reference**
- **[HTTP REST API](api/API_REFERENCE.md)** - Complete REST API documentation
- **[gRPC Services](api/API_REFERENCE.md#grpc-apis)** - Northbound and Southbound gRPC APIs
- **[Authentication](api/API_REFERENCE.md#authentication--security)** - Security and auth patterns

### **API Quick Reference**
| Service | Port | Purpose | Documentation |
|---------|------|---------|---------------|
| **HTTP API** | 8080 | Dashboard data, agent management | [REST API](api/API_REFERENCE.md) |
| **Northbound gRPC** | 50051 | Management operations | [gRPC APIs](api/API_REFERENCE.md#grpc-apis) |
| **Southbound gRPC** | 50052 | Agent connections | [gRPC APIs](api/API_REFERENCE.md#grpc-apis) |

---

## 🤖 **Agent Development**

### **Agent Integration Guides**
- **[Integrating Existing Agents](examples/INTEGRATING_EXISTING_AGENTS.md)** - Add monitoring to existing agents
- **[Agent Dependencies](../SLIM_AGENT_DEPENDENCIES.md)** - Complete dependency guide
- **[New Agent Requirements](../NEW_AGENT_REQUIREMENTS.md)** - Simple agent creation guide

### **Agent Development Path**
```
Have Existing Agent? → examples/INTEGRATING_EXISTING_AGENTS.md
                    ↓
Need New Agent?     → NEW_AGENT_REQUIREMENTS.md
                    ↓
Advanced Features?  → DEVELOPMENT.md
```

---

## 🛠️ **Development & Contributing**

### **Developer Resources**
- **[Development Guide](DEVELOPMENT.md)** - Contributing, extending, building features
- **[Troubleshooting](TROUBLESHOOTING.md)** - Common issues and solutions
- **[Agent Dependencies](../SLIM_AGENT_DEPENDENCIES.md)** - Complete dependency reference

### **Contributing Workflow**
```
Read → DEVELOPMENT.md
     ↓
Setup → deployment/LOCAL_SETUP.md
     ↓  
Build → DEVELOPMENT.md#development-workflow
     ↓
Test → DEVELOPMENT.md#testing-strategies
```

---

## 🔍 **Troubleshooting & Support**

### **Problem Resolution**
- **[Troubleshooting Guide](TROUBLESHOOTING.md)** - Common issues and solutions
- **[Quick Diagnosis](TROUBLESHOOTING.md#quick-diagnosis-commands)** - Health check scripts
- **[Recovery Procedures](TROUBLESHOOTING.md#recovery-procedures)** - System recovery steps

### **Common Issues Quick Links**
| Problem | Solution |
|---------|----------|
| **Containers won't start** | [Port Conflicts](TROUBLESHOOTING.md#containers-wont-start) |
| **Agents can't connect** | [Connection Issues](TROUBLESHOOTING.md#agent-connection-issues) |
| **Dashboard shows no data** | [Data Issues](TROUBLESHOOTING.md#dashboard-shows-no-data) |
| **CPU monitoring not working** | [CPU Issues](TROUBLESHOOTING.md#cpu-monitoring-not-working) |

---

## 📊 **Reference Materials**

### **Technical Specifications**
- **[Protocol Compliance Analysis](../PROTOCOL_COMPLIANCE_ANALYSIS.md)** - SLIM protocol adherence
- **[Dependency Analysis](../DEPENDENCY_REDUNDANCY_ISSUE.md)** - Architecture decisions

### **Configuration References**
- **[Docker Configuration](../docker-compose.yml)** - Complete service orchestration
- **[SLIM Server Config](../config/slim-node-config.yaml)** - SLIM Data Plane configuration
- **[Control Plane Config](../control-plane/config/config.yaml)** - Control Plane settings

---

## 🎯 **Documentation Navigation**

### **By User Type**

#### **👨‍💼 Managers/Stakeholders**
1. **[README](../README.md)** - Project overview and features
2. **[Control Plane Explanation](../CONTROL_PLANE_EXPLANATION_FOR_DEMO.md)** - What it actually does
3. **[Architecture Overview](ARCHITECTURE.md)** - High-level system design

#### **👩‍💻 Developers**
1. **[Getting Started](../GETTING_STARTED.md)** - Quick setup
2. **[Development Guide](DEVELOPMENT.md)** - Building and contributing
3. **[API Reference](api/API_REFERENCE.md)** - Complete API docs
4. **[Agent Integration](examples/INTEGRATING_EXISTING_AGENTS.md)** - Adding monitoring to existing agents

#### **🚀 DevOps/Infrastructure**
1. **[Local Setup](deployment/LOCAL_SETUP.md)** - Development environment
2. **[AWS Deployment](deployment/AWS_DEPLOYMENT.md)** - Production deployment
3. **[Troubleshooting](TROUBLESHOOTING.md)** - Operations and maintenance

#### **🤖 Agent Developers**
1. **[Agent Dependencies](../AGENT_DEPENDENCIES_SIMPLE.md)** - What you need to install
2. **[Integrating Existing Agents](examples/INTEGRATING_EXISTING_AGENTS.md)** - Add monitoring to your agents
3. **[New Agent Guide](../NEW_AGENT_REQUIREMENTS.md)** - Creating agents from scratch

---

## 📖 **Quick Start Paths**

### **Path 1: "I want to demo this system"**
1. [Getting Started](../GETTING_STARTED.md) → Start system in 5 minutes
2. [Control Plane Explanation](../CONTROL_PLANE_EXPLANATION_FOR_DEMO.md) → Understand what to show

### **Path 2: "I want to integrate my existing agent"**
1. [Agent Dependencies](../AGENT_DEPENDENCIES_SIMPLE.md) → Install requirements
2. [Integrating Existing Agents](examples/INTEGRATING_EXISTING_AGENTS.md) → Add monitoring
3. [Troubleshooting](TROUBLESHOOTING.md) → If issues arise

### **Path 3: "I want to deploy this to production"**
1. [Architecture](ARCHITECTURE.md) → Understand the system
2. [AWS Deployment](deployment/AWS_DEPLOYMENT.md) → Production setup
3. [API Reference](api/API_REFERENCE.md) → Integration details

### **Path 4: "I want to extend/contribute"**
1. [Development Guide](DEVELOPMENT.md) → Developer setup
2. [Local Setup](deployment/LOCAL_SETUP.md) → Development environment
3. [API Reference](api/API_REFERENCE.md) → API integration

---

## ✅ **Document Status**

| Document | Status | Purpose |
|----------|--------|---------|
| [Getting Started](../GETTING_STARTED.md) | ✅ Complete | Quick 5-minute setup |
| [Architecture](ARCHITECTURE.md) | ✅ Complete | System design overview |
| [API Reference](api/API_REFERENCE.md) | ✅ Complete | Complete API documentation |
| [Development Guide](DEVELOPMENT.md) | ✅ Complete | Contributing and extending |
| [Troubleshooting](TROUBLESHOOTING.md) | ✅ Complete | Problem resolution |
| [Local Setup](deployment/LOCAL_SETUP.md) | ✅ Complete | Development environment |
| [AWS Deployment](deployment/AWS_DEPLOYMENT.md) | ✅ Complete | Production deployment |
| [Agent Integration](examples/INTEGRATING_EXISTING_AGENTS.md) | ✅ Complete | Existing agent integration |

---

## 🔗 **External Resources**

### **SLIM Protocol**
- **[Original SLIM Repository](https://github.com/agntcy/slim)** - Standard SLIM protocol
- **[SLIM Documentation](https://slim.agntcy.com)** - Official SLIM docs
- **[slim_bindings](https://pypi.org/project/slim-bindings/)** - Python SLIM library

### **Technologies Used**
- **[gRPC Documentation](https://grpc.io/docs/)** - gRPC protocol and tools
- **[Protocol Buffers](https://developers.google.com/protocol-buffers)** - Message format
- **[Docker Compose](https://docs.docker.com/compose/)** - Container orchestration
- **[AWS ECS](https://docs.aws.amazon.com/ecs/)** - Container service documentation

---

**💡 Start with [Getting Started](../GETTING_STARTED.md) for immediate setup, or [Architecture](ARCHITECTURE.md) for system understanding.**