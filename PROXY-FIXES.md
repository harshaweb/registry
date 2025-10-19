# 🔧 Container Registry Proxy/Tunnel Fixes

## Issues Fixed for Proxy/Tunnel Usage

### ❌ **Previous Problem:**
When using DevTunnels or proxies like `zzr3r5qm-5000.use.devtunnels.ms`, you got:
```
unknown: failed commit on ref "layer-sha256:...": unexpected status from PUT request to https://...: 404 Not Found
```

### ✅ **Root Causes Identified & Fixed:**

#### 1. **Incorrect Location Headers**
- **Problem**: Location headers used local URLs (`/v2/...`) instead of full proxy URLs
- **Fix**: Added `getBaseURL()` function that detects proxy headers:
  - `X-Forwarded-Proto` → Uses HTTPS when tunneled
  - `X-Forwarded-Host` → Uses tunnel hostname
  - Returns proper base URL: `https://zzr3r5qm-5000.use.devtunnels.ms`

#### 2. **Upload Session Management**
- **Problem**: Sessions might expire or get lost during long uploads
- **Fix**: 
  - Added `LastAccess` timestamp to track session activity
  - Automatic cleanup of sessions older than 30 minutes
  - Better session debugging with `getSessionUUIDs()`

#### 3. **Enhanced Error Logging**
- **Problem**: Minimal logging made debugging difficult
- **Fix**:
  - Detailed logging for upload session creation/completion
  - Session not found errors show available sessions
  - Upload progress tracking

#### 4. **Session Status Endpoint**
- **Problem**: No way to check upload session status
- **Fix**: Added `GET /v2/{name}/blobs/uploads/{uuid}` endpoint

## 🚀 **Improvements Made:**

### **Proxy Detection:**
```go
func getBaseURL(r *http.Request) string {
    scheme := "http"
    if r.Header.Get("X-Forwarded-Proto") != "" {
        scheme = r.Header.Get("X-Forwarded-Proto")
    }
    
    host := r.Host
    if r.Header.Get("X-Forwarded-Host") != "" {
        host = r.Header.Get("X-Forwarded-Host")
    }
    
    return fmt.Sprintf("%s://%s", scheme, host)
}
```

### **Session Timeout Management:**
```go
type UploadSession struct {
    UUID       string
    Repository string
    StartedAt  time.Time
    Data       []byte
    LastAccess time.Time  // NEW: Track activity
}
```

### **Better Location Headers:**
- **Before**: `Location: /v2/queue/blobs/uploads/123`
- **After**: `Location: https://zzr3r5qm-5000.use.devtunnels.ms/v2/queue/blobs/uploads/123`

## 🧪 **Testing the Fixes:**

### Test with your tunnel:
```bash
# This should now work without 404 errors
docker push zzr3r5qm-5000.use.devtunnels.ms/queue:latest
```

### Monitor the logs:
The registry now provides detailed logging:
```
2025/10/19 16:30:15 Started upload session 1760870615123456789 for queue, Location: https://zzr3r5qm-5000.use.devtunnels.ms/v2/queue/blobs/uploads/1760870615123456789
2025/10/19 16:30:16 Upload chunk processed for 1760870615123456789, total size: 1024 bytes
2025/10/19 16:30:17 Upload completed successfully for queue, digest: sha256:abc123..., size: 2048 bytes
```

## 🎯 **Expected Behavior Now:**

1. **✅ Proper tunnel URL handling**
2. **✅ Session persistence during uploads**
3. **✅ Automatic cleanup of old sessions**
4. **✅ Detailed error logging for debugging**
5. **✅ Support for concurrent uploads**

## 🔍 **If Issues Persist:**

Run the test script:
```cmd
.\test-proxy.bat
```

Check the registry logs for:
- Session creation confirmations
- Proper Location headers with tunnel URLs
- Any remaining 404 errors

The registry should now handle your DevTunnel proxy correctly! 🎉