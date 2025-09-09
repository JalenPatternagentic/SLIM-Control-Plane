package nbapiservice

import (
	"context"
	"fmt"
	"time"

	controllerapi "github.com/agntcy/slim/control-plane/common/proto/controller/v1"
	controlplaneApi "github.com/agntcy/slim/control-plane/common/proto/controlplane/v1"
	"github.com/agntcy/slim/control-plane/control-plane/internal/config"
	"github.com/agntcy/slim/control-plane/control-plane/internal/db"
	"github.com/agntcy/slim/control-plane/control-plane/internal/services/groupservice"
	"github.com/agntcy/slim/control-plane/control-plane/internal/util"
)

type NorthboundAPIServer interface {
	controlplaneApi.ControlPlaneServiceServer
	SetAWSService(awsService interface{}) // Add method to set AWS service
	RegisterNodeHTTP(ctx context.Context, nodeId, host string, port uint32) error // Add HTTP registration method
	RegisterNodeHTTPEnhanced(ctx context.Context, nodeId, ciscoId, ipAddress string, endpoints []string, agentType, region, host string, port uint32) error // Enhanced registration
}

type nbAPIService struct {
	controlplaneApi.UnimplementedControlPlaneServiceServer
	config       config.APIConfig
	nodeService  *NodeService
	routeService *RouteService
	groupService *groupservice.GroupService
	awsService   interface{} // AWS service interface
}

func NewNorthboundAPIServer(
	config config.APIConfig,
	nodeService *NodeService,
	routeService *RouteService,
	groupService *groupservice.GroupService,
) NorthboundAPIServer {
	cpServer := &nbAPIService{
		config:       config,
		nodeService:  nodeService,
		routeService: routeService,
		groupService: groupService,
	}
	return cpServer
}

// SetAWSService sets the AWS service for this northbound API server
func (s *nbAPIService) SetAWSService(awsService interface{}) {
	s.awsService = awsService
}

func (s *nbAPIService) ListSubscriptions(
	ctx context.Context,
	node *controlplaneApi.Node,
) (*controllerapi.SubscriptionListResponse, error) {
	ctx = util.GetContextWithLogger(ctx, s.config.LogConfig)
	nodeEntry, err := s.nodeService.GetNodeByID(node.Id)
	if err != nil {
		return nil, fmt.Errorf("failed to get node by ID: %w", err)
	}
	return s.routeService.ListSubscriptions(ctx, nodeEntry)
}

func (s *nbAPIService) ListConnections(
	ctx context.Context,
	node *controlplaneApi.Node,
) (*controllerapi.ConnectionListResponse, error) {
	ctx = util.GetContextWithLogger(ctx, s.config.LogConfig)
	nodeEntry, err := s.nodeService.GetNodeByID(node.Id)
	if err != nil {
		return nil, fmt.Errorf("failed to get node by ID: %w", err)
	}
	return s.routeService.ListConnections(ctx, nodeEntry)
}

func (s *nbAPIService) ListNodes(
	ctx context.Context,
	nodeListRequest *controlplaneApi.NodeListRequest,
) (*controlplaneApi.NodeListResponse, error) {
	ctx = util.GetContextWithLogger(ctx, s.config.LogConfig)
	
	// Get standard nodes from node service
	response, err := s.nodeService.ListNodes(ctx, nodeListRequest)
	if err != nil {
		return nil, err
	}
	
	// If AWS service is available, extend the node list with AWS ECS services
	if s.awsService != nil {
		// Use type assertion to call the method
		if awsService, ok := s.awsService.(interface {
			ExtendNodeList(*controlplaneApi.NodeListResponse)
		}); ok {
			awsService.ExtendNodeList(response)
		}
	}
	
	return response, nil
}

func (s *nbAPIService) CreateConnection(
	ctx context.Context,
	createConnectionRequest *controlplaneApi.CreateConnectionRequest) (
	*controlplaneApi.CreateConnectionResponse, error,
) {
	ctx = util.GetContextWithLogger(ctx, s.config.LogConfig)
	nodeEntry, err := s.nodeService.GetNodeByID(createConnectionRequest.NodeId)
	if err != nil {
		return nil, fmt.Errorf("failed to get node by ID: %w", err)
	}

	err = s.routeService.CreateConnection(ctx, nodeEntry, createConnectionRequest.Connection)
	if err != nil {
		return nil, fmt.Errorf("failed to send config command to node: %w", err)
	}

	connID, err := s.nodeService.SaveConnection(nodeEntry, createConnectionRequest.Connection)
	if err != nil {
		return nil, fmt.Errorf("failed to save connection to db: %w", err)
	}
	return &controlplaneApi.CreateConnectionResponse{
		Success:      true,
		ConnectionId: connID,
	}, nil
}

func (s *nbAPIService) CreateSubscription(
	ctx context.Context,
	createSubscriptionRequest *controlplaneApi.CreateSubscriptionRequest) (
	*controlplaneApi.CreateSubscriptionResponse, error,
) {
	ctx = util.GetContextWithLogger(ctx, s.config.LogConfig)
	nodeEntry, err := s.nodeService.GetNodeByID(createSubscriptionRequest.NodeId)
	if err != nil {
		return nil, fmt.Errorf("failed to get node by ID: %w", err)
	}

	connectionID := createSubscriptionRequest.Subscription.ConnectionId
	// Instead of ID node should send endpoint as connection Id to the Node
	endpoint, err := s.nodeService.GetConnectionDetails(createSubscriptionRequest.NodeId, connectionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get connection by ID: %w", err)
	}

	createSubscriptionRequest.Subscription.ConnectionId = endpoint

	err = s.routeService.CreateSubscription(ctx, nodeEntry, createSubscriptionRequest.Subscription)
	if err != nil {
		fmt.Printf("router error: %v\n", err.Error())
		return nil, fmt.Errorf("failed to create subscription: %w", err)
	}

	// To properly save the subscription we restore the original connection ID making sure that db validation passes
	createSubscriptionRequest.Subscription.ConnectionId = connectionID
	subscriptionID, err := s.nodeService.SaveSubscription(createSubscriptionRequest.NodeId,
		createSubscriptionRequest.Subscription)
	if err != nil {
		fmt.Printf("save error: %v\n", err.Error())

		return nil, fmt.Errorf("failed to save subscription: %w", err)
	}
	response := &controlplaneApi.CreateSubscriptionResponse{
		Success:        true,
		SubscriptionId: subscriptionID,
	}
	return response, nil
}

func (s *nbAPIService) DeleteSubscription(
	ctx context.Context,
	deleteSubscriptionRequest *controlplaneApi.DeleteSubscriptionRequest) (
	*controlplaneApi.DeleteSubscriptionResponse, error,
) {
	ctx = util.GetContextWithLogger(ctx, s.config.LogConfig)
	nodeEntry, err := s.nodeService.GetNodeByID(deleteSubscriptionRequest.NodeId)
	if err != nil {
		return nil, fmt.Errorf("failed to get node by ID: %w", err)
	}

	subscription, err := s.nodeService.GetSubscription(deleteSubscriptionRequest.NodeId,
		deleteSubscriptionRequest.SubscriptionId)
	if err != nil {
		return nil, fmt.Errorf("failed to get subscription: %w", err)
	}
	connectionID := subscription.ConnectionId
	endpoint, err := s.nodeService.GetConnectionDetails(deleteSubscriptionRequest.NodeId, connectionID)
	if err != nil {
		return nil, fmt.Errorf("failed to get connectiondetails: %w", err)
	}
	subscription.ConnectionId = endpoint

	err = s.routeService.DeleteSubscription(ctx, nodeEntry, subscription)
	if err != nil {
		return nil, fmt.Errorf("failed to delete subscription: %w", err)
	}
	return &controlplaneApi.DeleteSubscriptionResponse{
		Success: true,
	}, nil
}

func (s *nbAPIService) DeregisterNode(
	context.Context,
	*controlplaneApi.Node,
) (*controlplaneApi.DeregisterNodeResponse, error) {
	return &controlplaneApi.DeregisterNodeResponse{
		Success: false,
	}, nil
}

func (s *nbAPIService) CreateChannel(
	ctx context.Context, createChannelRequest *controllerapi.CreateChannelRequest) (
	*controllerapi.CreateChannelResponse, error) {
	return s.groupService.CreateChannel(ctx, createChannelRequest)
}

func (s *nbAPIService) DeleteChannel(
	ctx context.Context, deleteChannelRequest *controllerapi.DeleteChannelRequest) (
	*controllerapi.Ack, error) {
	return s.groupService.DeleteChannel(ctx, deleteChannelRequest)
}

func (s *nbAPIService) AddParticipant(
	ctx context.Context, addParticipantRequest *controllerapi.AddParticipantRequest) (
	*controllerapi.Ack, error) {
	return s.groupService.AddParticipant(ctx, addParticipantRequest)
}

func (s *nbAPIService) DeleteParticipant(
	ctx context.Context, deleteParticipantRequest *controllerapi.DeleteParticipantRequest) (
	*controllerapi.Ack, error) {
	return s.groupService.DeleteParticipant(ctx, deleteParticipantRequest)
}

func (s *nbAPIService) ListChannels(
	ctx context.Context, listChannelsRequest *controllerapi.ListChannelsRequest) (
	*controllerapi.ListChannelsResponse, error) {
	return s.groupService.ListChannels(ctx, listChannelsRequest)
}

func (s *nbAPIService) ListParticipants(
	ctx context.Context, listParticipantsRequest *controllerapi.ListParticipantsRequest) (
	*controllerapi.ListParticipantsResponse, error) {
	return s.groupService.ListParticipants(ctx, listParticipantsRequest)
}

// AWS-specific methods (for HTTP/REST API or future gRPC extensions)

// GetAWSInfrastructure returns the current AWS infrastructure topology
func (s *nbAPIService) GetAWSInfrastructure(ctx context.Context) (interface{}, error) {
	if s.awsService == nil {
		return nil, fmt.Errorf("AWS service not available")
	}
	
	if awsService, ok := s.awsService.(interface {
		GetAWSInfrastructure() (interface{}, error)
	}); ok {
		return awsService.GetAWSInfrastructure()
	}
	
	return nil, fmt.Errorf("AWS service does not support infrastructure queries")
}

// GetWorldMapData returns data formatted for world map visualization
func (s *nbAPIService) GetWorldMapData(ctx context.Context) (interface{}, error) {
	if s.awsService == nil {
		return nil, fmt.Errorf("AWS service not available")
	}
	
	if awsService, ok := s.awsService.(interface {
		GetWorldMapData() (interface{}, error)
	}); ok {
		return awsService.GetWorldMapData()
	}
	
	return nil, fmt.Errorf("AWS service does not support world map data")
}

// GetServiceMetrics returns metrics for a specific AWS service
func (s *nbAPIService) GetServiceMetrics(ctx context.Context, serviceID string) (interface{}, error) {
	if s.awsService == nil {
		return nil, fmt.Errorf("AWS service not available")
	}
	
	if awsService, ok := s.awsService.(interface {
		GetServiceMetrics(string) (interface{}, error)
	}); ok {
		return awsService.GetServiceMetrics(serviceID)
	}
	
	return nil, fmt.Errorf("AWS service does not support metrics queries")
}

// IsAWSEnabled returns whether AWS integration is active
func (s *nbAPIService) IsAWSEnabled() bool {
	return s.awsService != nil
}

// RegisterNodeHTTP registers a node through HTTP API by saving directly to database
func (s *nbAPIService) RegisterNodeHTTP(ctx context.Context, nodeId, host string, port uint32) error {
	ctx = util.GetContextWithLogger(ctx, s.config.LogConfig)
	
	// Create node entry for database
	node := db.Node{
		ID:   nodeId,
		Host: host,
		Port: port,
	}
	
	// Save node to database through node service
	_, err := s.nodeService.dbService.SaveNode(node)
	if err != nil {
		return fmt.Errorf("failed to save node to database: %w", err)
	}
	
	return nil
}

// RegisterNodeHTTPEnhanced registers an enhanced node with Cisco ID, IP, endpoints through HTTP API
func (s *nbAPIService) RegisterNodeHTTPEnhanced(ctx context.Context, nodeId, ciscoId, ipAddress string, endpoints []string, agentType, region, host string, port uint32) error {
	ctx = util.GetContextWithLogger(ctx, s.config.LogConfig)
	
	// Create enhanced node entry for database
	node := db.Node{
		ID:           nodeId,
		Host:         host,
		Port:         port,
		CiscoID:      ciscoId,
		IPAddress:    ipAddress,
		Endpoints:    endpoints,
		AgentType:    agentType,
		Region:       region,
		Status:       "CONNECTED",
		RegisteredAt: time.Now().Unix(),
	}
	
	// Save enhanced node to database through node service
	_, err := s.nodeService.dbService.SaveNode(node)
	if err != nil {
		return fmt.Errorf("failed to save enhanced node to database: %w", err)
	}
	
	return nil
}
