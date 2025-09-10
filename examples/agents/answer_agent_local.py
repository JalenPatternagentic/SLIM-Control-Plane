#!/usr/bin/env python3
"""
Answer Agent v4 - Clean output formatting, single question-answer exchange
Based on working v2 agent with simplified output and no looping
"""

import asyncio
import os
import sys
import time
import slim_bindings
from openai import OpenAI
from dotenv import load_dotenv
import requests
import json
from grpc_controller import register_node_with_grpc, send_activity_stats, close_controller
import psutil

# Load environment variables
load_dotenv()

def split_id(id):
    """Split an ID into its components"""
    try:
        organization, namespace, agent = id.split("/")
    except ValueError as e:
        print("Error: IDs must be in the format organization/namespace/agent.")
        raise e
    return slim_bindings.PyName(organization, namespace, agent)

def shared_secret_identity(identity, secret):
    """Create a provider and verifier using a shared secret."""
    provider = slim_bindings.PyIdentityProvider.SharedSecret(
        identity=identity, shared_secret=secret
    )
    verifier = slim_bindings.PyIdentityVerifier.SharedSecret(
        identity=identity, shared_secret=secret
    )
    return provider, verifier

async def create_local_app(local: str, slim_config: dict, shared_secret: str = None):
    """Create a local app using the 0.4.0 API pattern"""
    # Initialize tracing
    slim_bindings.init_tracing({
        "log_level": "info",
        "opentelemetry": {"enabled": False},
    })
    
    if not shared_secret:
        shared_secret = "shared_secret_123"  # Default for base mode
    
    # Create identity provider and verifier
    provider, verifier = shared_secret_identity(identity=local, secret=shared_secret)
    
    # Split the local ID into components
    local_name = split_id(local)
    
    # Create the SLIM app using 0.4.0 API
    local_app = await slim_bindings.Slim.new(local_name, provider, verifier)
    
    print(f"✅ Agent created with ID: {local_app.get_id()}")
    
    # Connect to SLIM server
    await local_app.connect(slim_config)
    print(f"✅ Agent connected to {slim_config['endpoint']}")
    
    return local_app

async def register_with_control_plane(agent_id, endpoint):
    """Register agent with SLIM control plane"""
    try:
        control_plane_url = os.getenv('CONTROL_PLANE_URL', 'http://localhost:8080')
        registration_data = {
            'node_id': agent_id,
            # cisco_id now auto-assigned by Control Plane
            'ip_address': '127.0.0.1',  # Required field
            'endpoints': [endpoint],  # Required as array
            'region': os.getenv('AWS_REGION', 'us-west-2'),
            'agent_type': 'answer_agent'
        }
        
        print(f"🔗 ANSWER AGENT: Registering with control plane at {control_plane_url}")
        response = await asyncio.to_thread(
            requests.post,
            f'{control_plane_url}/api/register-node',
            json=registration_data,
            timeout=10
        )
        
        if response.status_code == 200:
            print(f"✅ ANSWER AGENT: Successfully registered with control plane")
            return True
        else:
            print(f"⚠️ ANSWER AGENT: Control plane registration failed: {response.status_code}")
            return False
            
    except Exception as e:
        print(f"⚠️ ANSWER AGENT: Control plane registration error: {e}")
        return False

def get_agent_cpu_usage():
    """Get current agent CPU usage"""
    try:
        process = psutil.Process(os.getpid())
        cpu_percent = process.cpu_percent(interval=0.5)
        return round(cpu_percent, 2)
    except Exception as e:
        print(f"⚠️ CPU monitoring error: {e}")
        return 0.0

def init_openrouter_ai():
    """Initialize OpenRouter AI"""
    api_key = os.getenv('OPENROUTER_API_KEY')
    if not api_key:
        raise ValueError("OPENROUTER_API_KEY environment variable is required")
    
    client = OpenAI(
        base_url="https://openrouter.ai/api/v1",
        api_key=api_key,
    )
    model_name = os.getenv('OPENROUTER_MODEL', 'anthropic/claude-3.5-sonnet')
    print(f"✅ OpenRouter AI initialized with model: {model_name}")
    return client, model_name

async def generate_ai_response(client, model_name, question):
    """Generate AI response to question"""
    try:
        prompt = f"""You are a helpful AI assistant. Provide a thoughtful, concise response to this question:

Question: {question}

Response (keep it conversational and under 200 words):"""
        
        print(f"🧠 ANSWER AGENT: Generating response...")
        response = await asyncio.to_thread(
            client.chat.completions.create,
            model=model_name,
            messages=[{"role": "user", "content": prompt}],
            max_tokens=300
        )
        answer = response.choices[0].message.content.strip()
        print(f"💬 ANSWER AGENT: {answer}")
        return answer
        
    except Exception as e:
        print(f"❌ AI generation error: {e}")
        return f"I apologize, but I encountered an error processing your question: {str(e)}"

async def run_answer_agent():
    """Run Answer Agent (receiver) with AI - Clean output, single exchange"""
    print("=== AI-Powered Answer Agent v4 - Clean Output ===")
    
    # Configuration
    org = os.getenv('SLIM_ORG', 'cisco')
    ns = os.getenv('SLIM_NAMESPACE', 'default')
    agent_name = 'answer_agent_local'
    secret = os.getenv('SLIM_SECRET', 'shared_secret_123')
    
    # Initialize OpenRouter AI
    client, model_name = init_openrouter_ai()
    
    # Create agent using 0.4.0 API
    local_id = f"{org}/{ns}/{agent_name}"
    # Connect to our local SLIM Data Plane for proper architecture
    slim_config = {
        "endpoint": 'http://localhost:46357',
        "tls": {"insecure": True},
    }
    
    agent_b = await create_local_app(local_id, slim_config, secret)
    
    # Register with control plane for dashboard visibility
    await register_with_control_plane(local_id, slim_config['endpoint'])
    
    # Register with gRPC southbound interface for message statistics
    await register_node_with_grpc(local_id)
    
    print(f"\n🎯 Answer Agent ready: {local_id}")
    print(f"🎯 Agent ID: {agent_b.get_id()}")
    print("🤖 AI-powered responses enabled")
    print("👂 Waiting for questions...")
    print()
    
    # Background task for periodic CPU reporting
    async def periodic_cpu_reporting():
        """Report CPU usage every 10 seconds while agent is running"""
        while True:
            try:
                await asyncio.sleep(10)  # Report every 10 seconds
                cpu_usage = get_agent_cpu_usage()
                await send_activity_stats(local_id, cpu_usage)
                print(f"📊 ANSWER AGENT: Periodic CPU report: {cpu_usage}%")
            except Exception as e:
                print(f"⚠️ CPU reporting error: {e}")
    
    # Main receiver - persistent 24/7 listener
    async with agent_b:
        print("🔄 ANSWER AGENT: Starting persistent listening mode (24/7)...")
        question_count = 0
        
        # Start background CPU reporting task
        cpu_task = asyncio.create_task(periodic_cpu_reporting())
        
        try:
            while True:  # Stay connected 24/7
                try:
                    print("👂 ANSWER AGENT: Waiting for new session...")
                    session_info, _ = await agent_b.receive()
                    print(f"🆕 ANSWER AGENT: New session received")
                    
                    # Handle message
                    print(f"👂 ANSWER AGENT: Waiting for message...")
                    session, msg = await agent_b.receive(session=session_info.id)
                    question = msg.decode()
                    question_count += 1
                    print(f"📨 ANSWER AGENT: Received question #{question_count}")
                    
                    # Generate AI response
                    ai_reply = await generate_ai_response(client, model_name, question)
                    reply = f"AI Response: {ai_reply}"
                    
                    await agent_b.publish_to(session, reply.encode())
                    print(f"📤 ANSWER AGENT: Sent reply #{question_count}")
                    print()
                    print("✅ Communication successful! Waiting for next question...")
                    print()
                    
                    # Send activity stats with CPU usage to control plane
                    cpu_usage = get_agent_cpu_usage()
                    await send_activity_stats(local_id, cpu_usage)
                    print(f"📊 ANSWER AGENT: Message handling CPU: {cpu_usage}%")
                    
                except Exception as e:
                    print(f"❌ Answer Agent session error: {e} - Continuing to listen...")
                    await asyncio.sleep(2)
                    
        except KeyboardInterrupt:
            print("\n🛑 Answer Agent stopped by user")
        except Exception as e:
            print(f"❌ Answer Agent critical error: {e}")
            import traceback
            traceback.print_exc()
        finally:
            # Cancel CPU reporting task
            cpu_task.cancel()
            # Close gRPC controller connection
            await close_controller()

if __name__ == "__main__":
    try:
        asyncio.run(run_answer_agent())
    except KeyboardInterrupt:
        print("\n🛑 Answer Agent stopped")
    except Exception as e:
        print(f"❌ Answer Agent failed: {e}")
        import traceback
        traceback.print_exc()