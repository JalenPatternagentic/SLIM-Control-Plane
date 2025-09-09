# ECS Health Check Fixes - Diagnosis & Solution

## 🪲 Root Cause Analysis

After analyzing the AWS ECS service logs and application code, I identified **3 critical issues** causing the health check failures:

### Issues Identified:

1. **❌ Missing Health Check Tool**
   - ECS task definition uses `wget` for health checks
   - Distroless container (`gcr.io/distroless/static:nonroot`) doesn't include `wget`
   - Health check command fails immediately

2. **❌ Missing Config File in Container**
   - `config.yaml` with `httpHost: 0.0.0.0` wasn't copied to container
   - Application falls back to default config with `localhost` binding
   - ECS health checks can't reach `localhost` from outside container

3. **❌ AWS Credentials Missing**
   - Task role not properly configured for AWS integration
   - Causes startup warnings but doesn't prevent app from starting

### CloudWatch Evidence:
```
2025/08/27 22:17:55 Starting HTTP API server on localhost:8080  ← WRONG BINDING
2025/08/27 22:17:55 Northbound API Service is listening on 127.0.0.1:50051  ← LOCALHOST
2025/08/27 22:17:55 Southbound API Service is Listening on 127.0.0.1:50052  ← LOCALHOST
```

## ✅ Fixes Applied

### 1. Fixed Health Check Command

**Before:**
```json
"healthCheck": {
  "command": ["CMD-SHELL", "wget --no-verbose --tries=1 --spider http://localhost:8080/api/health || exit 1"]
}
```

**After:**
```json
"healthCheck": {
  "command": ["CMD-SHELL", "/control-plane --health-check || exit 1"]
}
```

### 2. Added Health Check Flag to Application

**File:** `control-plane/control-plane/cmd/main.go`
```go
func main() {
	configFile := flag.String("config", "", "configuration file")
	healthCheck := flag.Bool("health-check", false, "perform health check and exit")
	flag.Parse()
	
	// Handle health check mode
	if *healthCheck {
		resp, err := http.Get("http://127.0.0.1:8080/api/health")
		if err != nil {
			log.Printf("Health check failed: %v", err)
			os.Exit(1)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			log.Printf("Health check failed: HTTP %d", resp.StatusCode)
			os.Exit(1)
		}
		log.Println("Health check passed")
		os.Exit(0)
	}
```

### 3. Fixed Dockerfile to Include Config File

**Before:**
```dockerfile
COPY --from=builder /ctx/.dist/bin/control-plane .
COPY --from=builder /ctx/.dist/bin/slimctl .

ENTRYPOINT ["/control-plane"]
```

**After:**
```dockerfile
COPY --from=builder /ctx/.dist/bin/control-plane .
COPY --from=builder /ctx/.dist/bin/slimctl .
COPY --from=builder /ctx/control-plane/control-plane/config/config.yaml .

ENTRYPOINT ["/control-plane", "--config", "config.yaml"]
```

### 4. Updated Both Task Definitions

**Files Updated:**
- `control-plane-task-fixed.json` 
- `control-plane-task-updated.json`

Both now use the new health check command that works with distroless containers.

## 🚀 Deployment Instructions

### Step 1: Rebuild and Push Container

```bash
# Build new image with fixes
cd SLIM-Control-Plane
docker build -t slim/control-plane:latest ./control-plane

# Tag for ECR
docker tag slim/control-plane:latest 085016484061.dkr.ecr.us-west-2.amazonaws.com/slim/control-plane:latest

# Push to ECR
aws ecr get-login-password --region us-west-2 | docker login --username AWS --password-stdin 085016484061.dkr.ecr.us-west-2.amazonaws.com
docker push 085016484061.dkr.ecr.us-west-2.amazonaws.com/slim/control-plane:latest
```

### Step 2: Update ECS Task Definition

```bash
# Register new task definition with health check fix
aws ecs register-task-definition --cli-input-json file://control-plane-task-updated.json --region us-west-2
```

### Step 3: Update ECS Service

```bash
# Update service to use new task definition
aws ecs update-service \
  --cluster slim-agents-cluster \
  --service slim-control-plane \
  --task-definition slim-control-plane \
  --region us-west-2
```

### Step 4: Monitor Deployment

```bash
# Watch service status
aws ecs describe-services --cluster slim-agents-cluster --services slim-control-plane --region us-west-2

# Check new logs
aws logs get-log-events --log-group-name "/ecs/slim-control-plane" --log-stream-name "ecs/control-plane/[NEW-TASK-ID]" --region us-west-2
```

## Expected Results

### ✅ Successful Logs After Fix:
```
2025/08/27 XX:XX:XX Starting HTTP API server on 0.0.0.0:8080
2025/08/27 XX:XX:XX Northbound API Service is listening on 0.0.0.0:50051  
2025/08/27 XX:XX:XX Southbound API Service is Listening on 0.0.0.0:50052
2025/08/27 XX:XX:XX Health check passed
```

### ✅ Health Check Success:
- ECS health checks will now pass
- Container will remain running
- No more task restarts due to health check failures

### ✅ Service Status:
```json
{
  "status": "ACTIVE",
  "runningCount": 1,
  "pendingCount": 0,
  "failedTasks": 0
}
```

## Summary

The health check failures were caused by a combination of:
1. **Wrong health check tool** (wget vs built-in Go HTTP client)
2. **Missing config file** causing localhost binding instead of 0.0.0.0
3. **Network accessibility** issues in containerized environment

All fixes maintain compatibility with:
- ✅ Local development (localhost binding still works)
- ✅ Container deployment (0.0.0.0 binding)  
- ✅ ECS health checks (built-in health check command)
- ✅ Distroless security (no additional tools required)

The service should now start successfully and pass all ECS health checks.