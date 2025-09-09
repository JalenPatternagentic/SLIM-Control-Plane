package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/ecs"
	"github.com/gorilla/mux"
	"github.com/rs/cors"
)

// WorldMapService provides ONLY AWS ECS geographical visualization
// Pure SLIM agent monitoring is handled by the control plane on port 8080
type WorldMapService struct {
	slimControlPlaneURL string
}

type AWSServiceData struct {
	ServiceName  string    `json:"service_name"`
	Region       string    `json:"region"`
	Status       string    `json:"status"`
	RunningCount int       `json:"running_count"`
	DesiredCount int       `json:"desired_count"`
	ServiceType  string    `json:"service_type"`
	LastUpdated  time.Time `json:"last_updated"`
}

type RegionData struct {
	Name           string            `json:"name"`
	Code           string            `json:"code"`
	Services       []AWSServiceData  `json:"services"`
	TotalServices  int               `json:"total_services"`
	ActiveServices int               `json:"active_services"`
	Latitude       float64           `json:"latitude"`
	Longitude      float64           `json:"longitude"`
}

type WorldMapResponse struct {
	Regions []RegionData `json:"regions"`
	Stats   struct {
		TotalRegions   int `json:"total_regions"`
		TotalServices  int `json:"total_services"`
		ActiveServices int `json:"active_services"`
	} `json:"stats"`
	LastUpdated time.Time `json:"last_updated"`
}

// AWS region coordinates for world map visualization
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
}

func main() {
	service := &WorldMapService{
		slimControlPlaneURL: getEnv("SLIM_CONTROL_PLANE_URL", "http://localhost:8080"),
	}

	r := mux.NewRouter()

	// Health check
	r.HandleFunc("/health", service.healthHandler).Methods("GET")

	// ONLY AWS geographical visualization endpoints
	r.HandleFunc("/api/worldmap", service.worldMapHandler).Methods("GET")
	r.HandleFunc("/api/aws/services", service.awsServicesHandler).Methods("GET")
	r.HandleFunc("/api/aws/regions", service.awsRegionsHandler).Methods("GET")

	// Setup CORS
	c := cors.New(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"*"},
	})

	handler := c.Handler(r)

	port := getEnv("PORT", "8081")
	fmt.Printf("🌍 AWS World Map Service starting on port %s\n", port)
	fmt.Printf("🗺️  World Map API: http://localhost:%s/api/worldmap\n", port)
	fmt.Printf("📡 SLIM Control Plane: %s\n", service.slimControlPlaneURL)
	log.Fatal(http.ListenAndServe(":"+port, handler))
}

func (s *WorldMapService) healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":      "healthy",
		"service":     "aws-worldmap",
		"version":     "1.0.0",
		"description": "AWS ECS geographical visualization service",
		"slim_integration": s.slimControlPlaneURL,
	})
}

func (s *WorldMapService) worldMapHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	log.Printf("🌍 Generating AWS world map data...")
	
	// Discover AWS ECS services across regions
	awsServices := s.discoverAWSServices()
	
	// Group services by region for world map display
	regionMap := make(map[string][]AWSServiceData)
	for _, service := range awsServices {
		regionMap[service.Region] = append(regionMap[service.Region], service)
	}

	var regions []RegionData
	totalServices := 0
	activeServices := 0

	for regionCode, regionServices := range regionMap {
		if coordinates, exists := regionCoordinates[regionCode]; exists {
			active := 0
			for _, service := range regionServices {
				if service.Status == "ACTIVE" && service.RunningCount > 0 {
					active++
				}
			}

			regionData := RegionData{
				Name:           coordinates.Name,
				Code:           regionCode,
				Services:       regionServices,
				TotalServices:  len(regionServices),
				ActiveServices: active,
				Latitude:       coordinates.Latitude,
				Longitude:      coordinates.Longitude,
			}
			regions = append(regions, regionData)
			totalServices += len(regionServices)
			activeServices += active
		}
	}

	response := WorldMapResponse{
		Regions: regions,
		Stats: struct {
			TotalRegions   int `json:"total_regions"`
			TotalServices  int `json:"total_services"`
			ActiveServices int `json:"active_services"`
		}{
			TotalRegions:   len(regions),
			TotalServices:  totalServices,
			ActiveServices: activeServices,
		},
		LastUpdated: time.Now(),
	}

	log.Printf("✅ World map generated: %d regions, %d/%d services active", 
		len(regions), activeServices, totalServices)
	
	json.NewEncoder(w).Encode(response)
}

func (s *WorldMapService) awsServicesHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	services := s.discoverAWSServices()
	response := map[string]interface{}{
		"services": services,
		"total":    len(services),
		"timestamp": time.Now(),
	}
	
	json.NewEncoder(w).Encode(response)
}

func (s *WorldMapService) awsRegionsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	
	var regions []map[string]interface{}
	for code, coord := range regionCoordinates {
		regions = append(regions, map[string]interface{}{
			"code":      code,
			"name":      coord.Name,
			"latitude":  coord.Latitude,
			"longitude": coord.Longitude,
		})
	}
	
	json.NewEncoder(w).Encode(map[string]interface{}{
		"regions": regions,
		"total":   len(regions),
	})
}

// Discover AWS ECS services across regions
func (s *WorldMapService) discoverAWSServices() []AWSServiceData {
	targetRegions := []string{"us-east-1", "us-west-2"} // Add regions as needed
	var allServices []AWSServiceData
	var wg sync.WaitGroup
	
	for _, region := range targetRegions {
		wg.Add(1)
		go func(r string) {
			defer wg.Done()
			
			log.Printf("🔍 Scanning AWS region: %s", r)
			
			sess, err := session.NewSession(&aws.Config{
				Region: aws.String(r),
			})
			if err != nil {
				log.Printf("❌ Failed to create AWS session for %s: %v", r, err)
				return
			}
			
			ecsClient := ecs.New(sess)
			services := s.discoverRegionServices(ecsClient, r)
			
			for _, service := range services {
				allServices = append(allServices, service)
			}
			
			log.Printf("✅ Found %d SLIM services in %s", len(services), r)
		}(region)
	}
	
	wg.Wait()
	return allServices
}

func (s *WorldMapService) discoverRegionServices(ecsClient *ecs.ECS, region string) []AWSServiceData {
	clusterName := "slim-agents-cluster"
	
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
		if s.isSLIMService(serviceName) {
			services = append(services, AWSServiceData{
				ServiceName:  serviceName,
				Region:       region,
				Status:       *service.Status,
				RunningCount: int(*service.RunningCount),
				DesiredCount: int(*service.DesiredCount),
				ServiceType:  s.categorizeService(serviceName),
				LastUpdated:  *service.CreatedAt,
			})
			
			log.Printf("✅ SLIM service: %s (%s) in %s", serviceName, *service.Status, region)
		}
	}
	
	return services
}

func (s *WorldMapService) isSLIMService(serviceName string) bool {
	serviceLower := strings.ToLower(serviceName)
	slimKeywords := []string{"slim", "agent", "control-plane", "answer", "question"}
	
	for _, keyword := range slimKeywords {
		if strings.Contains(serviceLower, keyword) {
			return true
		}
	}
	return false
}

func (s *WorldMapService) categorizeService(serviceName string) string {
	serviceLower := strings.ToLower(serviceName)
	
	if strings.Contains(serviceLower, "control-plane") {
		return "control-plane"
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

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
