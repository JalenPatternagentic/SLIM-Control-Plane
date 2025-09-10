# SLIM Control Plane UI Architecture Documentation

## Overview
The SLIM Control Plane UI is a modern, responsive web dashboard that provides real-time monitoring and management of the SLIM infrastructure, including live AWS integration for world map visualization.

## File Structure
```
ui/
├── index.html              # Main HTML structure (modularized)
├── css/
│   ├── styles.css          # Main CSS styles
│   ├── dashboard.css       # Dashboard-specific styles
│   ├── worldmap.css        # World map visualization styles
│   └── components.css      # Reusable component styles
├── js/
│   ├── app.js              # Main application logic
│   ├── api.js              # API communication layer
│   ├── navigation.js       # Navigation and routing
│   ├── dashboard.js        # Dashboard functionality
│   ├── worldmap.js         # World map integration
│   ├── topology.js         # Topology visualization
│   └── utils.js            # Utility functions
├── server.js               # Node.js backend server
└── package.json            # Dependencies
```

## Component Architecture

### 1. HTML Structure (`index.html`)
**Purpose**: Provides the basic layout and component containers
**Sections**:
- **App Container**: Main application wrapper
- **Sidebar Navigation**: Menu and navigation controls
- **Main Content Area**: Dynamic content container
- **Page Containers**: Individual page layouts (dashboard, nodes, worldmap, etc.)
- **Modal Components**: Dialogs and overlays

### 2. CSS Architecture

#### `css/styles.css`
**Purpose**: Core styling, CSS variables, and base layout
**Contains**:
- CSS custom properties (color scheme, spacing)
- Base layout (flexbox, grid)
- Typography and common elements

#### `css/components.css`
**Purpose**: Reusable UI components
**Contains**:
- Cards and panels
- Buttons and form elements
- Status badges and indicators
- Modal dialogs

#### `css/dashboard.css`
**Purpose**: Dashboard-specific styling
**Contains**:
- Dashboard grid layout
- Metrics cards
- Chart containers
- Activity feeds

#### `css/worldmap.css`
**Purpose**: World map visualization styling
**Contains**:
- SVG map styling
- Node animations and effects
- Connection line animations
- Interactive elements

### 3. JavaScript Architecture

#### `js/app.js`
**Purpose**: Main application orchestration
**Contains**:
- Application initialization
- Global state management
- Cross-module communication
- Error handling

#### `js/api.js`
**Purpose**: API communication layer
**Contains**:
- HTTP request functions
- Data fetching utilities
- AWS API integration
- Error handling and retries

#### `js/navigation.js`
**Purpose**: Navigation and routing
**Contains**:
- Page switching logic
- Menu state management
- URL routing (if implemented)

#### `js/dashboard.js`
**Purpose**: Dashboard functionality
**Contains**:
- Metrics display and updates
- Chart rendering
- System status monitoring
- Live data refresh

#### `js/worldmap.js`
**Purpose**: World map integration and AWS data
**Contains**:
- World map initialization
- AWS region data processing
- Node interaction handlers
- Real-time updates from AWS API

#### `js/topology.js`
**Purpose**: Network topology visualization
**Contains**:
- Topology graph rendering
- Node and connection management
- Interactive topology features

#### `js/utils.js`
**Purpose**: Common utility functions
**Contains**:
- Date/time formatting
- Data transformation helpers
- DOM manipulation utilities
- Common validators

## Data Flow

### 1. Initial Load
```
index.html → app.js → navigation.js → dashboard.js
                  ↓
              api.js → server.js → AWS API / Control Plane
```

### 2. World Map Updates
```
worldmap.js → api.js → server.js → AWS HTTP API → AWS ECS/CloudWatch
     ↓
Update SVG Map → Show Live Regions → Display Service Status
```

### 3. Dashboard Metrics
```
dashboard.js → api.js → server.js → Control Plane gRPC
     ↓
Process Metrics → Update Cards → Refresh Charts
```

## Key Features and Locations

### 1. Live AWS Integration
**Files**: `js/worldmap.js`, `js/api.js`
**Purpose**: Connects to live AWS infrastructure
**Key Functions**:
- `loadAWSWorldMapData()`: Fetches live AWS region data
- `updateWorldMapWithAWSData()`: Updates map with real-time info
- `fetchAWSMetrics()`: Gets infrastructure metrics

### 2. Real-time Updates
**Files**: `js/app.js`, `js/dashboard.js`
**Purpose**: Provides live system monitoring
**Key Functions**:
- `initializeLiveData()`: Sets up periodic updates
- `refreshAllData()`: Refreshes all components
- `updateDashboard()`: Updates dashboard metrics

### 3. Interactive World Map
**Files**: `js/worldmap.js`, `css/worldmap.css`
**Purpose**: Visual representation of global infrastructure
**Key Functions**:
- `initializeWorldMap()`: Sets up map interactions
- `updateRegionalStatistics()`: Updates region stats
- Interactive click handlers for regions

### 4. Navigation System
**Files**: `js/navigation.js`
**Purpose**: Handles page switching and menu state
**Key Functions**:
- Page routing logic
- Active menu state management
- Content area updates

## Customization Guide

### Adding New Pages
1. **HTML**: Add page container in `index.html`
2. **CSS**: Add page-specific styles in new CSS file
3. **JavaScript**: Create new JS module for page logic
4. **Navigation**: Update navigation menu and routing

### Modifying World Map
**Location**: `js/worldmap.js`, `css/worldmap.css`
**Common Changes**:
- Add new regions: Update coordinates and region data
- Change styling: Modify CSS animations and colors
- Add features: Extend interaction handlers

### Updating Dashboard
**Location**: `js/dashboard.js`, `css/dashboard.css`
**Common Changes**:
- Add metrics: Extend data fetching and display
- Modify layout: Update CSS grid and card styles
- Change refresh rate: Modify timer intervals

### API Integration
**Location**: `js/api.js`
**Common Changes**:
- Add endpoints: Extend API functions
- Modify data format: Update data processing
- Change error handling: Modify retry logic

## Performance Considerations

### 1. Data Updates
- **Dashboard**: 5-second intervals for live metrics
- **World Map**: 30-second intervals for AWS data
- **Topology**: 5-second intervals for status updates

### 2. Optimization
- **Lazy Loading**: Load page components on demand
- **Caching**: Cache static data with timestamps
- **Debouncing**: Prevent excessive API calls

### 3. Error Handling
- **Graceful Degradation**: Fall back to mock data
- **Retry Logic**: Automatic retry for failed requests
- **User Feedback**: Clear error messages

## Development Workflow

### 1. Local Development
```bash
cd ui/
npm install
npm run dev    # Starts server.js with hot reload
```

### 2. Adding Features
1. Plan the feature and identify affected files
2. Create/modify HTML structure if needed
3. Add CSS styles for new components
4. Implement JavaScript functionality
5. Test with live data and fallbacks

### 3. Testing
- **Manual Testing**: Test all pages and interactions
- **API Testing**: Verify AWS integration and fallbacks
- **Responsive Testing**: Check mobile and tablet views
- **Performance Testing**: Monitor update intervals and load times

## Common Maintenance Tasks

### 1. Adding New AWS Regions
**Files**: `js/worldmap.js`, `server.js`
**Steps**:
1. Add region coordinates in worldmap.js
2. Update region filtering logic
3. Add region to mock data fallback
4. Test region discovery and display

### 2. Updating Styling
**Files**: Various CSS files
**Steps**:
1. Identify affected components
2. Update CSS variables for consistent theming
3. Test responsive behavior
4. Verify dark theme compatibility

### 3. Modifying Data Sources
**Files**: `js/api.js`, `server.js`
**Steps**:
1. Update API endpoint functions
2. Modify data processing logic
3. Update mock data for testing
4. Test error handling and fallbacks

---

This modular architecture ensures maintainability, scalability, and ease of future development. Each component has a clear purpose and well-defined interfaces for communication.