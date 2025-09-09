# Local Testing Guide: UI + Control Plane Integration

## Quick Local Test Setup

Test the UI and Control Plane integration locally before deploying to ECS.

## Option 1: Docker Compose (Recommended)

### Step 1: Build the UI Container
```bash
cd slim/ui
docker build -t slim-ui:latest .
```

### Step 2: Start Control Plane + UI Only
```bash
cd slim
docker-compose -f docker-compose.ui.yml up control-plane ui
```

This starts:
- **Control Plane** on ports 50051/50052
- **UI** on port 3000

### Step 3: Access the Dashboard
Open your browser to: **http://localhost:3000**

You should see:
- ✅ **Connection Status:** "Connected" (green)
- ✅ **Dashboard** with system metrics
- ✅ **Navigation** working between pages
- ⚠️ **Demo Mode** data (since no data plane nodes are connected)

## Option 2: Manual Testing (Step by Step)

### Step 1: Start Control Plane
```bash
cd slim
docker run -d \
  --name slim-control-plane \
  -p 50051:50051 \
  -p 50052:50052 \
  slim/control-plane:latest
```

### Step 2: Start UI (Development Mode)
```bash
cd slim/ui
npm install
CONTROL_PLANE_URL=http://localhost:50051 npm start
```

### Step 3: Test Connection
Open: **http://localhost:3000**

## What You Should See

### 1. Connection Status
- **Top-right corner:** Green "Connected" badge
- **If red "Disconnected":** Control plane isn't running

### 2. Dashboard Page
- **System Status:** "Demo Mode" or "Healthy"
- **Active Nodes:** 0 (no data plane connected)
- **Total Routes:** 0
- **API Status:** "Online"

### 3. Navigation Test
Click through all menu items:
- ✅ **Dashboard** - Shows metrics
- ✅ **Nodes** - Shows "Loading nodes..." then empty list
- ✅ **Routes** - Shows "Loading routes..." then empty list  
- ✅ **Monitoring** - Shows system metrics

### 4. API Communication Test
Open browser developer tools (F12) and check:
- **Network tab:** Should see API calls to `/api/` endpoints
- **Console:** Should see connection logs, no errors

## Testing API Endpoints

### Manual API Testing
```bash
# Test Control Plane health
curl http://localhost:50051/health

# Test UI health  
curl http://localhost:3000/health

# Test API proxy (through UI)
curl http://localhost:3000/api/nodes
curl http://localhost:3000/api/routes
curl http://localhost:3000/api/system/status
```

## Expected Behavior

### ✅ Working Correctly
- UI loads without errors
- Connection status shows "Connected"
- Navigation works between pages
- API calls return responses (even if empty)
- No console errors in browser

### ❌ Common Issues

**1. UI shows "Disconnected"**
```bash
# Check if control plane is running
docker ps | grep control-plane

# Check control plane logs
docker logs slim-control-plane

# Verify ports are open
netstat -an | grep 50051
```

**2. UI won't start**
```bash
# Check Node.js version
node --version  # Should be 16+

# Install dependencies
cd slim/ui
npm install

# Check for port conflicts
netstat -an | grep 3000
```

**3. API calls fail**
```bash
# Test direct control plane connection
curl -v http://localhost:50051/health

# Check UI server logs
# Look for proxy errors in terminal
```

## Advanced Testing

### Test with Mock Data Plane
If you want to test with a data plane node:

```bash
# Start a data plane node
docker run -d \
  --name slim-node-test \
  -p 46357:46357 \
  -v $(pwd)/data-plane/config/base/server-config.yaml:/config.yaml \
  slim:latest /slim --config /config.yaml
```

Then refresh the UI - you should see:
- **Active Nodes:** 1
- **Node in list:** "slim-node-test" or similar

### Test UI Features

**1. Refresh Button**
- Click "Refresh" in header
- Should reload data without page refresh

**2. Add Node Button**  
- Click "Add Node" in header
- Should show placeholder dialog

**3. Real-time Updates**
- Leave UI open for 30+ seconds
- Should see periodic data updates

## Debugging Tips

### Check Logs
```bash
# Control plane logs
docker logs -f slim-control-plane

# UI logs (if running with npm)
# Check terminal where you ran `npm start`

# UI logs (if running with docker)
docker logs -f slim-ui
```

### Network Debugging
```bash
# Check what's listening on ports
sudo netstat -tlnp | grep -E "(3000|50051|50052)"

# Test connectivity
telnet localhost 50051
telnet localhost 3000
```

### Browser Debugging
1. **Open Developer Tools** (F12)
2. **Network Tab:** Check for failed API calls
3. **Console Tab:** Look for JavaScript errors
4. **Application Tab:** Check for any storage issues

## Success Criteria

✅ **UI loads successfully**  
✅ **Shows "Connected" status**  
✅ **All navigation pages work**  
✅ **API calls return data (even if empty)**  
✅ **No console errors**  
✅ **Refresh functionality works**

## Next Steps After Local Testing

Once local testing works:

1. **Push images to ECR**
2. **Deploy to ECS** using the AWS deployment guide
3. **Configure existing data plane** to connect to new control plane
4. **Monitor integration** through the UI dashboard

This local testing ensures the UI ↔ Control Plane integration works before deploying to AWS.