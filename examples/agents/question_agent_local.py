#!/usr/bin/env python3
"""
Question Agent v4 - Clean output formatting, single question-answer exchange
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
            'agent_type': 'question_agent'
        }
        
        print(f"🔗 QUESTION AGENT: Registering with control plane at {control_plane_url}")
        response = await asyncio.to_thread(
            requests.post,
            f'{control_plane_url}/api/register-node',
            json=registration_data,
            timeout=10
        )
        
        if response.status_code == 200:
            print(f"✅ QUESTION AGENT: Successfully registered with control plane")
            return True
        else:
            print(f"⚠️ QUESTION AGENT: Control plane registration failed: {response.status_code}")
            return False
            
    except Exception as e:
        print(f"⚠️ QUESTION AGENT: Control plane registration error: {e}")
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

async def generate_ai_question(client, model_name, conversation_count=0):
    """Generate AI question"""
    try:
        topics = os.getenv('CONVERSATION_TOPICS', 'technology,science,philosophy,creativity,problem-solving').split(',')
        
        prompt = f"""Generate an interesting, thought-provoking question for a conversation.

Guidelines:
- Make it engaging and open-ended
- Topics can include: {', '.join(topics)}
- Keep it concise (one sentence)
- Avoid yes/no questions
- Make it suitable for an AI assistant to answer

This is question #{conversation_count + 1} in the conversation.

Question:"""
        
        print(f"🧠 QUESTION AGENT: Generating question...")
        response = await asyncio.to_thread(
            client.chat.completions.create,
            model=model_name,
            messages=[{"role": "user", "content": prompt}],
            max_tokens=150
        )
        question = response.choices[0].message.content.strip()
        
        # Clean up the question
        if question.startswith('"') and question.endswith('"'):
            question = question[1:-1]
        
        print(f"❓ QUESTION AGENT: {question}")
        return question
        
    except Exception as e:
        print(f"❌ AI generation error: {e}")
        return f"What's your perspective on artificial intelligence and its impact on society?"

async def run_question_agent():
    """Run Question Agent (sender) with AI - Clean output, single exchange"""
    print("=== AI-Powered Question Agent v4 - Clean Output ===")
    
    # Configuration - LOCAL VERSION
    org = os.getenv('SLIM_ORG', 'cisco')
    ns = os.getenv('SLIM_NAMESPACE', 'default')
    agent_a_name = 'question_agent_local'
    agent_b_name = 'answer_agent_local'
    secret = os.getenv('SLIM_SECRET', 'shared_secret_123')
    
    # Initialize OpenRouter AI
    client, model_name = init_openrouter_ai()
    
    # Create Agent A using 0.4.0 API
    local_id = f"{org}/{ns}/{agent_a_name}"
    remote_id = f"{org}/{ns}/{agent_b_name}"
    # Connect to our local SLIM Data Plane for proper architecture
    slim_config = {
        "endpoint": 'http://localhost:46357',
        "tls": {"insecure": True},
    }
    
    agent_a = await create_local_app(local_id, slim_config, secret)
    
    # Register with control plane for dashboard visibility
    await register_with_control_plane(local_id, slim_config['endpoint'])
    
    # Register with gRPC southbound interface for message statistics
    await register_node_with_grpc(local_id)
    
    print(f"\n🎯 Question Agent ready: {local_id}")
    print(f"🎯 Agent ID: {agent_a.get_id()}")
    print(f"🎯 Target: {remote_id}")
    print(f"🤖 AI-powered question generation enabled")
    print()
    
    async with agent_a:
        # Set route to Answer Agent using 0.4.0 API
        remote_name = split_id(remote_id)
        print(f"🛤️  Setting route to {remote_id}")
        await agent_a.set_route(remote_name)
        print("✅ Route set")
        
        # Create session
        session = await agent_a.create_session(
            slim_bindings.PySessionConfiguration.FireAndForget()
        )
        print(f"✅ Session created: {session.id}")
        print()
        
        # Single question-answer exchange
        try:
            # Generate AI question
            ai_question = await generate_ai_question(client, model_name, 0)
            message = ai_question.encode()
            
            print(f"📤 QUESTION AGENT: Sending message...")
            
            # Send message and wait for reply using 0.4.0 API
            _, reply = await agent_a.request_reply(
                session, message, remote_name
            )
            
            reply_text = reply.decode()
            print(f"📨 QUESTION AGENT: Received reply from Answer Agent")
            print(f"💬 REPLY: {reply_text}")
            print()
            print("✅ Communication successful!")
            
            # Send activity stats with CPU usage to control plane
            cpu_usage = get_agent_cpu_usage()
            await send_activity_stats(local_id, cpu_usage)
            print(f"📊 QUESTION AGENT: CPU usage: {cpu_usage}%")
            
        except Exception as e:
            print(f"❌ Question Agent communication failed: {e}")
            import traceback
            traceback.print_exc()
        finally:
            # Close gRPC controller connection
            await close_controller()

if __name__ == "__main__":
    try:
        asyncio.run(run_question_agent())
    except KeyboardInterrupt:
        print("\n🛑 Question Agent stopped")
    except Exception as e:
        print(f"❌ Question Agent failed: {e}")
        import traceback
        traceback.print_exc()