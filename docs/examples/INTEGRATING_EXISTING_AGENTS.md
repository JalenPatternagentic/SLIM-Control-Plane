# Integrating Existing Agents with SLIM Control Plane

## 🎯 **Integration Overview**

This guide shows how to add Control Plane monitoring to your **existing agents**, whether they already use SLIM or not.

## 📋 **Two Integration Scenarios**

### **Scenario 1: You Have an Existing SLIM Agent**
```python
# Your existing SLIM agent (before integration)
import slim_bindings

agent = slim_bindings.Agent("my-org/my-agent")
agent.connect("localhost:46358")  # SLIM Data Plane
# Your existing agent logic...
```

### **Scenario 2: You Have a Non-SLIM Agent**
```python
# Your existing Python/Go/Node.js agent (before integration)
class MyAgent:
    def run(self):
        # Your existing business logic
        pass
```

---

## 🔧 **Integration Steps**

### **Step 1: Add Required Dependencies**

#### **For Existing SLIM Agents:**
```bash
# You already have slim_bindings, just add monitoring dependencies
pip install grpcio psutil aiohttp
```

#### **For Non-SLIM Agents:**
```bash
# Add all SLIM + monitoring dependencies
pip install slim_bindings grpcio psutil aiohttp
```

### **Step 2: Copy Integration Files**
```bash
# Copy these files to your agent directory
cp pa-slim-agents/agentic_agents/grpc_controller.py ./
cp -r pa-slim-agents/agentic_agents/controller ./
```

### **Step 3: Add Integration Code**

#### **For Existing SLIM Agents - Add This Code:**
```python
# Add these imports to your existing agent
import psutil
import os
from grpc_controller import register_node_with_grpc, send_activity_stats

class YourExistingSLIMAgent:
    def __init__(self):
        # Your existing initialization
        self.agent_id = "your-org/your-agent"  # Your existing agent ID
        self.agent_type = "your_agent_type"    # Add agent type
        
    def get_cpu_usage(self):
        """Add CPU monitoring capability"""
        try:
            process = psutil.Process(os.getpid())
            return round(process.cpu_percent(interval=0.5), 2)
        except Exception:
            return 0.0
    
    async def run(self):
        # ADD: Register with Control Plane (new)
        await register_node_with_grpc(self.agent_id, self.agent_type)
        
        # Your existing SLIM connection code
        agent = slim_bindings.Agent(self.agent_id)
        agent.connect("localhost:46358")  # Existing SLIM connection
        
        # ADD: Background CPU monitoring (new)
        async def cpu_monitoring():
            while True:
                cpu_usage = self.get_cpu_usage()
                await send_activity_stats(self.agent_id, cpu_usage)
                await asyncio.sleep(10)
        
        # Start CPU monitoring task
        cpu_task = asyncio.create_task(cpu_monitoring())
        
        try:
            # Your existing agent logic here (unchanged)
            while True:
                # Your existing message processing
                await self.your_existing_logic()
                await asyncio.sleep(1)
        finally:
            cpu_task.cancel()
```

#### **For Non-SLIM Agents - Add This Code:**
```python
# Add these imports to your existing agent
import asyncio
import psutil
import os
from grpc_controller import register_node_with_grpc, send_activity_stats

class YourExistingAgent:
    def __init__(self):
        # Your existing initialization
        self.agent_id = "your-org/your-agent"      # ADD: Define agent ID
        self.agent_type = "your_agent_type"        # ADD: Define agent type
        
    def get_cpu_usage(self):
        """ADD: CPU monitoring capability"""
        try:
            process = psutil.Process(os.getpid())
            return round(process.cpu_percent(interval=0.5), 2)
        except Exception:
            return 0.0
    
    async def run(self):
        # ADD: Register with Control Plane (new)
        success = await register_node_with_grpc(self.agent_id, self.agent_type)
        if not success:
            print("❌ Control Plane registration failed")
            return
        
        # ADD: Background CPU monitoring (new)
        async def cpu_monitoring():
            while True:
                cpu_usage = self.get_cpu_usage()
                await send_activity_stats(self.agent_id, cpu_usage)
                await asyncio.sleep(10)
        
        # Start monitoring task
        cpu_task = asyncio.create_task(cpu_monitoring())
        
        try:
            # Your existing agent logic (convert to async if needed)
            while True:
                await self.your_existing_logic()  # Your existing code
                await asyncio.sleep(1)
        finally:
            cpu_task.cancel()
    
    async def your_existing_logic(self):
        """Your existing agent logic - just make it async"""
        # Move your existing agent code here
        # Convert any blocking calls to async equivalents
        pass

# Change from sync to async execution
if __name__ == "__main__":
    agent = YourExistingAgent()
    asyncio.run(agent.run())  # ADD: Use asyncio.run()
```

---

## 🔄 **Step-by-Step Integration Process**

### **Integration Checklist:**

#### **☐ Step 1: Install Dependencies**
```bash
pip install grpcio psutil aiohttp  # For monitoring features
# pip install slim_bindings        # Only if not already using SLIM
```

#### **☐ Step 2: Copy Required Files**
```bash
cp pa-slim-agents/agentic_agents/grpc_controller.py ./
cp -r pa-slim-agents/agentic_agents/controller ./
```

#### **☐ Step 3: Add Imports**
```python
# Add to top of your agent file
import psutil
import os
from grpc_controller import register_node_with_grpc, send_activity_stats
```

#### **☐ Step 4: Define Agent Identity**
```python
# Add to your agent's __init__ method
self.agent_id = "your-org/namespace/agent-name"  # Must be unique
self.agent_type = "your_agent_type"              # Classification
```

#### **☐ Step 5: Add CPU Monitoring Function**
```python
def get_cpu_usage(self):
    """Add this method to your agent class"""
    try:
        process = psutil.Process(os.getpid())
        return round(process.cpu_percent(interval=0.5), 2)
    except Exception:
        return 0.0
```

#### **☐ Step 6: Add Registration to Your Main Loop**
```python
async def run(self):
    # Add this at the start of your main run method
    await register_node_with_grpc(self.agent_id, self.agent_type)
    
    # Your existing logic continues here...
```

#### **☐ Step 7: Add Background CPU Reporting**
```python
# Add this to your main run method
async def cpu_monitoring():
    while True:
        cpu_usage = self.get_cpu_usage()
        await send_activity_stats(self.agent_id, cpu_usage)
        await asyncio.sleep(10)

# Start as background task
cpu_task = asyncio.create_task(cpu_monitoring())

# Your existing logic runs concurrently
try:
    await self.your_existing_logic()
finally:
    cpu_task.cancel()
```

---

## 📝 **Real-World Integration Examples**

### **Example 1: Existing SLIM Agent Integration**
```python
# BEFORE: Your existing SLIM agent
import slim_bindings

class MyExistingSLIMAgent:
    def __init__(self):
        self.agent_id = "mycompany/production/worker-agent"
        
    def run(self):
        agent = slim_bindings.Agent(self.agent_id)
        agent.connect("localhost:46358")
        
        while True:
            # Your existing message processing
            message = agent.receive_message()
            result = self.process_message(message)
            agent.send_response(result)

# AFTER: Integrated with Control Plane monitoring
import asyncio
import slim_bindings
import psutil
import os
from grpc_controller import register_node_with_grpc, send_activity_stats

class MyExistingSLIMAgent:
    def __init__(self):
        self.agent_id = "mycompany/production/worker-agent"
        self.agent_type = "worker_agent"  # ADD: Agent type
        
    def get_cpu_usage(self):  # ADD: CPU monitoring
        try:
            process = psutil.Process(os.getpid())
            return round(process.cpu_percent(interval=0.5), 2)
        except Exception:
            return 0.0
    
    async def run(self):  # CHANGE: Make async
        # ADD: Register with Control Plane
        await register_node_with_grpc(self.agent_id, self.agent_type)
        
        # Your existing SLIM connection (unchanged)
        agent = slim_bindings.Agent(self.agent_id)
        agent.connect("localhost:46358")
        
        # ADD: Background CPU monitoring
        async def cpu_monitoring():
            while True:
                cpu_usage = self.get_cpu_usage()
                await send_activity_stats(self.agent_id, cpu_usage)
                await asyncio.sleep(10)
        
        cpu_task = asyncio.create_task(cpu_monitoring())
        
        try:
            # Your existing logic (convert to async)
            while True:
                message = agent.receive_message()  # Your existing code
                result = self.process_message(message)  # Your existing code
                agent.send_response(result)  # Your existing code
                await asyncio.sleep(0.1)  # ADD: Small async sleep
        finally:
            cpu_task.cancel()

# CHANGE: Use asyncio.run()
if __name__ == "__main__":
    agent = MyExistingSLIMAgent()
    asyncio.run(agent.run())
```

### **Example 2: Non-SLIM Agent Integration**
```python
# BEFORE: Your existing non-SLIM agent
import requests
import time

class MyExistingAgent:
    def __init__(self):
        self.api_url = "https://my-api.com"
        
    def run(self):
        while True:
            # Your existing logic
            data = requests.get(f"{self.api_url}/data").json()
            result = self.process_data(data)
            requests.post(f"{self.api_url}/results", json=result)
            time.sleep(30)

# AFTER: Integrated with Control Plane monitoring
import asyncio
import aiohttp  # CHANGE: Use async HTTP client
import psutil
import os
from grpc_controller import register_node_with_grpc, send_activity_stats

class MyExistingAgent:
    def __init__(self):
        self.api_url = "https://my-api.com"
        self.agent_id = "mycompany/integration/api-agent"  # ADD: Agent ID
        self.agent_type = "api_agent"  # ADD: Agent type
        
    def get_cpu_usage(self):  # ADD: CPU monitoring
        try:
            process = psutil.Process(os.getpid())
            return round(process.cpu_percent(interval=0.5), 2)
        except Exception:
            return 0.0
    
    async def process_data_async(self, data):  # CHANGE: Make async
        # Your existing data processing logic (unchanged)
        return self.process_data(data)
    
    async def run(self):  # CHANGE: Make async
        # ADD: Register with Control Plane
        await register_node_with_grpc(self.agent_id, self.agent_type)
        
        # ADD: Background CPU monitoring
        async def cpu_monitoring():
            while True:
                cpu_usage = self.get_cpu_usage()
                await send_activity_stats(self.agent_id, cpu_usage)
                await asyncio.sleep(10)
        
        cpu_task = asyncio.create_task(cpu_monitoring())
        
        try:
            # Your existing logic converted to async
            async with aiohttp.ClientSession() as session:
                while True:
                    # CHANGE: Use async HTTP calls
                    async with session.get(f"{self.api_url}/data") as resp:
                        data = await resp.json()
                    
                    result = await self.process_data_async(data)  # Your logic
                    
                    async with session.post(f"{self.api_url}/results", json=result) as resp:
                        pass
                    
                    await asyncio.sleep(30)  # CHANGE: Use async sleep
        finally:
            cpu_task.cancel()

# CHANGE: Use asyncio.run()
if __name__ == "__main__":
    agent = MyExistingAgent()
    asyncio.run(agent.run())
```

---

## 🔄 **Minimal Integration (Just Add Monitoring)**

### **Quick 5-Line Integration**
If you want the **absolute minimum** integration:

```python
# Add these 5 lines to your existing agent

# 1. Import (top of file)
from grpc_controller import register_node_with_grpc, send_activity_stats
import psutil, asyncio

# 2. Register (start of your main function)
await register_node_with_grpc("your-org/your-agent", "your_type")

# 3. CPU function (add to your class)
def get_cpu_usage(self):
    return round(psutil.Process().cpu_percent(interval=0.5), 2)

# 4. Background monitoring (in your main loop)
asyncio.create_task(self.send_cpu_stats())

# 5. CPU stats method (add to your class)
async def send_cpu_stats(self):
    while True:
        await send_activity_stats(self.agent_id, self.get_cpu_usage())
        await asyncio.sleep(10)
```

**Result: Your agent appears in the dashboard with CPU monitoring.**

---

## 🛠️ **Common Integration Patterns**

### **Pattern 1: Web Scraper Agent**
```python
# Existing web scraper
import requests
from bs4 import BeautifulSoup

# ADD: Control Plane integration
import asyncio
from grpc_controller import register_node_with_grpc, send_activity_stats
import psutil

class WebScraperAgent:
    def __init__(self):
        # ADD: Agent identity
        self.agent_id = "mycompany/scraping/web-scraper"
        self.agent_type = "scraper_agent"
        
    def get_cpu_usage(self):  # ADD: CPU monitoring
        return round(psutil.Process().cpu_percent(interval=0.5), 2)
    
    async def run(self):
        # ADD: Register with Control Plane
        await register_node_with_grpc(self.agent_id, self.agent_type)
        
        # ADD: Background CPU monitoring
        async def cpu_monitoring():
            while True:
                cpu_usage = self.get_cpu_usage()
                await send_activity_stats(self.agent_id, cpu_usage)
                await asyncio.sleep(10)
        
        asyncio.create_task(cpu_monitoring())
        
        # Your existing scraping logic (minimal changes)
        while True:
            # Your existing code
            page = requests.get("https://example.com")
            soup = BeautifulSoup(page.content, 'html.parser')
            data = self.extract_data(soup)  # Your existing method
            
            await asyncio.sleep(60)  # CHANGE: Use async sleep
```

### **Pattern 2: Database Worker Agent**
```python
# Existing database worker
import sqlite3
import time

# ADD: Control Plane integration
import asyncio
from grpc_controller import register_node_with_grpc, send_activity_stats
import psutil

class DatabaseWorkerAgent:
    def __init__(self):
        # ADD: Agent identity
        self.agent_id = "mycompany/data/db-worker"
        self.agent_type = "database_agent"
        
        # Your existing database setup
        self.db = sqlite3.connect('mydata.db')
        
    def get_cpu_usage(self):  # ADD: CPU monitoring
        return round(psutil.Process().cpu_percent(interval=0.5), 2)
    
    async def run(self):
        # ADD: Register with Control Plane  
        await register_node_with_grpc(self.agent_id, self.agent_type)
        
        # ADD: Background CPU monitoring
        asyncio.create_task(self.cpu_monitoring())
        
        # Your existing database work (minimal changes)
        while True:
            # Your existing database operations
            cursor = self.db.cursor()
            cursor.execute("SELECT * FROM work_queue LIMIT 10")
            tasks = cursor.fetchall()
            
            for task in tasks:
                result = self.process_task(task)  # Your existing method
                cursor.execute("UPDATE work_queue SET status=? WHERE id=?", 
                             ("completed", task[0]))
            
            self.db.commit()
            await asyncio.sleep(5)  # CHANGE: Use async sleep
    
    async def cpu_monitoring(self):  # ADD: CPU monitoring method
        while True:
            cpu_usage = self.get_cpu_usage()
            await send_activity_stats(self.agent_id, cpu_usage)
            await asyncio.sleep(10)
```

### **Pattern 3: API Service Agent**
```python
# Existing API service agent
from flask import Flask
import threading

# ADD: Control Plane integration
import asyncio
from grpc_controller import register_node_with_grpc, send_activity_stats
import psutil

class APIServiceAgent:
    def __init__(self):
        # ADD: Agent identity
        self.agent_id = "mycompany/api/service-agent"
        self.agent_type = "api_service_agent"
        
        # Your existing Flask app
        self.app = Flask(__name__)
        self.setup_routes()  # Your existing method
        
    def get_cpu_usage(self):  # ADD: CPU monitoring
        return round(psutil.Process().cpu_percent(interval=0.5), 2)
    
    def run(self):
        # ADD: Start Control Plane integration in background
        def start_monitoring():
            asyncio.run(self.control_plane_integration())
        
        monitoring_thread = threading.Thread(target=start_monitoring)
        monitoring_thread.daemon = True
        monitoring_thread.start()
        
        # Your existing Flask app startup (unchanged)
        self.app.run(host='0.0.0.0', port=5000)
    
    async def control_plane_integration(self):  # ADD: Integration method
        # Register with Control Plane
        await register_node_with_grpc(self.agent_id, self.agent_type)
        
        # CPU monitoring loop
        while True:
            cpu_usage = self.get_cpu_usage()
            await send_activity_stats(self.agent_id, cpu_usage)
            await asyncio.sleep(10)
```

---

## 📊 **What You Get After Integration**

### **Dashboard Features:**
- ✅ **Agent appears in node list** with your custom agent ID
- ✅ **Real-time CPU monitoring** with circular gauge
- ✅ **Enterprise Cisco ID** auto-assigned (CSR-YOURTYPE-001)
- ✅ **Connection status** showing CONNECTED/DISCONNECTED
- ✅ **Activity tracking** with last activity timestamps

### **Control Plane APIs:**
```bash
# Your agent will appear in these APIs
curl http://localhost:8080/api/nodes | jq '.nodes[] | select(.id == "your-agent-id")'
curl http://localhost:8080/api/message-stats | jq '.nodes[] | select(.id == "your-agent-id")'
```

### **Monitoring Capabilities:**
- ✅ **Real-time CPU usage** visible in dashboard
- ✅ **Activity reporting** every 10 seconds  
- ✅ **Health status** tracked automatically
- ✅ **Enterprise asset management** with Cisco IDs

---

## ⚡ **Quick Integration Test**

### **Test Your Integration:**
```bash
# 1. Start SLIM Control Plane
cd SLIM-Control-Plane
docker-compose up --build

# 2. Run your integrated agent
python your_agent.py

# 3. Verify integration worked
curl http://localhost:8080/api/nodes | jq '.nodes[] | {id, status, cpu_usage}'

# 4. Check dashboard
open http://localhost:3000
# Your agent should appear with live CPU monitoring
```

### **Expected Results:**
- ✅ Agent appears in `/api/nodes` response
- ✅ CPU usage shows real numbers (not 0.0)
- ✅ Dashboard shows your agent with circular CPU gauge
- ✅ Status shows "CONNECTED"
- ✅ Auto-assigned Cisco ID appears

---

## 🎯 **Integration Summary**

### **What to Add to Existing Agents:**

1. **3 Dependencies**: `grpcio psutil aiohttp`
2. **2 Files**: `grpc_controller.py` + `controller/` directory  
3. **4 Code Additions**:
   - Agent ID and type definition
   - CPU usage method
   - Control Plane registration call
   - Background CPU monitoring task

### **What You Don't Need to Change:**
- ❌ Your existing business logic
- ❌ Your existing SLIM messaging (if using SLIM)
- ❌ Your existing dependencies and imports
- ❌ Your existing data processing

### **Result:**
**Your existing agent works exactly the same + appears in professional monitoring dashboard with real-time CPU tracking.**

This integration approach **preserves your existing agent functionality** while adding **enterprise monitoring capabilities**.