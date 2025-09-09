package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

// MockDataPlane simulates a SLIM data plane server for testing integration
type MockDataPlane struct {
	agents []Agent
}

type Agent struct {
	ID       string    `json:"id"`
	Host     string    `json:"host"`
	Port     int       `json:"port"`
	Status   string    `json:"status"`
	Type     string    `json:"type"`
	LastSeen time.Time `json:"last_seen"`
}

type WorldMapResponse struct {
	Agents []WorldMapAgent `json:"agents"`
	Stats  Stats           `json:"stats"`
}

type WorldMapAgent struct {
	ID        string  `json:"id"`
	Location  string  `json:"location"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Status    string  `json:"status"`
	Type      string  `json:"type"`
}

type Stats struct {
	TotalAgents    int `json:"total_agents"`
	ActiveAgents   int `json:"active_agents"`
	InactiveAgents int `json:"inactive_agents"`
}

func main() {
	dataPlane := &MockDataPlane{
		agents: []Agent{
			{
				ID:       "cisco/default/question_agent",
				Host:     "localhost",
				Port:     46357,
				Status:   "CONNECTED",
				Type:     "question_agent",
				LastSeen: time.Now(),
			},
			{
				ID:       "cisco/default/answer_agent",
				Host:     "localhost", 
				Port:     46357,
				Status:   "CONNECTED",
				Type:     "answer_agent",
				LastSeen: time.Now(),
			},
			{
				ID:       "cisco/sf/routing_agent",
				Host:     "192.168.1.100",
				Port:     46357,
				Status:   "CONNECTED",
				Type:     "routing_agent",
				LastSeen: time.Now(),
			},
		},
	}

	r := mux.NewRouter()

	// Data plane controller API endpoints (what control plane queries)
	r.HandleFunc("/api/worldmap", dataPlane.worldMapHandler).Methods("GET")
	r.HandleFunc("/agents", dataPlane.agentsHandler).Methods("GET")
	r.HandleFunc("/nodes", dataPlane.nodesHandler).Methods("GET")
	r.HandleFunc("/status", dataPlane.statusHandler).Methods("GET")
	r.HandleFunc("/health", dataPlane.healthHandler).Methods("GET")

	// Setup CORS
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})

	handler := c.Handler(r)

	fmt.Println("🤖 Mock SLIM Data Plane starting on port 46358")
	fmt.Println("📡 Simulating real SLIM server for Control Plane integration testing")
	fmt.Printf("🔗 Control Plane can now query: http://localhost:46358/api/worldmap\n")
	fmt.Printf("📊 Available endpoints:\n")
	fmt.Printf("   - GET /api/worldmap (main endpoint Control Plane uses)\n")
	fmt.Printf("   - GET /agents (list all agents)\n")
	fmt.Printf("   - GET /nodes (list all nodes)\n")
	fmt.Printf("   - GET /status (server status)\n")
	fmt.Printf("   - GET /health (health check)\n")
	
	log.Fatal(http.ListenAndServe(":46358", handler))
}

// worldMapHandler - Main endpoint the Control Plane queries
func (m *MockDataPlane) worldMapHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("📡 Control Plane queried /api/worldmap at %s\n", time.Now().Format("15:04:05"))
	
	worldMapAgents := []WorldMapAgent{
		{
			ID:        "cisco/default/question_agent",
			Location:  "San Jose, CA",
			Latitude:  37.3382,
			Longitude: -121.8863,
			Status:    "CONNECTED",
			Type:      "question_agent",
		},
		{
			ID:        "cisco/default/answer_agent", 
			Location:  "Austin, TX",
			Latitude:  30.2672,
			Longitude: -97.7431,
			Status:    "CONNECTED",
			Type:      "answer_agent",
		},
		{
			ID:        "cisco/sf/routing_agent",
			Location:  "San Francisco, CA",
			Latitude:  37.7749,
			Longitude: -122.4194,
			Status:    "CONNECTED",
			Type:      "routing_agent",
		},
	}

	response := WorldMapResponse{
		Agents: worldMapAgents,
		Stats: Stats{
			TotalAgents:    len(worldMapAgents),
			ActiveAgents:   len(worldMapAgents),
			InactiveAgents: 0,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// agentsHandler - List all agents
func (m *MockDataPlane) agentsHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("📡 Queried /agents at %s\n", time.Now().Format("15:04:05"))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m.agents)
}

// nodesHandler - List all nodes (alias for agents)
func (m *MockDataPlane) nodesHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Printf("📡 Queried /nodes at %s\n", time.Now().Format("15:04:05"))
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(m.agents)
}

// statusHandler - Server status
func (m *MockDataPlane) statusHandler(w http.ResponseWriter, r *http.Request) {
	status := map[string]interface{}{
		"server":     "Mock SLIM Data Plane",
		"status":     "running",
		"port":       46358,
		"agents":     len(m.agents),
		"timestamp":  time.Now(),
		"uptime":     "simulated",
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(status)
}

// healthHandler - Health check
func (m *MockDataPlane) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "healthy"})
}