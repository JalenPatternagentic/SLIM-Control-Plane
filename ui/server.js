const http = require('http');
const fs = require('fs');
const path = require('path');
const grpc = require('@grpc/grpc-js');
const protoLoader = require('@grpc/proto-loader');

const PORT = process.env.PORT || 3000;
const CONTROL_PLANE_URL = process.env.CONTROL_PLANE_URL || 'http://control-plane:50051';

// Extract host and port from CONTROL_PLANE_URL
const controlPlaneHost = CONTROL_PLANE_URL.replace('http://', '').split(':')[0];
const controlPlanePort = CONTROL_PLANE_URL.replace('http://', '').split(':')[1] || '50051';

console.log(`Starting SLIM UI Server on port ${PORT}`);
console.log(`Control Plane: ${controlPlaneHost}:${controlPlanePort}`);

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
    res.end(JSON.stringify({ status: 'healthy', timestamp: new Date().toISOString() }));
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
      '.svg': 'image/svg+xml'
    };

    const contentType = contentTypes[ext] || 'text/plain';
    res.writeHead(200, { 'Content-Type': contentType });
    res.end(data);
  });
});

// Handle API requests - proxy to control plane
function handleApiRequest(req, res) {
  let body = '';
  
  req.on('data', chunk => {
    body += chunk.toString();
  });

  req.on('end', () => {
    // For now, return mock data since we don't have gRPC proto files
    // In a real implementation, this would proxy to the control plane gRPC service
    
    if (req.url === '/api/status') {
      const mockStatus = {
        controlPlane: {
          status: 'healthy',
          uptime: '2h 15m',
          version: '1.0.0'
        },
        dataPlanes: [
          {
            id: 'slim/node-1',
            status: 'connected',
            lastSeen: new Date().toISOString(),
            messagesProcessed: 1247
          },
          {
            id: 'slim/node-2', 
            status: 'connected',
            lastSeen: new Date().toISOString(),
            messagesProcessed: 892
          }
        ],
        metrics: {
          totalMessages: 2139,
          messagesPerSecond: 12.5,
          activeConnections: 2,
          errorRate: 0.02
        }
      };

      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify(mockStatus));
      return;
    }

    if (req.url === '/api/nodes') {
      const mockNodes = [
        {
          id: 'slim/node-1',
          status: 'active',
          endpoint: 'localhost:46357',
          lastHeartbeat: new Date().toISOString(),
          metrics: {
            messagesProcessed: 1247,
            uptime: '2h 15m',
            memoryUsage: '45MB',
            cpuUsage: '12%'
          }
        },
        {
          id: 'slim/node-2',
          status: 'active', 
          endpoint: 'localhost:46358',
          lastHeartbeat: new Date().toISOString(),
          metrics: {
            messagesProcessed: 892,
            uptime: '2h 10m',
            memoryUsage: '38MB',
            cpuUsage: '8%'
          }
        }
      ];

      res.writeHead(200, { 'Content-Type': 'application/json' });
      res.end(JSON.stringify(mockNodes));
      return;
    }

    // Default API response
    res.writeHead(404, { 'Content-Type': 'application/json' });
    res.end(JSON.stringify({ error: 'API endpoint not found' }));
  });
}

server.listen(PORT, '0.0.0.0', () => {
  console.log(`SLIM UI Server running at http://0.0.0.0:${PORT}`);
  console.log(`Serving static files from: ${__dirname}`);
  console.log(`API endpoints available at: /api/*`);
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