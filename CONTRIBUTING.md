# Contributing to Simple Container Registry

Thank you for your interest in contributing! This document provides guidelines for contributing to the project.

## 🚀 Getting Started

1. **Fork the repository** on GitHub
2. **Clone your fork** locally:
   ```bash
   git clone https://github.com/yourusername/registry.git
   cd registry
   ```
3. **Create a branch** for your feature:
   ```bash
   git checkout -b feature/your-feature-name
   ```

## 🛠️ Development Setup

### Prerequisites
- Go 1.20 or later
- Docker (for testing)
- Git

### Setup
```bash
# Install dependencies
go mod download

# Run the registry
go run main.go

# In another terminal, test it
curl http://localhost:5000/v2/
```

## 📝 Making Changes

### Code Style
- Follow standard Go formatting (`go fmt`)
- Use meaningful variable and function names
- Add comments for complex logic
- Keep functions small and focused

### Testing
Before submitting:
```bash
# Format code
go fmt ./...

# Run tests (when available)
go test ./...

# Test basic functionality
./health-check.bat  # Windows
./health-check.sh   # Linux/Mac

# Test with Docker
docker tag hello-world:latest localhost:5000/test:latest
docker push localhost:5000/test:latest
docker pull localhost:5000/test:latest
```

### Commit Messages
Use clear, descriptive commit messages:
```
feat: add support for custom storage paths
fix: handle proxy headers correctly
docs: update README with troubleshooting
refactor: simplify upload session management
```

## 🎯 Areas for Contribution

### High Priority
- [ ] Add authentication support
- [ ] Implement garbage collection
- [ ] Add comprehensive tests
- [ ] Improve error handling
- [ ] Add metrics/monitoring

### Medium Priority
- [ ] Support for Docker Compose
- [ ] Configuration file support
- [ ] Health check endpoints
- [ ] Logging levels
- [ ] Storage backends (S3, GCS)

### Low Priority
- [ ] Web UI for browsing images
- [ ] Image scanning integration
- [ ] Webhook support
- [ ] Clustering support

## 🐛 Bug Reports

When reporting bugs, please include:

1. **Go version**: `go version`
2. **Operating system**
3. **Docker version**: `docker --version`
4. **Registry logs**
5. **Steps to reproduce**
6. **Expected vs actual behavior**

### Bug Report Template
```markdown
**Environment:**
- OS: Windows 10/macOS/Ubuntu 20.04
- Go version: 1.20.x
- Docker version: 24.x.x

**Steps to reproduce:**
1. Start registry with `go run main.go`
2. Run `docker push localhost:5000/test:latest`
3. Observe error...

**Expected behavior:**
Push should succeed

**Actual behavior:**
Error: connection refused

**Logs:**
[Paste registry logs here]
```

## 💡 Feature Requests

For new features:

1. **Check existing issues** to avoid duplicates
2. **Describe the use case** clearly
3. **Provide examples** of how it would work
4. **Consider implementation complexity**

### Feature Request Template
```markdown
**Is your feature request related to a problem?**
A clear description of the problem.

**Describe the solution you'd like**
What you want to happen.

**Describe alternatives you've considered**
Other solutions you've thought about.

**Additional context**
Screenshots, examples, etc.
```

## 🔍 Code Review Process

1. **Create a pull request** with clear description
2. **Link related issues** using keywords (fixes #123)
3. **Wait for review** from maintainers
4. **Address feedback** promptly
5. **Keep PRs focused** - one feature per PR

### Pull Request Template
```markdown
**Description**
Brief description of changes

**Type of change**
- [ ] Bug fix
- [ ] New feature
- [ ] Breaking change
- [ ] Documentation update

**Testing**
- [ ] Tested locally
- [ ] Added/updated tests
- [ ] Tested with Docker client

**Checklist**
- [ ] Code follows style guidelines
- [ ] Self-review completed
- [ ] Comments added for complex code
- [ ] Documentation updated
```

## 📚 Documentation

Help improve documentation:

- Fix typos or unclear instructions
- Add examples for common use cases
- Improve API documentation
- Add troubleshooting guides
- Update setup instructions

## 🚦 Release Process

Releases follow semantic versioning:
- **Major** (v1.0.0): Breaking changes
- **Minor** (v0.1.0): New features, backward compatible
- **Patch** (v0.0.1): Bug fixes

## 📄 License

By contributing, you agree that your contributions will be licensed under the MIT License.

## 🤝 Code of Conduct

- Be respectful and inclusive
- Welcome newcomers
- Focus on constructive feedback
- Help others learn and grow

## 📞 Getting Help

- **GitHub Issues**: For bugs and features
- **Discussions**: For questions and ideas
- **Discord/Slack**: [If available]

## 🙏 Recognition

Contributors will be:
- Listed in README.md
- Mentioned in release notes
- Given credit in commit history

Thank you for contributing! 🎉