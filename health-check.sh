#!/bin/bash

echo "========================================"
echo "Container Registry Health Check"
echo "========================================"
echo

echo "1. Testing Registry API Endpoint..."
if curl -s http://localhost:5000/v2/ > /dev/null; then
    echo "✅ SUCCESS: Registry is responding"
else
    echo "❌ ERROR: Registry not responding"
fi
echo

echo "2. Checking Storage Directories..."
if [ -d "storage/blobs" ]; then
    echo "✅ SUCCESS: Blobs directory exists"
else
    echo "❌ ERROR: Blobs directory missing"
fi

if [ -d "storage/manifests" ]; then
    echo "✅ SUCCESS: Manifests directory exists"
else
    echo "❌ ERROR: Manifests directory missing"
fi
echo

echo "3. Checking Stored Images..."
echo "Manifests:"
if ls storage/manifests/ 2>/dev/null | head -5; then
    :
else
    echo "No manifests found"
fi
echo

echo "Blobs:"
if ls storage/blobs/ 2>/dev/null | head -5; then
    :
else
    echo "No blobs found"
fi
echo

echo "4. Docker Registry Test Commands..."
echo "To test push/pull functionality, run these commands:"
echo
echo "  # Pull a small image first"
echo "  docker pull hello-world:latest"
echo
echo "  # Tag it for your registry"
echo "  docker tag hello-world:latest localhost:5000/hello-world:test"
echo
echo "  # Push to your registry"
echo "  docker push localhost:5000/hello-world:test"
echo
echo "  # Remove local copy"
echo "  docker rmi localhost:5000/hello-world:test"
echo
echo "  # Pull from your registry"
echo "  docker pull localhost:5000/hello-world:test"
echo

echo "5. Registry Configuration Check..."
echo "Make sure Docker is configured for insecure registries:"
echo "Add \"localhost:5000\" to Docker daemon configuration"
echo

echo "========================================"
echo "Health Check Complete"
echo "========================================"