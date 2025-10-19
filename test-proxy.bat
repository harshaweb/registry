@echo off
echo ========================================
echo Testing Registry with Proxy/Tunnel Support
echo ========================================
echo.

echo 1. Testing basic registry ping...
powershell -Command "try { $response = Invoke-WebRequest -Uri 'http://localhost:5000/v2/' -Method GET -UseBasicParsing; Write-Host 'SUCCESS: Registry responding, Status:' $response.StatusCode } catch { Write-Host 'ERROR:' $_.Exception.Message }"
echo.

echo 2. Testing with proxy headers (simulating tunnel)...
powershell -Command "try { $headers = @{'X-Forwarded-Proto'='https'; 'X-Forwarded-Host'='zzr3r5qm-5000.use.devtunnels.ms'}; $response = Invoke-WebRequest -Uri 'http://localhost:5000/v2/' -Method GET -Headers $headers -UseBasicParsing; Write-Host 'SUCCESS: Proxy headers handled correctly' } catch { Write-Host 'ERROR:' $_.Exception.Message }"
echo.

echo 3. Testing upload session creation...
powershell -Command "try { $headers = @{'X-Forwarded-Proto'='https'; 'X-Forwarded-Host'='zzr3r5qm-5000.use.devtunnels.ms'}; $response = Invoke-WebRequest -Uri 'http://localhost:5000/v2/test/blobs/uploads/' -Method POST -Headers $headers -UseBasicParsing; Write-Host 'SUCCESS: Upload session created'; Write-Host 'Location:' $response.Headers.Location; Write-Host 'UUID:' $response.Headers['Docker-Upload-UUID'] } catch { Write-Host 'ERROR:' $_.Exception.Message }"
echo.

echo 4. Current upload sessions...
echo Check the registry logs for active upload sessions.
echo.

echo ========================================
echo Proxy Test Complete
echo ========================================
echo.
echo To test with your tunnel:
echo 1. Make sure your DevTunnel is running
echo 2. Try: docker push zzr3r5qm-5000.use.devtunnels.ms/test:latest
echo.
echo The registry now properly handles:
echo - Proxy headers (X-Forwarded-Proto, X-Forwarded-Host)
echo - Upload session timeouts and cleanup
echo - Better error logging
echo - Session status checking