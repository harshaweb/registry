@echo off
echo Testing Container Registry...
echo.

echo 1. Testing registry ping...
curl -s http://localhost:5000/v2/
echo.
echo.

echo 2. Testing with a real Docker image...
echo Please run these commands manually:
echo.
echo   docker tag hello-world:latest localhost:5000/hello-world:latest
echo   docker push localhost:5000/hello-world:latest
echo   docker rmi localhost:5000/hello-world:latest
echo   docker pull localhost:5000/hello-world:latest
echo.

echo Note: Make sure Docker is running and configured for insecure registries
echo Add "localhost:5000" to your Docker daemon's insecure-registries configuration