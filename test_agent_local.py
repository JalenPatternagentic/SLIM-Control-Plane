#!/usr/bin/env python3
"""
Simple Test Agent for SLIM Control Plane Enhanced Monitoring
Connects to local control plane southbound API (port 50052) to demonstrate live message tracking
"""

import asyncio
import sys
import time
import uuid
from pathlib import Path

# Add the agent directory to Python path for imports
sys.path.append(str(Path("../pa-slim-agents/agentic_agents").resolve()))

try:
    from grpc_controller import SLIMControllerClient
except ImportError:
    print("❌ ERROR: Could not import grpc_controller. Please check the path to pa-slim-agents.")
    sys.exit(1)

class SimpleTestAgent:
    def __init__(self, agent_name, control_plane_host='localhost', control_plane_port=50052):
        self.agent_name = agent_name
        self.node_id = f"cisco/test/{agent_name}"
        self.controller = SLIMControllerClient(control_plane_host, control_plane_port)
        self.message_count = 0
        
    async def run(self):
        """Run the test agent"""
        print(f"🚀 Starting Simple Test Agent: {self.agent_name}")
        print(f"📋 Node ID: {self.node_id}")
        print(f"🎯 Control Plane: {self.controller.control_plane_host}:{self.controller.control_plane_port}")
        print()
        
        # Connect to control plane southbound API
        print("🔗 Connecting to SLIM Control Plane...")
        if not await self.controller.connect():
            print("❌ Failed to connect to control plane")
            return
            
        # Open control channel and register
        print(f"📝 Registering node {self.node_id}...")
        if not await self.controller.open_control_channel(self.node_id):
            print("❌ Failed to register with control plane")
            return
            
        print("✅ Successfully connected and registered!")
        print("📊 Starting message activity simulation...")
        print()
        
        try:
            # Simulate message activity
            for i in range(10):
                await asyncio.sleep(2)  # 2 second intervals
                
                # Send activity stats
                await self.controller.send_message_stats(
                    self.node_id, 
                    message_count=self.message_count
                )
                
                self.message_count += 1
                print(f"📤 {self.agent_name}: Sent activity update #{self.message_count}")
                
        except KeyboardInterrupt:
            print("\n🛑 Agent stopped by user")
        except Exception as e:
            print(f"❌ Agent error: {e}")
        finally:
            # Clean shutdown
            print("🔒 Closing connection...")
            await self.controller.close()
            print("✅ Agent shutdown complete")

async def main():
    """Main function"""
    if len(sys.argv) > 1:
        agent_name = sys.argv[1]
    else:
        agent_name = f"test_agent_{int(time.time())}"
    
    agent = SimpleTestAgent(agent_name)
    await agent.run()

if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        print("\n🛑 Test Agent interrupted")
    except Exception as e:
        print(f"❌ Test Agent failed: {e}")
        import traceback
        traceback.print_exc()