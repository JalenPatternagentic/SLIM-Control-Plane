# SLIM Control Plane Deployment Instructions

## Quick Deployment to `slim-agents-cluster`

### Prerequisites
- AWS CLI configured with appropriate permissions
- Docker installed and running
- Access to `slim-agents-cluster` in `us-west-2`

### Deploy Control Plane

```bash
# Navigate to project directory
cd SLIM-Control-Plane

# Run deployment script
./deploy-control-plane-only.sh
```

### What the Script Does

1. **Creates ECR Repository** - `slim/control-plane`
2. **Builds Docker Image** - Using the existing Dockerfile
3. **Pushes to ECR** - Tags and uploads the image
4. **Creates Task Definition** - Configures ECS task for Control Plane
5. **Deploys to ECS** - Creates service in `slim-agents-cluster`

### Configuration

The Control Plane will be configured with:
- **Cluster**: `slim-agents-cluster`
- **Region**: `us-west-2`
- **Resources**: 512 CPU, 1024 MB RAM
- **Ports**: 50051 (gRPC), 8080 (HTTP API)
- **Environment**: 
  - `AWS_REGION=us-west-2`
  - `AWS_ECS_CLUSTER_NAME=slim-agents-cluster`

### Verification

```bash
# Check service status
aws ecs describe-services --cluster slim-agents-cluster --services slim-control-plane --region us-west-2

# View logs
aws logs tail /ecs/slim-control-plane --follow --region us-west-2

# Get public IP
aws ecs describe-tasks --cluster slim-agents-cluster --tasks $(aws ecs list-tasks --cluster slim-agents-cluster --service-name slim-control-plane --query 'taskArns[0]' --output text) --query 'tasks[0].attachments[0].details[?name==`networkInterfaceId`].value' --output text | xargs -I {} aws ec2 describe-network-interfaces --network-interface-ids {} --query 'NetworkInterfaces[0].Association.PublicIp' --output text

# Test health endpoint
curl http://<public-ip>:8080/api/health
```

### Expected Output

Once deployed, the Control Plane will:
- ✅ Automatically discover all services in `slim-agents-cluster`
- ✅ Provide real-time monitoring via HTTP API (port 8080)
- ✅ Show live service discovery logs
- ✅ Tag discovered services as `slim-component=true`

### Troubleshooting

**If deployment fails:**
- Check AWS permissions for ECS, ECR, CloudWatch
- Verify `slim-agents-cluster` exists in `us-west-2`
- Ensure Docker daemon is running

**If service doesn't start:**
- Check CloudWatch logs: `/ecs/slim-control-plane`
- Verify task definition registered correctly
- Check security group allows inbound traffic on ports 8080/50051

### Next Steps

After Control Plane is deployed:
1. **Access APIs** at `http://<public-ip>:8080/api/`
2. **Deploy Web UI** (separate containerization needed)
3. **Configure monitoring dashboards**

The Control Plane will automatically start monitoring your `slim-agents-cluster` and provide real-time insights into your SLIM services.