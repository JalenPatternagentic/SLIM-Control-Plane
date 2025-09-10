#!/bin/bash

# SLIM Control Plane AWS Deployment Script
# Automates deployment to AWS ECS

set -e

echo "🚀 SLIM Control Plane AWS Deployment"
echo "===================================="

# Configuration
AWS_REGION="${AWS_REGION:-us-west-2}"
CLUSTER_NAME="${CLUSTER_NAME:-slim-control-plane}"
ECR_REPOSITORY="${ECR_REPOSITORY:-}"

# Check prerequisites
echo "📋 Checking prerequisites..."

if ! command -v aws &> /dev/null; then
    echo "❌ AWS CLI is required but not installed"
    echo "   Please install: https://docs.aws.amazon.com/cli/latest/userguide/getting-started-install.html"
    exit 1
fi

if ! command -v docker &> /dev/null; then
    echo "❌ Docker is required but not installed"
    exit 1
fi

# Check AWS credentials
if ! aws sts get-caller-identity &> /dev/null; then
    echo "❌ AWS credentials not configured"
    echo "   Run: aws configure"
    exit 1
fi

echo "✅ Prerequisites OK"

# Get AWS account ID
ACCOUNT_ID=$(aws sts get-caller-identity --query Account --output text)
echo "📝 AWS Account ID: $ACCOUNT_ID"

# Set ECR repository if not provided
if [ -z "$ECR_REPOSITORY" ]; then
    ECR_REPOSITORY="$ACCOUNT_ID.dkr.ecr.$AWS_REGION.amazonaws.com"
fi

echo "🏗️  Building and pushing Docker images..."

# Login to ECR
aws ecr get-login-password --region $AWS_REGION | docker login --username AWS --password-stdin $ECR_REPOSITORY

# Build and push Control Plane
echo "📦 Building Control Plane image..."
docker build -t slim-control-plane ./control-plane/
docker tag slim-control-plane:latest $ECR_REPOSITORY/slim-control-plane:latest
docker push $ECR_REPOSITORY/slim-control-plane:latest

# Build and push UI
echo "📦 Building UI image..."
docker build -t slim-ui ./ui/
docker tag slim-ui:latest $ECR_REPOSITORY/slim-ui:latest
docker push $ECR_REPOSITORY/slim-ui:latest

# Build and push World Map Service
echo "📦 Building World Map Service image..."
docker build -t slim-worldmap ./worldmap-service/
docker tag slim-worldmap:latest $ECR_REPOSITORY/slim-worldmap:latest
docker push $ECR_REPOSITORY/slim-worldmap:latest

echo "✅ Images pushed to ECR"

# Check if ECS cluster exists
if aws ecs describe-clusters --clusters $CLUSTER_NAME --region $AWS_REGION &> /dev/null; then
    echo "✅ ECS cluster '$CLUSTER_NAME' exists"
else
    echo "🏗️  Creating ECS cluster '$CLUSTER_NAME'..."
    aws ecs create-cluster --cluster-name $CLUSTER_NAME --region $AWS_REGION
fi

echo ""
echo "🎉 Deployment preparation complete!"
echo ""
echo "📋 Next steps:"
echo "1. Update ECS task definitions with new image URIs:"
echo "   - Control Plane: $ECR_REPOSITORY/slim-control-plane:latest"
echo "   - UI: $ECR_REPOSITORY/slim-ui:latest"
echo "   - World Map: $ECR_REPOSITORY/slim-worldmap:latest"
echo ""
echo "2. Update ECS services to use new task definitions"
echo ""
echo "3. Verify deployment with health check:"
echo "   ./scripts/health-check.sh"
echo ""
echo "📖 For detailed deployment instructions, see docs/deployment/AWS_DEPLOYMENT.md"