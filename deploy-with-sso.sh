#!/bin/bash

# Deploy SLIM Control Plane with Registration Endpoints using AWS SSO
# First login with SSO, then deploy the updated control plane

set -e

echo "🔐 SLIM Control Plane Deployment with AWS SSO"
echo "============================================="

# Step 1: Check current AWS identity
echo "🔍 Checking current AWS identity..."
aws sts get-caller-identity

# Step 2: Check if we need SSO login
if aws sts get-caller-identity | grep -q "slim-control-plane-read-access"; then
    echo ""
    echo "⚠️  Detected read-only user. SSO login required for deployment."
    echo "🔑 Please run: aws sso login"
    echo ""
    read -p "Have you completed 'aws sso login'? (y/n): " -n 1 -r
    echo
    if [[ ! $REPLY =~ ^[Yy]$ ]]; then
        echo "❌ Please run 'aws sso login' first and try again"
        exit 1
    fi
    
    echo "🔍 Checking updated AWS identity after SSO..."
    aws sts get-caller-identity
fi

# Configuration
AWS_REGION="us-west-2"
CLUSTER_NAME="slim-agents-cluster"
AWS_ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text)
ECR_REGISTRY="${AWS_ACCOUNT_ID}.dkr.ecr.${AWS_REGION}.amazonaws.com"

echo ""
echo "🚀 Deploying Updated SLIM Control Plane with Registration Endpoints"
echo "============================================================"
echo "📍 AWS Account: ${AWS_ACCOUNT_ID}"
echo "🌍 Region: ${AWS_REGION}"
echo "🏗️ Cluster: ${CLUSTER_NAME}"
echo "✨ Features: HTTP Registration + Enhanced Node Management"

# Step 3: Create ECR repository for updated image
echo ""
echo "📦 Setting up ECR repository for updated control plane..."
aws ecr create-repository --repository-name slim/control-plane-v2 --region ${AWS_REGION} 2>/dev/null || echo "Repository slim/control-plane-v2 already exists"

# Step 4: Login to ECR
echo "🔐 Logging into ECR with SSO credentials..."
aws ecr get-login-password --region ${AWS_REGION} | docker login --username AWS --password-stdin ${ECR_REGISTRY}

# Step 5: Build and push updated Control Plane image
echo ""
echo "🏗️ Building Updated Control Plane with Registration Endpoints..."
echo "   ✅ Using Go 1.23 (matches go.mod requirements)"
echo "   ✅ Including /api/register-node endpoint"
echo "   ✅ Including enhanced /api/nodes endpoint"

# Build from root directory to include both control-plane and common directories
docker build -t slim/control-plane-v2:latest -f control-plane/Dockerfile.updated .
docker tag slim/control-plane-v2:latest ${ECR_REGISTRY}/slim/control-plane-v2:latest

echo "📤 Pushing Updated Control Plane image to ECR..."
docker push ${ECR_REGISTRY}/slim/control-plane-v2:latest

# Step 6: Create updated task definition
echo ""
echo "📋 Creating Updated Control Plane task definition..."

cat > control-plane-v2-task.json << EOF
{
  "family": "slim-control-plane-v2",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "1024",
  "memory": "2048",
  "executionRoleArn": "arn:aws:iam::${AWS_ACCOUNT_ID}:role/ecsTaskExecutionRole",
  "taskRoleArn": "arn:aws:iam::${AWS_ACCOUNT_ID}:role/ecsTaskRole",
  "containerDefinitions": [
    {
      "name": "control-plane-v2",
      "image": "${ECR_REGISTRY}/slim/control-plane-v2:latest",
      "portMappings": [
        {
          "containerPort": 50051,
          "protocol": "tcp",
          "name": "northbound-grpc"
        },
        {
          "containerPort": 50052,
          "protocol": "tcp",
          "name": "southbound-grpc"
        },
        {
          "containerPort": 8080,
          "protocol": "tcp",
          "name": "http-api"
        }
      ],
      "environment": [
        {
          "name": "AWS_REGION",
          "value": "${AWS_REGION}"
        },
        {
          "name": "AWS_ECS_CLUSTER_NAME", 
          "value": "${CLUSTER_NAME}"
        }
      ],
      "logConfiguration": {
        "logDriver": "awslogs",
        "options": {
          "awslogs-group": "/ecs/slim-control-plane-v2",
          "awslogs-region": "${AWS_REGION}",
          "awslogs-stream-prefix": "ecs",
          "awslogs-create-group": "true"
        }
      },
      "healthCheck": {
        "command": ["CMD-SHELL", "/control-plane --health-check"],
        "interval": 30,
        "timeout": 5,
        "retries": 3
      }
    }
  ]
}
EOF

# Step 7: Register updated task definition
echo "📝 Registering Updated Control Plane task definition..."
aws ecs register-task-definition --cli-input-json file://control-plane-v2-task.json --region ${AWS_REGION}

# Step 8: Get network configuration from existing services
echo ""
echo "🔍 Getting network configuration from existing cluster..."
EXISTING_SERVICE=$(aws ecs list-services --cluster ${CLUSTER_NAME} --region ${AWS_REGION} --query 'serviceArns[0]' --output text)

if [ "$EXISTING_SERVICE" != "None" ] && [ "$EXISTING_SERVICE" != "" ]; then
    echo "📍 Found existing service, copying network configuration..."
    SERVICE_DETAILS=$(aws ecs describe-services --cluster ${CLUSTER_NAME} --services ${EXISTING_SERVICE} --region ${AWS_REGION})
    SUBNETS=$(echo ${SERVICE_DETAILS} | jq -r '.services[0].networkConfiguration.awsvpcConfiguration.subnets | join(",")')
    SECURITY_GROUPS=$(echo ${SERVICE_DETAILS} | jq -r '.services[0].networkConfiguration.awsvpcConfiguration.securityGroups | join(",")')
    ASSIGN_PUBLIC_IP=$(echo ${SERVICE_DETAILS} | jq -r '.services[0].networkConfiguration.awsvpcConfiguration.assignPublicIp')
else
    echo "⚠️  Using default VPC configuration"
    VPC_ID=$(aws ec2 describe-vpcs --filters "Name=is-default,Values=true" --query 'Vpcs[0].VpcId' --output text --region ${AWS_REGION})
    SUBNETS=$(aws ec2 describe-subnets --filters "Name=vpc-id,Values=${VPC_ID}" --query 'Subnets[0:2].SubnetId' --output text --region ${AWS_REGION} | tr '\t' ',')
    SECURITY_GROUPS=$(aws ec2 describe-security-groups --filters "Name=vpc-id,Values=${VPC_ID}" "Name=group-name,Values=default" --query 'SecurityGroups[0].GroupId' --output text --region ${AWS_REGION})
    ASSIGN_PUBLIC_IP="ENABLED"
fi

# Step 9: Create updated Control Plane service
echo ""
echo "🚀 Creating Updated Control Plane ECS service..."

aws ecs create-service \
  --cluster ${CLUSTER_NAME} \
  --service-name slim-control-plane-v2 \
  --task-definition slim-control-plane-v2 \
  --desired-count 1 \
  --launch-type FARGATE \
  --network-configuration "awsvpcConfiguration={subnets=[${SUBNETS}],securityGroups=[${SECURITY_GROUPS}],assignPublicIp=${ASSIGN_PUBLIC_IP}}" \
  --region ${AWS_REGION} \
  --tags key=slim-component,value=control-plane-v2 key=version,value=registration-endpoints

echo ""
echo "✅ Updated Control Plane deployment initiated!"

# Step 10: Monitor deployment
echo ""
echo "📊 Monitoring deployment status..."
aws ecs describe-services \
  --cluster ${CLUSTER_NAME} \
  --services slim-control-plane-v2 \
  --region ${AWS_REGION} \
  --query 'services[*].[serviceName,status,taskDefinition,runningCount,desiredCount]' \
  --output table

echo ""
echo "📝 Monitor deployment progress:"
echo "aws ecs describe-services --cluster ${CLUSTER_NAME} --services slim-control-plane-v2 --region ${AWS_REGION}"

echo ""
echo "📋 View logs once running:"
echo "aws logs tail /ecs/slim-control-plane-v2 --follow --region ${AWS_REGION}"

# Cleanup
rm -f control-plane-v2-task.json

echo ""
echo "✅ Updated Control Plane with Registration Endpoints Created!"
echo "⏳ Allow 2-3 minutes for the service to start completely"
echo "🎯 Once running, agents will be able to register via /api/register-node"