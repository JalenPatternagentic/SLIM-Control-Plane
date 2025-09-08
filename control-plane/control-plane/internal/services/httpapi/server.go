// Copyright AGNTCY Contributors (https://github.com/agntcy)
// SPDX-License-Identifier: Apache-2.0

package httpapi

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/agntcy/slim/control-plane/control-plane/internal/config"
	"github.com/agntcy/slim/control-plane/control-plane/internal/services/nbapiservice"
	"github.com/agntcy/slim/control-plane/control-plane/internal/services/sbapiservice"
	"github.com/agntcy/slim/control-plane/control-plane/internal/services/awsservice"
	controlplaneApi "github.com/agntcy/slim/control-plane/common/proto/controlplane/v1"
)

// HTTPAPIServer provides REST API endpoints for the Web UI
type HTTPAPIServer struct {
	config     config.APIConfig
	nbService  nbapiservice.NorthboundAPIServer
	sbService  sbapiservice.SouthboundAPIServer
	awsService *awsservice.AWSService
}

// NewHTTPAPIServer creates a new HTTP API server
func NewHTTPAPIServer(config config.APIConfig, nbService nbapiservice.NorthboundAPIServer, sbService sbapiservice.SouthboundAPIServer, awsService *awsservice.AWSService) *HTTPAPIServer {
	return &HTTPAPIServer{
		config:     config,
		nbService:  nbService,
		sbService:  sbService,
		awsService: awsService,
	}
}

// Start starts the HTTP API server
func (s *HTTPAPIServer) Start() error {
	mux := http.NewServeMux()
	
	// Enable CORS for all endpoints
	corsHandler := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			
			next.ServeHTTP(w, r)
		}
	}
	
	// API routes
	mux.HandleFunc("/api/aws/infrastructure", corsHandler(s.handleAWSInfrastructure))
	mux.HandleFunc("/api/worldmap", corsHandler(s.handleWorldMapData))        // ← Fixed path for UI
	mux.HandleFunc("/api/aws/worldmap", corsHandler(s.handleWorldMapData))     // ← Keep both paths
	mux.HandleFunc("/api/aws/metrics/", corsHandler(s.handleServiceMetrics))
	mux.HandleFunc("/api/live-messages", corsHandler(s.handleLiveMessages))   // ← NEW: Missing endpoint
	mux.HandleFunc("/api/logs", corsHandler(s.handleLogs))                    // ← NEW: Real logs endpoint
	mux.HandleFunc("/api/nodes", corsHandler(s.handleNodes))
	mux.HandleFunc("/api/register-node", corsHandler(s.handleRegisterNode))   // ← NEW: Agent registration
	mux.HandleFunc("/api/message-stats", corsHandler(s.handleMessageStats))  // ← NEW: Message statistics
	mux.HandleFunc("/api/health", corsHandler(s.handleHealth))
	
	// Start server - bind to all interfaces for ECS container compatibility
	address := "0.0.0.0:8080"
	log.Printf("Starting HTTP API server on %s", address)
	
	return http.ListenAndServe(address, mux)
}

// handleAWSInfrastructure returns the complete AWS infrastructure topology
func (s *HTTPAPIServer) handleAWSInfrastructure(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Check if AWS service is available
	if !s.isAWSEnabled() {
		s.writeJSONError(w, "AWS integration not enabled", http.StatusServiceUnavailable)
		return
	}
	
	if s.awsService == nil {
		s.writeJSONError(w, "AWS service not available", http.StatusServiceUnavailable)
		return
	}

	// Get services from AWS service
	services := s.awsService.GetServices()
	data := map[string]interface{}{
		"services": services,
		"region": "us-west-2", // This could be made dynamic
	}
	
	s.writeJSON(w, data)
}

// handleWorldMapData returns data formatted for the world map visualization
func (s *HTTPAPIServer) handleWorldMapData(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Check if AWS service is available
	if !s.isAWSEnabled() {
		s.writeJSONError(w, "AWS integration not enabled", http.StatusServiceUnavailable)
		return
	}
	
	if s.awsService == nil {
		s.writeJSONError(w, "AWS service not available", http.StatusServiceUnavailable)
		return
	}

	// Get world map data from AWS service
	data := s.awsService.GetWorldMapData()
	
	s.writeJSON(w, data)
}

// handleServiceMetrics returns metrics for a specific service
func (s *HTTPAPIServer) handleServiceMetrics(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Extract service ID from URL path
	path := strings.TrimPrefix(r.URL.Path, "/api/aws/metrics/")
	serviceID := strings.Split(path, "/")[0]
	
	if serviceID == "" {
		s.writeJSONError(w, "Service ID required", http.StatusBadRequest)
		return
	}
	
	// Check if AWS service is available
	if !s.isAWSEnabled() {
		s.writeJSONError(w, "AWS integration not enabled", http.StatusServiceUnavailable)
		return
	}
	
	if s.awsService == nil {
		s.writeJSONError(w, "AWS service not available", http.StatusServiceUnavailable)
		return
	}

	// Get services and find the requested one
	services := s.awsService.GetServices()
	service, exists := services[serviceID]
	if !exists {
		s.writeJSONError(w, "Service not found", http.StatusNotFound)
		return
	}
	
	// Return basic service metrics
	data := map[string]interface{}{
		"service_id": serviceID,
		"cpu_utilization": service.CPUUtilization,
		"memory_utilization": service.MemoryUtilization,
		"status": service.Status,
		"running_count": service.RunningCount,
		"desired_count": service.DesiredCount,
	}
	
	s.writeJSON(w, data)
}

// handleNodes returns all nodes (including AWS ECS services)
func (s *HTTPAPIServer) handleNodes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Get registered SLIM nodes from gRPC service
	var slimNodes []map[string]interface{}
	if s.nbService != nil {
		ctx := context.Background()
		nodeListResp, err := s.nbService.ListNodes(ctx, &controlplaneApi.NodeListRequest{})
		if err != nil {
			log.Printf("Failed to get nodes from gRPC service: %v", err)
		} else {
			// Convert gRPC response to JSON format
			for _, entry := range nodeListResp.Entries {
				node := map[string]interface{}{
					"id":     entry.Id,
					"host":   entry.Host,
					"port":   entry.Port,
					"status": entry.Status.String(),
					"type":   "slim_agent",
				}
				slimNodes = append(slimNodes, node)
			}
		}
	}
	
	// Return both SLIM nodes and AWS services
	response := map[string]interface{}{
		"nodes":       slimNodes,
		"aws_enabled": s.isAWSEnabled(),
		"total":       len(slimNodes),
		"timestamp":   time.Now(),
	}
	
	if s.awsService != nil {
		services := s.awsService.GetServices()
		response["aws_services"] = services
	}
	
	s.writeJSON(w, response)
}

// handleHealth returns the health status of the API
func (s *HTTPAPIServer) handleHealth(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	health := map[string]interface{}{
		"status": "healthy",
		"aws_enabled": s.isAWSEnabled(),
		"version": "1.0.0",
	}
	
	s.writeJSON(w, health)
}

// Helper methods

func (s *HTTPAPIServer) isAWSEnabled() bool {
	return s.awsService != nil
}

func (s *HTTPAPIServer) writeJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Failed to encode JSON response: %v", err)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
	}
}

func (s *HTTPAPIServer) writeJSONError(w http.ResponseWriter, message string, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	
	errorResponse := map[string]interface{}{
		"error": message,
		"status": statusCode,
	}
	
	if err := json.NewEncoder(w).Encode(errorResponse); err != nil {
		log.Printf("Failed to encode error response: %v", err)
	}
}

// handleLiveMessages returns live SLIM messages for the message log
func (s *HTTPAPIServer) handleLiveMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Mock live messages for now - you can replace with real AWS logs later
	messages := map[string]interface{}{
		"messages": []map[string]interface{}{
			{
				"timestamp": "2025-08-26T20:00:00Z",
				"from": "us-east-1",
				"to": "us-west-2",
				"customer": "Customer-A",
				"messageType": "QuestionRequest",
				"content": "Processing customer question about product availability",
				"status": "delivered",
			},
			{
				"timestamp": "2025-08-26T20:00:15Z",
				"from": "us-west-2",
				"to": "eu-west-1",
				"customer": "Customer-B",
				"messageType": "DataSync",
				"content": "Synchronizing customer data across regions",
				"status": "delivered",
			},
			{
				"timestamp": "2025-08-26T20:00:30Z",
				"from": "ap-southeast-1",
				"to": "us-east-1",
				"customer": "Customer-C",
				"messageType": "AnswerResponse",
				"content": "AI agent response: Product is available in your region",
				"status": "delivered",
			},
		},
	}
	
	s.writeJSON(w, messages)
}

// handleLogs returns real Control Plane logs
func (s *HTTPAPIServer) handleLogs(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Check if AWS service is available
	if !s.isAWSEnabled() {
		s.writeJSONError(w, "AWS integration not enabled", http.StatusServiceUnavailable)
		return
	}
	
	if s.awsService == nil {
		s.writeJSONError(w, "AWS service not available", http.StatusServiceUnavailable)
		return
	}
	
	// Get logs from AWS service
	logs := s.awsService.GetLogs()
	
	// Format for UI compatibility (similar to live-messages format)
	response := map[string]interface{}{
		"logs": logs,
		"count": len(logs),
		"timestamp": time.Now(),
	}
	
	s.writeJSON(w, response)
}

// handleRegisterNode handles agent registration requests
func (s *HTTPAPIServer) handleRegisterNode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Parse JSON request
	var req struct {
		NodeId   string `json:"node_id"`
		Endpoint string `json:"endpoint"`
		Region   string `json:"region"`
		AgentType string `json:"agent_type"`
	}
	
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.writeJSONError(w, "Invalid JSON request", http.StatusBadRequest)
		return
	}
	
	// Validate required fields
	if req.NodeId == "" {
		s.writeJSONError(w, "node_id is required", http.StatusBadRequest)
		return
	}
	
	if req.Endpoint == "" {
		s.writeJSONError(w, "endpoint is required", http.StatusBadRequest)
		return
	}
	
	// Parse host and port from endpoint
	host := req.Endpoint
	port := uint32(46358) // Default SLIM port
	
	if strings.Contains(req.Endpoint, ":") {
		parts := strings.Split(req.Endpoint, ":")
		if len(parts) == 2 {
			host = parts[0]
			if portNum, err := strconv.ParseUint(parts[1], 10, 32); err == nil {
				port = uint32(portNum)
			}
		}
	}
	
	log.Printf("📥 HTTP Agent Registration: %s (%s) from %s", req.NodeId, req.AgentType, req.Endpoint)
	
	// Save node to database through gRPC service
	if s.nbService != nil {
		ctx := context.Background()
		err := s.nbService.RegisterNodeHTTP(ctx, req.NodeId, host, port)
		if err != nil {
			log.Printf("❌ Failed to register node %s: %v", req.NodeId, err)
			s.writeJSONError(w, fmt.Sprintf("Failed to register node: %v", err), http.StatusInternalServerError)
			return
		}
		
		response := map[string]interface{}{
			"success":    true,
			"node_id":    req.NodeId,
			"endpoint":   req.Endpoint,
			"region":     req.Region,
			"host":       host,
			"port":       port,
			"timestamp":  time.Now(),
			"message":    "Node registered successfully in control plane database",
		}
		
		log.Printf("✅ Node registration successful: %s saved to database", req.NodeId)
		s.writeJSON(w, response)
		return
	}
	
	// Fallback response if no service available
	s.writeJSONError(w, "Node service not available", http.StatusServiceUnavailable)
}

// handleMessageStats returns message statistics from southbound gRPC connections
func (s *HTTPAPIServer) handleMessageStats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	
	// Get real message statistics from southbound service
	if s.sbService != nil {
		// Call the southbound service's GetMessageStatistics method
		stats := s.sbService.GetMessageStatistics()
		s.writeJSON(w, stats)
		return
	}
	
	// Fallback to placeholder data if southbound service not available
	response := map[string]interface{}{
		"nodes":          map[string]interface{}{},
		"total_messages": 0,
		"active_nodes":   0,
		"last_updated":   time.Now(),
		"source":         "fallback-no-southbound",
		"error":          "Southbound service not connected",
	}
	
	s.writeJSON(w, response)
}