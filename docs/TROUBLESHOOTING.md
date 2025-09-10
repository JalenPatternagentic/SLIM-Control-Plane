# Troubleshooting Guide

## 🚨 **Quick Diagnosis Commands**

### **System Health Check Script**
```bash
#!/bin/bash
echo "🔍 SLIM Control Plane Diagnostic Report"
echo "========================================="

echo "📦 Docker Container Status:"
docker-compose ps

echo -e "\n🏥 Service Health Checks:"
curl -s http://localhost:8080/api/health | jq '.status' || echo "❌ Control Plane unreachable"
curl -s http://localhost:8081/health | jq '.status' || echo "❌ World Map unreachable" 
curl -s -o /dev/null -w "Dashboard: %{http_code}\n" http://localhost:3000

echo -e "\n🤖 Agent Status:"
curl -s http://localhost:8080/api/nodes | jq '.total_nodes' || echo "❌ Cannot get node count"

echo -e "\n🐳 Docker Network:"
docker network ls | grep slim

echo -e "\n💾 Docker Resources:"
docker system df

echo "✅ Diagnostic complete"
```

---

## 🔧 **Common Issues & Solutions**

### **1. Containers Won't Start**

#### **Problem: Port conflicts**
```
ERROR: bind: address already in use
```

**Solution:**
```bash
# Find what's using the ports
lsof -i :3000 -i :8080 -i :8081 -i :50051 -i :50052 -i :46357 -i :46358

# Kill conflicting processes
sudo kill -9 $(lsof -t -i:8080)  # Replace with actual conflicting port

# Clean Docker state and restart
docker-compose down -v
docker system prune -f
docker-compose up --build
```

#### **Problem: Docker daemon not running**
```
Cannot connect to the Docker daemon at unix:///var/run/docker.sock
```

**Solution:**
```bash
# Start Docker daemon
sudo systemctl start docker          # Linux
brew services start docker           # macOS
# Start Docker Desktop                # Windows

# Verify Docker is running
docker info
```

#### **Problem: Insufficient memory**
```
ERROR: failed to create container: insufficient memory
```

**Solution:**
```bash
# Check available memory
free -h                              # Linux
vm_stat | grep "Pages free"          # macOS

# Increase Docker memory limit (Docker Desktop)
# Settings → Resources → Memory → Increase to 4GB+

# Clean unused Docker resources
docker system prune -a --volumes
```

### **2. Services Start But Don't Respond**

#### **Problem: Services show as running but health checks fail**
```bash
# Check container logs
docker-compose logs control-plane --tail 50
docker-compose logs worldmap-service --tail 50
docker-compose logs ui --tail 50
docker-compose logs slim-data-plane --tail 50
```

**Solution:**
```bash
# Restart specific service
docker-compose restart control-plane

# Check internal network connectivity
docker exec -it slim-control-plane-control-plane-1 ping slim-data-plane
docker exec -it slim-control-plane-control-plane-1 ping worldmap-service

# Verify environment variables
docker-compose exec control-plane env | grep SLIM
```

#### **Problem: SLIM Data Plane connection refused**
```
Error: failed to connect to slim-data-plane:46358
```

**Solution:**
```bash
# Check SLIM Data Plane logs
docker-compose logs slim-data-plane

# Verify SLIM container is using correct image
docker-compose config | grep -A 5 slim-data-plane

# Test Data Plane directly
curl http://localhost:46358/health || echo "Data Plane not responding"

# Recreate Data Plane container
docker-compose stop slim-data-plane
docker-compose rm -f slim-data-plane
docker-compose up slim-data-plane
```

### **3. Agent Connection Issues**

#### **Problem: Agents can't register with Control Plane**
```
❌ gRPC Controller: Connection timeout to localhost:50052
```

**Solution:**
```bash
# Verify Control Plane gRPC service
grpcurl -plaintext localhost:50052 list

# Check firewall/network
telnet localhost 50052

# Verify gRPC server is listening
docker-compose exec control-plane netstat -tlnp | grep 50052

# Check Control Plane logs for gRPC service startup
docker-compose logs control-plane | grep "gRPC\|50052"
```

#### **Problem: Python import errors in agents**
```
ModuleNotFoundError: No module named 'grpc'
```

**Solution:**
```bash
# Verify agent environment
cd pa-slim-agents
source venv/bin/activate

# Install missing dependencies
pip install grpcio grpcio-tools psutil aiohttp

# Verify installations
python -c "import grpc, psutil, aiohttp; print('✅ All imports working')"

# Check Python path
python -c "import sys; print('\n'.join(sys.path))"
```

#### **Problem: Agent registration succeeds but no CPU monitoring**
```
✅ Agent registered but CPU shows 0.0%
```

**Solution:**
```bash
# Test psutil directly
python -c "import psutil; print(f'CPU: {psutil.cpu_percent(interval=1)}%')"

# Check if CPU monitoring task is running
# Add debug prints to agent code:
# print(f"📊 CPU Report: {cpu_usage}%")

# Verify Control Plane receives CPU data
curl http://localhost:8080/api/message-stats | jq '.nodes[] | {id, cpu_usage}'
```

### **4. Dashboard Issues**

#### **Problem: Dashboard loads but shows no data**
```
Dashboard shows "No agents connected" but agents are running
```

**Solution:**
```bash
# Check if agents are actually registered
curl http://localhost:8080/api/nodes | jq '.nodes | length'

# Verify dashboard API calls
# Open browser dev tools → Network tab
# Look for failed API calls to /api/nodes or /api/performance

# Check CORS issues
curl -H "Origin: http://localhost:3000" http://localhost:8080/api/nodes

# Restart UI service
docker-compose restart ui
```

#### **Problem: JavaScript errors in browser console**
```
TypeError: Cannot read property 'nodes' of null
```

**Solution:**
```bash
# Check API response format
curl http://localhost:8080/api/nodes | jq

# Verify response includes nodes array
curl http://localhost:8080/api/nodes | jq '.nodes'

# Check for null responses
curl http://localhost:8080/api/performance | jq
```

#### **Problem: CPU gauges not updating**
```
Circular CPU gauges stuck at 0% or not visible
```

**Solution:**
```bash
# Verify CPU data in API
curl http://localhost:8080/api/message-stats | jq '.nodes[] | {id, cpu_usage}'

# Check browser console for SVG errors
# Open browser dev tools → Console

# Verify JavaScript is parsing numbers correctly
# Check if cpu_usage values are valid numbers, not strings
```

### **5. AWS Integration Issues**

#### **Problem: World Map shows "AWS Status: DISABLED"**
```
World Map loads but shows no AWS regions
```

**Solution:**
```bash
# Check AWS credentials (if configured)
aws sts get-caller-identity

# Verify World Map service logs
docker-compose logs worldmap-service

# Test World Map API directly
curl http://localhost:8081/api/worldmap | jq

# Check if World Map can reach Control Plane
docker-compose exec worldmap-service curl http://control-plane:8080/api/health
```

#### **Problem: ECS cluster not detected**
```
AWS integration enabled but no clusters shown
```

**Solution:**
```bash
# Check AWS region configuration
docker-compose exec control-plane env | grep AWS

# Verify ECS permissions
aws ecs list-clusters --region us-west-2

# Check World Map service configuration
docker-compose exec worldmap-service env | grep AWS
```

---

## 🔍 **Advanced Debugging**

### **Network Connectivity Debugging**
```bash
# Check Docker network
docker network inspect slim-control-plane_default

# Test inter-container connectivity
docker-compose exec control-plane ping worldmap-service
docker-compose exec control-plane ping slim-data-plane
docker-compose exec control-plane ping ui

# Check port accessibility from containers
docker-compose exec control-plane nc -zv slim-data-plane 46358
docker-compose exec ui nc -zv control-plane 8080
```

### **gRPC Debugging**
```bash
# Install grpcurl for testing
go install github.com/fullstorydev/grpcurl/cmd/grpcurl@latest

# List available gRPC services
grpcurl -plaintext localhost:50051 list
grpcurl -plaintext localhost:50052 list

# Test specific gRPC calls
grpcurl -plaintext localhost:50051 controlplane.v1.NodeService/ListNodes

# Check gRPC service reflection
grpcurl -plaintext localhost:50052 grpc.reflection.v1alpha.ServerReflection/ServerReflectionInfo
```

### **Database Issues**
```bash
# Check Control Plane database state
docker-compose exec control-plane ls -la /data

# View in-memory database content (if exposed)
curl http://localhost:8080/api/nodes | jq '.nodes[] | {id, status}'

# Reset database by restarting Control Plane
docker-compose restart control-plane
```

### **Performance Issues**
```bash
# Check container resource usage
docker stats

# Monitor logs in real-time
docker-compose logs -f control-plane

# Check for memory leaks
docker-compose exec control-plane ps aux

# Monitor agent CPU reporting
curl -s http://localhost:8080/api/message-stats | watch -n 2 jq '.nodes[] | {id, cpu_usage}'
```

---

## 🛠️ **Recovery Procedures**

### **Complete System Reset**
```bash
# Nuclear option: complete clean restart
docker-compose down -v          # Stop and remove volumes
docker system prune -a          # Remove all unused Docker resources
docker volume prune             # Remove unused volumes

# Rebuild everything
docker-compose up --build --force-recreate
```

### **Selective Service Reset**
```bash
# Reset specific service
docker-compose stop control-plane
docker-compose rm -f control-plane
docker-compose up --build control-plane

# Reset agent environment
cd pa-slim-agents
rm -rf venv
python3 -m venv venv
source venv/bin/activate
pip install -r requirements.txt
pip install grpcio psutil aiohttp
```

### **Configuration Reset**
```bash
# Reset to default configuration
git checkout HEAD -- config/
git checkout HEAD -- docker-compose.yml

# Verify configuration is valid
docker-compose config --quiet
```

---

## 📊 **Monitoring and Logging**

### **Real-time Log Monitoring**
```bash
# Watch all logs
docker-compose logs -f

# Watch specific service
docker-compose logs -f control-plane

# Filter logs by level
docker-compose logs control-plane | grep ERROR
docker-compose logs control-plane | grep -E "(ERROR|WARN)"
```

### **Log Analysis**
```bash
# Check for common error patterns
docker-compose logs control-plane | grep -E "(connection refused|timeout|failed)"

# Monitor gRPC connection attempts
docker-compose logs control-plane | grep -E "(gRPC|50052|southbound)"

# Monitor agent registrations
docker-compose logs control-plane | grep -E "(register|agent|node)"
```

### **Performance Monitoring**
```bash
# Monitor system resources
docker stats --no-stream

# Monitor API response times
time curl -s http://localhost:8080/api/nodes > /dev/null

# Monitor agent CPU reporting
watch -n 5 'curl -s http://localhost:8080/api/message-stats | jq ".nodes[] | {id, cpu_usage}"'
```

---

## 🔧 **Configuration Issues**

### **Environment Variable Problems**
```bash
# Check environment variables in containers
docker-compose exec control-plane env | grep -E "(AWS|SLIM|LOG)"

# Verify configuration loading
docker-compose logs control-plane | grep -E "(config|configuration)"

# Test with custom environment
AWS_REGION=us-east-1 docker-compose up --build
```

### **Docker Compose Issues**
```bash
# Validate docker-compose.yml
docker-compose config --quiet

# Check for syntax errors
docker-compose config

# Test with minimal setup
docker-compose up slim-data-plane control-plane  # Start just core services
```

---

## ⚡ **Emergency Procedures**

### **System Not Responding**
1. **Check Docker daemon**: `docker info`
2. **Check system resources**: `free -h` and `df -h`
3. **Restart Docker**: `sudo systemctl restart docker`
4. **Clean restart**: `docker-compose down -v && docker-compose up --build`

### **Data Loss Recovery**
1. **No persistent data**: System uses in-memory storage
2. **Restart recovers**: `docker-compose restart`
3. **Configuration preserved**: Git repository has all configs

### **Demo Day Emergency**
```bash
# 30-second recovery procedure
docker-compose down
docker-compose up --build -d
sleep 30

# Verify everything works
curl http://localhost:8080/api/health
curl http://localhost:3000
echo "✅ Demo ready"
```

---

## 📞 **Support Information**

### **Self-Diagnosis Checklist**
Before asking for help, verify:

- [ ] All 4 containers running: `docker-compose ps`
- [ ] All health checks pass: `curl localhost:8080/api/health`
- [ ] Dashboard loads: `curl localhost:3000`
- [ ] Agents can install dependencies: `pip install grpcio psutil`
- [ ] No port conflicts: `lsof -i :8080 -i :3000 -i :8081`

### **Information to Collect**
When reporting issues, include:

```bash
# System information
uname -a
docker --version
docker-compose --version
python3 --version

# Service status
docker-compose ps
docker-compose logs control-plane --tail 20

# API responses
curl -s http://localhost:8080/api/health | jq
curl -s http://localhost:8080/api/nodes | jq '.total_nodes'
```

### **Common Error Patterns**

| Error Pattern | Cause | Solution |
|---------------|-------|----------|
| `connection refused` | Service not started | Check `docker-compose ps` |
| `bind: address already in use` | Port conflict | Kill process using port |
| `No module named 'grpc'` | Missing Python deps | `pip install grpcio` |
| `timeout` | Network/firewall issue | Check `docker network ls` |
| `404 Not Found` | Wrong endpoint | Verify URL and port |

### **Log Investigation Guide**
```bash
# Error investigation workflow
echo "1. Check container status:"
docker-compose ps | grep -v Up

echo "2. Check recent errors:"
docker-compose logs --since 5m | grep -i error

echo "3. Check connectivity:"
docker-compose exec control-plane curl -s http://slim-data-plane:46358/health

echo "4. Check API responses:"
curl -s http://localhost:8080/api/health | jq
```

---

## 🎯 **Specific Scenarios**

### **"Demo Day - Nothing Works"**
```bash
# Emergency reset (2 minutes)
docker-compose down -v
docker system prune -f -a
docker-compose up --build -d

# Wait for startup
sleep 60

# Verify core functionality
curl http://localhost:8080/api/health
curl http://localhost:3000

# Start agents for live demo
cd pa-slim-agents/agentic_agents
python question_agent_local.py &
python answer_agent_local.py &

# Verify agents appeared
sleep 10
curl http://localhost:8080/api/nodes | jq '.total_nodes'
```

### **"New Developer Setup"**
```bash
# Complete fresh setup verification
git clone <repo>
cd SLIM-Control-Plane

# Verify prerequisites
docker --version || echo "❌ Install Docker first"
python3 --version || echo "❌ Install Python first"

# Start system
docker-compose up --build

# Wait and test (in new terminal)
sleep 60
curl http://localhost:8080/api/health | jq '.status'
```

### **"Production Deployment Issues"**
```bash
# Check production-specific issues
echo "🏭 Production Environment Check:"

# Environment variables
env | grep -E "(AWS|SLIM|PRODUCTION)"

# Network security
curl -v http://your-domain:8080/api/health

# SSL/TLS issues
openssl s_client -connect your-domain:443 -servername your-domain

# Load balancer health
curl -H "Host: your-domain" http://load-balancer-ip/api/health
```

---

## 🔄 **Maintenance Procedures**

### **Regular Health Checks**
```bash
# Weekly system check
docker-compose exec control-plane df -h    # Disk usage
docker system df                           # Docker space usage
docker-compose logs --since 24h | grep ERROR  # Recent errors

# Monthly cleanup
docker system prune -a                     # Remove unused images
docker volume prune                        # Remove unused volumes
```

### **Log Rotation**
```bash
# Configure Docker log rotation
cat > /etc/docker/daemon.json << EOF
{
  "log-driver": "json-file",
  "log-opts": {
    "max-size": "10m",
    "max-file": "3"
  }
}
EOF

sudo systemctl restart docker
```

### **Backup Procedures**
```bash
# Backup configuration
tar -czf slim-config-backup.tar.gz config/ docker-compose.yml

# Backup agent environments
tar -czf agent-env-backup.tar.gz pa-slim-agents/

# Restore from backup
tar -xzf slim-config-backup.tar.gz
```

---

## 📱 **Quick Reference Commands**

### **System Commands**
```bash
# Start system
docker-compose up --build

# Stop system  
docker-compose down

# Restart specific service
docker-compose restart control-plane

# View logs
docker-compose logs -f control-plane

# Health check
curl http://localhost:8080/api/health
```

### **Agent Commands**
```bash
# Start agents
cd pa-slim-agents/agentic_agents
python question_agent_local.py &
python answer_agent_local.py &

# Check agent status
curl http://localhost:8080/api/nodes | jq

# Monitor CPU reporting
watch -n 5 'curl -s http://localhost:8080/api/message-stats | jq ".nodes[].cpu_usage"'
```

### **Development Commands**
```bash
# Hot-reload Control Plane
docker-compose stop control-plane
cd control-plane && go run main.go

# Hot-reload UI
docker-compose stop ui  
cd ui && node server.js

# Reset everything
docker-compose down -v && docker-compose up --build
```

**For additional help, check the [Architecture Documentation](ARCHITECTURE.md) and [API Reference](api/API_REFERENCE.md).**