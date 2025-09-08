#!/bin/bash

# Deploy SLIM Control Plane ONLY to existing slim-agents-cluster
# Region: us-west-2
# Cluster: slim-agents-cluster

set -e

# Configuration
AWS_REGION="us-west-2"
CLUSTER_NAME="slim-agents-cluster"
AWS_ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text)
ECR_REGISTRY="${AWS_ACCOUNT_ID}.dkr.ecr.${AWS_REGION}.amazonaws.com"

echo "🚀 Deploying SLIM Control Plane to ${CLUSTER_NAME} in ${AWS_REGION}"
echo "📍 AWS Account: ${AWS_ACCOUNT_ID}"

# Step 1: Create ECR repository if it doesn't exist
echo "📦 Setting up ECR repository for Control Plane..."
aws ecr create-repository --repository-name slim/control-plane --region ${AWS_REGION} 2>/dev/null || echo "Repository slim/control-plane already exists"

# Step 2: Login to ECR
echo "🔐 Logging into ECR..."
aws ecr get-login-password --region ${AWS_REGION} | docker login --username AWS --password-stdin ${ECR_REGISTRY}

# Step 3: Build and push Control Plane image
echo "🏗️ Building Control Plane image..."
cd control-plane
docker build -t slim/control-plane:latest -f Dockerfile.simple .
docker tag slim/control-plane:latest ${ECR_REGISTRY}/slim/control-plane:latest
echo "📤 Pushing Control Plane image to ECR..."
docker push ${ECR_REGISTRY}/slim/control-plane:latest
cd ..

# Step 4: Create Control Plane task definition
echo "📋 Creating Control Plane task definition..."

cat > control-plane-task.json << EOF
{
  "family": "slim-control-plane",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "512",
  "memory": "1024",
  "executionRoleArn": "arn:aws:iam::${AWS_ACCOUNT_ID}:role/ecsTaskExecutionRole",
  "taskRoleArn": "arn:aws:iam::${AWS_ACCOUNT_ID}:role/ecsTaskRole",
  "containerDefinitions": [
    {
      "name": "control-plane",
      "image": "${ECR_REGISTRY}/slim/control-plane:latest",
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
          "name": "http"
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
          "awslogs-group": "/ecs/slim-control-plane",
          "awslogs-region": "${AWS_REGION}",
          "awslogs-stream-prefix": "ecs",
          "awslogs-create-group": "true"
        }
      },
      "healthCheck": {
        "command": ["CMD-SHELL", "wget --no-verbose --tries=1 --spider http://localhost:8080/api/health || exit 1"],
        "interval": 30,
        "timeout": 5,
        "retries": 3
      }
    }
  ]
}
EOF

# Step 5: Register task definition
echo "📝 Registering Control Plane task definition..."
aws ecs register-task-definition --cli-input-json file://control-plane-task.json --region ${AWS_REGION}

# Step 6: Get VPC info from existing cluster
echo "🔍 Getting VPC configuration from existing cluster..."
EXISTING_SERVICE=$(aws ecs list-services --cluster ${CLUSTER_NAME} --region ${AWS_REGION} --query 'serviceArns[0]' --output text)

if [ "$EXISTING_SERVICE" != "None" ] && [ "$EXISTING_SERVICE" != "" ]; then
    echo "📍 Found existing service, copying network configuration..."
    SERVICE_DETAILS=$(aws ecs describe-services --cluster ${CLUSTER_NAME} --services ${EXISTING_SERVICE} --region ${AWS_REGION})
    SUBNETS=$(echo ${SERVICE_DETAILS} | jq -r '.services[0].networkConfiguration.awsvpcConfiguration.subnets | join(",")')
    SECURITY_GROUPS=$(echo ${SERVICE_DETAILS} | jq -r '.services[0].networkConfiguration.awsvpcConfiguration.securityGroups | join(",")')
    ASSIGN_PUBLIC_IP=$(echo ${SERVICE_DETAILS} | jq -r '.services[0].networkConfiguration.awsvpcConfiguration.assignPublicIp')
    
    echo "✅ Using existing network configuration:"
    echo "  Subnets: ${SUBNETS}"
    echo "  Security Groups: ${SECURITY_GROUPS}"
    echo "  Assign Public IP: ${ASSIGN_PUBLIC_IP}"
else
    echo "⚠️  No existing services found. Using default configuration."
    echo "❗ You may need to update security groups after deployment."
    # Get default VPC info
    VPC_ID=$(aws ec2 describe-vpcs --filters "Name=is-default,Values=true" --query 'Vpcs[0].VpcId' --output text --region ${AWS_REGION})
    SUBNETS=$(aws ec2 describe-subnets --filters "Name=vpc-id,Values=${VPC_ID}" --query 'Subnets[0:2].SubnetId' --output text --region ${AWS_REGION} | tr '\t' ',')
    SECURITY_GROUPS=$(aws ec2 describe-security-groups --filters "Name=vpc-id,Values=${VPC_ID}" "Name=group-name,Values=default" --query 'SecurityGroups[0].GroupId' --output text --region ${AWS_REGION})
    ASSIGN_PUBLIC_IP="ENABLED"
fi

# Step 7: Create Control Plane service
echo "🚀 Creating Control Plane ECS service..."

aws ecs create-service \
  --cluster ${CLUSTER_NAME} \
  --service-name slim-control-plane \
  --task-definition slim-control-plane \
  --desired-count 1 \
  --launch-type FARGATE \
  --network-configuration "awsvpcConfiguration={subnets=[${SUBNETS}],securityGroups=[${SECURITY_GROUPS}],assignPublicIp=${ASSIGN_PUBLIC_IP}}" \
  --region ${AWS_REGION} \
  --tags key=slim-component,value=true

echo "✅ Control Plane deployment initiated!"
echo ""
echo "📊 Checking deployment status..."
aws ecs describe-services \
  --cluster ${CLUSTER_NAME} \
  --services slim-control-plane \
  --region ${AWS_REGION} \
  --query 'services[*].[serviceName,status,taskDefinition,runningCount,desiredCount]' \
  --output table

echo ""
echo "🔍 To monitor deployment:"
echo "aws ecs describe-services --cluster ${CLUSTER_NAME} --services slim-control-plane --region ${AWS_REGION}"
echo ""
echo "📝 To view logs:"
echo "aws logs tail /ecs/slim-control-plane --follow --region ${AWS_REGION}"
echo ""
echo "🌐 Control Plane will be accessible on:"
echo "  - Northbound gRPC API (control plane clients): port 50051"
echo "  - Southbound gRPC API (data plane agents): port 50052"
echo "  - HTTP API (Web UI): port 8080"
echo "  - Health check: http://<public-ip>:8080/api/health"
echo ""
echo "📋 To get the public IP once running:"
echo "aws ecs describe-tasks --cluster ${CLUSTER_NAME} --tasks \$(aws ecs list-tasks --cluster ${CLUSTER_NAME} --service-name slim-control-plane --query 'taskArns[0]' --output text) --query 'tasks[0].attachments[0].details[?name==\`networkInterfaceId\`].value' --output text | xargs -I {} aws ec2 describe-network-interfaces --network-interface-ids {} --query 'NetworkInterfaces[0].Association.PublicIp' --output text"

# Cleanup temp files
rm -f control-plane-task.json

echo "✅ Control Plane deployment script completed!"
echo ""
echo "⏳ Note: It may take 2-3 minutes for the service to fully start and pass health checks."