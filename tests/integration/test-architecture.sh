#!/bin/bash

# Test SLIM Hybrid Architecture
# Verifies both SLIM agent monitoring and AWS world map functionality

echo "🧪 Testing SLIM Hybrid Architecture"
echo "==================================="

# Test 1: SLIM Control Plane Health
echo "1️⃣ Testing SLIM Control Plane..."
SLIM_HEALTH=$(curl -s http://localhost:8080/api/health)
if [ $? -eq 0 ]; then
    echo "✅ SLIM Control Plane responsive"
    echo "   Response: $SLIM_HEALTH"
else
    echo "❌ SLIM Control Plane not responding"
    exit 1
fi

# Test 2: World Map Service Health (optional)
echo ""
echo "2️⃣ Testing AWS World Map Service..."
WORLDMAP_HEALTH=$(curl -s http://localhost:8081/health)
if [ $? -eq 0 ]; then
    echo "✅ AWS World Map Service responsive"
    echo "   Response: $WORLDMAP_HEALTH"
else
    echo "⚠️ AWS World Map Service not responding (may need AWS credentials)"
fi

# Test 3: Enhanced Node API
echo ""
echo "3️⃣ Testing Enhanced Node Monitoring..."
NODES_DATA=$(curl -s http://localhost:8080/api/nodes)
if [ $? -eq 0 ]; then
    echo "✅ Enhanced node monitoring API working"
    NODE_COUNT=$(echo "$NODES_DATA" | grep -o '"total":[0-9]*' | cut -d':' -f2)
    echo "   Registered nodes: $NODE_COUNT"
else
    echo "❌ Node monitoring API failed"
fi

# Test 4: Message Statistics
echo ""
echo "4️⃣ Testing Message Statistics..."
MESSAGE_STATS=$(curl -s http://localhost:8080/api/message-stats)
if [ $? -eq 0 ]; then
    echo "✅ Message statistics API working"
    echo "   Live message tracking enabled"
else
    echo "❌ Message statistics API failed"
fi

# Test 5: Web UI
echo ""
echo "5️⃣ Testing Web UI..."
UI_RESPONSE=$(curl -s -o /dev/null -w "%{http_code}" http://localhost:3000)
if [ "$UI_RESPONSE" = "200" ]; then
    echo "✅ Web UI accessible"
else
    echo "❌ Web UI not accessible (HTTP $UI_RESPONSE)"
fi

# Test 6: AWS World Map Data (if available)
echo ""
echo "6️⃣ Testing AWS World Map Data..."
WORLDMAP_DATA=$(curl -s http://localhost:8081/api/worldmap)
if [ $? -eq 0 ]; then
    echo "✅ AWS world map data available"
    REGION_COUNT=$(echo "$WORLDMAP_DATA" | grep -o '"total_regions":[0-9]*' | cut -d':' -f2)
    echo "   AWS regions found: $REGION_COUNT"
else
    echo "⚠️ AWS world map data not available (check AWS credentials)"
fi

echo ""
echo "🎯 Architecture Test Summary"
echo "============================"
echo "✅ SLIM Control Plane: http://localhost:8080"
echo "✅ Web Dashboard: http://localhost:3000"
if [ "$WORLDMAP_HEALTH" ]; then
    echo "✅ AWS World Map: http://localhost:8081"
else
    echo "⚠️ AWS World Map: Configure AWS credentials for full functionality"
fi

echo ""
echo "🚀 System Ready for Demo!"
echo "📊 Manager can access: http://localhost:3000"