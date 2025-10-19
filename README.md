# Simple Container Registry

A very simple Docker container registry implementation in Go that supports basic push and pull operations.

## Features

- Docker Registry HTTP API V2 compatible
- Push container images
- Pull container images
- File-based storage
- No authentication (simple setup)

## Running the Registry

```bash
go run main.go
```

The registry will start on port 5000.

## Usage Examples

### 1. Test the registry is running
```bash
curl http://localhost:5000/v2/
```

### 2. Push an image

First, tag an existing image to point to your registry:
```bash
docker tag nginx:latest localhost:5000/my-nginx:latest
```

Then push it:
```bash
docker push localhost:5000/my-nginx:latest
```

### 3. Pull an image

```bash
docker pull localhost:5000/my-nginx:latest
```

### 4. Configure Docker to use insecure registry (if needed)

Add the following to your Docker daemon configuration (`/etc/docker/daemon.json` on Linux, or through Docker Desktop settings on Windows/Mac):

```json
{
  "insecure-registries": ["localhost:5000"]
}
```

Then restart Docker.

## Storage

- **Manifests**: Stored in `./storage/manifests/` as JSON files
- **Blobs**: Stored in `./storage/blobs/` with SHA256 digest as filename

## API Endpoints

The registry implements the following Docker Registry HTTP API V2 endpoints:

- `GET /v2/` - Registry ping
- `GET /v2/{name}/manifests/{reference}` - Get image manifest
- `PUT /v2/{name}/manifests/{reference}` - Push image manifest
- `GET /v2/{name}/blobs/{digest}` - Get blob (layer data)
- `HEAD /v2/{name}/blobs/{digest}` - Check if blob exists
- `POST /v2/{name}/blobs/uploads/` - Start blob upload
- `PATCH /v2/{name}/blobs/uploads/{uuid}` - Upload blob chunk
- `PUT /v2/{name}/blobs/uploads/{uuid}` - Complete blob upload

## Notes

- This is a **very simple** implementation for development/testing purposes
- No authentication or authorization
- No garbage collection
- No clustering support
- File-based storage only
- Not production-ready

## Dependencies

- [gorilla/mux](https://github.com/gorilla/mux) - HTTP router

## Building

```bash
go build -o registry main.go
./registry
```