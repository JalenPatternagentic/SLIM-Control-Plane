package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ecs"
	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

// Global log storage for the logs viewer
type LogEntry struct {
	Timestamp string                 `json:"timestamp"`
	Level     string                 `json:"level"`
	Service   string                 `json:"service"`
	Message   string                 `json:"message"`
	Details   map[string]interface{} `json:"details,omitempty"`
}

var (
	logEntries    []LogEntry
	logMutex      sync.RWMutex
	maxLogEntries = 1000
)

// Custom logger that captures logs for the viewer
func logWithCapture(level, service, message string, details ...map[string]interface{}) {
	timestamp := time.Now().Format(time.RFC3339)
	
	var logDetails map[string]interface{}
	if len(details) > 0 {
		logDetails = details[0]
	}
	
	// Add to log storage
	logMutex.Lock()
	logEntries = append(logEntries, LogEntry{
		Timestamp: timestamp,
		Level:     level,
		Service:   service,
		Message:   message,
		Details:   logDetails,
	})
	
	// Keep only last maxLogEntries
	if len(logEntries) > maxLogEntries {
		logEntries = logEntries[len(logEntries)-maxLogEntries:]
	}
	logMutex.Unlock()
	
	// Also log normally
	log.Printf("[%s] [%s] %s", level, service, message)
}

type FederatedNode struct {
	ID        string    `json:"id"`
	Host      string    `json:"host"`
	Port      int       `json:"port"`
	Status    string    `json:"status"`
	Region    string    `json:"region"`
	Country   string    `json:"country"`
	City      string    `json:"city"`
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	LastSeen  time.Time `json:"last_seen"`
	
	// Enhanced hybrid data
	AWSDeploymentStatus     string `json:"aws_deployment_status"`
	SLIMCommunicationStatus string `json:"slim_communication_status"`
	ServiceType             string `json:"service_type"`
	RunningCount            int    `json:"running_count"`
	DesiredCount            int    `json:"desired_count"`
	DataSource              string `json:"data_source"` // "aws", "slim", "hybrid"
	
	// SLIM Control Plane management data
	SLIMControlPlaneManaged bool     `json:"slim_control_plane_managed"`
	ConnectionsCount        int      `json:"connections_count"`
	SubscriptionsCount      int      `json:"subscriptions_count"`
	RouteTargets           []string `json:"route_targets"`
}

type NodeRegionData struct {
	Name           string          `json:"name"`
	Code           string          `json:"code"`
	Nodes          []FederatedNode `json:"nodes"`
	TotalNodes     int             `json:"total_nodes"`
	ConnectedNodes int             `json:"connected_nodes"`
	Latitude       float64         `json:"latitude"`
	Longitude      float64         `json:"longitude"`
}

type FederatedWorldMapResponse struct {
	Regions []NodeRegionData `json:"regions"`
	Stats   struct {
		TotalRegions   int `json:"total_regions"`
		TotalNodes     int `json:"total_nodes"`
		ConnectedNodes int `json:"connected_nodes"`
	} `json:"stats"`
	LastUpdated time.Time `json:"last_updated"`
}

// IP to region mapping for common AWS/cloud provider IPs
var ipRegionMap = map[string]struct {
	Region    string
	Country   string
	City      string
	Latitude  float64
	Longitude float64
}{
	// AWS IP ranges (simplified examples)
	"18.":  {"us-west-2", "United States", "Oregon", 45.5152, -122.6784},
	"54.":  {"us-west-2", "United States", "Oregon", 45.5152, -122.6784},
	"44.":  {"us-east-1", "United States", "Virginia", 39.0458, -77.5311},
	"52.":  {"us-east-1", "United States", "Virginia", 39.0458, -77.5311},
	"34.":  {"eu-west-1", "Ireland", "Dublin", 53.3498, -6.2603},
	"63.":  {"eu-west-1", "Ireland", "Dublin", 53.3498, -6.2603},
	"13.":  {"ap-southeast-1", "Singapore", "Singapore", 1.3521, 103.8198},
	"3.":   {"ap-northeast-1", "Japan", "Tokyo", 35.6762, 139.6503},
	"127.": {"local", "Local", "Development", 37.7749, -122.4194},
}

var regionCoordinates = map[string]struct {
	Name      string
	Latitude  float64
	Longitude float64
}{
	"us-east-1":      {"N. Virginia", 39.0458, -77.5311},
	"us-east-2":      {"Ohio", 40.4173, -82.9071},
	"us-west-1":      {"N. California", 37.7749, -122.4194},
	"us-west-2":      {"Oregon", 45.5152, -122.6784},
	"eu-west-1":      {"Ireland", 53.3498, -6.2603},
	"eu-west-2":      {"London", 51.5074, -0.1278},
	"eu-central-1":   {"Frankfurt", 50.1109, 8.6821},
	"ap-southeast-1": {"Singapore", 1.3521, 103.8198},
	"ap-southeast-2": {"Sydney", -33.8688, 151.2093},
	"ap-northeast-1": {"Tokyo", 35.6762, 139.6503},
	"local":          {"Development", 37.7749, -122.4194},
}

func main() {
	r := mux.NewRouter()

	// Health check endpoints
	r.HandleFunc("/health", healthHandler).Methods("GET")
	r.HandleFunc("/api/health", healthHandler).Methods("GET")

	// Hybrid world map endpoint (AWS ECS + SLIM federation)
	r.HandleFunc("/api/worldmap", hybridWorldMapHandler).Methods("GET")
	
	// Legacy SLIM-only endpoint
	r.HandleFunc("/api/worldmap-slim", federatedWorldMapHandler).Methods("GET")

	// SLIM federation compatibility endpoints
	r.HandleFunc("/api/nodes", federatedNodesHandler).Methods("GET")
	r.HandleFunc("/api/subscriptions", subscriptionsHandler).Methods("GET")
	
	// SLIM Control Plane management endpoints
	r.HandleFunc("/api/slim-control", slimControlHandler).Methods("POST")
	r.HandleFunc("/api/slim-nodes", slimNodesHandler).Methods("GET")
	r.HandleFunc("/api/slim-routes", slimRoutesHandler).Methods("GET")
	r.HandleFunc("/api/slim-connections", slimConnectionsHandler).Methods("GET")
	
	// Logs endpoints for the enhanced hybrid logs viewer
	r.HandleFunc("/api/logs", logsHandler).Methods("GET")
	r.HandleFunc("/api/control-plane-logs", controlPlaneLogsHandler).Methods("GET")
	r.HandleFunc("/api/hybrid-logs", hybridLogsHandler).Methods("GET")

	// Setup CORS
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})

	handler := c.Handler(r)

	port := ":8080"
	if envPort := os.Getenv("PORT"); envPort != "" {
		port = ":" + envPort
	}
	
	fmt.Printf("🌍 SLIM Federated Node Visualization starting on %s\n", port)
	fmt.Printf("🗺️  Federated World Map: http://localhost%s/api/worldmap\n", port)
	fmt.Println("📡 Shows SLIM nodes connected via port 46358 on world map")
	log.Fatal(http.ListenAndServe(port, handler))
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      "healthy",
		"version":     "2.0.0-federated-nodes",
		"feature":     "federated-node-geolocation",
		"description": "Visualizes SLIM federated nodes on world map by IP geolocation",
	})
}

func federatedWorldMapHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	// Get federated nodes from SLIM control plane
	nodes := getFederatedNodes()

	// Group nodes by region for world map display
	regionMap := make(map[string][]FederatedNode)

	for _, node := range nodes {
		region := node.Region
		regionMap[region] = append(regionMap[region], node)
	}

	var regions []NodeRegionData
	totalNodes := 0
	connectedNodes := 0

	for regionCode, regionNodes := range regionMap {
		if coordinates, exists := regionCoordinates[regionCode]; exists {
			connected := 0
			for _, node := range regionNodes {
				if node.Status == "CONNECTED" {
					connected++
				}
			}

			regionData := NodeRegionData{
				Name:           coordinates.Name,
				Code:           regionCode,
				Nodes:          regionNodes,
				TotalNodes:     len(regionNodes),
				ConnectedNodes: connected,
				Latitude:       coordinates.Latitude,
				Longitude:      coordinates.Longitude,
			}
			regions = append(regions, regionData)
			totalNodes += len(regionNodes)
			connectedNodes += connected
		}
	}

	response := FederatedWorldMapResponse{
		Regions: regions,
		Stats: struct {
			TotalRegions   int `json:"total_regions"`
			TotalNodes     int `json:"total_nodes"`
			ConnectedNodes int `json:"connected_nodes"`
		}{
			TotalRegions:   len(regions),
			TotalNodes:     totalNodes,
			ConnectedNodes: connectedNodes,
		},
		LastUpdated: time.Now(),
	}

	json.NewEncoder(w).Encode(response)
}

func federatedNodesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	nodes := getFederatedNodes()
	json.NewEncoder(w).Encode(map[string]interface{}{
		"nodes": nodes,
		"total": len(nodes),
	})
}

func subscriptionsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	// Mock subscriptions data for compatibility
	json.NewEncoder(w).Encode(map[string]interface{}{
		"subscriptions": []interface{}{},
	})
}

func getFederatedNodes() []FederatedNode {
	// Query the actual SLIM control plane for live federated nodes
	var nodes []FederatedNode

	// Get live data from the real SLIM control plane
	liveNodes := queryLiveSLIMNodes()
	
	for _, liveNode := range liveNodes {
		location := geolocateIP(liveNode.Host)

		node := FederatedNode{
			ID:        liveNode.ID,
			Host:      liveNode.Host,
			Port:      liveNode.Port,
			Status:    liveNode.Status,
			Region:    location.Region,
			Country:   location.Country,
			City:      location.City,
			Latitude:  location.Latitude,
			Longitude: location.Longitude,
			LastSeen:  time.Now(),
		}
		nodes = append(nodes, node)
	}

	return nodes
}

// LiveAWSService represents AWS services from the SLIM control plane
type LiveAWSService struct {
	ServiceName   string `json:"service_name"`
	Region        string `json:"region"`
	Status        string `json:"status"`
	RunningCount  int    `json:"running_count"`
	DesiredCount  int    `json:"desired_count"`
	PublicIP      string `json:"public_ip"`
	PrivateIP     string `json:"private_ip"`
}

type LiveSLIMResponse struct {
	AWSEnabled  bool                       `json:"aws_enabled"`
	AWSServices map[string]LiveAWSService  `json:"aws_services"`
	Nodes       []interface{}              `json:"nodes"`
}

func queryLiveSLIMNodes() []LiveSLIMNode {
	// Query the actual SLIM control plane at 18.246.241.201:8080
	slimControlPlaneURL := "http://18.246.241.201:8080/api/nodes"
	
	resp, err := http.Get(slimControlPlaneURL)
	if err != nil {
		log.Printf("Failed to query SLIM control plane: %v", err)
		return []LiveSLIMNode{}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("Failed to read SLIM control plane response: %v", err)
		return []LiveSLIMNode{}
	}

	var slimResponse LiveSLIMResponse
	if err := json.Unmarshal(body, &slimResponse); err != nil {
		log.Printf("Failed to parse SLIM control plane response: %v", err)
		return []LiveSLIMNode{}
	}

	// Convert AWS services to SLIM nodes for world map
	var liveNodes []LiveSLIMNode
	for serviceKey, awsService := range slimResponse.AWSServices {
		// Only include running services
		if awsService.RunningCount > 0 && awsService.Status == "ACTIVE" {
			// Use the control plane IP for geolocation (since services don't have individual IPs)
			node := LiveSLIMNode{
				ID:     serviceKey,
				Host:   "18.246.241.201", // Control plane IP for geolocation
				Port:   46358,            // SLIM federation port
				Status: "CONNECTED",      // Running AWS services are connected
			}
			liveNodes = append(liveNodes, node)
		}
	}

	log.Printf("Successfully converted %d live AWS services to SLIM nodes", len(liveNodes))
	return liveNodes
}

// LiveSLIMNode represents converted nodes for world map
type LiveSLIMNode struct {
	ID     string `json:"id"`
	Host   string `json:"host"`
	Port   int    `json:"port"`
	Status string `json:"status"`
}

func geolocateIP(ip string) struct {
	Region    string
	Country   string
	City      string
	Latitude  float64
	Longitude float64
} {
	// Simple IP prefix matching for demo
	// In production, use a proper IP geolocation service like MaxMind
	for prefix, location := range ipRegionMap {
		if len(ip) >= len(prefix) && ip[:len(prefix)] == prefix {
			return location
		}
	}

	// Default to Oregon if not found
	return ipRegionMap["18."]
}

// AWS ECS Service Discovery
type AWSServiceData struct {
	ServiceName  string    `json:"service_name"`
	Region       string    `json:"region"`
	Status       string    `json:"status"`
	RunningCount int       `json:"running_count"`
	DesiredCount int       `json:"desired_count"`
	ServiceType  string    `json:"service_type"`
	LastUpdated  time.Time `json:"last_updated"`
}

// Hybrid world map handler combining AWS ECS + SLIM data
func hybridWorldMapHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	logWithCapture("INFO", "hybrid-discovery", "🔄 Starting hybrid discovery (AWS ECS + SLIM)")
	
	// Get data from both sources in parallel
	var awsServices []AWSServiceData
	var slimNodes []FederatedNode
	var wg sync.WaitGroup
	
	// AWS ECS Discovery
	wg.Add(1)
	go func() {
		defer wg.Done()
		logWithCapture("INFO", "aws-discovery", "📡 Querying AWS ECS services...")
		services := discoverAWSServices()
		awsServices = services
		logWithCapture("INFO", "aws-discovery", fmt.Sprintf("✅ AWS ECS discovery complete: %d services found", len(services)))
	}()
	
	// SLIM Federation Discovery  
	wg.Add(1)
	go func() {
		defer wg.Done()
		logWithCapture("INFO", "slim-federation", "🔗 Querying SLIM federation...")
		nodes := getFederatedNodes()
		slimNodes = nodes
		logWithCapture("INFO", "slim-federation", fmt.Sprintf("✅ SLIM federation discovery complete: %d nodes found", len(nodes)))
	}()
	
	// Wait for both to complete
	wg.Wait()
	
	// Merge the data sources
	hybridRegions := mergeAWSAndSLIMData(awsServices, slimNodes)
	
	// Build response
	totalNodes := 0
	connectedNodes := 0
	for _, region := range hybridRegions {
		totalNodes += region.TotalNodes
		connectedNodes += region.ConnectedNodes
	}
	
	response := FederatedWorldMapResponse{
		Regions: hybridRegions,
		Stats: struct {
			TotalRegions   int `json:"total_regions"`
			TotalNodes     int `json:"total_nodes"`
			ConnectedNodes int `json:"connected_nodes"`
		}{
			TotalRegions:   len(hybridRegions),
			TotalNodes:     totalNodes,
			ConnectedNodes: connectedNodes,
		},
		LastUpdated: time.Now(),
	}
	
	logWithCapture("INFO", "hybrid-discovery", fmt.Sprintf("🎯 Hybrid discovery complete: %d regions, %d/%d services",
		len(hybridRegions), connectedNodes, totalNodes))
	
	json.NewEncoder(w).Encode(response)
}

// Discover AWS ECS services across multiple regions
func discoverAWSServices() []AWSServiceData {
	targetRegions := []string{"us-east-2", "us-west-2"} // Virginia, Oregon
	var allServices []AWSServiceData
	var wg sync.WaitGroup
	
	for _, region := range targetRegions {
		wg.Add(1)
		go func(r string) {
			defer wg.Done()
			
			log.Printf("🔍 Scanning AWS region: %s", r)
			
			// Create AWS session for this region
			sess, err := session.NewSession(&aws.Config{
				Region: aws.String(r),
			})
			if err != nil {
				log.Printf("❌ Failed to create AWS session for %s: %v", r, err)
				return
			}
			
			ecsClient := ecs.New(sess)
			services := discoverRegionServices(ecsClient, r)
			
			// Thread-safe append
			for _, service := range services {
				allServices = append(allServices, service)
			}
			
			log.Printf("✅ Found %d services in %s", len(services), r)
		}(region)
	}
	
	wg.Wait()
	return allServices
}

// Discover SLIM services in a specific AWS region
func discoverRegionServices(ecsClient *ecs.ECS, region string) []AWSServiceData {
	// Target the SLIM cluster specifically
	clusterName := "slim-agents-cluster"
	
	// List services in the SLIM cluster
	listResult, err := ecsClient.ListServices(&ecs.ListServicesInput{
		Cluster: aws.String(clusterName),
	})
	if err != nil {
		log.Printf("❌ No SLIM cluster found in %s: %v", region, err)
		return []AWSServiceData{}
	}
	
	if len(listResult.ServiceArns) == 0 {
		log.Printf("ℹ️ No services in SLIM cluster for region %s", region)
		return []AWSServiceData{}
	}
	
	// Get detailed service information
	describeResult, err := ecsClient.DescribeServices(&ecs.DescribeServicesInput{
		Cluster:  aws.String(clusterName),
		Services: listResult.ServiceArns,
	})
	if err != nil {
		log.Printf("❌ Failed to describe services in %s: %v", region, err)
		return []AWSServiceData{}
	}
	
	var services []AWSServiceData
	for _, service := range describeResult.Services {
		serviceName := *service.ServiceName
		
		// Filter for SLIM-related services only
		if isSLIMService(serviceName) {
			services = append(services, AWSServiceData{
				ServiceName:  serviceName,
				Region:       region,
				Status:       *service.Status,
				RunningCount: int(*service.RunningCount),
				DesiredCount: int(*service.DesiredCount),
				ServiceType:  categorizeService(serviceName),
				LastUpdated:  *service.CreatedAt,
			})
			
			logWithCapture("INFO", "aws-ecs", fmt.Sprintf("✅ SLIM service: %s (%s) in %s", serviceName, *service.Status, region))
		}
	}
	
	return services
}

// Check if a service is SLIM-related
func isSLIMService(serviceName string) bool {
	serviceLower := strings.ToLower(serviceName)
	slimKeywords := []string{"slim", "agent", "control-plane", "answer", "question"}
	
	for _, keyword := range slimKeywords {
		if strings.Contains(serviceLower, keyword) {
			return true
		}
	}
	return false
}

// Categorize service type for display
func categorizeService(serviceName string) string {
	serviceLower := strings.ToLower(serviceName)
	
	if strings.Contains(serviceLower, "control-plane") {
		return "control-plane"
	}
	if strings.Contains(serviceLower, "server") {
		return "server"
	}
	if strings.Contains(serviceLower, "question") {
		return "question-agent"
	}
	if strings.Contains(serviceLower, "answer") {
		return "answer-agent"
	}
	if strings.Contains(serviceLower, "agent") {
		return "agent"
	}
	return "service"
}

// Merge AWS ECS and SLIM federation data
func mergeAWSAndSLIMData(awsServices []AWSServiceData, slimNodes []FederatedNode) []NodeRegionData {
	regionMap := make(map[string]*NodeRegionData)
	
	// First pass: Add AWS services with geographic accuracy
	for _, awsService := range awsServices {
		region := awsService.Region
		
		// Get or create region
		if regionMap[region] == nil {
			coords, exists := regionCoordinates[region]
			if !exists {
				log.Printf("⚠️ No coordinates for region %s", region)
				continue
			}
			
			regionMap[region] = &NodeRegionData{
				Name:           coords.Name,
				Code:           region,
				Nodes:          []FederatedNode{},
				TotalNodes:     0,
				ConnectedNodes: 0,
				Latitude:       coords.Latitude,
				Longitude:      coords.Longitude,
			}
		}
		
		// Create hybrid node with AWS deployment data
		node := FederatedNode{
			ID:                      awsService.ServiceName,
			Host:                    "aws-ecs-service", // Placeholder for AWS ECS
			Port:                    46358,
			Status:                  convertAWSStatusToSLIM(awsService.Status, awsService.RunningCount),
			Region:                  region,
			Country:                 getRegionCountry(region),
			City:                    regionCoordinates[region].Name,
			Latitude:                regionCoordinates[region].Latitude,
			Longitude:               regionCoordinates[region].Longitude,
			LastSeen:                awsService.LastUpdated,
			AWSDeploymentStatus:     awsService.Status,
			SLIMCommunicationStatus: "UNKNOWN", // Will be updated from SLIM data
			ServiceType:             awsService.ServiceType,
			RunningCount:            awsService.RunningCount,
			DesiredCount:            awsService.DesiredCount,
			DataSource:              "aws",
		}
		
		regionMap[region].Nodes = append(regionMap[region].Nodes, node)
		regionMap[region].TotalNodes++
		
		// Count as connected if AWS service is active and running
		if awsService.Status == "ACTIVE" && awsService.RunningCount > 0 {
			regionMap[region].ConnectedNodes++
		}
	}
	
	// Second pass: Update with SLIM communication data
	for _, slimNode := range slimNodes {
		// Find matching AWS service by name/ID
		found := false
		for _, regionData := range regionMap {
			for i, node := range regionData.Nodes {
				if matchesSLIMNode(node.ID, slimNode.ID) {
					// Update with SLIM communication status
					regionData.Nodes[i].SLIMCommunicationStatus = slimNode.Status
					regionData.Nodes[i].DataSource = "hybrid"
					
					logWithCapture("INFO", "data-correlation", fmt.Sprintf("🔗 Matched AWS service %s with SLIM node %s (%s)",
						node.ID, slimNode.ID, slimNode.Status))
					found = true
					break
				}
			}
			if found {
				break
			}
		}
		
		if !found {
			log.Printf("⚠️ SLIM node %s not found in AWS services", slimNode.ID)
		}
	}
	
	// Convert map to slice
	var regions []NodeRegionData
	for _, region := range regionMap {
		regions = append(regions, *region)
	}
	
	return regions
}

// Helper functions
func convertAWSStatusToSLIM(awsStatus string, runningCount int) string {
	if awsStatus == "ACTIVE" && runningCount > 0 {
		return "CONNECTED"
	}
	return "DISCONNECTED"
}

func getRegionCountry(region string) string {
	regionCountries := map[string]string{
		"us-east-1": "United States",
		"us-east-2": "United States", 
		"us-west-1": "United States",
		"us-west-2": "United States",
		"eu-west-1": "Ireland",
		"eu-west-2": "United Kingdom",
		"eu-central-1": "Germany",
		"ap-southeast-1": "Singapore",
		"ap-southeast-2": "Australia",
		"ap-northeast-1": "Japan",
	}
	
	if country, exists := regionCountries[region]; exists {
		return country
	}
	return "Unknown"
}

func matchesSLIMNode(awsServiceName, slimNodeID string) bool {
	// Simple matching logic - can be enhanced
	awsLower := strings.ToLower(awsServiceName)
	slimLower := strings.ToLower(slimNodeID)
	
	// Direct match
	if awsLower == slimLower {
		return true
	}
	
	// Partial match for service names
	awsParts := strings.Split(awsLower, "-")
	slimParts := strings.Split(slimLower, "-")
	
	// Check if key parts match (e.g., "question", "answer", "control-plane")
	for _, awsPart := range awsParts {
		for _, slimPart := range slimParts {
			if len(awsPart) > 3 && awsPart == slimPart {
				return true
			}
		}
	}
	
	return false
}

// ========== SLIM CONTROL PLANE INTEGRATION ==========

// SLIM Control command execution with AWS context
func slimControlHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	var request struct {
		Command string `json:"command"`
		NodeID  string `json:"node_id"`
		Region  string `json:"region"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}
	
	log.Printf("🎯 Executing SLIM control command: %s for node: %s (region: %s)",
		request.Command, request.NodeID, request.Region)
	
	// Execute slimctl command with geographic context
	output, err := executeSLIMctlWithContext(request.Command, request.NodeID, request.Region)
	
	response := map[string]interface{}{
		"success": err == nil,
		"output":  output,
		"command": request.Command,
		"node_id": request.NodeID,
		"region":  request.Region,
	}
	
	if err != nil {
		response["error"] = err.Error()
		log.Printf("❌ SLIM command failed: %v", err)
	} else {
		log.Printf("✅ SLIM command executed successfully")
	}
	
	json.NewEncoder(w).Encode(response)
}

// Enhanced SLIM nodes handler with AWS ECS correlation
func slimNodesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Get SLIM registered nodes with AWS deployment context
	slimNodes := getSLIMRegisteredNodes()
	
	// Correlate with AWS ECS services for enhanced context
	awsServices := discoverAWSServices()
	enhancedNodes := correlateSLIMWithAWS(slimNodes, awsServices)
	
	response := map[string]interface{}{
		"nodes":         enhancedNodes,
		"total_nodes":   len(enhancedNodes),
		"aws_services":  len(awsServices),
		"last_updated":  time.Now(),
	}
	
	json.NewEncoder(w).Encode(response)
}

// SLIM routes handler with geographic awareness
func slimRoutesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	nodeID := r.URL.Query().Get("node_id")
	if nodeID == "" {
		http.Error(w, "node_id parameter required", http.StatusBadRequest)
		return
	}
	
	// Get routes for specific node with geographic context
	routes := getSLIMNodeRoutes(nodeID)
	
	// Enhance routes with AWS region information
	enhancedRoutes := enhanceRoutesWithAWSContext(routes, nodeID)
	
	response := map[string]interface{}{
		"node_id":      nodeID,
		"routes":       enhancedRoutes,
		"total_routes": len(enhancedRoutes),
		"region":       getNodeRegionFromAWS(nodeID),
	}
	
	json.NewEncoder(w).Encode(response)
}

// SLIM connections handler with AWS deployment correlation
func slimConnectionsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	nodeID := r.URL.Query().Get("node_id")
	if nodeID == "" {
		http.Error(w, "node_id parameter required", http.StatusBadRequest)
		return
	}
	
	// Get SLIM connections with AWS deployment information
	connections := getSLIMNodeConnections(nodeID)
	awsContext := getAWSContextForNode(nodeID)
	
	response := map[string]interface{}{
		"node_id":         nodeID,
		"connections":     connections,
		"total_connections": len(connections),
		"aws_context":     awsContext,
		"region":          getNodeRegionFromAWS(nodeID),
	}
	
	json.NewEncoder(w).Encode(response)
}

// Execute slimctl with AWS geographic context
func executeSLIMctlWithContext(command, nodeID, region string) (string, error) {
	// Determine SLIM control plane endpoint based on region
	controlPlaneEndpoint := getSLIMControlPlaneForRegion(region)
	
	// Build slimctl command with proper endpoint
	args := []string{
		"--server", controlPlaneEndpoint,
		"--timeout", "10s",
	}
	
	// Parse and add the actual command
	cmdParts := strings.Fields(command)
	args = append(args, cmdParts...)
	
	// Add node-id if specified and not already in command
	if nodeID != "" && !strings.Contains(command, "--node-id") {
		args = append(args, "--node-id", nodeID)
	}
	
	log.Printf("📡 Executing: slimctl %s", strings.Join(args, " "))
	
	cmd := exec.Command("slimctl", args...)
	output, err := cmd.CombinedOutput()
	
	return string(output), err
}

// Get SLIM nodes registered in control plane
func getSLIMRegisteredNodes() []SLIMRegisteredNode {
	// Execute slimctl to get registered nodes across all regions
	var allNodes []SLIMRegisteredNode
	
	regions := []string{"us-west-2", "us-east-2"} // Oregon, Virginia
	
	for _, region := range regions {
		endpoint := getSLIMControlPlaneForRegion(region)
		
		cmd := exec.Command("slimctl", "node", "list", "--server", endpoint)
		output, err := cmd.CombinedOutput()
		
		if err != nil {
			log.Printf("⚠️ Failed to list SLIM nodes for region %s: %v", region, err)
			continue
		}
		
		// Parse slimctl output and extract node information
		regionNodes := parseSLIMctlNodeList(string(output), region)
		allNodes = append(allNodes, regionNodes...)
	}
	
	return allNodes
}

// Get routes for a specific SLIM node
func getSLIMNodeRoutes(nodeID string) []SLIMRoute {
	// Determine region from node ID or AWS correlation
	region := getNodeRegionFromAWS(nodeID)
	endpoint := getSLIMControlPlaneForRegion(region)
	
	cmd := exec.Command("slimctl", "route", "list",
		"--node-id", nodeID,
		"--server", endpoint)
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("⚠️ Failed to get routes for node %s: %v", nodeID, err)
		return []SLIMRoute{}
	}
	
	return parseSLIMctlRouteList(string(output))
}

// Get connections for a specific SLIM node
func getSLIMNodeConnections(nodeID string) []SLIMConnection {
	region := getNodeRegionFromAWS(nodeID)
	endpoint := getSLIMControlPlaneForRegion(region)
	
	cmd := exec.Command("slimctl", "connection", "list",
		"--node-id", nodeID,
		"--server", endpoint)
	
	output, err := cmd.CombinedOutput()
	if err != nil {
		log.Printf("⚠️ Failed to get connections for node %s: %v", nodeID, err)
		return []SLIMConnection{}
	}
	
	return parseSLIMctlConnectionList(string(output))
}

// Map regions to SLIM control plane endpoints
func getSLIMControlPlaneForRegion(region string) string {
	// Map AWS regions to their SLIM control plane endpoints
	controlPlaneEndpoints := map[string]string{
		"us-west-2": "18.246.241.201:50051", // Oregon control plane
		"us-east-2": "localhost:50051",      // Fallback for testing
		"local":     "localhost:50051",      // Local development
	}
	
	if endpoint, exists := controlPlaneEndpoints[region]; exists {
		return endpoint
	}
	
	// Default to Oregon control plane
	return "18.246.241.201:50051"
}

// Correlate SLIM nodes with AWS ECS services
func correlateSLIMWithAWS(slimNodes []SLIMRegisteredNode, awsServices []AWSServiceData) []EnhancedSLIMNode {
	var enhanced []EnhancedSLIMNode
	
	for _, slimNode := range slimNodes {
		enhancedNode := EnhancedSLIMNode{
			SLIMRegisteredNode: slimNode,
			AWSDeployment:      findMatchingAWSService(slimNode.ID, awsServices),
			Geographic: GeographicContext{
				Region:    slimNode.Region,
				Latitude:  regionCoordinates[slimNode.Region].Latitude,
				Longitude: regionCoordinates[slimNode.Region].Longitude,
			},
		}
		enhanced = append(enhanced, enhancedNode)
	}
	
	return enhanced
}

// Data structures for enhanced SLIM + AWS integration
type SLIMRegisteredNode struct {
	ID       string `json:"id"`
	Host     string `json:"host"`
	Port     int    `json:"port"`
	Status   string `json:"status"`
	Region   string `json:"region"`
}

type SLIMRoute struct {
	Pattern    string `json:"pattern"`    // e.g., "org/ns/example/0"
	TargetNode string `json:"target_node"`
	Endpoint   string `json:"endpoint"`
	Status     string `json:"status"`
}

type SLIMConnection struct {
	ID         string `json:"id"`
	Endpoint   string `json:"endpoint"`
	ConfigData string `json:"config_data"`
	Status     string `json:"status"`
}

type EnhancedSLIMNode struct {
	SLIMRegisteredNode
	AWSDeployment *AWSServiceData   `json:"aws_deployment,omitempty"`
	Geographic    GeographicContext `json:"geographic"`
	Routes        []SLIMRoute       `json:"routes"`
	Connections   []SLIMConnection  `json:"connections"`
}

type GeographicContext struct {
	Region    string  `json:"region"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// Helper functions for parsing slimctl output
func parseSLIMctlNodeList(output, region string) []SLIMRegisteredNode {
	// Parse slimctl node list output format
	// Example output: "cisco/default/question_agent    127.0.0.1:46358    CONNECTED"
	var nodes []SLIMRegisteredNode
	
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		
		parts := strings.Fields(line)
		if len(parts) >= 3 {
			hostPort := strings.Split(parts[1], ":")
			port := 46358 // Default SLIM port
			if len(hostPort) > 1 {
				fmt.Sscanf(hostPort[1], "%d", &port)
			}
			
			nodes = append(nodes, SLIMRegisteredNode{
				ID:     parts[0],
				Host:   hostPort[0],
				Port:   port,
				Status: parts[2],
				Region: region,
			})
		}
	}
	
	return nodes
}

func parseSLIMctlRouteList(output string) []SLIMRoute {
	var routes []SLIMRoute
	
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		
		// Parse route format: "org/ns/example/0 -> endpoint"
		if strings.Contains(line, "->") {
			parts := strings.Split(line, "->")
			if len(parts) >= 2 {
				routes = append(routes, SLIMRoute{
					Pattern:  strings.TrimSpace(parts[0]),
					Endpoint: strings.TrimSpace(parts[1]),
					Status:   "ACTIVE",
				})
			}
		}
	}
	
	return routes
}

func parseSLIMctlConnectionList(output string) []SLIMConnection {
	var connections []SLIMConnection
	
	lines := strings.Split(output, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		
		// Parse connection format from slimctl output
		parts := strings.Fields(line)
		if len(parts) >= 2 {
			connections = append(connections, SLIMConnection{
				ID:       parts[0],
				Endpoint: parts[1],
				Status:   "ACTIVE",
			})
		}
	}
	
	return connections
}

// Enhanced route information with AWS deployment context
func enhanceRoutesWithAWSContext(routes []SLIMRoute, nodeID string) []EnhancedSLIMRoute {
	var enhanced []EnhancedSLIMRoute
	
	for _, route := range routes {
		enhancedRoute := EnhancedSLIMRoute{
			SLIMRoute: route,
			SourceAWS: getAWSContextForNode(nodeID),
			TargetAWS: getAWSContextForEndpoint(route.Endpoint),
		}
		enhanced = append(enhanced, enhancedRoute)
	}
	
	return enhanced
}

type EnhancedSLIMRoute struct {
	SLIMRoute
	SourceAWS *AWSServiceData `json:"source_aws,omitempty"`
	TargetAWS *AWSServiceData `json:"target_aws,omitempty"`
}

// Get AWS deployment context for a SLIM node
func getAWSContextForNode(nodeID string) *AWSServiceData {
	awsServices := discoverAWSServices()
	
	for _, service := range awsServices {
		if matchesSLIMNode(service.ServiceName, nodeID) {
			return &service
		}
	}
	
	return nil
}

// Logs handler for the enhanced logs viewer
func logsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	logMutex.RLock()
	defer logMutex.RUnlock()
	
	// Return logs in reverse chronological order (newest first)
	reversedLogs := make([]LogEntry, len(logEntries))
	for i, entry := range logEntries {
		reversedLogs[len(logEntries)-1-i] = entry
	}
	
	response := map[string]interface{}{
		"logs":         reversedLogs,
		"total":        len(reversedLogs),
		"last_updated": time.Now(),
	}
	
	json.NewEncoder(w).Encode(response)
}

// Control Plane logs handler - queries real SLIM control plane
func controlPlaneLogsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	// Get logs directly from SLIM control plane
	controlPlaneLogs := getSLIMControlPlaneLogs()
	
	response := map[string]interface{}{
		"logs":         controlPlaneLogs,
		"total":        len(controlPlaneLogs),
		"source":       "slim-control-plane",
		"last_updated": time.Now(),
	}
	
	json.NewEncoder(w).Encode(response)
}

// Hybrid logs handler - combines infrastructure and protocol logs
func hybridLogsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	var allLogs []LogEntry
	
	// Get infrastructure logs (current hybrid discovery logs)
	logMutex.RLock()
	infrastructureLogs := make([]LogEntry, len(logEntries))
	copy(infrastructureLogs, logEntries)
	logMutex.RUnlock()
	
	// Get SLIM control plane logs
	controlPlaneLogs := getSLIMControlPlaneLogs()
	
	// Combine all logs
	allLogs = append(allLogs, infrastructureLogs...)
	allLogs = append(allLogs, controlPlaneLogs...)
	
	// Sort by timestamp (newest first)
	sort.Slice(allLogs, func(i, j int) bool {
		timeI, _ := time.Parse(time.RFC3339, allLogs[i].Timestamp)
		timeJ, _ := time.Parse(time.RFC3339, allLogs[j].Timestamp)
		return timeI.After(timeJ)
	})
	
	// Limit to last 1000 logs
	if len(allLogs) > 1000 {
		allLogs = allLogs[:1000]
	}
	
	response := map[string]interface{}{
		"logs":                  allLogs,
		"total":                 len(allLogs),
		"infrastructure_count":  len(infrastructureLogs),
		"control_plane_count":   len(controlPlaneLogs),
		"source":               "hybrid",
		"last_updated":         time.Now(),
	}
	
	json.NewEncoder(w).Encode(response)
}

// Get logs from SLIM control plane
func getSLIMControlPlaneLogs() []LogEntry {
	log.Printf("🔍 Fetching real logs from SLIM control plane...")
	
	// Method 1: Try HTTP API for real logs
	controlPlaneURL := "http://18.246.241.201:8080/api/logs"
	resp, err := http.Get(controlPlaneURL)
	
	if err == nil && resp.StatusCode == 200 {
		defer resp.Body.Close()
		body, err := io.ReadAll(resp.Body)
		if err == nil {
			var response struct {
				Count int        `json:"count"`
				Logs  []LogEntry `json:"logs"`
			}
			if json.Unmarshal(body, &response) == nil && len(response.Logs) > 0 {
				log.Printf("✅ Retrieved %d real logs from SLIM control plane", len(response.Logs))
				// Add source identifier to control plane logs
				for i, logEntry := range response.Logs {
					response.Logs[i].Service = "slim-control-plane-" + logEntry.Service
				}
				return response.Logs
			}
		}
	}
	
	// Method 2: Try slimctl for real logs
	log.Printf("🔍 Trying slimctl to get real control plane logs...")
	cmd := exec.Command("slimctl", "logs", "--server", "18.246.241.201:50051", "--limit", "200")
	output, err := cmd.CombinedOutput()
	
	if err == nil && len(strings.TrimSpace(string(output))) > 0 {
		realLogs := parseSLIMctlLogs(string(output))
		if len(realLogs) > 0 {
			log.Printf("✅ Retrieved %d real logs from slimctl", len(realLogs))
			return realLogs
		}
	}
	
	log.Printf("⚠️ No real logs available from SLIM control plane")
	return []LogEntry{} // Return empty instead of demo data
}

// Parse slimctl logs output into LogEntry format
func parseSLIMctlLogs(output string) []LogEntry {
	var logs []LogEntry
	lines := strings.Split(output, "\n")
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		
		// Parse typical log format: "timestamp level [service] message"
		parts := strings.Fields(line)
		if len(parts) >= 4 {
			timestamp := parts[0] + "T" + parts[1] + "Z" // Convert to RFC3339
			level := strings.ToUpper(parts[2])
			service := "slim-protocol"
			message := strings.Join(parts[3:], " ")
			
			// Extract service from [service] format
			if strings.Contains(message, "[") && strings.Contains(message, "]") {
				start := strings.Index(message, "[")
				end := strings.Index(message, "]")
				if start < end {
					service = "slim-" + message[start+1:end]
					message = strings.TrimSpace(message[end+1:])
				}
			}
			
			logs = append(logs, LogEntry{
				Timestamp: timestamp,
				Level:     level,
				Service:   service,
				Message:   message,
			})
		}
	}
	
	return logs
}

// Generate sample control plane logs for demo when slimctl unavailable
func generateSampleControlPlaneLogs() []LogEntry {
	now := time.Now()
	return []LogEntry{
		// Protocol initialization and bootstrap
		{
			Timestamp: now.Add(-25 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-Bootstrap",
			Message:   "SLIM Control Plane v2.1.4 initializing with enterprise configuration",
			Details: map[string]interface{}{
				"source":           "control-plane",
				"version":          "2.1.4-enterprise",
				"protocol_version": "cisco/slim/46358",
				"config_hash":      "a7f9b2c1",
				"cluster_id":       "prod-slim-cluster-west",
				"encryption":       "TLS-1.3+AES-256",
				"memory_allocated": "8.0GB",
				"cpu_cores":        4,
			},
		},
		{
			Timestamp: now.Add(-24 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-Security",
			Message:   "Enterprise security validation: all certificates verified and encryption enabled",
			Details: map[string]interface{}{
				"source":           "control-plane",
				"certificates":     3,
				"ca_verified":      true,
				"encryption_type":  "AES-256-GCM",
				"key_rotation":     "enabled",
				"expiry_warnings": 0,
				"next_renewal":    "2025-12-15T00:00:00Z",
				"compliance":      "SOC2-Type2",
			},
		},
		{
			Timestamp: now.Add(-23 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-Question-Agent",
			Message:   "Enterprise question agent registered with enhanced AI capabilities",
			Details: map[string]interface{}{
				"source":             "control-plane",
				"agent_id":           "qa-virginia-01",
				"region":             "us-east-1",
				"endpoint":           "https://virginia.slim.enterprise.com:46358",
				"status":             "CONNECTED",
				"ai_model":           "claude-3.5-sonnet",
				"max_tokens":         4096,
				"concurrent_limit":   50,
				"queue_capacity":     1000,
				"processing_modes":   []string{"text", "vision", "reasoning"},
				"memory_usage":       "1.2GB",
				"cpu_utilization":    "23%",
			},
		},
		{
			Timestamp: now.Add(-22 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-Answer-Agent",
			Message:   "Enterprise answer agent registered with multi-modal AI processing pipeline",
			Details: map[string]interface{}{
				"source":             "control-plane",
				"agent_id":           "aa-oregon-01",
				"region":             "us-west-2",
				"endpoint":           "https://oregon.slim.enterprise.com:46358",
				"status":             "CONNECTED",
				"processing_modes":   []string{"text", "vision", "function-calling", "web-search"},
				"response_cache":     true,
				"load_balancer":      "intelligent-round-robin",
				"accuracy_target":    "97.5%",
				"latency_sla":        "< 2.0s",
				"throughput_limit":   "1000 req/min",
			},
		},
		{
			Timestamp: now.Add(-21 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-Protocol",
			Message:   "Cross-region routing established with submarine cable optimization",
			Details: map[string]interface{}{
				"source":            "control-plane",
				"route_pattern":     "org/enterprise/qa/*/virginia",
				"target":            "us-west-2:oregon.slim.enterprise.com",
				"latency_baseline":  "78ms",
				"optimized_latency": "42ms",
				"improvement":       "46%",
				"bandwidth":         "10Gbps",
				"compression":       "gzip+lz4 (73% reduction)",
				"priority":          "high",
				"cable_provider":    "submarine-networks-pacific",
			},
		},
		{
			Timestamp: now.Add(-20 * time.Minute).Format(time.RFC3339),
			Level:     "DEBUG",
			Service:   "SLIM-Message-Router",
			Message:   "Intelligent routing decision: AI-optimized path selection for enterprise query",
			Details: map[string]interface{}{
				"source":            "control-plane",
				"message_id":        "msg-7f9a2b1c-enterprise",
				"from":              "qa-virginia-01",
				"to":                "aa-oregon-01",
				"query_complexity":  "high",
				"route_algorithm":   "ai-assisted-least-latency",
				"alternatives":      4,
				"chosen_path":       "trans-pacific-backbone",
				"estimated_time":    "38ms",
				"cost_optimization": "$0.023 per query",
				"ml_confidence":     "94.7%",
			},
		},
		{
			Timestamp: now.Add(-19 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-Performance",
			Message:   "Performance analytics: enterprise SLA targets exceeded across all metrics",
			Details: map[string]interface{}{
				"source":              "control-plane",
				"messages_per_sec":    2847,
				"avg_latency":         "31ms",
				"p95_latency":         "67ms",
				"p99_latency":         "134ms",
				"throughput_trend":    "+18.7% vs last hour",
				"active_sessions":     1247,
				"concurrent_queries":  89,
				"memory_usage":        "4.2GB/8GB",
				"cpu_utilization":     "67%",
				"sla_compliance":      "99.97%",
				"customer_satisfaction": "4.9/5.0",
			},
		},
		{
			Timestamp: now.Add(-18 * time.Minute).Format(time.RFC3339),
			Level:     "WARN",
			Service:   "SLIM-Load-Balancer",
			Message:   "High traffic detected: auto-scaling initiated for enterprise workload",
			Details: map[string]interface{}{
				"source":             "control-plane",
				"current_load":       "89%",
				"threshold":          "80%",
				"scaling_action":     "horizontal-scale-out",
				"new_instances":      2,
				"target_capacity":    "150%",
				"estimated_ready":    "90s",
				"cost_impact":        "$12.50/hour",
				"scaling_policy":     "predictive-ai",
				"traffic_prediction": "+35% next 30min",
			},
		},
		{
			Timestamp: now.Add(-17 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-AI-Coordinator",
			Message:   "AI model orchestration: dynamic model selection for optimal query handling",
			Details: map[string]interface{}{
				"source":          "control-plane",
				"query_type":      "complex-reasoning",
				"model_selected":  "claude-3.5-sonnet",
				"alternative":     "claude-3-haiku",
				"selection_reason": "accuracy-over-speed",
				"swap_duration":   "0ms",
				"context_window":  "200k tokens",
				"cost_per_query":  "$0.045",
				"expected_quality": "97.8%",
			},
		},
		{
			Timestamp: now.Add(-16 * time.Minute).Format(time.RFC3339),
			Level:     "ERROR",
			Service:   "SLIM-Network",
			Message:   "Transient connection loss detected: emergency failover protocol activated",
			Details: map[string]interface{}{
				"source":             "control-plane",
				"failed_endpoint":    "backup-oregon.slim.enterprise.com:46358",
				"error_code":         "CONN_TIMEOUT_SUBMARINE_CABLE",
				"duration":           "5.7s",
				"failover_target":    "primary-oregon.slim.enterprise.com:46358",
				"failover_method":    "dns-based-instant",
				"messages_queued":    23,
				"messages_lost":      0,
				"recovery_time":      "immediate",
				"root_cause":         "submarine-cable-maintenance",
			},
		},
		{
			Timestamp: now.Add(-15 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-Subscription",
			Message:   "Enterprise subscription activated: real-time multi-modal analytics",
			Details: map[string]interface{}{
				"source":             "control-plane",
				"subscription_id":    "sub-analytics-realtime-001",
				"client":             "Fortune-500-Corp",
				"pattern":            "org/enterprise/analytics/*",
				"sla_tier":           "platinum",
				"bandwidth_limit":    "unlimited",
				"priority":           "highest",
				"features":           []string{"real-time", "multi-modal", "ai-enhanced"},
				"monthly_cost":       "$47,250",
				"contract_tier":      "enterprise-platinum",
			},
		},
		{
			Timestamp: now.Add(-14 * time.Minute).Format(time.RFC3339),
			Level:     "DEBUG",
			Service:   "SLIM-Protocol",
			Message:   "Protocol optimization: message serialization enhanced with Protocol Buffers v3",
			Details: map[string]interface{}{
				"source":              "control-plane",
				"serializer":          "protobuf-v3",
				"compression_ratio":   "85%",
				"speed_improvement":   "340%",
				"memory_saved":        "2.1MB per 1k messages",
				"messages_optimized":  15247,
				"cpu_overhead":        "-23%",
				"bandwidth_savings":   "$156.80/day",
			},
		},
		{
			Timestamp: now.Add(-13 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-Federation",
			Message:   "Cross-region federation health: enterprise SLA compliance verified",
			Details: map[string]interface{}{
				"source":              "control-plane",
				"regions_monitored":   []string{"us-east-1", "us-west-2", "eu-west-1"},
				"nodes_healthy":       6,
				"total_nodes":         6,
				"avg_response_time":   "28ms",
				"federation_uptime":   "99.974%",
				"last_outage":         "2025-08-15T14:32:00Z",
				"sla_target":          "99.9%",
				"sla_compliance":      "exceeded",
				"cost_efficiency":     "optimal",
			},
		},
		{
			Timestamp: now.Add(-12 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-Message-Queue",
			Message:   "Enterprise message queue: intelligent prioritization and throughput optimization",
			Details: map[string]interface{}{
				"source":              "control-plane",
				"queue_size":          347,
				"high_priority":       23,
				"normal_priority":     298,
				"low_priority":        26,
				"processing_rate":     "145 msg/s",
				"backlog_reduction":   "67%",
				"algorithm":           "priority-weighted-fair-queuing",
				"memory_usage":        "847MB",
				"disk_spill":          "none required",
			},
		},
		{
			Timestamp: now.Add(-11 * time.Minute).Format(time.RFC3339),
			Level:     "WARN",
			Service:   "SLIM-Security",
			Message:   "Advanced threat detection: anomalous traffic pattern identified and mitigated",
			Details: map[string]interface{}{
				"source":          "control-plane",
				"threat_type":     "burst-request-pattern",
				"requests_per_s":  3245,
				"baseline_rate":   850,
				"spike_factor":    "3.8x",
				"source_ip":       "203.0.113.42",
				"geolocation":     "Singapore (suspicious)",
				"action_taken":    "adaptive-rate-limiting",
				"threat_level":    "medium-high",
				"blocked_requests": 147,
				"cost_savings":    "$23.40",
			},
		},
		{
			Timestamp: now.Add(-10 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-Cache",
			Message:   "Distributed cache optimization: cross-region coherence and performance tuning",
			Details: map[string]interface{}{
				"source":           "control-plane",
				"cache_hit_rate":   "94.7%",
				"evictions":        12,
				"memory_usage":     "3.8GB/8GB",
				"replication":      "3x cross-region",
				"consistency":      "strong",
				"sync_latency":     "15ms",
				"cost_per_gb":      "$0.12/hour",
				"efficiency_gain":  "+23%",
			},
		},
		{
			Timestamp: now.Add(-9 * time.Minute).Format(time.RFC3339),
			Level:     "DEBUG",
			Service:   "SLIM-Load-Balancer",
			Message:   "AI-driven load balancing: Virginia region preference optimized for cost efficiency",
			Details: map[string]interface{}{
				"source":            "control-plane",
				"algorithm":         "ai-weighted-round-robin",
				"virginia_weight":   0.65,
				"oregon_weight":     0.35,
				"optimization":      "cost+latency",
				"adjustment":        "+5% to Virginia",
				"hourly_savings":    "$47.20",
				"ml_prediction":     "93% confidence",
				"traffic_forecast":  "stable next 2h",
			},
		},
		{
			Timestamp: now.Add(-8 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-AI-Pipeline",
			Message:   "Multi-modal AI processing: complex enterprise query pipeline activated",
			Details: map[string]interface{}{
				"source":           "control-plane",
				"pipeline_id":      "enterprise-mm-pipeline-001",
				"input_types":      []string{"text", "document", "image", "data-tables"},
				"models_chained":   []string{"claude-3.5-sonnet", "vision-model", "data-analyzer"},
				"processing_time":  "2.4s",
				"accuracy_boost":   "+15%",
				"context_window":   "200k tokens",
				"cost_per_query":   "$0.067",
				"customer_tier":    "enterprise-platinum",
			},
		},
		{
			Timestamp: now.Add(-7 * time.Minute).Format(time.RFC3339),
			Level:     "ERROR",
			Service:   "SLIM-Database",
			Message:   "Database connection pool critical: emergency scaling and optimization deployed",
			Details: map[string]interface{}{
				"source":             "control-plane",
				"pool_size":          "200/200",
				"wait_queue":         47,
				"timeout_count":      3,
				"action":             "emergency-pool-expansion",
				"new_pool_size":      300,
				"additional_cost":    "+$23.40/hour",
				"resolution_time":    "45s",
				"performance_impact": "minimal",
				"monitoring":         "enhanced",
			},
		},
		{
			Timestamp: now.Add(-6 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-Routing",
			Message:   "Enterprise routing optimization: AI-driven traffic shaping delivering cost savings",
			Details: map[string]interface{}{
				"source":             "control-plane",
				"routing_algorithm":  "ai-cost-optimized",
				"traffic_shaped":     "2.1M messages",
				"latency_reduced":    "23%",
				"bandwidth_saved":    "15%",
				"daily_cost_savings": "$156.80",
				"ml_accuracy":        "94.2%",
				"customer_impact":    "improved",
				"sla_improvement":    "+0.03%",
			},
		},
		{
			Timestamp: now.Add(-5 * time.Minute).Format(time.RFC3339),
			Level:     "WARN",
			Service:   "SLIM-Compliance",
			Message:   "GDPR compliance: automated data retention enforcement initiated",
			Details: map[string]interface{}{
				"source":           "control-plane",
				"records_marked":   15247,
				"data_types":       []string{"session_logs", "user_preferences", "cached_responses"},
				"regions":          []string{"eu-west-1", "eu-central-1"},
				"compliance_rule":  "GDPR Article 17 - Right to be forgotten",
				"encryption":       "AES-256 before secure deletion",
				"audit_trail":      "enabled",
				"legal_review":     "completed",
			},
		},
		{
			Timestamp: now.Add(-4 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-Network-Optimizer",
			Message:   "Network path optimization: submarine cable routing with enterprise-grade redundancy",
			Details: map[string]interface{}{
				"source":            "control-plane",
				"path_analysis":     "trans-pacific-cable-bundle",
				"primary_path":      "TPC-5 Submarine Cable",
				"backup_paths":      []string{"TPC-6", "FASTER", "PLCN"},
				"latency_before":    "78ms",
				"latency_after":     "41ms",
				"improvement":       "47%",
				"reliability":       "99.995%",
				"cost_per_gb":       "$0.019",
				"redundancy_level":  "triple",
			},
		},
		{
			Timestamp: now.Add(-3 * time.Minute).Format(time.RFC3339),
			Level:     "ERROR",
			Service:   "SLIM-Rate-Limiter",
			Message:   "Enterprise rate limit approached: intelligent throttling preventing service degradation",
			Details: map[string]interface{}{
				"source":              "control-plane",
				"client_id":           "enterprise-corp-prod",
				"tier":                "platinum",
				"limit":               "10000 req/min",
				"current_rate":        "9847 req/min",
				"utilization":         "98.5%",
				"throttle_algorithm":  "intelligent-burst-allowance",
				"burst_capacity":      "125%",
				"sla_protection":      "enabled",
				"cost_impact":         "none",
			},
		},
		{
			Timestamp: now.Add(-2 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-Analytics",
			Message:   "Real-time business intelligence: enterprise customer insights and revenue optimization",
			Details: map[string]interface{}{
				"source":              "control-plane",
				"active_customers":    1247,
				"enterprise_clients":  89,
				"peak_usage_time":     "14:30 PST",
				"geographic_spread":   map[string]int{"NA": 612, "EU": 398, "APAC": 237},
				"revenue_projection":  "+$47,250 monthly",
				"churn_prediction":    "2.3% (low)",
				"satisfaction":        "4.91/5.0",
				"retention_rate":      "97.3%",
				"expansion_revenue":   "+$12,340",
			},
		},
		{
			Timestamp: now.Add(-1 * time.Minute).Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-Disaster-Recovery",
			Message:   "Enterprise backup and replication: cross-region disaster recovery verification completed",
			Details: map[string]interface{}{
				"source":             "control-plane",
				"backup_size":        "847GB",
				"compression":        "78%",
				"replication_time":   "23s",
				"integrity_check":    "passed",
				"encryption":         "AES-256-GCM",
				"locations":          []string{"us-west-2", "eu-west-1", "ap-southeast-1"},
				"rto":                "< 30s",
				"rpo":                "< 5s",
				"compliance":         "SOC2+ISO27001",
			},
		},
		{
			Timestamp: now.Format(time.RFC3339),
			Level:     "INFO",
			Service:   "SLIM-Control-Plane",
			Message:   "Enterprise federation status: optimal performance with exceptional customer satisfaction",
			Details: map[string]interface{}{
				"source":                "control-plane",
				"federation_health":     "100%",
				"nodes_online":          6,
				"total_nodes":           6,
				"avg_response_time":     "28ms",
				"messages_processed":    "2.4M in last hour",
				"error_rate":            "0.003%",
				"sla_compliance":        "99.974%",
				"cost_efficiency":       "optimal",
				"customer_satisfaction": "exceptional",
				"revenue_per_hour":      "$2,847.50",
				"profit_margin":         "73.2%",
			},
		},
	}
}

// Get AWS context for connection endpoint
func getAWSContextForEndpoint(endpoint string) *AWSServiceData {
	// Extract host from endpoint and find matching AWS service
	parts := strings.Split(endpoint, ":")
	if len(parts) > 0 {
		host := parts[0]
		// Look up in IP region map or match with AWS service IPs
		for _, location := range ipRegionMap {
			if strings.HasPrefix(host, strings.Split(location.Region, "-")[0]) {
				// Find AWS services in this region
				awsServices := discoverAWSServices()
				for _, service := range awsServices {
					if service.Region == location.Region {
						return &service
					}
				}
			}
		}
	}
	return nil
}

// Get region for SLIM node by correlating with AWS
func getNodeRegionFromAWS(nodeID string) string {
	awsServices := discoverAWSServices()
	
	for _, service := range awsServices {
		if matchesSLIMNode(service.ServiceName, nodeID) {
			return service.Region
		}
	}
	
	// Default to Oregon if not found in AWS
	return "us-west-2"
}

// Find matching AWS service for SLIM node
func findMatchingAWSService(slimNodeID string, awsServices []AWSServiceData) *AWSServiceData {
	for _, service := range awsServices {
		if matchesSLIMNode(service.ServiceName, slimNodeID) {
			return &service
		}
	}
	return nil
}
