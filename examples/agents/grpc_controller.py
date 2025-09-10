#!/usr/bin/env python3
"""
gRPC Controller for SLIM Southbound Interface
Handles bidirectional streaming communication with control plane port 50052
"""

import asyncio
import grpc
import uuid
from controller.v1 import controller_pb2, controller_pb2_grpc

class SLIMControllerClient:
    def __init__(self, control_plane_host='localhost', control_plane_port=50052):
        self.control_plane_host = control_plane_host
        self.control_plane_port = control_plane_port
        self.channel = None
        self.stub = None
        self.stream = None
        self.is_connected = False
        
    async def connect(self):
        """Connect to the southbound gRPC service"""
        try:
            # Create gRPC channel
            self.channel = grpc.aio.insecure_channel(f'{self.control_plane_host}:{self.control_plane_port}')
            self.stub = controller_pb2_grpc.ControllerServiceStub(self.channel)
            
            print(f"🔗 gRPC Controller: Connecting to {self.control_plane_host}:{self.control_plane_port}")
            
            # Test connection with timeout
            await asyncio.wait_for(self.channel.channel_ready(), timeout=10.0)
            self.is_connected = True
            print(f"✅ gRPC Controller: Connected to southbound service")
            return True
            
        except asyncio.TimeoutError:
            print(f"❌ gRPC Controller: Connection timeout to {self.control_plane_host}:{self.control_plane_port}")
            return False
        except Exception as e:
            print(f"❌ gRPC Controller: Connection failed: {e}")
            return False
    
    async def open_control_channel(self, node_id):
        """Open bidirectional control channel for message monitoring"""
        if not self.is_connected:
            if not await self.connect():
                return False
                
        try:
            print(f"🌊 gRPC Controller: Opening control channel for node {node_id}")
            
            # Create bidirectional stream
            self.stream = self.stub.OpenControlChannel()
            
            # Send initial RegisterNodeRequest
            await self.register_node(node_id)
            
            # Start listening for responses
            asyncio.create_task(self._listen_for_responses())
            
            print(f"✅ gRPC Controller: Control channel opened for {node_id}")
            return True
            
        except Exception as e:
            print(f"❌ gRPC Controller: Failed to open control channel: {e}")
            return False
    
    async def register_node(self, node_id):
        """Send RegisterNodeRequest to control plane"""
        try:
            # Create RegisterNodeRequest
            register_request = controller_pb2.RegisterNodeRequest(nodeId=node_id)
            
            # Wrap in ControlMessage
            control_message = controller_pb2.ControlMessage(
                message_id=str(uuid.uuid4()),
                register_node_request=register_request
            )
            
            # Send to stream
            await self.stream.write(control_message)
            print(f"📤 gRPC Controller: Sent RegisterNodeRequest for {node_id}")
            
        except Exception as e:
            print(f"❌ gRPC Controller: Failed to register node: {e}")
    
    async def send_message_stats(self, node_id, message_count=None, bytes_sent=None, bytes_received=None, cpu_usage=None):
        """Send message statistics to control plane"""
        if not self.stream:
            return False
            
        try:
            # Include CPU usage in activity message
            messages = [f"Node {node_id} active - messages processed"]
            if cpu_usage is not None:
                messages.append(f"CPU usage: {cpu_usage}%")
            
            ack_message = controller_pb2.Ack(
                original_message_id=str(uuid.uuid4()),
                success=True,
                messages=messages
            )
            
            control_message = controller_pb2.ControlMessage(
                message_id=str(uuid.uuid4()),
                ack=ack_message
            )
            
            await self.stream.write(control_message)
            print(f"📊 gRPC Controller: Sent activity stats for {node_id} (CPU: {cpu_usage}%)")
            return True
            
        except Exception as e:
            print(f"❌ gRPC Controller: Failed to send stats: {e}")
            return False
    
    async def _listen_for_responses(self):
        """Listen for responses from control plane"""
        try:
            async for response in self.stream:
                await self._handle_control_message(response)
                
        except Exception as e:
            print(f"⚠️ gRPC Controller: Stream listening error: {e}")
    
    async def _handle_control_message(self, message):
        """Handle incoming control messages"""
        try:
            if message.HasField('register_node_response'):
                response = message.register_node_response
                if response.success:
                    print(f"✅ gRPC Controller: Node registration confirmed")
                else:
                    print(f"❌ gRPC Controller: Node registration failed")
                    
            elif message.HasField('ack'):
                ack = message.ack
                print(f"📥 gRPC Controller: Received ack: {ack.success}")
                
            elif message.HasField('config_command'):
                print(f"📥 gRPC Controller: Received configuration command")
                
            else:
                print(f"📥 gRPC Controller: Received unknown message type")
                
        except Exception as e:
            print(f"❌ gRPC Controller: Message handling error: {e}")
    
    async def close(self):
        """Close the gRPC connection"""
        try:
            if self.stream:
                await self.stream.done_writing()
                
            if self.channel:
                await self.channel.close()
                
            self.is_connected = False
            print(f"🔒 gRPC Controller: Connection closed")
            
        except Exception as e:
            print(f"⚠️ gRPC Controller: Close error: {e}")

# Singleton instance for easy use
_controller_client = None

async def get_controller_client():
    """Get or create singleton controller client"""
    global _controller_client
    if _controller_client is None:
        _controller_client = SLIMControllerClient()
    return _controller_client

async def register_node_with_grpc(node_id):
    """Convenience function to register node via gRPC"""
    controller = await get_controller_client()
    return await controller.open_control_channel(node_id)

async def send_activity_stats(node_id, cpu_usage=None):
    """Convenience function to send activity stats with CPU usage"""
    controller = await get_controller_client()
    return await controller.send_message_stats(node_id, cpu_usage=cpu_usage)

async def close_controller():
    """Convenience function to close controller connection"""
    global _controller_client
    if _controller_client:
        await _controller_client.close()
        _controller_client = None