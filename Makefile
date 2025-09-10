# SLIM Control Plane Makefile
# Build automation for SLIM Control Plane project

.PHONY: help build run clean test docker-build docker-run docker-clean setup

# Default target
help:
	@echo "SLIM Control Plane Build Commands:"
	@echo ""
	@echo "  make setup          - Install dependencies and setup development environment"
	@echo "  make build          - Build all components"
	@echo "  make run            - Start the Control Plane system"
	@echo "  make test           - Run all tests"
	@echo "  make clean          - Clean build artifacts"
	@echo ""
	@echo "Docker Commands:"
	@echo "  make docker-build   - Build Docker containers"
	@echo "  make docker-run     - Run system with Docker Compose"
	@echo "  make docker-clean   - Clean Docker containers and images"
	@echo ""
	@echo "Quick Start:"
	@echo "  make setup && make docker-run"

# Setup development environment
setup:
	@echo "Setting up SLIM Control Plane development environment..."
	@echo "Installing Python dependencies for agents..."
	pip install grpcio aiohttp psutil
	@echo "Installing Node.js dependencies for UI..."
	cd ui && npm install
	@echo "Setup complete! Run 'make docker-run' to start the system."

# Build all components
build:
	@echo "Building SLIM Control Plane components..."
	cd control-plane && go build -o bin/control-plane ./cmd/main.go
	cd worldmap-service && go build -o bin/worldmap-service ./main.go
	cd ui && npm install
	@echo "Build complete!"

# Run the system
run: docker-run

# Start with Docker Compose
docker-run:
	@echo "Starting SLIM Control Plane system..."
	docker-compose up --build

# Run in background
docker-run-bg:
	@echo "Starting SLIM Control Plane system in background..."
	docker-compose up --build -d

# Build Docker containers
docker-build:
	@echo "Building Docker containers..."
	docker-compose build

# Run tests
test:
	@echo "Running SLIM Control Plane tests..."
	cd tests/integration && ./test-local.sh
	cd tests/integration && ./test-architecture.sh
	@echo "Tests complete!"

# Clean build artifacts
clean:
	@echo "Cleaning build artifacts..."
	rm -f control-plane/bin/*
	rm -f worldmap-service/bin/*
	docker-compose down
	@echo "Clean complete!"

# Clean Docker containers and images
docker-clean:
	@echo "Cleaning Docker containers and images..."
	docker-compose down -v
	docker system prune -f
	@echo "Docker clean complete!"

# Development helpers
dev-setup:
	@echo "Setting up development environment..."
	@./scripts/dev-setup.sh

health-check:
	@echo "Running system health check..."
	@./scripts/health-check.sh

# Start agents for testing
start-agents:
	@echo "Starting question and answer agents..."
	python examples/agents/question_agent_local.py &
	python examples/agents/answer_agent_local.py &
	@echo "Agents started! Check Control Plane dashboard at http://localhost:8080"

# Stop background processes
stop:
	@echo "Stopping all SLIM Control Plane processes..."
	docker-compose down
	pkill -f "question_agent_local.py" || true
	pkill -f "answer_agent_local.py" || true
	@echo "All processes stopped!"
