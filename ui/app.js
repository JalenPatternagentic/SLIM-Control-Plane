// SLIM Control Plane Dashboard
class SlimControlPlane {
    constructor() {
        this.apiBaseUrl = window.location.protocol === 'https:' ? 'https://localhost:8080' : 'http://localhost:8080';
        this.connected = false;
        this.retryCount = 0;
        this.maxRetries = 5;
        this.retryDelay = 2000;
        
        this.init();
    }

    init() {
        this.setupNavigation();
        this.setupEventListeners();
        this.connectToControlPlane();
        this.startPeriodicUpdates();
    }

    setupNavigation() {
        const navItems = document.querySelectorAll('.nav-item');
        const pageTitle = document.querySelector('.page-title');
        
        const pages = {
            'dashboard': 'Dashboard',
            'nodes': 'Node Manager',
            'routes': 'Route Configuration',
            'monitoring': 'System Monitoring'
        };

        navItems.forEach(item => {
            item.addEventListener('click', () => {
                const page = item.dataset.page;
                
                // Update active nav
                navItems.forEach(nav => nav.classList.remove('active'));
                item.classList.add('active');
                
                // Update page title
                pageTitle.textContent = pages[page];
                
                // Show/hide pages
                document.querySelectorAll('.page-content').forEach(content => {
                    content.classList.remove('active');
                });
                document.getElementById(`${page}-page`).classList.add('active');
                
                // Load page data
                this.loadPageData(page);
            });
        });
    }

    setupEventListeners() {
        // Refresh button
        window.refreshData = () => {
            const activePage = document.querySelector('.nav-item.active').dataset.page;
            this.loadPageData(activePage);
        };

        // Add node button
        window.addNode = () => {
            this.showAddNodeDialog();
        };
    }

    async connectToControlPlane() {
        try {
            this.updateConnectionStatus('connecting', 'Connecting...');
            
            // Try to connect to the control plane
            const response = await this.makeApiCall('/api/health', 'GET');
            
            if (response.ok) {
                this.connected = true;
                this.retryCount = 0;
                this.updateConnectionStatus('connected', 'Connected');
                this.loadDashboardData();
            } else {
                throw new Error('Health check failed');
            }
        } catch (error) {
            console.error('Failed to connect to control plane:', error);
            this.connected = false;
            this.updateConnectionStatus('disconnected', 'Disconnected');
            
            // Retry connection
            if (this.retryCount < this.maxRetries) {
                this.retryCount++;
                setTimeout(() => this.connectToControlPlane(), this.retryDelay);
            } else {
                this.showMockData();
            }
        }
    }

    updateConnectionStatus(status, text) {
        const statusElement = document.getElementById('connectionStatus');
        const textElement = document.getElementById('connectionText');
        
        statusElement.className = `connection-status ${status}`;
        textElement.textContent = text;
    }

    async makeApiCall(endpoint, method = 'GET', data = null) {
        const url = `${this.apiBaseUrl}${endpoint}`;
        const options = {
            method,
            headers: {
                'Content-Type': 'application/json',
            },
        };

        if (data) {
            options.body = JSON.stringify(data);
        }

        try {
            const response = await fetch(url, options);
            return {
                ok: response.ok,
                status: response.status,
                data: response.ok ? await response.json() : null
            };
        } catch (error) {
            console.error('API call failed:', error);
            return { ok: false, error: error.message };
        }
    }

    async loadPageData(page) {
        switch (page) {
            case 'dashboard':
                await this.loadDashboardData();
                break;
            case 'nodes':
                await this.loadNodesData();
                break;
            case 'routes':
                await this.loadRoutesData();
                break;
            case 'monitoring':
                await this.loadMonitoringData();
                break;
        }
    }

    async loadDashboardData() {
        try {
            if (this.connected) {
                // Try to load real data from control plane
                const nodes = await this.makeApiCall('/api/nodes');

                if (nodes.ok) {
                    this.updateDashboard({
                        systemStatus: 'Healthy',
                        uptime: '99.98%',
                        activeNodes: nodes.data.total || 0,
                        totalRoutes: 0,
                        apiStatus: 'Online',
                        architecture: nodes.data.architecture || 'slim_standard'
                    });
                    return;
                }
            }
            
            // Fallback to mock data
            this.showMockDashboard();
        } catch (error) {
            console.error('Failed to load dashboard data:', error);
            this.showMockDashboard();
        }
    }

    updateDashboard(data) {
        document.getElementById('systemStatusText').textContent = data.systemStatus;
        document.getElementById('systemUptime').textContent = data.uptime;
        document.getElementById('activeNodes').textContent = data.activeNodes;
        document.getElementById('totalRoutes').textContent = data.totalRoutes;
        document.getElementById('apiStatus').textContent = data.apiStatus;

        // Update system status badge
        const statusBadge = document.getElementById('systemStatus');
        statusBadge.className = `status-badge ${data.systemStatus.toLowerCase() === 'healthy' ? 'healthy' : 'warning'}`;
    }

    showMockDashboard() {
        this.updateDashboard({
            systemStatus: 'Demo Mode',
            uptime: '99.98%',
            activeNodes: 3,
            totalRoutes: 12,
            apiStatus: 'Mock Data'
        });

        // Show mock recent activity
        const activityHtml = `
            <div class="node-list">
                <div class="node-item">
                    <div class="node-info">
                        <div class="node-details">
                            <h3>Node Registration</h3>
                            <p>slim/node-us-east-1 connected successfully</p>
                        </div>
                    </div>
                    <span class="status-badge healthy">
                        <span class="status-dot"></span>
                        Success
                    </span>
                </div>
                <div class="node-item">
                    <div class="node-info">
                        <div class="node-details">
                            <h3>Route Update</h3>
                            <p>Route org/example/api updated</p>
                        </div>
                    </div>
                    <span class="status-badge healthy">
                        <span class="status-dot"></span>
                        Success
                    </span>
                </div>
                <div class="node-item">
                    <div class="node-info">
                        <div class="node-details">
                            <h3>Health Check</h3>
                            <p>All nodes responding normally</p>
                        </div>
                    </div>
                    <span class="status-badge healthy">
                        <span class="status-dot"></span>
                        OK
                    </span>
                </div>
            </div>
        `;
        document.getElementById('recentActivity').innerHTML = activityHtml;
    }

    async loadNodesData() {
        try {
            if (this.connected) {
                const response = await this.makeApiCall('/api/nodes');
                if (response.ok) {
                    this.displayNodes(response.data);
                    return;
                }
            }
            
            // Fallback to mock data
            this.showMockNodes();
        } catch (error) {
            console.error('Failed to load nodes data:', error);
            this.showMockNodes();
        }
    }

    displayNodes(data) {
        const nodes = data.nodes || [];
        const nodesHtml = nodes.map(node => `
            <div class="node-item">
                <div class="node-info">
                    <div class="node-icon">🖥️</div>
                    <div class="node-details">
                        <h3>${node.id || node.name}</h3>
                        <p>Host: ${node.host || 'Unknown'} | Port: ${node.port || 'Unknown'} | Type: ${node.type || 'Unknown'}</p>
                        <p>Source: ${node.source || 'Unknown'} | Container: ${node.container || 'N/A'}</p>
                    </div>
                </div>
                <span class="status-badge ${node.status === 'CONNECTED' ? 'healthy' : 'warning'}">
                    <span class="status-dot"></span>
                    ${node.status || 'Unknown'}
                </span>
            </div>
        `).join('');

        const summaryHtml = `
            <div class="architecture-info">
                <h3>SLIM Architecture: ${data.architecture || 'Unknown'}</h3>
                <p>Data Plane Nodes: ${data.data_plane_nodes || 0} | Registered Nodes: ${data.registered_nodes || 0}</p>
                <p>AWS Enabled: ${data.aws_enabled ? 'Yes' : 'No'} | Data Plane Controller: ${data.data_plane_controller || 'N/A'}</p>
            </div>
        `;

        document.getElementById('nodesList').innerHTML = summaryHtml + `<div class="node-list">${nodesHtml}</div>`;
    }

    showMockNodes() {
        const mockNodes = [
            { id: 'slim/node-us-east-1', address: '192.168.1.101:46357', status: 'active' },
            { id: 'slim/node-eu-west-1', address: '192.168.2.201:46357', status: 'active' },
            { id: 'slim/node-ap-south-1', address: '192.168.3.301:46357', status: 'warning' }
        ];
        this.displayNodes(mockNodes);
    }

    async loadRoutesData() {
        try {
            if (this.connected) {
                const response = await this.makeApiCall('/api/routes');
                if (response.ok) {
                    this.displayRoutes(response.data);
                    return;
                }
            }
            
            // Fallback to mock data
            this.showMockRoutes();
        } catch (error) {
            console.error('Failed to load routes data:', error);
            this.showMockRoutes();
        }
    }

    displayRoutes(routes) {
        const routesHtml = routes.map(route => `
            <div class="node-item">
                <div class="node-info">
                    <div class="node-details">
                        <h3>${route.pattern || route.topic}</h3>
                        <p>Target: ${route.target || route.destination} | Type: ${route.type || 'Unknown'}</p>
                    </div>
                </div>
                <span class="status-badge healthy">
                    <span class="status-dot"></span>
                    Active
                </span>
            </div>
        `).join('');

        document.getElementById('routesList').innerHTML = `<div class="node-list">${routesHtml}</div>`;
    }

    showMockRoutes() {
        const mockRoutes = [
            { pattern: 'org/example/api/*', target: 'slim/node-us-east-1', type: 'HTTP' },
            { pattern: 'org/example/events/*', target: 'slim/node-eu-west-1', type: 'WebSocket' },
            { pattern: 'org/example/data/*', target: 'slim/node-ap-south-1', type: 'gRPC' }
        ];
        this.displayRoutes(mockRoutes);
    }

    async loadMonitoringData() {
        const metricsHtml = `
            <div class="dashboard-grid">
                <div class="card">
                    <div class="card-header">
                        <h3 class="card-title">CPU Usage</h3>
                    </div>
                    <div class="card-value">42%</div>
                </div>
                <div class="card">
                    <div class="card-header">
                        <h3 class="card-title">Memory Usage</h3>
                    </div>
                    <div class="card-value">6.2 GB</div>
                </div>
                <div class="card">
                    <div class="card-header">
                        <h3 class="card-title">Network I/O</h3>
                    </div>
                    <div class="card-value">125 Mbps</div>
                </div>
                <div class="card">
                    <div class="card-header">
                        <h3 class="card-title">Active Connections</h3>
                    </div>
                    <div class="card-value">1,247</div>
                </div>
            </div>
        `;
        document.getElementById('systemMetrics').innerHTML = metricsHtml;
    }

    showMockData() {
        console.log('Control plane not available, showing mock data');
        this.showMockDashboard();
    }

    showAddNodeDialog() {
        alert('Add Node functionality would open a dialog to register a new SLIM node with the control plane.');
    }

    startPeriodicUpdates() {
        // Update data every 30 seconds
        setInterval(() => {
            if (this.connected) {
                const activePage = document.querySelector('.nav-item.active').dataset.page;
                this.loadPageData(activePage);
            }
        }, 30000);

        // Try to reconnect every 10 seconds if disconnected
        setInterval(() => {
            if (!this.connected) {
                this.connectToControlPlane();
            }
        }, 10000);
    }
}

// Initialize the application when DOM is loaded
document.addEventListener('DOMContentLoaded', () => {
    new SlimControlPlane();
});