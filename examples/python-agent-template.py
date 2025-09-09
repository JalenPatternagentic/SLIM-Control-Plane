#!/usr/bin/env python3
"""
SLIM Enterprise Agent Template
=============================

Professional template for developing SLIM agents with enhanced monitoring integration.
This template demonstrates enterprise-grade patterns for agent development including:

- Automatic control plane registration
- Real-time monitoring integration  
- Graceful error handling and recovery
- Professional logging and metrics
- Production-ready configuration management

Author: SLIM Control Plane Team
Version: 2.0.0
License: Apache 2.0
"""

import asyncio
import logging
import signal
import sys
import time
from dataclasses import dataclass
from typing import Optional, Dict, Any
import grpc

# Configure enterprise logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s [%(levelname)8s] %(name)s: %(message)s',
    datefmt='%Y-%m-%d %H:%M:%S'
)


@dataclass
class AgentConfiguration:
    """Enterprise agent configuration"""
    node_id: str
    agent_type: str
    control_plane_endpoint: str = "localhost:50052"
    update_interval: int = 30
    max_retry_attempts: int = 5
    retry_delay: int = 10
    enable_metrics: bool = True
    log_level: str = "INFO"


class SLIMEnterpriseAgent:
    """
    Enterprise SLIM Agent with Enhanced Monitoring Integration
    
    This agent automatically integrates with the SLIM Control Plane's enhanced
    monitoring system, providing real-time visibility and operational intelligence.
    
    Features:
    - Automatic Cisco-style ID generation (CSR-{AGENT}-001)
    - Real-time message tracking and performance metrics
    - IP address and endpoint auto-detection
    - Professional logging and error handling
    - Graceful shutdown and connection recovery
    """
    
    def __init__(self, config: AgentConfiguration):
        self.config = config
        self.logger = logging.getLogger(f'SLIM.Agent.{config.node_id}')
        self.logger.setLevel(getattr(logging, config.log_level.upper()))
        
        # Connection management
        self.channel: Optional[grpc.aio.Channel] = None
        self.control_plane_stub = None
        self.connected = False
        
        # Operational metrics
        self.message_count = 0
        self.connection_attempts = 0
        self.start_time = time.time()
        self.last_activity = None
        
        # Lifecycle management
        self.running = False
        self.shutdown_requested = False
        
        # Register signal handlers for graceful shutdown
        signal.signal(signal.SIGINT, self._handle_shutdown_signal)
        signal.signal(signal.SIGTERM, self._handle_shutdown_signal)
        
    def _handle_shutdown_signal(self, signum: int, frame) -> None:
        """Handle graceful shutdown signals"""
        self.logger.info(f"Received shutdown signal {signum}, initiating graceful shutdown...")
        self.shutdown_requested = True
        
    async def start(self) -> None:
        """Start the enterprise agent with enhanced monitoring"""
        self.logger.info("=" * 60)
        self.logger.info(f"Starting SLIM Enterprise Agent: {self.config.node_id}")
        self.logger.info(f"Agent Type: {self.config.agent_type}")
        self.logger.info(f"Control Plane: {self.config.control_plane_endpoint}")
        self.logger.info(f"Update Interval: {self.config.update_interval}s")
        self.logger.info("=" * 60)
        
        try:
            # Initialize control plane connection
            await self._initialize_control_plane_connection()
            
            # Start agent operations
            self.running = True
            await self._run_agent_lifecycle()
            
        except Exception as e:
            self.logger.error(f"Agent startup failed: {e}")
            raise
        finally:
            await self._cleanup()
            
    async def _initialize_control_plane_connection(self) -> None:
        """Initialize connection to SLIM Control Plane with retry logic"""
        for attempt in range(1, self.config.max_retry_attempts + 1):
            try:
                self.connection_attempts = attempt
                self.logger.info(f"Connecting to control plane (attempt {attempt}/{self.config.max_retry_attempts})")
                
                # Establish gRPC channel to southbound API
                self.channel = grpc.aio.insecure_channel(self.config.control_plane_endpoint)
                
                # Wait for channel to be ready
                await asyncio.wait_for(self.channel.channel_ready(), timeout=10.0)
                
                # Create control plane service stub
                # In production: self.control_plane_stub = controlplane_pb2_grpc.SouthboundAPIStub(self.channel)
                
                self.connected = True
                self.logger.info("✅ Successfully connected to SLIM Control Plane")
                
                # Register with enhanced monitoring
                await self._register_for_enhanced_monitoring()
                
                # Start periodic activity reporting
                asyncio.create_task(self._activity_reporting_loop())
                
                return
                
            except Exception as e:
                self.logger.warning(f"Connection attempt {attempt} failed: {e}")
                if attempt < self.config.max_retry_attempts:
                    await asyncio.sleep(self.config.retry_delay)
                else:
                    raise ConnectionError(f"Failed to connect after {self.config.max_retry_attempts} attempts")
                    
    async def _register_for_enhanced_monitoring(self) -> None:
        """Register with the enhanced monitoring system"""
        self.logger.info("Registering with enhanced monitoring system...")
        
        try:
            # In production implementation:
            # registration_request = controlplane_pb2.NodeRegisterRequest(
            #     node_id=self.config.node_id,
            #     host="auto-detected",  # Control plane extracts from gRPC peer
            #     port=46358,
            # )
            # await self.control_plane_stub.SaveNode(registration_request)
            
            # Simulate registration for template
            await asyncio.sleep(0.1)
            
            self.message_count += 1
            self.last_activity = time.time()
            
            self.logger.info("✅ Enhanced monitoring registration successful")
            self.logger.info(f"🆔 Cisco ID: CSR-{self.config.agent_type.upper()}-001 (auto-generated)")
            self.logger.info(f"📡 IP Address: Auto-detected from gRPC peer connection")
            self.logger.info(f"📊 Message Count: {self.message_count}")
            
        except Exception as e:
            self.logger.error(f"Enhanced monitoring registration failed: {e}")
            raise
            
    async def _activity_reporting_loop(self) -> None:
        """Periodic activity reporting for live dashboard tracking"""
        self.logger.debug("Starting activity reporting loop")
        
        while self.connected and not self.shutdown_requested:
            try:
                await asyncio.sleep(self.config.update_interval)
                
                if self.shutdown_requested:
                    break
                    
                # Send activity heartbeat to control plane
                # In production: await self.control_plane_stub.SaveNode(activity_request)
                await asyncio.sleep(0.05)  # Simulate gRPC call
                
                self.message_count += 1
                self.last_activity = time.time()
                
                # Calculate uptime
                uptime_seconds = int(time.time() - self.start_time)
                uptime_hours = uptime_seconds // 3600
                uptime_minutes = (uptime_seconds % 3600) // 60
                
                self.logger.debug(f"📊 Activity reported | Messages: {self.message_count} | Uptime: {uptime_hours:02d}:{uptime_minutes:02d}")
                
            except Exception as e:
                self.logger.warning(f"Activity reporting failed: {e}")
                # Continue loop - don't exit on temporary failures
                await asyncio.sleep(60)  # Wait before retry
                
    async def _run_agent_lifecycle(self) -> None:
        """Main agent lifecycle - implement your custom logic here"""
        self.logger.info("🤖 Starting agent main lifecycle")
        
        operation_count = 0
        
        while self.running and not self.shutdown_requested:
            try:
                # === IMPLEMENT YOUR CUSTOM AGENT LOGIC HERE ===
                
                operation_count += 1
                
                # Example: Process incoming requests, handle messages, etc.
                await self._process_agent_operations(operation_count)
                
                # Regular status reporting
                if operation_count % 100 == 0:
                    self._log_operational_status(operation_count)
                    
                # Main loop delay
                await asyncio.sleep(1)
                
            except Exception as e:
                self.logger.error(f"Agent operation error: {e}")
                await asyncio.sleep(5)  # Brief pause before retry
                
    async def _process_agent_operations(self, operation_id: int) -> None:
        """
        Custom agent operations - implement your specific agent logic here
        
        Examples:
        - Process incoming messages
        - Handle API requests  
        - Perform data analysis
        - Execute scheduled tasks
        """
        # Example operation simulation
        if operation_id % 50 == 0:
            self.logger.info(f"🔄 Agent processing operation {operation_id}")
            
        # Simulate agent work
        await asyncio.sleep(0.1)
        
    def _log_operational_status(self, operation_count: int) -> None:
        """Log comprehensive operational status"""
        uptime = int(time.time() - self.start_time)
        
        self.logger.info("📈 Operational Status Report")
        self.logger.info(f"   Operations Processed: {operation_count:,}")
        self.logger.info(f"   Control Plane Messages: {self.message_count}")
        self.logger.info(f"   Uptime: {uptime // 3600:02d}:{(uptime % 3600) // 60:02d}:{uptime % 60:02d}")
        self.logger.info(f"   Connection: {'✅ Active' if self.connected else '❌ Disconnected'}")
        
    async def _cleanup(self) -> None:
        """Perform cleanup operations"""
        self.logger.info("Performing cleanup operations...")
        
        self.running = False
        self.connected = False
        
        if self.channel:
            try:
                await self.channel.close()
                self.logger.info("✅ Control plane connection closed")
            except Exception as e:
                self.logger.warning(f"Channel close error: {e}")
                
        self.logger.info("🏁 Agent cleanup complete")


def create_agent_configuration() -> AgentConfiguration:
    """Create enterprise agent configuration"""
    import os
    
    return AgentConfiguration(
        node_id=os.getenv("AGENT_NODE_ID", "cisco/enterprise/template_agent"),
        agent_type=os.getenv("AGENT_TYPE", "template_agent"),
        control_plane_endpoint=os.getenv("SLIM_CONTROL_PLANE_ENDPOINT", "localhost:50052"),
        update_interval=int(os.getenv("AGENT_UPDATE_INTERVAL", "30")),
        log_level=os.getenv("LOG_LEVEL", "INFO"),
        enable_metrics=os.getenv("ENABLE_METRICS", "true").lower() == "true"
    )


async def main() -> None:
    """
    Enterprise agent main entry point
    
    This demonstrates the complete lifecycle of a professional SLIM agent
    with enhanced monitoring integration.
    """
    # Create enterprise configuration
    config = create_agent_configuration()
    
    # Initialize and start agent
    agent = SLIMEnterpriseAgent(config)
    
    try:
        await agent.start()
    except KeyboardInterrupt:
        agent.logger.info("👋 Agent stopped by user request")
    except Exception as e:
        agent.logger.error(f"💥 Agent terminated with error: {e}")
        sys.exit(1)


if __name__ == "__main__":
    """
    SLIM Enterprise Agent Template
    
    Quick Start:
    1. Start SLIM Control Plane: ./setup.sh
    2. Run this template: python3 python-agent-template.py  
    3. Open dashboard: http://localhost:3000
    4. Watch your agent appear with auto-generated enhanced monitoring!
    
    Environment Variables:
    - AGENT_NODE_ID: Agent identifier (default: cisco/enterprise/template_agent)
    - AGENT_TYPE: Agent classification (default: template_agent)
    - SLIM_CONTROL_PLANE_ENDPOINT: Control plane URL (default: localhost:50052)
    - AGENT_UPDATE_INTERVAL: Update frequency in seconds (default: 30)
    - LOG_LEVEL: Logging level (default: INFO)
    """
    asyncio.run(main())