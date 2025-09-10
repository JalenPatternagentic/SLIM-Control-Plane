const http = require('http');
const fs = require('fs');
const path = require('path');

const PORT = process.env.PORT || 3000;
const AWS_API_URL = process.env.AWS_API_URL || 'http://localhost:8080';

// Extract host and port from AWS_API_URL
const awsApiHost = AWS_API_URL.replace('http://', '').split(':')[0];
const awsApiPort = AWS_API_URL.replace('http://', '').split(':')[1] || '8080';

console.log(`🚀 Starting SLIM UI Server (Real Data Only) on port ${PORT}`);
console.log(`🔗 AWS Control Plane API: ${awsApiHost}:${awsApiPort}`);
console.log(`📍 Serving live AWS data only - no mock data`);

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
      realDataOnly: true,
      awsIntegration: true,
      version: '1.0.0'
    }));
    return;
  }

  // API proxy endpoints - all requests go to AWS Control Plane
  if (req.url.startsWith('/api/')) {
    proxyToAWSAPI(req.url, res);
    return;
  }

  // Serve static files - always serve index.html for root
  let filePath;
  if (req.url === '/') {
    filePath = '/index.html';  // Always serve our enhanced index.html
  } else {
    filePath = req.url;  // Direct file access
  }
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

// Function to proxy all API requests to AWS Control Plane
function proxyToAWSAPI(endpoint, res) {
  const url = `http://${awsApiHost}:${awsApiPort}${endpoint}`;
  
  const proxyReq = http.get(url, (proxyRes) => {
    let data = '';
    
    proxyRes.on('data', (chunk) => {
      data += chunk;
    });
    
    proxyRes.on('end', () => {
      res.writeHead(proxyRes.statusCode, {
        'Content-Type': 'application/json',
        'Access-Control-Allow-Origin': '*'
      });
      res.end(data);
    });
  });

  proxyReq.on('error', (err) => {
    console.error(`AWS API proxy error for ${endpoint}:`, err.message);
    res.writeHead(503, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({
      error: 'AWS Control Plane API not available',
      message: 'Make sure the control plane is running on port 8080',
      endpoint: url,
      realDataOnly: true
    }));
  });
  
  // Set timeout for the request
  proxyReq.setTimeout(5000, () => {
    console.error(`AWS API timeout for ${endpoint}`);
    proxyReq.destroy();
    res.writeHead(504, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({
      error: 'AWS Control Plane API timeout',
      message: 'Request to control plane timed out',
      endpoint: url
    }));
  });
}

// Real-time monitoring heartbeat (no mock data)
setInterval(() => {
  console.log(`💓 Live AWS Integration heartbeat: ${new Date().toISOString()}`);
  console.log(`🔗 Proxying API calls to: ${awsApiHost}:${awsApiPort}`);
}, 30000); // Every 30 seconds

server.listen(PORT, '0.0.0.0', () => {
  console.log(`✅ SLIM UI Server (Real Data Only) running at http://0.0.0.0:${PORT}`);
  console.log(`📂 Serving enhanced index.html with real-time performance monitoring`);
  console.log(`🔄 All API calls proxied to AWS Control Plane at ${awsApiHost}:${awsApiPort}`);
  console.log(`🚫 No mock data - 100% real-time AWS ECS integration`);
  console.log('');
  console.log('Available endpoints (proxied to control plane):');
  console.log('  - GET /api/worldmap       - Live AWS world map data');
  console.log('  - GET /api/health         - AWS integration health');
  console.log('  - GET /api/live-messages  - Real-time message stream');
  console.log('  - GET /health             - UI server health');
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