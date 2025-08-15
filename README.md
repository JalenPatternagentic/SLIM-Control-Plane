# SLIM Control Plane

A management layer and web interface for SLIM (Secure Lightweight Infrastructure for Messaging) systems. This repository provides containerized control plane services and a web dashboard that integrate with existing SLIM data plane deployments.

## Overview

The SLIM Control Plane extends SLIM data plane functionality with:

- **Management APIs**: Northbound and southbound gRPC APIs for configuration and monitoring
- **Web Dashboard**: Real-time monitoring interface with node management capabilities
- **Container Orchestration**: Docker-based deployment with service discovery
- **AWS ECS Integration**: Production deployment configurations for cloud environments

## Architecture

```
Web UI (3000) <-> Control Plane (50051/50052) <-> Data Plane (46357/46358)
   Node.js           Go Service                    Rust Binary
   164MB             39.1MB                        42.6MB
```

### Components

1. **Control Plane Service** (`slim/control-plane:latest`)
   - Go-based management service
   - Northbound API (port 50051) for web UI communication
   - Southbound API (port 50052) for data plane control
   - Configuration management and health monitoring

2. **Web UI Service** (`slim-ui:latest`)
   - Node.js server with gRPC-to-HTTP proxy
   - Real-time dashboard with multiple management pages
   - Connection status monitoring and mock data fallbacks
   - Responsive design with dark theme interface

3. **Data Plane Integration**
   - Connects to existing SLIM data plane containers
   - Uses service discovery for seamless communication
   - No modifications required to existing deployments

## Quick Start

### Prerequisites

- Docker and Docker Compose
- Existing SLIM data plane deployment
- Node.js 18+ (for UI development)

### Local Development

1. **Clone and Setup**
   ```bash
   git clone <repository-url>
   cd slim-control-plane
   ```

2. **Build Containers**
   ```bash
   # Build control plane (uses existing SLIM docker-bake.hcl)
   docker buildx bake control-plane
   
   # Build web UI
   docker build -t slim-ui:latest ./ui
   ```

3. **Start Services**
   ```bash
   docker-compose -f docker-compose.ui.yml up -d
   ```

4. **Access Dashboard**
   - Web UI: http://localhost:3000
   - Control Plane APIs: localhost:50051, localhost:50052

### Production Deployment

See [ECS_DEPLOYMENT_GUIDE.md](ECS_DEPLOYMENT_GUIDE.md) for AWS ECS deployment instructions.

## Repository Structure

```
slim-control-plane/
├── ui/                          # Web dashboard
│   ├── index.html              # Main dashboard interface
│   ├── app.js                  # Frontend JavaScript application
│   ├── server.js               # Node.js server with gRPC proxy
│   ├── package.json            # Node.js dependencies
│   └── Dockerfile              # UI container definition
├── control-plane/              # Go management service
│   ├── Dockerfile              # Control plane container
│   └── control-plane/          # Go source code and configs
├── terraform/                  # Infrastructure as code
│   └── main.tf                 # ECS deployment configuration
├── docker-compose.ui.yml       # Local orchestration
├── ECS_DEPLOYMENT_GUIDE.md     # AWS deployment guide
├── LOCAL_TESTING_GUIDE.md      # Local development guide
└── SLIM_UI_DEPLOYMENT_GUIDE.md # Architecture documentation
```

## Configuration

### Environment Variables

**Control Plane Container:**
- `DATA_PLANE_HOST`: Hostname of SLIM data plane (default: data-plane.slim.local)
- `DATA_PLANE_PORT`: Data plane control port (default: 46358)
- `BIND_ADDRESS`: Service bind address (default: 0.0.0.0)

**Web UI Container:**
- `CONTROL_PLANE_HOST`: Control plane hostname (default: control-plane.slim.local)
- `CONTROL_PLANE_PORT`: Control plane API port (default: 50051)
- `NODE_ENV`: Runtime environment (default: production)

### Network Ports

- **3000**: Web UI HTTP interface
- **50051**: Control plane northbound API (gRPC)
- **50052**: Control plane southbound API (gRPC)
- **46357**: Data plane message routing
- **46358**: Data plane node control

## Integration with Existing SLIM Deployments

### Docker Networks

The control plane connects to existing SLIM data plane containers through:

1. **Shared Docker Networks**: Use `docker network create slim-network`
2. **Service Discovery**: Automatic DNS resolution between containers
3. **Port-based Communication**: Standard SLIM protocol ports

### AWS ECS Integration

For ECS deployments:

1. **Same Cluster**: Deploy control plane services to existing SLIM cluster
2. **Service Discovery**: Use ECS service discovery for inter-service communication
3. **Security Groups**: Configure network access between services
4. **Load Balancing**: ALB integration for web UI access

## Development

### Web UI Development

```bash
cd ui
npm install
npm run dev  # Development server with hot reload
```

### Control Plane Development

The control plane uses the existing SLIM build system:

```bash
# From SLIM repository root
docker buildx bake control-plane
```

## Monitoring and Logging

### Health Checks

- Control plane: gRPC health probe on port 50051
- Web UI: HTTP health check on port 3000/health
- Data plane: Existing SLIM health monitoring

### CloudWatch Integration

For AWS deployments:
- Log groups: `/ecs/slim-control-plane`, `/ecs/slim-web-ui`
- Metrics: Service CPU/memory, target group health, ALB requests
- Auto-scaling: CPU-based scaling policies

## API Reference

### Control Plane APIs

**Northbound API (50051)**
- Node management and configuration
- Status monitoring and health checks
- Route configuration and updates

**Southbound API (50052)**
- Data plane communication
- Message routing control
- Node registration and discovery

### Web UI Endpoints

- `GET /`: Main dashboard interface
- `GET /health`: Health check endpoint
- `POST /api/*`: Proxied gRPC calls to control plane

## Deployment Options

### Local Development
```bash
docker-compose -f docker-compose.ui.yml up -d
```

### AWS ECS with Terraform
```bash
cd terraform
terraform init
terraform plan -var="vpc_id=vpc-xxx" -var="subnet_ids=[\"subnet-xxx\"]"
terraform apply
```

### Manual ECS Deployment
See [ECS_DEPLOYMENT_GUIDE.md](ECS_DEPLOYMENT_GUIDE.md) for step-by-step instructions.

## Security Considerations

- **Network Isolation**: Services communicate through private networks
- **Access Control**: Security groups restrict port access
- **TLS Encryption**: gRPC communication uses TLS in production
- **Authentication**: Integration with existing SLIM auth mechanisms

## Troubleshooting

### Common Issues

1. **Connection Failures**: Check service discovery configuration
2. **Port Conflicts**: Ensure ports 3000, 50051, 50052 are available
3. **Container Build Errors**: Verify Docker buildx and Node.js versions
4. **gRPC Errors**: Check control plane logs and network connectivity

### Debugging

```bash
# Check container logs
docker-compose -f docker-compose.ui.yml logs control-plane
docker-compose -f docker-compose.ui.yml logs ui

# Test API connectivity
curl http://localhost:3000/health
grpc_health_probe -addr=localhost:50051
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make changes and test locally
4. Submit a pull request with detailed description

## License

This project follows the same license as the main SLIM project.