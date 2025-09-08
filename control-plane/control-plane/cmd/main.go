package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"

	"google.golang.org/grpc"

	southboundApi "github.com/agntcy/slim/control-plane/common/proto/controller/v1"
	controlplaneApi "github.com/agntcy/slim/control-plane/common/proto/controlplane/v1"
	"github.com/agntcy/slim/control-plane/control-plane/internal/config"
	"github.com/agntcy/slim/control-plane/control-plane/internal/db"
	"github.com/agntcy/slim/control-plane/control-plane/internal/services/awsservice"
	"github.com/agntcy/slim/control-plane/control-plane/internal/services/groupservice"
	"github.com/agntcy/slim/control-plane/control-plane/internal/services/httpapi"
	"github.com/agntcy/slim/control-plane/control-plane/internal/services/nbapiservice"
	"github.com/agntcy/slim/control-plane/control-plane/internal/services/nodecontrol"
	"github.com/agntcy/slim/control-plane/control-plane/internal/services/sbapiservice"
)

func main() {
	configFile := flag.String("config", "", "configuration file")
	healthCheck := flag.Bool("health-check", false, "perform health check and exit")
	flag.Parse()
	
	// Handle health check mode
	if *healthCheck {
		log.Printf("Starting health check...")
		resp, err := http.Get("http://127.0.0.1:8080/api/health")
		if err != nil {
			log.Printf("Health check failed - connection error: %v", err)
			os.Exit(1)
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			log.Printf("Health check failed - HTTP %d", resp.StatusCode)
			os.Exit(1)
		}
		log.Printf("Health check passed - HTTP %d", resp.StatusCode)
		os.Exit(0)
	}
	
	config := config.DefaultConfig().OverrideFromFile(*configFile).OverrideFromEnv().Validate()

	var opts []grpc.ServerOption

	dbService := db.NewInMemoryDBService()
	cmdHandler := nodecontrol.DefaultNodeCommandHandler()
	nodeService := nbapiservice.NewNodeService(dbService, cmdHandler)
	routeService := nbapiservice.NewRouteService(cmdHandler)
	groupService := groupservice.NewGroupService(dbService)
	registrationService := nbapiservice.NewNodeRegistrationService(dbService, cmdHandler)

	// Initialize AWS service from environment variables
	var awsService *awsservice.AWSService
	awsRegion := os.Getenv("AWS_REGION")
	awsCluster := os.Getenv("AWS_ECS_CLUSTER_NAME")
	
	if awsRegion != "" && awsCluster != "" {
		log.Printf("Initializing AWS integration for region %s, cluster %s", awsRegion, awsCluster)
		var err error
		awsService, err = awsservice.NewAWSService(awsRegion, awsCluster)
		if err != nil {
			log.Printf("Failed to initialize AWS service: %v", err)
		} else {
			log.Printf("✅ AWS integration enabled for region %s", awsRegion)
		}
	} else {
		log.Println("AWS integration disabled - missing AWS_REGION or AWS_ECS_CLUSTER_NAME")
	}

	// Create Northbound API server (shared between gRPC and HTTP)
	cpServer := nbapiservice.NewNorthboundAPIServer(config.Northbound, nodeService, routeService, groupService)
	
	// Extend the server with AWS service if available
	if awsService != nil {
		cpServer.SetAWSService(awsService)
	}
	
	// Start gRPC Northbound service
	go func() {
		grpcServer := grpc.NewServer(opts...)
		controlplaneApi.RegisterControlPlaneServiceServer(grpcServer, cpServer)

		listeningAddress := fmt.Sprintf("%s:%s", config.Northbound.HTTPHost, config.Northbound.HTTPPort)
		lis, err := net.Listen("tcp", listeningAddress)
		if err != nil {
			log.Fatalf("failed to listen: %v", err)
		}
		fmt.Printf("Northbound API Service is listening on %s\n", lis.Addr())
		if awsService != nil {
			fmt.Printf("AWS integration active for regions: %v\n", config.AWS.Regions)
		}
		err = grpcServer.Serve(lis)
		if err != nil {
			log.Fatalf("failed to serve: %v", err)
		}
	}()

	sbGrpcServer := grpc.NewServer(opts...)
	sbAPISvc := sbapiservice.NewSBAPIService(config.Southbound, dbService, cmdHandler,
		[]nodecontrol.NodeRegistrationHandler{registrationService}, groupService)
	southboundApi.RegisterControllerServiceServer(sbGrpcServer, sbAPISvc)

	// Start HTTP API server for Web UI (connected to both northbound and southbound services)
	go func() {
		httpAPIServer := httpapi.NewHTTPAPIServer(config.Northbound, cpServer, sbAPISvc, awsService)
		log.Println("Starting HTTP API server for Web UI on port 8080...")
		log.Println("✅ HTTP API server connected to Northbound and Southbound gRPC services")
		if err := httpAPIServer.Start(); err != nil {
			log.Fatalf("Failed to start HTTP API server: %v", err)
		}
	}()

	sbListeningAddress := fmt.Sprintf("%s:%s", config.Southbound.HTTPHost, config.Southbound.HTTPPort)
	lisSB, err := net.Listen("tcp", sbListeningAddress)
	if err != nil {
		log.Fatalf("failed to listen: %v", err)
	}
	fmt.Printf("Southbound API Service is Listening on %s\n", lisSB.Addr())
	err = sbGrpcServer.Serve(lisSB)
	if err != nil {
		log.Fatalf("failed to serve: %v", err)
	}
}
