# 🐳 Simple Container Registry

A lightweight, Docker-compatible container registry implementation in Go that supports push and pull operations with proxy/tunnel support.

![Go](https://img.shields.io/badge/go-%2300ADD8.svg?style=for-the-badge&logo=go&logoColor=white)
![Docker](https://img.shields.io/badge/docker-%230db7ed.svg?style=for-the-badge&logo=docker&logoColor=white)

## ✨ Features

- 🚀 **Docker Registry HTTP API v2** compatible
- 📤 **Push** container images and layers
- 📥 **Pull** container images and layers  
- 🌐 **Proxy/Tunnel support** (DevTunnels, ngrok, etc.)
- 💾 **File-based storage** (no database required)
- 🧹 **Automatic session cleanup**
- 🔍 **Detailed logging** for debugging
- ⚡ **Concurrent upload support**
- 🖥️ **Windows compatible** (safe file naming)

## 🏗️ Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Docker Client │────│  Your Registry  │────│  File Storage   │
│                 │    │  (Port 5000)    │    │                 │
│ docker push/pull│    │                 │    │ ./storage/      │
└─────────────────┘    └─────────────────┘    └─────────────────┘
```

## 🚀 Quick Start

### Prerequisites

- [Go 1.20+](https://golang.org/dl/)
- [Docker](https://docs.docker.com/get-docker/)
- Git

### 1. Clone & Setup

```bash
git clone <your-repo-url>
cd registry
```

### 2. Install Dependencies

```bash
go mod download
```

### 3. Run the Registry

```bash
go run main.go
```

The registry will start on port **5000** and create storage directories automatically.

```
📁 storage/
  📁 blobs/       # Container layers and configs
  📁 manifests/   # Image manifests
```

### 4. Configure Docker (Important!)

Add your registry to Docker's insecure registries:

#### For Docker Desktop:
1. Open Docker Desktop Settings
2. Go to **Docker Engine**
3. Add to the configuration:
```json
{
  "insecure-registries": ["localhost:5000"]
}
```
4. Click **Apply & Restart**

#### For Linux Docker:
Edit `/etc/docker/daemon.json`:
```json
{
  "insecure-registries": ["localhost:5000"]
}
```

Restart Docker:
```bash
sudo systemctl restart docker
```

## 📖 Usage Examples

### Basic Push/Pull

```bash
# Pull an image
docker pull hello-world:latest

# Tag for your registry
docker tag hello-world:latest localhost:5000/hello-world:v1

# Push to your registry
docker push localhost:5000/hello-world:v1

# Remove local copy
docker rmi localhost:5000/hello-world:v1

# Pull from your registry
docker pull localhost:5000/hello-world:v1
```

### With Complex Images

```bash
# Tag and push a larger image
docker tag nginx:latest localhost:5000/my-nginx:latest
docker push localhost:5000/my-nginx:latest

# Pull it back
docker pull localhost:5000/my-nginx:latest
```

## 🌐 Proxy/Tunnel Usage

Perfect for development with tunneling services!

### With DevTunnels

```bash
# Start your registry
go run main.go

# In another terminal, create tunnel
devtunnel host -p 5000

# Use the tunnel URL
docker push your-tunnel-url.use.devtunnels.ms/myapp:latest
docker pull your-tunnel-url.use.devtunnels.ms/myapp:latest
```

### With ngrok

```bash
# Start registry
go run main.go

# Create tunnel
ngrok http 5000

# Use ngrok URL
docker push abc123.ngrok.io/myapp:latest
```

## 🔧 API Endpoints

### Registry Health
```http
GET /v2/
```

### Manifests
```http
GET /v2/{name}/manifests/{reference}
PUT /v2/{name}/manifests/{reference}
```

### Blobs
```http
GET /v2/{name}/blobs/{digest}
HEAD /v2/{name}/blobs/{digest}
```

### Upload Operations
```http
POST /v2/{name}/blobs/uploads/
PATCH /v2/{name}/blobs/uploads/{uuid}
PUT /v2/{name}/blobs/uploads/{uuid}
GET /v2/{name}/blobs/uploads/{uuid}
```

## 🧪 Testing

### Health Check
```bash
# Run comprehensive health check
./health-check.bat   # Windows
./health-check.sh    # Linux/Mac

# Or test manually
curl http://localhost:5000/v2/
```

### Proxy Testing
```bash
# Test proxy header handling
./test-proxy.bat     # Windows
```

## 📊 Monitoring

### View Stored Images
```bash
# List manifests
ls storage/manifests/

# List blobs  
ls storage/blobs/
```

### Check Logs
The registry provides detailed logging:
```
2025/10/19 16:30:15 Starting container registry on :5000
2025/10/19 16:30:20 POST start upload for: myapp
2025/10/19 16:30:21 Started upload session 1760870615123456789
2025/10/19 16:30:25 Upload completed successfully for myapp, digest: sha256:abc123...
```

## ⚙️ Configuration

### Environment Variables
```bash
# Port (default: 5000)
PORT=8080 go run main.go

# Storage location (default: ./storage)
STORAGE_PATH=/data/registry go run main.go
```

### Custom Storage Location
Edit `main.go`:
```go
// Change these paths
os.MkdirAll("/custom/path/blobs", 0755)
os.MkdirAll("/custom/path/manifests", 0755)
```

## 🐛 Troubleshooting

### Common Issues

#### "connection refused"
- ✅ Check if registry is running: `curl http://localhost:5000/v2/`
- ✅ Verify port 5000 is available

#### "http: server gave HTTP response to HTTPS client"
- ✅ Add registry to Docker's `insecure-registries`
- ✅ Use `http://` not `https://` for local registry

#### "blob upload unknown"
- ✅ Check upload session logs
- ✅ Verify disk space for storage
- ✅ Try smaller image first

#### "manifest unknown"
- ✅ Ensure image was pushed successfully
- ✅ Check manifest files in `storage/manifests/`

### Debug Mode
Enable verbose logging:
```go
log.SetLevel(log.DebugLevel)
```

## 🏗️ Building

### Build Binary
```bash
go build -o registry main.go
./registry
```

### Cross-Platform Build
```bash
# Linux
GOOS=linux GOARCH=amd64 go build -o registry-linux main.go

# Windows
GOOS=windows GOARCH=amd64 go build -o registry.exe main.go

# Mac
GOOS=darwin GOARCH=amd64 go build -o registry-mac main.go
```

### Docker Build
```dockerfile
FROM golang:1.20-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o registry main.go

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/
COPY --from=builder /app/registry .
EXPOSE 5000
CMD ["./registry"]
```

## 📁 Project Structure

```
registry/
├── main.go                 # Main registry implementation
├── go.mod                  # Go dependencies
├── go.sum                  # Dependency checksums
├── README.md               # This file
├── health-check.bat        # Health check script
├── test-proxy.bat          # Proxy testing script
├── STATUS-REPORT.md        # Registry status report
├── PROXY-FIXES.md          # Proxy implementation details
└── storage/                # Data storage
    ├── blobs/             # Container layers
    └── manifests/         # Image manifests
```

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## ⚠️ Limitations

- **No authentication** - For development/testing only
- **No garbage collection** - Storage grows over time
- **No clustering** - Single instance only
- **No SSL/TLS** - Use reverse proxy for production

## 🎯 Use Cases

- ✅ **Local development** registry
- ✅ **CI/CD pipeline** testing
- ✅ **Docker registry** learning/prototyping
- ✅ **Air-gapped environments**
- ❌ **Production use** (use Harbor, GitLab Registry, etc.)

## 📚 Resources

- [Docker Registry HTTP API V2](https://docs.docker.com/registry/spec/api/)
- [OCI Distribution Specification](https://github.com/opencontainers/distribution-spec)
- [Docker Registry Implementation](https://github.com/distribution/distribution)

---

Made with ❤️ for container enthusiasts