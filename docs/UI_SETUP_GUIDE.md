# SLIM UI - Enhanced World Map Setup

**Run the SLIM UI with realistic world map on any operating system!**

## Quick Start (2 Minutes)

1. **Install Node.js**
2. **Navigate to UI folder**
3. **Run the server**
4. **Open browser and see the enhanced world map!**

---

## Step 1: Install Node.js

### Windows
1. Go to **https://nodejs.org**
2. Download **Windows Installer (.msi)**
3. Run installer → Click "Next" through all steps
4. **Test:** Open Command Prompt → Type `node --version`

### Mac
1. Go to **https://nodejs.org**
2. Download **macOS Installer (.pkg)**
3. Run installer → Click "Continue" through all steps
4. **Test:** Open Terminal → Type `node --version`

### Linux/Ubuntu
```bash
sudo apt update
sudo apt install nodejs npm
```
**Test:** Type `node --version`

---

## Step 2: Run SLIM UI

### Find Your UI Folder
Search for `slim-control-plane-repo` on your computer, then go to the `ui` folder inside it.

### Run the Server

**Windows (Command Prompt):**
```cmd
cd C:\path\to\your\slim-control-plane-repo\ui
node server.js
```

**Mac:**
```bash
cd /path/to/your/slim-control-plane-repo/ui
node server.js
```

**Linux/Ubuntu:**
```bash
cd /path/to/your/slim-control-plane-repo/ui
node server.js
```

### Success Message
You should see:
```
Starting SLIM UI Server on port 3000
SLIM UI Server running at http://0.0.0.0:3000
World Map functionality enabled with global SLIM network monitoring
```

---

## Step 3: View Enhanced World Map

1. **Open browser:** Go to `http://localhost:3000`
2. **Click "World Map"** in the left sidebar
3. **Enjoy the realistic world map!**

### What You'll See:
- **Realistic continents** with accurate shapes
- **Animated SLIM nodes** pulsing in different colors
- **Live data flows** moving between regions
- **Geographic grid lines** for professional appearance
- **Ocean gradients** and visual effects
- **Interactive nodes** - click for details

---

## Step 4: Stopping the Server

### Stop the UI Server
To stop the Node.js server running in your terminal:

**All Operating Systems:**
```bash
Ctrl + C
```

This will:
- Send a **SIGINT** (interrupt signal) to the Node.js process
- Terminate the server immediately
- Free up port 3000
- Return you to the command prompt

### Alternative Methods (if needed)

**If server is running in background:**
```bash
# Find the process ID
ps aux | grep "node server.js"

# Kill the process (replace XXXX with the actual PID)
kill XXXX
```

**Kill all Node.js processes:**
```bash
pkill -f "node server.js"
```

**Check if port 3000 is still in use:**
```bash
# Linux/Mac
netstat -tlnp | grep :3000
lsof -i :3000

# Windows
netstat -ano | findstr :3000
```

### To Restart Later
Simply run the command again:
```bash
node server.js
```

**Ctrl + C is the standard and recommended way to stop Node.js applications.**

---

## Troubleshooting

### "node is not recognized" (Windows)
- Restart Command Prompt after installing Node.js
- Or reinstall Node.js and check "Add to PATH"

### "node: command not found" (Mac/Linux)
```bash
# Mac with Homebrew:
brew install node

# Ubuntu/Linux:
sudo apt install nodejs npm
```

### Can't find the folder?
**Windows:** File Explorer → Search "slim-control-plane-repo"  
**Mac:** Finder → Search "slim-control-plane-repo"  
**Linux:** Terminal → `find ~ -name "slim-control-plane-repo"`

### Port 3000 already in use?
**Windows:**
```cmd
netstat -ano | findstr :3000
taskkill /PID [PID_NUMBER] /F
```

**Mac / Linux:**
```bash
sudo lsof -ti:3000 | xargs kill -9
```

### Wrong folder?
Make sure you're in the `ui` folder, not the main repository folder. You should see `index.html` and `server.js` files.

---

## Verification

### Check Node.js:
```bash
node --version
# Should show v16.x.x or higher
```

### Check UI Health:
Open browser → `http://localhost:3000/health`  
Should show: `{"status":"healthy","timestamp":"..."}`

---

## Features

### Enhanced World Map:
- **Realistic geography** with accurate continent outlines
- **5 global SLIM nodes** with real-time status indicators
- **Animated data packets** flowing between regions
- **Professional design** with grid lines and gradients
- **Live simulated data** updating every few seconds

### Full Dashboard:
- **Dashboard** - System overview and metrics
- **Node Manager** - Data plane node status
- **World Map** - Enhanced global visualization
- **Topology** - Network architecture view
- **Logs Viewer** - System activity logs

---

## Common Paths

**Windows:**
- `C:\Users\YourName\Desktop\slim-control-plane-repo\ui`
- `C:\Users\YourName\Downloads\slim-control-plane-repo\ui`

**Mac:**
- `/Users/YourName/Desktop/slim-control-plane-repo/ui`
- `/Users/YourName/Downloads/slim-control-plane-repo/ui`

**Linux:**
- `/home/yourusername/Desktop/slim-control-plane-repo/ui`
- `/home/yourusername/Downloads/slim-control-plane-repo/ui`

---

## That's It!

**Open `http://localhost:3000` → Click "World Map" → Enjoy the enhanced realistic world visualization!**

The enhanced world map works with simulated data and shows professional-grade geographic visualization of the global SLIM network.