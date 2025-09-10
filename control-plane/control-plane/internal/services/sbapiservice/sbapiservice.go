package sbapiservice

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/rs/zerolog"
	"google.golang.org/grpc/peer"

	controllerapi "github.com/agntcy/slim/control-plane/common/proto/controller/v1"
	"github.com/agntcy/slim/control-plane/control-plane/internal/config"
	"github.com/agntcy/slim/control-plane/control-plane/internal/db"
	"github.com/agntcy/slim/control-plane/control-plane/internal/services/groupservice"
	"github.com/agntcy/slim/control-plane/control-plane/internal/services/nodecontrol"
	"github.com/agntcy/slim/control-plane/control-plane/internal/util"
)

type SouthboundAPIServer interface {
	controllerapi.ControllerServiceServer
	GetMessageStatistics() map[string]interface{}
}

type sbAPIService struct {
	config config.APIConfig
	controllerapi.UnimplementedControllerServiceServer
	dbService                 db.DataAccess
	nodeCommandHandler        nodecontrol.NodeCommandHandler
	nodeRegistrationListeners []nodecontrol.NodeRegistrationHandler
	groupservice              *groupservice.GroupService
	// Real message statistics tracking (actual communication)
	messageCounters    map[string]int
	activityTimestamps map[string]time.Time
	// Separate CPU monitoring tracking
	cpuUsageData      map[string]float64
	cpuTimestamps     map[string]time.Time
	counterMutex      sync.RWMutex
}

func NewSBAPIService(
	config config.APIConfig,
	dbService db.DataAccess,
	cmdHandler nodecontrol.NodeCommandHandler,
	nodeRegistrationListeners []nodecontrol.NodeRegistrationHandler,
	groupservice *groupservice.GroupService,
) SouthboundAPIServer {
	return &sbAPIService{
		config:                    config,
		dbService:                 dbService,
		nodeCommandHandler:        cmdHandler,
		nodeRegistrationListeners: nodeRegistrationListeners,
		groupservice:              groupservice,
		// Initialize real message tracking (actual communication)
		messageCounters:    make(map[string]int),
		activityTimestamps: make(map[string]time.Time),
		// Initialize CPU monitoring tracking (separate from messages)
		cpuUsageData:      make(map[string]float64),
		cpuTimestamps:     make(map[string]time.Time),
	}
}

func (s *sbAPIService) OpenControlChannel(stream controllerapi.ControllerService_OpenControlChannelServer) error {
	ctx := util.GetContextWithLogger(context.Background(), s.config.LogConfig)
	zlog := zerolog.Ctx(ctx)

	// Acknowledge the connection
	messageID := uuid.NewString()
	msg := &controllerapi.ControlMessage{
		MessageId: messageID,
		Payload: &controllerapi.ControlMessage_Ack{
			Ack: &controllerapi.Ack{
				Success: true,
			},
		},
	}
	err := stream.Send(msg)
	if err != nil {
		zlog.Error().Msgf("Error sending message: %v", err)
		return err
	}

	// if no register request received within a certain time, close the stream
	recvTimeout := 15 * time.Second // assume this is a time.Duration field in your config
	recvCtx, cancel := context.WithTimeout(ctx, recvTimeout)
	defer cancel()

	msgCh := make(chan *controllerapi.ControlMessage, 1)
	errCh := make(chan error, 1)

	go func() {
		rmsg, rerr := stream.Recv()
		if err != nil {
			errCh <- rerr
			return
		}
		msgCh <- rmsg
	}()

	select {
	case <-recvCtx.Done():
		zlog.Error().Msgf("Timeout waiting for register node request")
		return recvCtx.Err()
	case rerr := <-errCh:
		zlog.Error().Msgf("Error receiving message: %v", err)
		return rerr
	case m := <-msgCh:
		msg = m
	}

	registeredNodeID := ""

	// Check for ControlMessage_RegisterNodeRequest
	if regReq, ok := msg.Payload.(*controllerapi.ControlMessage_RegisterNodeRequest); ok {
		registeredNodeID = regReq.RegisterNodeRequest.NodeId
		zlog.Info().Msgf("Registering node with ID: %v", registeredNodeID)
		
		// Initialize real message counters for this node
		s.counterMutex.Lock()
		s.messageCounters[registeredNodeID] = 1 // Registration is first message
		s.activityTimestamps[registeredNodeID] = time.Now()
		s.counterMutex.Unlock()
		
		// Extract connection information from gRPC context
		peer, ok := peer.FromContext(stream.Context())
		peerAddr := "unknown"
		if ok {
			peerAddr = peer.Addr.String()
		}
		
		// Parse IP address from peer address (remove port)
		ipAddress := peerAddr
		if strings.Contains(peerAddr, ":") {
			ipAddress = strings.Split(peerAddr, ":")[0]
		}
		
		// Generate Cisco ID from node pattern
		ciscoID := s.generateCiscoID(registeredNodeID)
		
		// Determine agent type from node ID
		agentType := s.extractAgentType(registeredNodeID)
		
		// Create enhanced node with connection information
		_, err = s.dbService.SaveNode(db.Node{
			ID:           registeredNodeID,
			CiscoID:      ciscoID,
			IPAddress:    ipAddress,
			Endpoints:    []string{fmt.Sprintf("grpc://%s:50052", ipAddress)},
			AgentType:    agentType,
			Region:       "auto-detected",
			Status:       "CONNECTED",
			RegisteredAt: time.Now().Unix(),
		})
		if err != nil {
			zlog.Error().Msgf("Error saving node: %v", err)
			return err
		}
		s.nodeCommandHandler.AddStream(registeredNodeID, stream)
		s.nodeCommandHandler.UpdateConnectionStatus(registeredNodeID, nodecontrol.NodeStatusConnected)

		// Acknowledge the registration
		ackMsg := &controllerapi.ControlMessage{
			MessageId: uuid.NewString(),
			Payload: &controllerapi.ControlMessage_Ack{
				Ack: &controllerapi.Ack{
					Success:  true,
					Messages: []string{"Node registered successfully"},
				},
			},
		}
		_ = stream.Send(ackMsg)

		// call all registered listeners in a goroutine
		go func() {
			for _, listener := range s.nodeRegistrationListeners {
				if err := listener.NodeRegistered(ctx, registeredNodeID); err != nil {
					zlog.Error().Msgf("Error in node registration listener: %v", err)
				}
			}
		}()
	}

	if registeredNodeID == "" {
		zlog.Info().Msgf("No register node request received, closing stream.")
		return nil
	}

	return s.handleNodeMessages(stream, zlog, registeredNodeID)
}

func (s *sbAPIService) handleNodeMessages(stream controllerapi.ControllerService_OpenControlChannelServer,
	zlog *zerolog.Logger, registeredNodeID string) error {
	for {
		msg, err := stream.Recv()
		if err != nil {
			zlog.Error().Msgf("Stream connection failed for node %s: %v", registeredNodeID, err)

			// Update the node status to not connected
			s.nodeCommandHandler.UpdateConnectionStatus(registeredNodeID, nodecontrol.NodeStatusNotConnected)
			zlog.Error().Msgf("Node %s status set to: %v", registeredNodeID, nodecontrol.NodeStatusNotConnected)

			err := s.nodeCommandHandler.RemoveStream(registeredNodeID)
			if err != nil {
				zlog.Error().Msgf("Error removing stream for node %s: %v", registeredNodeID, err)
			}

			return err
		}
		
		// Check if this is a CPU monitoring message vs actual communication
		isCPUMonitoring := false
		if ackPayload, ok := msg.Payload.(*controllerapi.ControlMessage_Ack); ok {
			if ackPayload.Ack != nil && len(ackPayload.Ack.Messages) > 0 {
				// Check if any message contains CPU usage indicator
				for _, message := range ackPayload.Ack.Messages {
					if strings.Contains(message, "CPU usage:") || strings.Contains(message, "active -") {
						isCPUMonitoring = true
						// Extract CPU usage from message
						if strings.Contains(message, "CPU usage:") {
							// Parse "CPU usage: X.X%" format
							parts := strings.Split(message, "CPU usage: ")
							if len(parts) > 1 {
								cpuStr := strings.TrimSuffix(parts[1], "%")
								if cpuVal, err := strconv.ParseFloat(cpuStr, 64); err == nil {
									s.counterMutex.Lock()
									s.cpuUsageData[registeredNodeID] = cpuVal
									s.cpuTimestamps[registeredNodeID] = time.Now()
									s.counterMutex.Unlock()
								}
							}
						}
						break
					}
				}
			}
		}
		
		// Only increment message counter for actual communication (not CPU monitoring)
		if !isCPUMonitoring {
			s.counterMutex.Lock()
			s.messageCounters[registeredNodeID]++
			s.activityTimestamps[registeredNodeID] = time.Now()
			s.counterMutex.Unlock()
		}
		
		switch payload := msg.Payload.(type) {
		case *controllerapi.ControlMessage_DeregisterNodeRequest:
			// Handle deregistration logic
			if payload.DeregisterNodeRequest.Node != nil {
				nodeID := payload.DeregisterNodeRequest.Node.Id
				zlog.Info().Msgf("Deregister node with ID: %v", nodeID)
				// Update the node status to not connected
				s.nodeCommandHandler.UpdateConnectionStatus(nodeID, nodecontrol.NodeStatusNotConnected)

				err := s.nodeCommandHandler.RemoveStream(nodeID)
				if err != nil {
					zlog.Error().Msgf("Error removing stream for node %s: %v", nodeID, err)
				}

				if err = s.nodeCommandHandler.SendMessage(nodeID, &controllerapi.ControlMessage{
					MessageId: uuid.NewString(),
					Payload: &controllerapi.ControlMessage_DeregisterNodeResponse{
						DeregisterNodeResponse: &controllerapi.DeregisterNodeResponse{
							Success: true,
						},
					},
				}); err != nil {
					zlog.Error().Msgf("Error sending DeregisterNodeResponse to node %s: %v", nodeID, err)
				}
				return nil
			}
			continue
		case *controllerapi.ControlMessage_Ack:
			zlog.Debug().Msgf("Received ACK for message ID: %s, Success: %t", msg.MessageId, payload.Ack.Success)
			s.nodeCommandHandler.ResponseReceived(registeredNodeID, msg)
			continue
		case *controllerapi.ControlMessage_ConnectionListResponse:
			zlog.Debug().Msgf(
				"Received ConnectionListResponse for node %s: %v",
				registeredNodeID, payload.ConnectionListResponse,
			)
			s.nodeCommandHandler.ResponseReceived(registeredNodeID, msg)
		case *controllerapi.ControlMessage_SubscriptionListResponse:
			zlog.Debug().Msgf(
				"Received SubscriptionListResponse for node %s: %v",
				registeredNodeID, payload.SubscriptionListResponse)
			s.nodeCommandHandler.ResponseReceived(registeredNodeID, msg)

		case *controllerapi.ControlMessage_CreateChannelRequest:
			zlog.Debug().Msgf(
				"Received CreateChannelRequest for node %s: %v", registeredNodeID, payload.CreateChannelRequest,
			)
			resp, err := s.groupservice.CreateChannel(
				util.GetContextWithLogger(context.Background(), s.config.LogConfig),
				payload.CreateChannelRequest,
			)
			if err != nil {
				zlog.Error().Msgf("Error creating channel: %v", err)
				return err
			}
			ackMsg := &controllerapi.ControlMessage{
				MessageId: uuid.NewString(),
				Payload: &controllerapi.ControlMessage_CreateChannelResponse{
					CreateChannelResponse: resp,
				},
			}
			if err := s.nodeCommandHandler.SendMessage(registeredNodeID, ackMsg); err != nil {
				zlog.Error().Msgf("Error sending CreateChannelResponse to node %s: %v", registeredNodeID, err)
				return err
			}
			zlog.Info().Msgf("Channel created successfully for node %s: %s", registeredNodeID, resp.ChannelId)

		case *controllerapi.ControlMessage_DeleteChannelRequest:
			zlog.Debug().Msgf(
				"Received DeleteChannelRequest for node %s: %v", registeredNodeID, payload.DeleteChannelRequest,
			)
			resp, err := s.groupservice.DeleteChannel(
				util.GetContextWithLogger(context.Background(), s.config.LogConfig),
				payload.DeleteChannelRequest,
			)
			if err != nil {
				zlog.Error().Msgf("Error deleting channel: %v", err)
				return err
			}
			ackMsg := &controllerapi.ControlMessage{
				MessageId: uuid.NewString(),
				Payload: &controllerapi.ControlMessage_Ack{
					Ack: &controllerapi.Ack{
						Success:           resp.Success,
						OriginalMessageId: msg.MessageId,
					},
				},
			}
			if err := s.nodeCommandHandler.SendMessage(registeredNodeID, ackMsg); err != nil {
				zlog.Error().Msgf("Error sending DeleteChannelResponse to node %s: %v", registeredNodeID, err)
				return err
			}
			zlog.Info().Msgf("Channel deleted successfully for node %s", registeredNodeID)

		case *controllerapi.ControlMessage_AddParticipantRequest:
			zlog.Debug().Msgf(
				"Received AddParticipantRequest for node %s: %v", registeredNodeID, payload.AddParticipantRequest,
			)
			resp, err := s.groupservice.AddParticipant(
				util.GetContextWithLogger(context.Background(), s.config.LogConfig),
				payload.AddParticipantRequest,
			)
			if err != nil {
				zlog.Error().Msgf("Error adding participant: %v", err)
				return err
			}
			ackMsg := &controllerapi.ControlMessage{
				MessageId: uuid.NewString(),
				Payload: &controllerapi.ControlMessage_Ack{
					Ack: &controllerapi.Ack{
						Success:           resp.Success,
						OriginalMessageId: msg.MessageId,
					},
				},
			}
			if err := s.nodeCommandHandler.SendMessage(registeredNodeID, ackMsg); err != nil {
				zlog.Error().Msgf("Error sending AddParticipantResponse to node %s: %v", registeredNodeID, err)
				return err
			}
			zlog.Info().Msgf(
				"Participant added successfully for node %s: %s", registeredNodeID, payload.AddParticipantRequest.ParticipantId)

		case *controllerapi.ControlMessage_DeleteParticipantRequest:
			zlog.Debug().Msgf(
				"Received DeleteParticipantRequest for node %s: %v", registeredNodeID, payload.DeleteParticipantRequest,
			)
			resp, err := s.groupservice.DeleteParticipant(
				util.GetContextWithLogger(context.Background(), s.config.LogConfig),
				payload.DeleteParticipantRequest,
			)
			if err != nil {
				zlog.Error().Msgf("Error deleting participant: %v", err)
				return err
			}
			ackMsg := &controllerapi.ControlMessage{
				MessageId: uuid.NewString(),
				Payload: &controllerapi.ControlMessage_Ack{
					Ack: &controllerapi.Ack{
						Success:           resp.Success,
						OriginalMessageId: msg.MessageId,
					},
				},
			}
			if err := s.nodeCommandHandler.SendMessage(registeredNodeID, ackMsg); err != nil {
				zlog.Error().Msgf("Error sending DeleteParticipantResponse to node %s: %v", registeredNodeID, err)
				return err
			}
			zlog.Info().Msgf(
				"Participant deleted successfully for node %s: %s",
				registeredNodeID,
				payload.DeleteParticipantRequest.ParticipantId,
			)

		case *controllerapi.ControlMessage_ListChannelRequest:
			zlog.Debug().Msgf(
				"Received ListChannelRequest for node %s: %v", registeredNodeID, payload.ListChannelRequest,
			)
			resp, err := s.groupservice.ListChannels(
				util.GetContextWithLogger(context.Background(), s.config.LogConfig),
				payload.ListChannelRequest,
			)
			if err != nil {
				zlog.Error().Msgf("Error listing channels: %v", err)
				return err
			}
			ackMsg := &controllerapi.ControlMessage{
				MessageId: uuid.NewString(),
				Payload: &controllerapi.ControlMessage_ListChannelResponse{
					ListChannelResponse: resp,
				},
			}
			if err := s.nodeCommandHandler.SendMessage(registeredNodeID, ackMsg); err != nil {
				zlog.Error().Msgf("Error sending ListChannelResponse to node %s: %v", registeredNodeID, err)
				return err
			}
			zlog.Info().Msgf("Channels listed successfully for node %s", registeredNodeID)

		case *controllerapi.ControlMessage_ListParticipantsRequest:
			zlog.Debug().Msgf(
				"Received ListParticipantsRequest for node %s: %v", registeredNodeID, payload.ListParticipantsRequest,
			)
			resp, err := s.groupservice.ListParticipants(
				util.GetContextWithLogger(context.Background(), s.config.LogConfig),
				payload.ListParticipantsRequest,
			)
			if err != nil {
				zlog.Error().Msgf("Error listing participants: %v", err)
				return err
			}
			ackMsg := &controllerapi.ControlMessage{
				MessageId: uuid.NewString(),
				Payload: &controllerapi.ControlMessage_ListParticipantsResponse{
					ListParticipantsResponse: resp,
				},
			}
			if err := s.nodeCommandHandler.SendMessage(registeredNodeID, ackMsg); err != nil {
				zlog.Error().Msgf("Error sending ListParticipantsResponse to node %s: %v", registeredNodeID, err)
				return err
			}
			zlog.Info().Msgf("Participants listed successfully for node %s", registeredNodeID)

		default:
			zlog.Debug().Msgf(
				"Invalid payload received from node %s: %s : %v",
				registeredNodeID, msg.MessageId, msg.Payload,
			)
		}
	}
}

// generateCiscoID generates a Cisco-style ID from node ID
func (s *sbAPIService) generateCiscoID(nodeID string) string {
	// Extract agent name from node ID (org/namespace/agent)
	parts := strings.Split(nodeID, "/")
	if len(parts) >= 3 {
		agentName := strings.ToUpper(parts[2])
		return fmt.Sprintf("CSR-%s-001", agentName)
	}
	return fmt.Sprintf("CSR-AGENT-001")
}

// extractAgentType determines agent type from node ID
func (s *sbAPIService) extractAgentType(nodeID string) string {
	if strings.Contains(nodeID, "question") {
		return "question_agent"
	} else if strings.Contains(nodeID, "answer") {
		return "answer_agent"
	} else if strings.Contains(nodeID, "test") {
		return "test_agent"
	}
	return "slim_node"
}

// GetMessageStatistics returns real message statistics from gRPC southbound connections
func (s *sbAPIService) GetMessageStatistics() map[string]interface{} {
	s.counterMutex.RLock()
	defer s.counterMutex.RUnlock()
	
	nodeStats := make(map[string]interface{})
	totalMessages := 0
	activeNodes := 0
	
	for nodeID, messageCount := range s.messageCounters {
		lastActivity := s.activityTimestamps[nodeID]
		
		// Get CPU data for this node
		cpuUsage := s.cpuUsageData[nodeID]
		cpuTimestamp := s.cpuTimestamps[nodeID]
		
		// Consider node active if it had activity in the last 30 seconds
		isActive := time.Since(lastActivity) < 30*time.Second
		
		// Also consider CPU monitoring for activity (but don't count CPU as messages)
		if time.Since(cpuTimestamp) < 30*time.Second {
			isActive = true
		}
		
		if isActive {
			activeNodes++
		}
		
		nodeStats[nodeID] = map[string]interface{}{
			"node_id":         nodeID,
			"message_count":   messageCount,           // Only actual communication messages
			"last_activity":   lastActivity.Format(time.RFC3339),
			"active":          isActive,
			"cpu_usage":       cpuUsage,              // Separate CPU monitoring data
			"cpu_last_update": cpuTimestamp.Format(time.RFC3339),
		}
		totalMessages += messageCount
	}
	
	return map[string]interface{}{
		"nodes":          nodeStats,
		"total_messages": totalMessages,  // Only actual communication, no CPU reports
		"active_nodes":   activeNodes,
		"last_updated":   time.Now(),
		"source":         "southbound-grpc-real",
	}
}
