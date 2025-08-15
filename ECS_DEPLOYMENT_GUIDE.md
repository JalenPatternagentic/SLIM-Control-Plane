# SLIM Control Plane ECS Deployment Guide

This guide shows how to deploy the Control Plane and Web UI to AWS ECS alongside your existing data plane service.

## Architecture Overview

```
ECS Cluster: slim-cluster
├── Data Plane Service (existing)
│   ├── Service: slim-data-plane
│   ├── Ports: 46357, 46358
│   └── Service Discovery: data-plane.slim.local
├── Control Plane Service (new)
│   ├── Service: slim-control-plane
│   ├── Ports: 50051, 50052
│   └── Service Discovery: control-plane.slim.local
└── Web UI Service (new)
    ├── Service: slim-web-ui
    ├── Port: 3000
    └── Service Discovery: web-ui.slim.local
```

## Step 1: Build and Push Images to ECR

```bash
# Create ECR repositories
aws ecr create-repository --repository-name slim/control-plane
aws ecr create-repository --repository-name slim/web-ui

# Get login token
aws ecr get-login-password --region us-east-1 | docker login --username AWS --password-stdin <account-id>.dkr.ecr.us-east-1.amazonaws.com

# Build and tag images
docker build -t slim/control-plane:latest ./control-plane
docker build -t slim/web-ui:latest ./ui

# Tag for ECR
docker tag slim/control-plane:latest <account-id>.dkr.ecr.us-east-1.amazonaws.com/slim/control-plane:latest
docker tag slim/web-ui:latest <account-id>.dkr.ecr.us-east-1.amazonaws.com/slim/web-ui:latest

# Push to ECR
docker push <account-id>.dkr.ecr.us-east-1.amazonaws.com/slim/control-plane:latest
docker push <account-id>.dkr.ecr.us-east-1.amazonaws.com/slim/web-ui:latest
```

## Step 2: Create Task Definitions

### Control Plane Task Definition

```json
{
  "family": "slim-control-plane",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "512",
  "memory": "1024",
  "executionRoleArn": "arn:aws:iam::<account-id>:role/ecsTaskExecutionRole",
  "containerDefinitions": [
    {
      "name": "control-plane",
      "image": "<account-id>.dkr.ecr.us-east-1.amazonaws.com/slim/control-plane:latest",
      "portMappings": [
        {
          "containerPort": 50051,
          "protocol": "tcp"
        },
        {
          "containerPort": 50052,
          "protocol": "tcp"
        }
      ],
      "environment": [
        {
          "name": "DATA_PLANE_HOST",
          "value": "data-plane.slim.local"
        },
        {
          "name": "DATA_PLANE_PORT",
          "value": "46358"
        }
      ],
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/slim-control-plane",
          "awslogs-region": "us-east-1",
          "awslogs-stream-prefix": "ecs"
        }
      },
      "healthCheck": {
        "command": ["CMD-SHELL", "grpc_health_probe -addr=:50051 || exit 1"],
        "interval": 30,
        "timeout": 5,
        "retries": 3
      }
    }
  ]
}
```

### Web UI Task Definition

```json
{
  "family": "slim-web-ui",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "256",
  "memory": "512",
  "executionRoleArn": "arn:aws:iam::<account-id>:role/ecsTaskExecutionRole",
  "containerDefinitions": [
    {
      "name": "web-ui",
      "image": "<account-id>.dkr.ecr.us-east-1.amazonaws.com/slim/web-ui:latest",
      "portMappings": [
        {
          "containerPort": 3000,
          "protocol": "tcp"
        }
      ],
      "environment": [
        {
          "name": "CONTROL_PLANE_HOST",
          "value": "control-plane.slim.local"
        },
        {
          "name": "CONTROL_PLANE_PORT",
          "value": "50051"
        }
      ],
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/slim-web-ui",
          "awslogs-region": "us-east-1",
          "awslogs-stream-prefix": "ecs"
        }
      },
      "healthCheck": {
        "command": ["CMD-SHELL", "curl -f http://localhost:3000/health || exit 1"],
        "interval": 30,
        "timeout": 5,
        "retries": 3
      }
    }
  ]
}
```

## Step 3: Create ECS Services

### Control Plane Service

```bash
aws ecs create-service \
  --cluster slim-cluster \
  --service-name slim-control-plane \
  --task-definition slim-control-plane \
  --desired-count 1 \
  --launch-type FARGATE \
  --network-configuration "awsvpcConfiguration={subnets=[subnet-xxx,subnet-yyy],securityGroups=[sg-xxx],assignPublicIp=DISABLED}" \
  --service-registries "registryArn=arn:aws:servicediscovery:us-east-1:<account-id>:service/srv-xxx,containerName=control-plane"
```

### Web UI Service with Load Balancer

```bash
aws ecs create-service \
  --cluster slim-cluster \
  --service-name slim-web-ui \
  --task-definition slim-web-ui \
  --desired-count 1 \
  --launch-type FARGATE \
  --network-configuration "awsvpcConfiguration={subnets=[subnet-xxx,subnet-yyy],securityGroups=[sg-xxx],assignPublicIp=DISABLED}" \
  --load-balancers "targetGroupArn=arn:aws:elasticloadbalancing:us-east-1:<account-id>:targetgroup/slim-web-ui/xxx,containerName=web-ui,containerPort=3000" \
  --service-registries "registryArn=arn:aws:servicediscovery:us-east-1:<account-id>:service/srv-yyy,containerName=web-ui"
```

## Step 4: Configure Service Discovery

### Create Service Discovery Namespace (if not exists)

```bash
aws servicediscovery create-private-dns-namespace \
  --name slim.local \
  --vpc vpc-xxx \
  --description "SLIM services namespace"
```

### Create Service Discovery Services

```bash
# Control Plane
aws servicediscovery create-service \
  --name control-plane \
  --namespace-id ns-xxx \
  --dns-config "NamespaceId=ns-xxx,DnsRecords=[{Type=A,TTL=60}]" \
  --health-check-custom-config "FailureThreshold=1"

# Web UI
aws servicediscovery create-service \
  --name web-ui \
  --namespace-id ns-xxx \
  --dns-config "NamespaceId=ns-xxx,DnsRecords=[{Type=A,TTL=60}]" \
  --health-check-custom-config "FailureThreshold=1"
```

## Step 5: Security Groups Configuration

### Control Plane Security Group Rules

```bash
# Allow inbound from Web UI
aws ec2 authorize-security-group-ingress \
  --group-id sg-control-plane \
  --protocol tcp \
  --port 50051 \
  --source-group sg-web-ui

# Allow outbound to Data Plane
aws ec2 authorize-security-group-egress \
  --group-id sg-control-plane \
  --protocol tcp \
  --port 46358 \
  --source-group sg-data-plane
```

### Web UI Security Group Rules

```bash
# Allow inbound from ALB
aws ec2 authorize-security-group-ingress \
  --group-id sg-web-ui \
  --protocol tcp \
  --port 3000 \
  --source-group sg-alb

# Allow outbound to Control Plane
aws ec2 authorize-security-group-egress \
  --group-id sg-web-ui \
  --protocol tcp \
  --port 50051 \
  --source-group sg-control-plane
```

## Step 6: Application Load Balancer Setup

### Create Target Group

```bash
aws elbv2 create-target-group \
  --name slim-web-ui \
  --protocol HTTP \
  --port 3000 \
  --vpc-id vpc-xxx \
  --target-type ip \
  --health-check-path /health \
  --health-check-interval-seconds 30
```

### Create ALB Listener Rule

```bash
aws elbv2 create-rule \
  --listener-arn arn:aws:elasticloadbalancing:us-east-1:<account-id>:listener/app/slim-alb/xxx/yyy \
  --priority 100 \
  --conditions Field=host-header,Values=slim-ui.yourdomain.com \
  --actions Type=forward,TargetGroupArn=arn:aws:elasticloadbalancing:us-east-1:<account-id>:targetgroup/slim-web-ui/xxx
```

## Communication Flow

```
Internet → ALB → Web UI Service → Control Plane Service → Data Plane Service
   ↓           ↓         ↓                ↓                    ↓
  HTTPS      HTTP     gRPC-HTTP         gRPC                SLIM Protocol
  :443       :3000    :50051           :50052              :46357/:46358
```

## Environment Variables Summary

### Control Plane Container
- `DATA_PLANE_HOST=data-plane.slim.local`
- `DATA_PLANE_PORT=46358`
- `BIND_ADDRESS=0.0.0.0`

### Web UI Container
- `CONTROL_PLANE_HOST=control-plane.slim.local`
- `CONTROL_PLANE_PORT=50051`
- `NODE_ENV=production`

## Monitoring and Logging

### CloudWatch Log Groups
- `/ecs/slim-control-plane`
- `/ecs/slim-web-ui`

### CloudWatch Metrics
- Service CPU/Memory utilization
- Target group health checks
- ALB request metrics

## Scaling Configuration

### Auto Scaling Policies
```bash
# Control Plane scaling
aws application-autoscaling register-scalable-target \
  --service-namespace ecs \
  --resource-id service/slim-cluster/slim-control-plane \
  --scalable-dimension ecs:service:DesiredCount \
  --min-capacity 1 \
  --max-capacity 3

# Web UI scaling
aws application-autoscaling register-scalable-target \
  --service-namespace ecs \
  --resource-id service/slim-cluster/slim-web-ui \
  --scalable-dimension ecs:service:DesiredCount \
  --min-capacity 1 \
  --max-capacity 5
```

## Deployment Commands Summary

```bash
# 1. Build and push images
./build-and-push.sh

# 2. Register task definitions
aws ecs register-task-definition --cli-input-json file://control-plane-task.json
aws ecs register-task-definition --cli-input-json file://web-ui-task.json

# 3. Create services
aws ecs create-service --cli-input-json file://control-plane-service.json
aws ecs create-service --cli-input-json file://web-ui-service.json

# 4. Verify deployment
aws ecs describe-services --cluster slim-cluster --services slim-control-plane slim-web-ui
```

## Integration Benefits

1. **Zero Downtime**: Control Plane deploys alongside existing data plane
2. **Service Discovery**: Automatic DNS resolution between services
3. **Scalability**: Independent scaling of each component
4. **Monitoring**: CloudWatch integration for all services
5. **Security**: VPC isolation with security group controls
6. **Load Balancing**: ALB distributes traffic to Web UI instances

The Control Plane integrates seamlessly with your team member's existing data plane service through ECS service discovery, requiring no changes to the existing deployment.