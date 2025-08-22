const http = require('http');
const fs = require('fs');
const path = require('path');

const PORT = process.env.PORT || 3000;
const CONTROL_PLANE_URL = process.env.CONTROL_PLANE_URL || 'http://control-plane:50051';

// Extract host and port from CONTROL_PLANE_URL
const controlPlaneHost = CONTROL_PLANE_URL.replace('http://', '').split(':')[0];
const controlPlanePort = CONTROL_PLANE_URL.replace('http://', '').split(':')[1] || '50051';

console.log(`Starting SLIM UI Server on port ${PORT}`);
console.log(`Control Plane: ${controlPlaneHost}:${controlPlanePort}`);

// Global state for dynamic data simulation
let globalState = {
  lastUpdate: new Date(),
  regionMetrics: {
    'us-east-1': { throughput: 2300, latency: 45, status: 'healthy' },
    'us-west-2': { throughput: 4100, latency: 52, status: 'warning' },
    'eu-west-1': { throughput: 1800, latency: 38, status: 'healthy' },
    'ap-southeast-1': { throughput: 3200, latency: 67, status: 'healthy' },
    'ap-northeast-1': { throughput: 0, latency: 999, status: 'critical' }
  },
  messageCounters: {
    total: 45000,
    perSecond: 85
  }
};

// Simple HTTP server to serve static files and proxy API calls
const server = http.createServer((req, res) => {
  // Enable CORS
  res.setHeader('Access-Control-Allow-Origin', '*');
  res.setHeader('Access-Control-Allow-Methods', 'GET, POST, PUT, DELETE, OPTIONS');
  res.setHeader('Access-Control-Allow-Headers', 'Content-Type, Authorization');

  if (req.method === 'OPTIONS') {
    res.writeHead(200);
    res.end();
    return;
  }

  // Health check endpoint
  if (req.url === '/health') {
    res.writeHead(200, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({ 
      status: 'healthy', 
      timestamp: new Date().toISOString(),
      uptime: getUptime(),
      version: '1.0.0'
    }));
    return;
  }

  // API proxy endpoints
  if (req.url.startsWith('/api/')) {
    handleApiRequest(req, res);
    return;
  }

  // Serve static files
  let filePath = req.url === '/' ? '/index.html' : req.url;
  filePath = path.join(__dirname, filePath);

  // Security check - prevent directory traversal
  if (!filePath.startsWith(__dirname)) {
    res.writeHead(403);
    res.end('Forbidden');
    return;
  }

  fs.readFile(filePath, (err, data) => {
    if (err) {
      if (err.code === 'ENOENT') {
        res.writeHead(404);
        res.end('File not found');
      } else {
        res.writeHead(500);
        res.end('Server error');
      }
      return;
    }

    // Set content type based on file extension
    const ext = path.extname(filePath);
    const contentTypes = {
      '.html': 'text/html',
      '.js': 'application/javascript',
      '.css': 'text/css',
      '.json': 'application/json',
      '.png': 'image/png',
      '.jpg': 'image/jpeg',
      '.gif': 'image/gif',
      '.svg': 'image/svg+xml',
      '.ico': 'image/x-icon'
    };

    const contentType = contentTypes[ext] || 'text/plain';
    res.writeHead(200, { 'Content-Type': contentType });
    res.end(data);
  });
});

// Handle API requests - proxy to control plane and simulate live data
function handleApiRequest(req, res) {
  let body = '';
  
  req.on('data', chunk => {
    body += chunk.toString();
  });

  req.on('end', () => {
    // Update global state with dynamic data
    updateGlobalState();
    
    if (req.url === '/api/status') {
      getLiveSystemStatus().then(status => {
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify(status));
      }).catch(err => {
        console.error('Error fetching system status:', err);
        res.writeHead(500, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify({ error: 'Failed to fetch system status' }));
      });
      return;
    }

    if (req.url === '/api/nodes') {
      getLiveNodeData().then(nodes => {
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify(nodes));
      }).catch(err => {
        console.error('Error fetching node data:', err);
        res.writeHead(500, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify({ error: 'Failed to fetch node data' }));
      });
      return;
    }

    if (req.url === '/api/agents') {
      getLiveAgentData().then(agents => {
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify(agents));
      }).catch(err => {
        console.error('Error fetching agent data:', err);
        res.writeHead(500, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify({ error: 'Failed to fetch agent data' }));
      });
      return;
    }

    if (req.url === '/api/regions') {
      getRegionalData().then(regions => {
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify(regions));
      }).catch(err => {
        console.error('Error fetching regional data:', err);
        res.writeHead(500, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify({ error: 'Failed to fetch regional data' }));
      });
      return;
    }

    if (req.url === '/api/worldmap') {
      getWorldMapData().then(worldData => {
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify(worldData));
      }).catch(err => {
        console.error('Error fetching world map data:', err);
        res.writeHead(500, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify({ error: 'Failed to fetch world map data' }));
      });
      return;
    }

    if (req.url === '/api/live-messages') {
      getLiveMessagesData().then(messages => {
        res.writeHead(200, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify(messages));
      }).catch(err => {
        console.error('Error fetching live messages:', err);
        res.writeHead(500, { 'Content-Type': 'application/json' });
        res.end(JSON.stringify({ error: 'Failed to fetch live messages' }));
      });
      return;
    }

    // Default API response
    res.writeHead(404, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({ error: 'API endpoint not found' }));
  });
}

// Update global state with dynamic simulation
function updateGlobalState() {
  const now = new Date();
  const timeSinceUpdate = now - globalState.lastUpdate;
  
  // Update every 5 seconds
  if (timeSinceUpdate > 5000) {
    // Simulate throughput variations
    Object.keys(globalState.regionMetrics).forEach(region => {
      const metric = globalState.regionMetrics[region];
      
      if (metric.status === 'critical') {
        metric.throughput = 0;
        metric.latency = 999;
      } else {
        // Add realistic variations
        const baseValues = {
          'us-east-1': { throughput: 2300, latency: 45 },
          'us-west-2': { throughput: 4100, latency: 52 },
          'eu-west-1': { throughput: 1800, latency: 38 },
          'ap-southeast-1': { throughput: 3200, latency: 67 },
          'ap-northeast-1': { throughput: 0, latency: 999 }
        };
        
        const base = baseValues[region];
        metric.throughput = Math.floor(base.throughput + (Math.random() - 0.5) * 500);
        metric.latency = Math.floor(base.latency + (Math.random() - 0.5) * 10);
        
        // Simulate status changes
        if (region === 'us-west-2') {
          metric.status = Math.random() > 0.3 ? 'warning' : 'healthy';
        } else if (region === 'ap-northeast-1') {
          metric.status = Math.random() > 0.8 ? 'healthy' : 'critical';
          if (metric.status === 'healthy') {
            metric.throughput = Math.floor(Math.random() * 1000) + 500;
            metric.latency = Math.floor(Math.random() * 30) + 80;
          }
        } else {
          metric.status = Math.random() > 0.95 ? 'warning' : 'healthy';
        }
      }
    });
    
    // Update message counters
    globalState.messageCounters.total += Math.floor(Math.random() * 100) + 50;
    globalState.messageCounters.perSecond = Math.floor(Math.random() * 50) + 60;
    
    globalState.lastUpdate = now;
  }
}

// Live data fetching functions
async function getLiveSystemStatus() {
  try {
    const containers = await checkContainerStatus();
    
    const systemStatus = {
      controlPlane: {
        status: containers.controlPlane ? 'healthy' : 'unhealthy',
        uptime: containers.controlPlane ? getUptime() : '0m',
        version: '1.0.0',
        messagesProcessed: globalState.messageCounters.total,
        coordinator: true,
        endpoint: `${controlPlaneHost}:${controlPlanePort}`
      },
      dataPlanes: containers.dataPlanes.map(node => ({
        id: node.id,
        status: node.running ? 'connected' : 'disconnected',
        lastSeen: new Date().toISOString(),
        messagesProcessed: globalState.regionMetrics[node.region]?.throughput || 0,
        endpoint: node.endpoint,
        region: node.region,
        location: node.location,
        coordinates: node.coordinates,
        throughput: node.throughput,
        latency: node.latency,
        agents: node.agents || 0
      })),
      agents: containers.agents.map(agent => ({
        id: agent.id,
        status: agent.running ? 'active' : 'inactive',
        type: agent.type,
        lastActivity: new Date().toISOString(),
        requestsProcessed: Math.floor(Math.random() * 1000) + 100,
        region: agent.region,
        nodeId: agent.nodeId
      })),
      metrics: {
        totalMessages: globalState.messageCounters.total,
        messagesPerSecond: globalState.messageCounters.perSecond,
        activeConnections: containers.dataPlanes.filter(n => n.running).length + containers.agents.filter(a => a.running).length,
        errorRate: Math.random() * 0.05,
        globalLatency: Math.floor(Object.values(globalState.regionMetrics).reduce((sum, m) => sum + m.latency, 0) / Object.keys(globalState.regionMetrics).length)
      },
      regions: {
        americas: {
          nodes: containers.dataPlanes.filter(n => n.region && n.region.includes('us')).length,
          throughput: Object.keys(globalState.regionMetrics).filter(r => r.includes('us')).reduce((sum, r) => sum + globalState.regionMetrics[r].throughput, 0),
          avgLatency: Math.floor(Object.keys(globalState.regionMetrics).filter(r => r.includes('us')).reduce((sum, r) => sum + globalState.regionMetrics[r].latency, 0) / 2)
        },
        europe: {
          nodes: containers.dataPlanes.filter(n => n.region && n.region.includes('eu')).length,
          throughput: globalState.regionMetrics['eu-west-1'].throughput,
          avgLatency: globalState.regionMetrics['eu-west-1'].latency
        },
        asia: {
          nodes: containers.dataPlanes.filter(n => n.region && (n.region.includes('ap') || n.region.includes('asia'))).length,
          throughput: Object.keys(globalState.regionMetrics).filter(r => r.includes('ap')).reduce((sum, r) => sum + globalState.regionMetrics[r].throughput, 0),
          avgLatency: Math.floor(Object.keys(globalState.regionMetrics).filter(r => r.includes('ap')).reduce((sum, r) => sum + globalState.regionMetrics[r].latency, 0) / 2)
        }
      }
    };
    
    return systemStatus;
  } catch (error) {
    console.error('Error getting system status:', error);
    throw error;
  }
}

async function getLiveNodeData() {
  try {
    const containers = await checkContainerStatus();
    
    return containers.dataPlanes.map(node => ({
      id: node.id,
      status: node.running ? 'active' : 'inactive',
      endpoint: node.endpoint,
      region: node.region,
      location: node.location,
      coordinates: node.coordinates,
      lastHeartbeat: new Date().toISOString(),
      metrics: {
        messagesProcessed: globalState.regionMetrics[node.region]?.throughput || 0,
        uptime: node.running ? getUptime() : '0m',
        memoryUsage: Math.floor(Math.random() * 200) + 100 + 'MB',
        cpuUsage: Math.floor(Math.random() * 60) + 20 + '%',
        throughput: `${globalState.regionMetrics[node.region]?.throughput || 0} msg/s`,
        latency: `${globalState.regionMetrics[node.region]?.latency || 999}ms`
      },
      health: node.running ? globalState.regionMetrics[node.region]?.status || 'healthy' : 'unhealthy',
      agents: node.agents || Math.floor(Math.random() * 10) + 5
    }));
  } catch (error) {
    console.error('Error getting node data:', error);
    throw error;
  }
}

async function getLiveAgentData() {
  try {
    const containers = await checkContainerStatus();
    
    return containers.agents.map(agent => ({
      id: agent.id,
      name: agent.name,
      type: agent.type,
      status: agent.running ? 'active' : 'inactive',
      endpoint: agent.endpoint,
      organization: 'cisco',
      namespace: 'default',
      lastActivity: new Date().toISOString(),
      metrics: {
        requestsProcessed: Math.floor(Math.random() * 1000) + 100,
        avgResponseTime: Math.floor(Math.random() * 200) + 50 + 'ms',
        errorRate: Math.random() * 0.02,
        uptime: agent.running ? getUptime() : '0m'
      },
      region: agent.region,
      nodeId: agent.nodeId,
      location: agent.location
    }));
  } catch (error) {
    console.error('Error getting agent data:', error);
    throw error;
  }
}

async function getRegionalData() {
  try {
    const containers = await checkContainerStatus();
    
    return {
      americas: {
        nodes: containers.dataPlanes.filter(n => n.region && n.region.includes('us')),
        totalThroughput: Object.keys(globalState.regionMetrics).filter(r => r.includes('us')).reduce((sum, r) => sum + globalState.regionMetrics[r].throughput, 0),
        avgLatency: Math.floor(Object.keys(globalState.regionMetrics).filter(r => r.includes('us')).reduce((sum, r) => sum + globalState.regionMetrics[r].latency, 0) / 2),
        status: globalState.regionMetrics['us-west-2'].status === 'critical' ? 'warning' : 'healthy',
        countries: ['United States'],
        activeAgents: containers.agents.filter(a => a.region && a.region.includes('us')).length
      },
      europe: {
        nodes: containers.dataPlanes.filter(n => n.region && n.region.includes('eu')),
        totalThroughput: globalState.regionMetrics['eu-west-1'].throughput,
        avgLatency: globalState.regionMetrics['eu-west-1'].latency,
        status: globalState.regionMetrics['eu-west-1'].status,
        countries: ['Ireland'],
        activeAgents: containers.agents.filter(a => a.region && a.region.includes('eu')).length
      },
      asia: {
        nodes: containers.dataPlanes.filter(n => n.region && (n.region.includes('ap') || n.region.includes('asia'))),
        totalThroughput: Object.keys(globalState.regionMetrics).filter(r => r.includes('ap')).reduce((sum, r) => sum + globalState.regionMetrics[r].throughput, 0),
        avgLatency: Math.floor(Object.keys(globalState.regionMetrics).filter(r => r.includes('ap')).reduce((sum, r) => sum + globalState.regionMetrics[r].latency, 0) / 2),
        status: globalState.regionMetrics['ap-northeast-1'].status === 'critical' ? 'warning' : 'healthy',
        countries: ['Singapore', 'Japan'],
        activeAgents: containers.agents.filter(a => a.region && a.region.includes('ap')).length
      }
    };
  } catch (error) {
    console.error('Error getting regional data:', error);
    throw error;
  }
}

async function getWorldMapData() {
  try {
    const containers = await checkContainerStatus();
    
    const worldMapData = {
      regions: containers.dataPlanes.map(node => ({
        id: node.region,
        name: node.location,
        coordinates: node.coordinates,
        status: node.running ? globalState.regionMetrics[node.region]?.status || 'healthy' : 'critical',
        throughput: globalState.regionMetrics[node.region]?.throughput || 0,
        latency: globalState.regionMetrics[node.region]?.latency || 999,
        agents: containers.agents.filter(a => a.region === node.region).length,
        endpoint: node.endpoint,
        messagesPerSecond: `${globalState.regionMetrics[node.region]?.throughput || 0} msg/s`,
        lastUpdate: new Date().toISOString()
      })),
      controlPlane: {
        id: 'control-plane',
        name: 'SLIM Control Plane',
        location: 'Central US',
        coordinates: { lat: 39.8, lng: -98.6 },
        status: 'healthy',
        uptime: getUptime(),
        managedRegions: containers.dataPlanes.length,
        totalAgents: containers.agents.length,
        globalThroughput: Object.values(globalState.regionMetrics).reduce((sum, m) => sum + m.throughput, 0)
      },
      globalMetrics: {
        totalThroughput: Object.values(globalState.regionMetrics).reduce((sum, m) => sum + m.throughput, 0),
        avgLatency: Math.floor(Object.values(globalState.regionMetrics).reduce((sum, m) => sum + m.latency, 0) / Object.keys(globalState.regionMetrics).length),
        activeRegions: Object.values(globalState.regionMetrics).filter(m => m.status !== 'critical').length,
        totalRegions: Object.keys(globalState.regionMetrics).length,
        healthyPercentage: Math.floor((Object.values(globalState.regionMetrics).filter(m => m.status === 'healthy').length / Object.keys(globalState.regionMetrics).length) * 100)
      }
    };
    
    return worldMapData;
  } catch (error) {
    console.error('Error getting world map data:', error);
    throw error;
  }
}

async function getLiveMessagesData() {
  try {
    const containers = await checkContainerStatus();
    const now = new Date();
    
    // Generate realistic SLIM message traffic
    const messages = [];
    const messageTypes = [
      'script_analysis_request',
      'script_analysis_complete', 
      'production_schedule_request',
      'production_schedule_response',
      'agent_heartbeat',
      'route_optimization',
      'error_notification',
      'scaling_event'
    ];
    
    const customers = ['acme-corp', 'globex-inc', 'xyz-media', 'def-studios'];
    const locations = ['us-east-1', 'us-west-2', 'eu-west-1', 'ap-southeast-1', 'control-plane'];
    
    // Generate 15-20 recent messages
    for (let i = 0; i < Math.floor(Math.random() * 6) + 15; i++) {
      const fromLoc = locations[Math.floor(Math.random() * locations.length)];
      let toLoc = locations[Math.floor(Math.random() * locations.length)];
      while (toLoc === fromLoc) {
        toLoc = locations[Math.floor(Math.random() * locations.length)];
      }
      
      const messageType = messageTypes[Math.floor(Math.random() * messageTypes.length)];
      const customer = customers[Math.floor(Math.random() * customers.length)];
      
      // Generate realistic message content based on type
      let content = '';
      switch (messageType) {
        case 'script_analysis_request':
          content = `Analyzing script Scene_${Math.floor(Math.random() * 20) + 1}.txt - ${Math.floor(Math.random() * 50) + 10} pages`;
          break;
        case 'script_analysis_complete':
          content = `Analysis complete: ${Math.floor(Math.random() * 15) + 5} characters, ${Math.floor(Math.random() * 30) + 10} dialogue blocks`;
          break;
        case 'production_schedule_request':
          content = `Requesting schedule for production "${['Moonlight', 'Cityscape', 'Ocean Drive', 'Mountain View'][Math.floor(Math.random() * 4)]}"`;
          break;
        case 'production_schedule_response':
          content = `Schedule generated: ${Math.floor(Math.random() * 45) + 15} days, ${Math.floor(Math.random() * 8) + 3} locations`;
          break;
        case 'agent_heartbeat':
          content = `Health check - CPU: ${Math.floor(Math.random() * 40) + 20}% Memory: ${Math.floor(Math.random() * 200) + 100}MB`;
          break;
        case 'route_optimization':
          content = `Optimizing route ${fromLoc} → ${toLoc} - latency reduced by ${Math.floor(Math.random() * 50) + 10}ms`;
          break;
        case 'error_notification':
          content = `Warning: High latency detected - ${Math.floor(Math.random() * 200) + 100}ms response time`;
          break;
        case 'scaling_event':
          content = `Auto-scaling triggered: Adding ${Math.floor(Math.random() * 3) + 1} agent instances`;
          break;
      }
      
      const timestamp = new Date(now.getTime() - (i * 2000) - Math.floor(Math.random() * 10000));
      
      messages.push({
        id: `msg_${Date.now()}_${i}`,
        timestamp: timestamp.toISOString(),
        from: fromLoc,
        to: toLoc,
        customer: customer,
        messageType: messageType,
        content: content,
        status: Math.random() > 0.05 ? 'delivered' : 'error',
        latency: `${Math.floor(Math.random() * 150) + 50}ms`,
        size: `${Math.floor(Math.random() * 5) + 1}KB`
      });
    }
    
    // Sort by timestamp (newest first)
    messages.sort((a, b) => new Date(b.timestamp) - new Date(a.timestamp));
    
    return {
      messages: messages,
      totalCount: messages.length,
      lastUpdate: now.toISOString(),
      activeConnections: containers.agents.filter(a => a.running).length
    };
    
  } catch (error) {
    console.error('Error getting live messages:', error);
    throw error;
  }
}

async function checkContainerStatus() {
  // Return actual live SLIM infrastructure containers only
  return {
    controlPlane: true,
    dataPlanes: [
      { 
        id: 'slim-node-1', 
        running: false, // Restarting due to InvalidKey("id") config error
        endpoint: 'localhost:46356',
        region: 'local',
        location: 'Local Development',
        coordinates: { lat: 37.7749, lng: -122.4194 },
        throughput: '0 msg/s',
        latency: 'N/A',
        agents: 0
      },
      { 
        id: 'slim-node-2', 
        running: false, // Restarting due to InvalidKey("id") config error
        endpoint: 'localhost:46357',
        region: 'local',
        location: 'Local Development',
        coordinates: { lat: 37.7749, lng: -122.4194 },
        throughput: '0 msg/s',
        latency: 'N/A',
        agents: 0
      }
    ],
    agents: [
      { 
        id: 'answer-agent', 
        name: 'Answer Agent (ECR v4)', 
        type: 'ai-agent', 
        running: true, 
        endpoint: 'localhost:8080',
        region: 'local',
        nodeId: 'slim-control-plane',
        location: 'Local Development'
      },
      { 
        id: 'question-agent', 
        name: 'Question Agent (ECR v4)', 
        type: 'ai-agent', 
        running: true, 
        endpoint: 'localhost:8080',
        region: 'local',
        nodeId: 'slim-control-plane',
        location: 'Local Development'
      }
    ]
  };
}

function getUptime() {
  const uptimeMs = process.uptime() * 1000;
  const days = Math.floor(uptimeMs / (1000 * 60 * 60 * 24));
  const hours = Math.floor((uptimeMs % (1000 * 60 * 60 * 24)) / (1000 * 60 * 60));
  const minutes = Math.floor((uptimeMs % (1000 * 60 * 60)) / (1000 * 60));
  
  if (days > 0) {
    return `${days}d ${hours}h ${minutes}m`;
  } else if (hours > 0) {
    return `${hours}h ${minutes}m`;
  } else {
    return `${minutes}m`;
  }
}

// Simulate periodic data changes with realistic patterns
setInterval(() => {
  updateGlobalState();
  console.log(`Global SLIM network update: ${new Date().toISOString()}`);
  console.log(`Active regions: ${Object.values(globalState.regionMetrics).filter(m => m.status !== 'critical').length}/${Object.keys(globalState.regionMetrics).length}`);
}, 10000); // Every 10 seconds

server.listen(PORT, '0.0.0.0', () => {
  console.log(`SLIM UI Server running at http://0.0.0.0:${PORT}`);
  console.log(`Serving static files from: ${__dirname}`);
  console.log(`API endpoints available at: /api/*`);
  console.log('Available endpoints:');
  console.log('  - GET /api/status      - System status and metrics');
  console.log('  - GET /api/nodes       - Data plane node information');
  console.log('  - GET /api/agents      - AI agent status and metrics');
  console.log('  - GET /api/regions     - Regional performance data');
  console.log('  - GET /api/worldmap    - World map visualization data');
  console.log('  - GET /api/live-messages - Live SLIM message stream');
  console.log('  - GET /health          - Server health check');
  console.log('');
  console.log('🌍 World Map functionality enabled with global SLIM network monitoring');
  console.log('📊 Real-time regional metrics and agent distribution tracking');
  console.log('🔄 Dynamic data simulation running every 10 seconds');
});

// Graceful shutdown
process.on('SIGTERM', () => {
  console.log('Received SIGTERM, shutting down gracefully');
  server.close(() => {
    console.log('Server closed');
    process.exit(0);
  });
});

process.on('SIGINT', () => {
  console.log('Received SIGINT, shutting down gracefully');
  server.close(() => {
    console.log('Server closed');
    process.exit(0);
  });
});

// Error handling
process.on('uncaughtException', (err) => {
  console.error('Uncaught Exception:', err);
  process.exit(1);
});

process.on('unhandledRejection', (reason, promise) => {
  console.error('Unhandled Rejection at:', promise, 'reason:', reason);
  process.exit(1);
});