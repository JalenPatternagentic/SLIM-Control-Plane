
# AWS Production Deployment Guide

## 🚀 **AWS ECS Deployment**

This guide covers deploying SLIM Control Plane to AWS ECS with production-grade configuration.

## 📋 **Prerequisites**

### **AWS Requirements**
- AWS CLI configured with appropriate permissions
- ECS cluster created or permissions to create one
- VPC with public/private subnets
- Application Load Balancer (ALB) or Network Load Balancer (NLB)
- Route 53 hosted zone (optional, for custom domain)

### **Required AWS Permissions**
```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "ecs:*",
        "ec2:*",
        "elasticloadbalancing:*",
        "logs:*",
        "iam:PassRole",
        "ecr:*"
      ],
      "Resource": "*"
    }
  ]
}
```

---

## 🏗️ **Infrastructure Setup**

### **Step 1: Create ECR Repositories**
```bash
# Create repositories for each component
aws ecr create-repository --repository-name slim/control-plane --region us-west-2
aws ecr create-repository --repository-name slim/worldmap-service --region us-west-2
aws ecr create-repository --repository-name slim/ui-dashboard --region us-west-2

# Get login token
aws ecr get-login-password --region us-west-2 | docker login --username AWS --password-stdin <account-id>.dkr.ecr.us-west-2.amazonaws.com
```

### **Step 2: Build and Push Images**
```bash
# Build production images
docker build -t slim-control-plane:latest ./control-plane
docker build -t slim-worldmap:latest ./worldmap-service
docker build -t slim-ui:latest ./ui

# Tag for ECR
docker tag slim-control-plane:latest <account-id>.dkr.ecr.us-west-2.amazonaws.com/slim/control-plane:latest
docker tag slim-worldmap:latest <account-id>.dkr.ecr.us-west-2.amazonaws.com/slim/worldmap-service:latest
docker tag slim-ui:latest <account-id>.dkr.ecr.us-west-2.amazonaws.com/slim/ui-dashboard:latest

# Push to ECR
docker push <account-id>.dkr.ecr.us-west-2.amazonaws.com/slim/control-plane:latest
docker push <account-id>.dkr.ecr.us-west-2.amazonaws.com/slim/worldmap-service:latest
docker push <account-id>.dkr.ecr.us-west-2.amazonaws.com/slim/ui-dashboard:latest
```

### **Step 3: Create ECS Cluster**
```bash
# Create ECS cluster
aws ecs create-cluster --cluster-name slim-control-plane-cluster --region us-west-2

# Create log groups
aws logs create-log-group --log-group-name /ecs/slim-control-plane --region us-west-2
aws logs create-log-group --log-group-name /ecs/slim-worldmap --region us-west-2
aws logs create-log-group --log-group-name /ecs/slim-ui --region us-west-2
```

---

## 🔧 **ECS Task Definitions**

### **Control Plane Task Definition**
```json
{
  "family": "slim-control-plane",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "1024",
  "memory": "2048",
  "executionRoleArn": "arn:aws:iam::<account-id>:role/ecsTaskExecutionRole",
  "taskRoleArn": "arn:aws:iam::<account-id>:role/slimControlPlaneTaskRole",
  "containerDefinitions": [
    {
      "name": "control-plane",
      "image": "<account-id>.dkr.ecr.us-west-2.amazonaws.com/slim/control-plane:latest",
      "essential": true,
      "portMappings": [
        {"containerPort": 8080, "protocol": "tcp"},
        {"containerPort": 50051, "protocol": "tcp"},
        {"containerPort": 50052, "protocol": "tcp"}
      ],
      "environment": [
        {"name": "AWS_REGION", "value": "us-west-2"},
        {"name": "AWS_ECS_CLUSTER_NAME", "value": "slim-agents-cluster"},
        {"name": "ENVIRONMENT", "value": "production"},
        {"name": "LOG_LEVEL", "value": "info"},
        {"name": "DATA_PLANE_URL", "value": "http://slim-data-plane:46358"}
      ],
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/slim-control-plane",
          "awslogs-region": "us-west-2",
          "awslogs-stream-prefix": "ecs"
        }
      },
      "healthCheck": {
        "command": ["CMD-SHELL", "curl -f http://localhost:8080/api/health || exit 1"],
        "interval": 30,
        "timeout": 5,
        "retries": 3,
        "startPeriod": 60
      }
    }
  ]
}
```

### **World Map Service Task Definition**
```json
{
  "family": "slim-worldmap-service",
  "networkMode": "awsvpc", 
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "512",
  "memory": "1024",
  "executionRoleArn": "arn:aws:iam::<account-id>:role/ecsTaskExecutionRole",
  "taskRoleArn": "arn:aws:iam::<account-id>:role/slimWorldMapTaskRole",
  "containerDefinitions": [
    {
      "name": "worldmap-service",
      "image": "<account-id>.dkr.ecr.us-west-2.amazonaws.com/slim/worldmap-service:latest",
      "essential": true,
      "portMappings": [
        {"containerPort": 8081, "protocol": "tcp"}
      ],
      "environment": [
        {"name": "AWS_REGION", "value": "us-west-2"},
        {"name": "PORT", "value": "8081"},
        {"name": "SLIM_CONTROL_PLANE_URL", "value": "http://control-plane:8080"}
      ],
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/slim-worldmap",
          "awslogs-region": "us-west-2",
          "awslogs-stream-prefix": "ecs"
        }
      }
    }
  ]
}
```

### **UI Dashboard Task Definition**
```json
{
  "family": "slim-ui-dashboard",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "256",
  "memory": "512", 
  "executionRoleArn": "arn:aws:iam::<account-id>:role/ecsTaskExecutionRole",
  "containerDefinitions": [
    {
      "name": "ui-dashboard",
      "image": "<account-id>.dkr.ecr.us-west-2.amazonaws.com/slim/ui-dashboard:latest",
      "essential": true,
      "portMappings": [
        {"containerPort": 3000, "protocol": "tcp"}
      ],
      "environment": [
        {"name": "CONTROL_PLANE_URL", "value": "http://control-plane:8080"},
        {"name": "WORLDMAP_API_URL", "value": "http://worldmap-service:8081"}
      ],
      "logConfiguration": {
        "logDriver": "awslogs", 
        "options": {
          "awslogs-group": "/ecs/slim-ui",
          "awslogs-region": "us-west-2",
          "awslogs-stream-prefix": "ecs"
        }
      }
    }
  ]
}
```

---

## 🌐 **Load Balancer Configuration**

### **Application Load Balancer Setup**
```yaml
# CloudFormation template for ALB
Resources:
  SlimALB:
    Type: AWS::ElasticLoadBalancingV2::LoadBalancer
    Properties:
      Name: slim-control-plane-alb
      Type: application
      Scheme: internet-facing
      SecurityGroups: [!Ref SlimSecurityGroup]
      Subnets: [!Ref PublicSubnet1, !Ref PublicSubnet2]
      
  SlimControlPlaneTargetGroup:
    Type: AWS::ElasticLoadBalancingV2::TargetGroup
    Properties:
      Name: slim-control-plane-tg
      Port: 8080
      Protocol: HTTP
      TargetType: ip
      VpcId: !Ref VPC
      HealthCheckPath: /api/health
      HealthCheckIntervalSeconds: 30
      HealthCheckTimeoutSeconds: 5
      HealthyThresholdCount: 2
      UnhealthyThresholdCount: 3
      
  SlimUITargetGroup:
    Type: AWS::ElasticLoadBalancingV2::TargetGroup
    Properties:
      Name: slim-ui-tg
      Port: 3000
      Protocol: HTTP
      TargetType: ip
      VpcId: !Ref VPC
      HealthCheckPath: /
      
  SlimWorldMapTargetGroup:
    Type: AWS::ElasticLoadBalancingV2::TargetGroup
    Properties:
      Name: slim-worldmap-tg
      Port: 8081
      Protocol: HTTP
      TargetType: ip
      VpcId: !Ref VPC
      HealthCheckPath: /health

  SlimALBListener:
    Type: AWS::ElasticLoadBalancingV2::Listener
    Properties:
      DefaultActions:
        - Type: forward
          TargetGroupArn: !Ref SlimUITargetGroup
      LoadBalancerArn: !Ref SlimALB
      Port: 80
      Protocol: HTTP
      
  SlimALBListenerRule1:
    Type: AWS::ElasticLoadBalancingV2::ListenerRule
    Properties:
      Actions:
        - Type: forward
          TargetGroupArn: !Ref SlimControlPlaneTargetGroup
      Conditions:
        - Field: path-pattern
          Values: ["/api/*"]
      ListenerArn: !Ref SlimALBListener
      Priority: 100
      
  SlimALBListenerRule2:
    Type: AWS::ElasticLoadBalancingV2::ListenerRule
    Properties:
      Actions:
        - Type: forward
          TargetGroupArn: !Ref SlimWorldMapTargetGroup
      Conditions:
        - Field: path-pattern
          Values: ["/worldmap/*", "/api/worldmap/*"]
      ListenerArn: !Ref SlimALBListener
      Priority: 200
```

### **Security Groups**
```yaml
SlimSecurityGroup:
  Type: AWS::EC2::SecurityGroup
  Properties:
    GroupDescription: Security group for SLIM Control Plane
    VpcId: !Ref VPC
    SecurityGroupIngress:
      # HTTP access for dashboards
      - IpProtocol: tcp
        FromPort: 80
        ToPort: 80
        CidrIp: 0.0.0.0/0
      # HTTPS access
      - IpProtocol: tcp
        FromPort: 443
        ToPort: 443
        CidrIp: 0.0.0.0/0
      # Internal Control Plane API
      - IpProtocol: tcp
        FromPort: 8080
        ToPort: 8080
        SourceSecurityGroupId: !Ref SlimInternalSecurityGroup
      # gRPC services (internal only)
      - IpProtocol: tcp
        FromPort: 50051
        ToPort: 50052
        SourceSecurityGroupId: !Ref SlimInternalSecurityGroup
      # World Map service
      - IpProtocol: tcp
        FromPort: 8081
        ToPort: 8081
        SourceSecurityGroupId: !Ref SlimInternalSecurityGroup

SlimInternalSecurityGroup:
  Type: AWS::EC2::SecurityGroup
  Properties:
    GroupDescription: Internal security group for SLIM components
    VpcId: !Ref VPC
```

---

## 🎛️ **ECS Service Definitions**

### **Control Plane Service**
```json
{
  "serviceName": "slim-control-plane",
  "cluster": "slim-control-plane-cluster",
  "taskDefinition": "slim-control-plane",
  "desiredCount": 2,
  "launchType": "FARGATE",
  "networkConfiguration": {
    "awsvpcConfiguration": {
      "subnets": ["subnet-12345", "subnet-67890"],
      "securityGroups": ["sg-slim-control-plane"],
      "assignPublicIp": "ENABLED"
    }
  },
  "loadBalancers": [
    {
      "targetGroupArn": "arn:aws:elasticloadbalancing:us-west-2:<account-id>:targetgroup/slim-control-plane-tg/1234567890abcdef",
      "containerName": "control-plane",
      "containerPort": 8080
    }
  ],
  "healthCheckGracePeriodSeconds": 120
}
```

### **Auto Scaling Configuration**
```json
{
  "serviceArn": "arn:aws:ecs:us-west-2:<account-id>:service/slim-control-plane-cluster/slim-control-plane",
  "scalableDimension": "ecs:service:DesiredCount",
  "minCapacity": 2,
  "maxCapacity": 10,
  "roleArn": "arn:aws:iam::<account-id>:role/aws-ecs-autoscaling-role",
  "targetTrackingScalingPolicy": {
    "targetValue": 70.0,
    "predefinedMetricSpecification": {
      "predefinedMetricType": "ECSServiceAverageCPUUtilization"
    },
    "scaleOutCooldown": 300,
    "scaleInCooldown": 300
  }
}
```

---

## 🔐 **IAM Roles and Policies**

### **ECS Task Execution Role**
```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Principal": {"Service": "ecs-tasks.amazonaws.com"},
      "Action": "sts:AssumeRole"
    }
  ]
}
```

**Attached Policies:**
- `AmazonECSTaskExecutionRolePolicy`
- Custom policy for ECR access

### **SLIM Control Plane Task Role**
```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "ecs:ListClusters",
        "ecs:DescribeClusters", 
        "ecs:ListServices",
        "ecs:DescribeServices",
        "ecs:ListTasks",
        "ecs:DescribeTasks",
        "ec2:DescribeRegions"
      ],
      "Resource": "*"
    }
  ]
}
```

### **World Map Service Task Role**
```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": [
        "ecs:ListClusters",
        "ecs:DescribeClusters",
        "ec2:DescribeRegions"
      ],
      "Resource": "*"
    }
  ]
}
```

---

## 🚀 **Deployment Commands**

### **Register Task Definitions**
```bash
# Register Control Plane task definition
aws ecs register-task-definition --cli-input-json file://aws/task-definitions/control-plane.json

# Register World Map service task definition  
aws ecs register-task-definition --cli-input-json file://aws/task-definitions/worldmap-service.json

# Register UI Dashboard task definition
aws ecs register-task-definition --cli-input-json file://aws/task-definitions/ui-dashboard.json
```

### **Create ECS Services**
```bash
# Create Control Plane service
aws ecs create-service --cli-input-json file://aws/services/control-plane-service.json

# Create World Map service
aws ecs create-service --cli-input-json file://aws/services/worldmap-service.json

# Create UI Dashboard service
aws ecs create-service --cli-input-json file://aws/services/ui-dashboard-service.json
```

### **Deploy Updates**
```bash
# Update service with new task definition
aws ecs update-service \
  --cluster slim-control-plane-cluster \
  --service slim-control-plane \
  --task-definition slim-control-plane:2

# Force new deployment
aws ecs update-service \
  --cluster slim-control-plane-cluster \
  --service slim-control-plane \
  --force-new-deployment
```

---

## 🔍 **Production Configuration**

### **Environment Variables for Production**
```bash
# Control Plane production config
AWS_REGION=us-west-2
AWS_ECS_CLUSTER_NAME=slim-agents-cluster
ENVIRONMENT=production
LOG_LEVEL=info
DATA_PLANE_URL=http://slim-data-plane:46358
METRICS_ENABLED=true
HEALTH_CHECK_INTERVAL=30s

# World Map production config
AWS_REGION=us-west-2
PORT=8081
SLIM_CONTROL_PLANE_URL=http://control-plane:8080
CACHE_DURATION=300
AWS_SDK_LOAD_CONFIG=1

# UI production config
CONTROL_PLANE_URL=http://control-plane:8080
WORLDMAP_API_URL=http://worldmap-service:8081
ENVIRONMENT=production
CACHE_STATIC_ASSETS=true
```

### **Production docker-compose.yml**
```yaml
# docker-compose.prod.yml
version: '3.8'

services:
  control-plane:
    image: <account-id>.dkr.ecr.us-west-2.amazonaws.com/slim/control-plane:latest
    environment:
      - ENVIRONMENT=production
      - LOG_LEVEL=info
      - AWS_REGION=us-west-2
      - AWS_ECS_CLUSTER_NAME=slim-agents-cluster
    ports:
      - "8080:8080"
      - "50051:50051"
      - "50052:50052"
    healthcheck:
      test: ["CMD", "curl", "-f", "http://localhost:8080/api/health"]
      interval: 30s
      timeout: 10s
      retries: 3
      start_period: 40s
    restart: unless-stopped
    
  worldmap-service:
    image: <account-id>.dkr.ecr.us-west-2.amazonaws.com/slim/worldmap-service:latest
    environment:
      - AWS_REGION=us-west-2
      - PORT=8081
      - SLIM_CONTROL_PLANE_URL=http://control-plane:8080
    ports:
      - "8081:8081"
    depends_on:
      - control-plane
    restart: unless-stopped
    
  ui-dashboard:
    image: <account-id>.dkr.ecr.us-west-2.amazonaws.com/slim/ui-dashboard:latest
    environment:
      - CONTROL_PLANE_URL=http://control-plane:8080
      - WORLDMAP_API_URL=http://worldmap-service:8081
      - ENVIRONMENT=production
    ports:
      - "3000:3000"
    depends_on:
      - control-plane
      - worldmap-service
    restart: unless-stopped

networks:
  default:
    driver: bridge
```

---

## 📊 **Monitoring and Observability**

### **CloudWatch Dashboards**
```json
{
  "widgets": [
    {
      "type": "metric",
      "properties": {
        "metrics": [
          ["AWS/ECS", "CPUUtilization", "ServiceName", "slim-control-plane"],
          [".", "MemoryUtilization", ".", "."]
        ],
        "period": 300,
        "stat": "Average",
        "region": "us-west-2",
        "title": "SLIM Control Plane Resources"
      }
    },
    {
      "type": "log",
      "properties": {
        "query": "SOURCE '/ecs/slim-control-plane' | fields @timestamp, @message | filter @message like /ERROR/ | sort @timestamp desc | limit 20",
        "region": "us-west-2",
        "title": "Recent Errors"
      }
    }
  ]
}
```

### **CloudWatch Alarms**
```bash
# CPU utilization alarm
aws cloudwatch put-metric-alarm \
  --alarm-name "SLIM-ControlPlane-HighCPU" \
  --alarm-description "SLIM Control Plane high CPU usage" \
  --metric-name CPUUtilization \
  --namespace AWS/ECS \
  --statistic Average \
  --period 300 \
  --threshold 80 \
  --comparison-operator GreaterThanThreshold \
  --dimensions Name=ServiceName,Value=slim-control-plane \
  --evaluation-periods 2

# Memory utilization alarm
aws cloudwatch put-metric-alarm \
  --alarm-name "SLIM-ControlPlane-HighMemory" \
  --alarm-description "SLIM Control Plane high memory usage" \
  --metric-name MemoryUtilization \
  --namespace AWS/ECS \
  --statistic Average \
  --period 300 \
  --threshold 85 \
  --comparison-operator GreaterThanThreshold \
  --dimensions Name=ServiceName,Value=slim-control-plane \
  --evaluation-periods 2
```

---

## 🔒 **Security Configuration**

### **SSL/TLS Configuration**
```yaml
# ALB Listener with SSL
SlimHTTPSListener:
  Type: AWS::ElasticLoadBalancingV2::Listener
  Properties:
    DefaultActions:
      - Type: forward
        TargetGroupArn: !Ref SlimUITargetGroup
    LoadBalancerArn: !Ref SlimALB
    Port: 443
    Protocol: HTTPS
    Certificates:
      - CertificateArn: !Ref SlimSSLCertificate

SlimSSLCertificate:
  Type: AWS::CertificateManager::Certificate
  Properties:
    DomainName: slim.yourdomain.com
    ValidationMethod: DNS
```

### **Network Security**
```yaml
# Network ACLs for additional security
SlimNetworkAcl:
  Type: AWS::EC2::NetworkAcl
  Properties:
    VpcId: !Ref VPC
    
SlimNetworkAclEntryInbound:
  Type: AWS::EC2::NetworkAclEntry
  Properties:
    NetworkAclId: !Ref SlimNetworkAcl
    RuleNumber: 100
    Protocol: 6
    RuleAction: allow
    PortRange:
      From: 80
      To: 443
    CidrBlock: 0.0.0.0/0
```

---

## 📈 **High Availability Setup**

### **Multi-AZ Deployment**
```bash
# Deploy across multiple availability zones
aws ecs create-service \
  --cluster slim-control-plane-cluster \
  --service-name slim-control-plane \
  --task-definition slim-control-plane \
  --desired-count 3 \
  --network-configuration "awsvpcConfiguration={subnets=[subnet-1a,subnet-1b,subnet-1c],securityGroups=[sg-slim],assignPublicIp=ENABLED}"
```

### **Database Persistence (Optional)**
```yaml
# RDS for persistent storage (if needed)
SlimDatabase:
  Type: AWS::RDS::DBInstance
  Properties:
    DBInstanceIdentifier: slim-control-plane-db
    DBInstanceClass: db.t3.micro
    Engine: postgres
    MasterUsername: slimadmin
    MasterUserPassword: !Ref DBPassword
    AllocatedStorage: 20
    VPCSecurityGroups: [!Ref SlimDBSecurityGroup]
    DBSubnetGroupName: !Ref SlimDBSubnetGroup
```

---

## 🚢 **Deployment Automation**

### **CI/CD Pipeline (GitHub Actions)**
```yaml
# .github/workflows/deploy-aws.yml
name: Deploy to AWS ECS

on:
  push:
    branches: [main]

jobs:
  deploy:
    runs-on: ubuntu-latest
    steps:
    - uses: actions/checkout@v3
    
    - name: Configure AWS credentials
      uses: aws-actions/configure-aws-credentials@v1
      with:
        aws-access-key-id: ${{ secrets.AWS_ACCESS_KEY_ID }}
        aws-secret-access-key: ${{ secrets.AWS_SECRET_ACCESS_KEY }}
        aws-region: us-west-2
        
    - name: Login to Amazon ECR
      uses: aws-actions/amazon-ecr-login@v1
      
    - name: Build and push Control Plane
      run: |
        docker build -t slim-control-plane ./control-plane
        docker tag slim-control-plane:latest $ECR_REGISTRY/slim/control-plane:latest
        docker push $ECR_REGISTRY/slim/control-plane:latest
        
    - name: Build and push World Map
      run: |
        docker build -t slim-worldmap ./worldmap-service
        docker tag slim-worldmap:latest $ECR_REGISTRY/slim/worldmap-service:latest  
        docker push $ECR_REGISTRY/slim/worldmap-service:latest
        
    - name: Build and push UI
      run: |
        docker build -t slim-ui ./ui
        docker tag slim-ui:latest $ECR_REGISTRY/slim/ui-dashboard:latest
        docker push $ECR_REGISTRY/slim/ui-dashboard:latest
        
    - name: Deploy to ECS
      run: |
        aws ecs update-service --cluster slim-control-plane-cluster --service slim-control-plane --force-new-deployment
        aws ecs update-service --cluster slim-control-plane-cluster --service slim-worldmap-service --force-new-deployment
        aws ecs update-service --cluster slim-control-plane-cluster --service slim-ui-dashboard --force-new-deployment
```

### **Deployment Script**
```bash
#!/bin/bash
# scripts/deploy-aws.sh

set -e

REGION="us-west-2"
CLUSTER="slim-control-plane-cluster"
ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text)
ECR_BASE="${ACCOUNT_ID}.dkr.ecr.${REGION}.amazonaws.com"

echo "🚀 Deploying SLIM Control Plane to AWS ECS"

# Login to ECR
echo "🔐 Logging into ECR..."
aws ecr get-login-password --region $REGION | docker login --username AWS --password-stdin $ECR_BASE

# Build and push images
echo "🏗️ Building and pushing images..."
docker build -t ${ECR_BASE}/slim/control-plane:latest ./control-plane
docker build -t ${ECR_BASE}/slim/worldmap-service:latest ./worldmap-service  
docker build -t ${ECR_BASE}/slim/ui-dashboard:latest ./ui

docker push ${ECR_BASE}/slim/control-plane:latest
docker push ${ECR_BASE}/slim/worldmap-service:latest
docker push ${ECR_BASE}/slim/ui-dashboard:latest

# Update services
echo "🔄 Updating ECS services..."
aws ecs update-service --cluster $CLUSTER --service slim-control-plane --force-new-deployment
aws ecs update-service --cluster $CLUSTER --service slim-worldmap-service --force-new-deployment
aws ecs update-service --cluster $CLUSTER --service slim-ui-dashboard --force-new-deployment

echo "✅ Deployment complete"
echo "🌐 Access your deployment at: https://your-domain.com"
```

---

## 🌍 **Custom Domain Setup**

### **Route 53 Configuration**
```yaml
SlimDNSRecord:
  Type: AWS::Route53::RecordSet
  Properties:
    HostedZoneId: !Ref HostedZone
    Name: slim.yourdomain.com
    Type: A
    AliasTarget:
      DNSName: !GetAtt SlimALB.DNSName
      HostedZoneId: !GetAtt SlimALB.CanonicalHostedZoneID
```

### **SSL Certificate**
```bash
# Request certificate via ACM
aws acm request-certificate \
  --domain-name slim.yourdomain.com \
  --validation-method DNS \
  --region us-west-2

# Validate certificate (follow DNS validation steps)
```

---

## 📊 **Production Monitoring**

### **Custom CloudWatch Metrics**
```go
// Add custom metrics to Control Plane
import "github.com/aws/aws-sdk-go/service/cloudwatch"

func (s *ControlPlaneService) publishCustomMetrics() {
    cloudwatchClient := cloudwatch.New(sess)
    
    // Publish agent count metric
    agentCount := float64(len(s.getConnectedAgents()))
    _, err := cloudwatchClient.PutMetricData(&cloudwatch.PutMetricDataInput{
        Namespace: aws.String("SLIM/ControlPlane"),
        MetricData: []*cloudwatch.MetricDatum{
            {
                MetricName: aws.String("ConnectedAgents"),
                Value:      &agentCount,
                Unit:       aws.String("Count"),
                Timestamp:  aws.Time(time.Now()),
            },
        },
    })
}
```

### **Log Analysis**
```bash
# Query CloudWatch Logs
aws logs start-query \
  --log-group-name "/ecs/slim-control-plane" \
  --start-time $(date -d "1 hour ago" +%s) \
  --end-time $(date +%s) \
  --query-string 'fields @timestamp, @message | filter @message like /ERROR/ | sort @timestamp desc'
```

---

## 🎯 **Production Validation**

### **Health Check Script**
```bash
#!/bin/bash
# scripts/prod-health-check.sh

DOMAIN="https://slim.yourdomain.com"

echo "🔍 Production Health Check"

# Test main endpoints
curl -f $DOMAIN/api/health || echo "❌ Control Plane unhealthy"
curl -f $DOMAIN/worldmap/