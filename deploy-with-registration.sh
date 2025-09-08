#!/bin/bash

# Deploy Updated SLIM Control Plane with Registration Endpoints
# Uses Go 1.23 and includes /api/register-node endpoint

set -e

# Configuration
AWS_REGION="us-west-2"
CLUSTER_NAME="slim-agents-cluster"
AWS_ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text)
ECR_REGISTRY="${AWS_ACCOUNT_ID}.dkr.ecr.${AWS_REGION}.amazonaws.com"

echo "🚀 Deploying Updated SLIM Control Plane with Registration Endpoints"
echo "============================================================"
echo "📍 AWS Account: ${AWS_ACCOUNT_ID}"
echo "🌍 Region: ${AWS_REGION}"
echo "🏗️ Cluster: ${CLUSTER_NAME}"
echo "✨ Features: HTTP Registration + Enhanced Node Management"

# Step 1: Create ECR repository if it doesn't exist
echo ""
echo "📦 Setting up ECR repository..."
aws ecr create-repository --repository-name slim/control-plane-v2 --region ${AWS_REGION} 2>/dev/null || echo "Repository slim/control-plane-v2 already exists"

# Step 2: Login to ECR
echo "🔐 Logging into ECR..."
aws ecr get-login-password --region ${AWS_REGION} | docker login --username AWS --password-stdin ${ECR_REGISTRY}

# Step 3: Build and push updated Control Plane image
echo ""
echo "🏗️ Building Updated Control Plane with Registration Endpoints..."
echo "   ✅ Using Go 1.23 (matches go.mod requirements)"
echo "   ✅ Including /api/register-node endpoint"
echo "   ✅ Including enhanced /api/nodes endpoint"

cd control-plane
docker build -t slim/control-plane-v2:latest -f Dockerfile.updated .
docker tag slim/control-plane-v2:latest ${ECR_REGISTRY}/slim/control-plane-v2:latest

echo "📤 Pushing Updated Control Plane image to ECR..."
docker push ${ECR_REGISTRY}/slim/control-plane-v2:latest
cd ..

# Step 4: Stop existing control plane service
echo ""
echo "🛑 Stopping existing control plane service..."
aws ecs update-service \
  --cluster ${CLUSTER_NAME} \
  --service slim-control-plane \
  --desired-count 0 \
  --region ${AWS_REGION} || echo "No existing service to stop"

echo "⏳ Waiting for old service to stop..."
sleep 10

# Step 5: Create updated task definition
echo ""
echo "📋 Creating Updated Control Plane task definition..."

cat > control-plane-v2-task.json << EOF
{
  "family": "slim-control-plane-v2",
  "networkMode": "awsvpc",
  "requiresCompatibilities": ["FARGATE"],
  "cpu": "512",
  "memory": "1024",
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

# Step 6: Register updated task definition
echo "📝 Registering Updated Control Plane task definition..."
aws ecs register-task-definition --cli-input-json file://control-plane-v2-task.json --region ${AWS_REGION}

# Step 7: Get network configuration from existing services
echo ""
echo "🔍 Getting network configuration from existing cluster..."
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
    VPC_ID=$(aws ec2 describe-vpcs --filters "Name=is-default,Values=true" --query 'Vpcs[0].VpcId' --output text --region ${AWS_REGION})
    SUBNETS=$(aws ec2 describe-subnets --filters "Name=vpc-id,Values=${VPC_ID}" --query 'Subnets[0:2].SubnetId' --output text --region ${AWS_REGION} | tr '\t' ',')
    SECURITY_GROUPS=$(aws ec2 describe-security-groups --filters "Name=vpc-id,Values=${VPC_ID}" "Name=group-name,Values=default" --query 'SecurityGroups[0].GroupId' --output text --region ${AWS_REGION})
    ASSIGN_PUBLIC_IP="ENABLED"
fi

# Step 8: Create updated Control Plane service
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

# Step 9: Monitor deployment
echo ""
echo "📊 Monitoring deployment status..."
for i in {1..10}; do
    echo "   Checking deployment progress... (${i}/10)"
    
    SERVICE_STATUS=$(aws ecs describe-services \
      --cluster ${CLUSTER_NAME} \
      --services slim-control-plane-v2 \
      --region ${AWS_REGION} \
      --query 'services[0].[runningCount,desiredCount,deployments[0].status]' \
      --output text)
    
    echo "   Status: ${SERVICE_STATUS}"
    
    if echo "${SERVICE_STATUS}" | grep -q "PRIMARY.*1.*1"; then
        echo "   ✅ Service is running successfully!"
        break
    fi
    
    sleep 30
done

# Step 10: Get public IP
echo ""
echo "🌐 Getting public IP address..."
TASK_ARN=$(aws ecs list-tasks --cluster ${CLUSTER_NAME} --service-name slim-control-plane-v2 --query 'taskArns[0]' --output text --region ${AWS_REGION})

if [ "$TASK_ARN" != "None" ] && [ "$TASK_ARN" != "" ]; then
    PUBLIC_IP=$(aws ecs describe-tasks \
      --cluster ${CLUSTER_NAME} \
      --tasks ${TASK_ARN} \
      --region ${AWS_REGION} \
      --query 'tasks[0].attachments[0].details[?name==`networkInterfaceId`].value' \
      --output text | \
      xargs -I {} aws ec2 describe-network-interfaces \
      --network-interface-ids {} \
      --query 'NetworkInterfaces[0].Association.PublicIp' \
      --output text)
    
    echo "✅ Control Plane Public IP: ${PUBLIC_IP}"
    echo ""
    echo "🧪 Test New Registration Endpoint:"
    echo "   curl -X POST http://${PUBLIC_IP}:8080/api/register-node \\"
    echo "     -H 'Content-Type: application/json' \\"
    echo "     -d '{\"node_id\":\"cisco/default/test_agent\",\"endpoint\":\"127.0.0.1:46359\"}'"
    echo ""
    echo "🔍 Query Registered Nodes:"
    echo "   curl http://${PUBLIC_IP}:8080/api/nodes"
    echo ""
    echo "🏥 Health Check:"
    echo "   curl http://${PUBLIC_IP}:8080/api/health"
fi

# Cleanup
rm -f control-plane-v2-task.json

echo ""
echo "📋 Service Information:"
aws ecs describe-services \
  --cluster ${CLUSTER_NAME} \
  --services slim-control-plane-v2 \
  --region ${AWS_REGION} \
  --query 'services[*].[serviceName,status,taskDefinition,runningCount,desiredCount]' \
  --output table

echo ""
echo "📝 To view logs:"
echo "aws logs tail /ecs/slim-control-plane-v2 --follow --region ${AWS_REGION}"

echo ""
echo "✅ Updated Control Plane with Registration Endpoints Deployed!"
echo "🎯 Ready for agent registration testing!"