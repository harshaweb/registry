@echo off
echo ========================================
echo Container Registry Health Check
echo ========================================
echo.

echo 1. Testing Registry API Endpoint...
powershell -Command "try { $response = Invoke-WebRequest -Uri 'http://localhost:5000/v2/' -Method GET -UseBasicParsing; Write-Host 'SUCCESS: Registry is responding'; Write-Host 'Status Code:' $response.StatusCode; Write-Host 'API Version:' $response.Headers['Docker-Distribution-API-Version'] } catch { Write-Host 'ERROR: Registry not responding -' $_.Exception.Message }"
echo.

echo 2. Checking Storage Directories...
if exist "storage\blobs" (
    echo SUCCESS: Blobs directory exists
) else (
    echo ERROR: Blobs directory missing
)

if exist "storage\manifests" (
    echo SUCCESS: Manifests directory exists
) else (
    echo ERROR: Manifests directory missing
)
echo.

echo 3. Checking Stored Images...
echo Manifests:
dir /b storage\manifests 2>nul || echo No manifests found
echo.
echo Blobs:
dir /b storage\blobs 2>nul || echo No blobs found
echo.

echo 4. Docker Registry Test Commands...
echo To test push/pull functionality, run these commands:
echo.
echo   # Pull a small image first
echo   docker pull hello-world:latest
echo.
echo   # Tag it for your registry
echo   docker tag hello-world:latest localhost:5000/hello-world:test
echo.
echo   # Push to your registry
echo   docker push localhost:5000/hello-world:test
echo.
echo   # Remove local copy
echo   docker rmi localhost:5000/hello-world:test
echo.
echo   # Pull from your registry
echo   docker pull localhost:5000/hello-world:test
echo.

echo 5. Registry Configuration Check...
echo Make sure Docker is configured for insecure registries:
echo Add "localhost:5000" to Docker Desktop Settings ^> Docker Engine ^> insecure-registries
echo.

echo ========================================
echo Health Check Complete
echo ========================================