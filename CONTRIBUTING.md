# Contributing to SLIM Control Plane

## 🎯 **Welcome Contributors**

Thank you for your interest in contributing to SLIM Control Plane! This guide will help you get started with contributing to the project.

## 🚀 **Quick Start for Contributors**

### **1. Development Setup**
```bash
# Fork and clone your fork
git clone https://github.com/your-username/SLIM-Control-Plane.git
cd SLIM-Control-Plane

# Setup development environment
make install-dev  # or follow manual setup below

# Start development system
docker-compose up --build
```

### **2. Development Environment**
```bash
# Control Plane (Go) development
cd control-plane
go mod tidy
go install golang.org/x/tools/cmd/goimports@latest
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest

# UI development
cd ui
npm install

# Agent development
cd examples/agents
python -m venv venv
source venv/bin/activate
pip install grpcio psutil aiohttp
```

## 🔄 **Development Workflow**

### **Branch Strategy**
```bash
# Create feature branch from main
git checkout main
git pull origin main
git checkout -b feature/your-feature-name

# Work on your changes
# ...

# Push and create PR
git push origin feature/your-feature-name
```

### **Testing Before Submitting**
```bash
# Run all tests
make test

# Or manually:
cd control-plane && go test ./...
cd ui && npm test
cd examples/agents && python -m pytest

# Integration test
docker-compose up --build -d
./scripts/health-check.sh
docker-compose down
```

## 📝 **Contribution Types**

### **🐛 Bug Fixes**
- Fix issues in existing functionality
- Add tests to prevent regression
- Update documentation if needed

### **✨ New Features**
- Add new monitoring capabilities
- Create new agent types
- Extend dashboard functionality
- Add AWS integration features

### **📚 Documentation**
- Improve setup guides
- Add examples and tutorials
- Fix typos and clarifications
- Translate documentation

### **🚀 Performance**
- Optimize Control Plane performance
- Improve dashboard loading times
- Reduce memory usage
- Enhance scalability

## 🎯 **Contribution Guidelines**

### **Code Standards**

#### **Go Code (Control Plane)**
```bash
# Format code
gofmt -w .
goimports -w .

# Lint code
golangci-lint run

# Test code
go test ./... -race -cover
```

#### **Python Code (Agents)**
```bash
# Format code
black examples/agents/
isort examples/agents/

# Lint code
flake8 examples/agents/
mypy examples/agents/

# Test code
pytest examples/agents/tests/ -v
```

#### **JavaScript Code (UI)**
```bash
# Format and lint
npx prettier --write app.js
npx eslint app.js --fix

# Test
npm test
```

### **Documentation Standards**
- **Clear headings** with emoji for visual organization
- **Code examples** with complete, runnable code
- **Step-by-step instructions** with verification commands
- **Consistent formatting** following existing documentation style

### **Commit Standards**
```bash
# Use conventional commits
git commit -m "feat: add CPU monitoring for Go agents"
git commit -m "fix: resolve dashboard crash on null nodes"
git commit -m "docs: update agent integration guide"
git commit -m "test: add integration tests for gRPC services"
```

## 🔍 **Pull Request Process**

### **Before Submitting**
- [ ] Code follows style guidelines
- [ ] All tests pass
- [ ] Documentation updated if needed
- [ ] No commented-out code or debug prints
- [ ] Changes tested locally

### **PR Description Template**
```markdown
## Description
Brief description of changes made.

## Type of Change
- [ ] Bug fix (non-breaking change that fixes an issue)
- [ ] New feature (non-breaking change that adds functionality)
- [ ] Breaking change (fix or feature that would cause existing functionality to not work as expected)
- [ ] Documentation update

## Testing
- [ ] Unit tests pass (`make test`)
- [ ] Integration tests pass
- [ ] Manual testing completed
- [ ] Documentation tested

## Checklist
- [ ] My code follows the style guidelines
- [ ] I have performed a self-review of my code
- [ ] I have commented my code, particularly in hard-to-understand areas
- [ ] I have made corresponding changes to the documentation
- [ ] My changes generate no new warnings
- [ ] Any dependent changes have been merged and published
```

### **Review Process**
1. **Automated checks** - CI pipeline runs tests
2. **Code review** - Maintainers review code quality
3. **Documentation review** - Check documentation completeness
4. **Integration testing** - Verify changes work with full system
5. **Approval and merge** - Changes merged to main branch

## 🛠️ **Development Guidelines**

### **Adding New Features**

#### **Control Plane Features**
1. **Add HTTP endpoint** in `internal/services/httpapi/server.go`
2. **Add gRPC method** in `internal/services/nbapiservice/` or `sbapiservice/`
3. **Update data models** in `internal/db/`
4. **Add tests** in corresponding `_test.go` files
5. **Update API documentation** in `docs/api/API_REFERENCE.md`

#### **Dashboard Features**
1. **Add JavaScript function** in `ui/app.js`
2. **Update HTML** in `ui/index.html`
3. **Add CSS styles** if needed
4. **Test in browser** with real Control Plane data
5. **Update UI documentation**

#### **Agent Features**
1. **Create example agent** in `examples/agents/`
2. **Add integration guide** in `docs/examples/`
3. **Update agent dependencies** documentation
4. **Test with Control Plane** integration

### **Best Practices**

#### **Code Quality**
- **Error handling** - Always handle errors gracefully
- **Logging** - Use appropriate log levels
- **Comments** - Document complex logic
- **Performance** - Consider scalability implications

#### **Testing**
- **Unit tests** - Test individual components
- **Integration tests** - Test component interactions
- **Manual testing** - Test with real data
- **Documentation testing** - Verify setup guides work

#### **Documentation**
- **User-focused** - Write for the audience (developers, operators)
- **Complete examples** - Provide working code
- **Verification steps** - Include how to verify it works
- **Troubleshooting** - Address common issues

## 🤝 **Community**

### **Getting Help**
- **GitHub Issues** - Report bugs or request features
- **Discussions** - Ask questions or share ideas
- **Documentation** - Check existing guides first

### **Code of Conduct**
- **Be respectful** and professional
- **Be helpful** and constructive
- **Be patient** with new contributors
- **Focus on the code**, not personal attributes

## 🎉 **Recognition**

Contributors will be:
- **Listed in CHANGELOG.md** for their contributions
- **Credited in commit history** and PR descriptions
- **Acknowledged** in release notes for significant contributions

## 📞 **Contact**

For questions about contributing:
- **Open an issue** for bugs or feature requests
- **Start a discussion** for questions or ideas
- **Submit a PR** for code contributions

**Thank you for contributing to SLIM Control Plane!**