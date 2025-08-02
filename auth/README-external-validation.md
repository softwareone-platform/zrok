# External validation for share requests in zrok

This module adds the ability to externally validate share requests via HTTP call after limits checking.

## How it works

1. User executes `zrok share ...` command
2. zrok controller checks limits
3. **NEW**: Controller makes HTTP POST request to external validation server
4. If external server returns `allowed: false`, share is rejected
5. If `allowed: true`, share is created

## Installation

### 1. Update zrok controller configuration

Add `external_validation` section to your `/etc/zrok-controller/config.yml`:

```yaml
v: 4
admin:
  secrets:
    - your-admin-secret

endpoint:
  host: 0.0.0.0
  port: 18080

# Внешняя валидация share запросов
external_validation:
  enabled: true
  url: "http://your-validation-server.com/validate-share"
  timeout: 10s
  headers:
    Authorization: "Bearer your-api-key"
    X-Custom-Header: "custom-value"

# Other settings...
store:
  path: /var/lib/zrok-controller/sqlite3.db
  type: sqlite3

ziti:
  api_endpoint: https://ziti.ext.s1.today:80/edge/management/v1
  username: admin
```

### 2. Start validation server

#### Option A: Python Flask server

```bash
# Install Flask
pip install flask

# Start server
python3 example-validation-server.py
```

#### Option B: Custom server

Create HTTP server that accepts POST requests to `/validate-share` and returns JSON:

```json
{
  "allowed": true,
  "reason": "All validation checks passed"
}
```

or

```json
{
  "allowed": false,
  "reason": "User not authorized"
}
```

## HTTP request format

### Request (from zrok controller)

```json
{
  "account_id": 123,
  "email": "user@example.com",
  "share_mode": "private",
  "backend_mode": "proxy",
  "reserved": true,
  "unique_name": "myapp",
  "target": "http://localhost:8080",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

### Response (from validation server)

```json
{
  "allowed": true,
  "reason": "All validation checks passed"
}
```

## Validation rules examples

### 1. Allow only specific users

```python
ALLOWED_USERS = ["user1@example.com", "user2@example.com"]

if email not in ALLOWED_USERS:
    return {"allowed": False, "reason": "User not authorized"}
```

### 2. Forbid specific backend modes

```python
FORBIDDEN_MODES = ["vpn", "socks"]

if backend_mode in FORBIDDEN_MODES:
    return {"allowed": False, "reason": "Backend mode forbidden"}
```

### 3. Check target URL

```python
FORBIDDEN_TARGETS = ["localhost:22", "localhost:3306"]

for forbidden in FORBIDDEN_TARGETS:
    if forbidden in target:
        return {"allowed": False, "reason": "Target contains forbidden pattern"}
```

### 4. Time-based restrictions

```python
from datetime import datetime, time

current_time = datetime.now().time()
if current_time < time(9, 0) or current_time > time(18, 0):
    return {"allowed": False, "reason": "Sharing only allowed during business hours"}
```

## Monitoring

### zrok controller logs

```bash
# View logs
journalctl -u zrok-controller -f

# Search for validation
grep "external validation" /var/log/zrok-controller.log
```

### Validation server logs

```bash
# Flask server outputs logs to stdout
python3 example-validation-server.py
```

## Security

### 1. Authentication

Use headers for authentication:

```yaml
external_validation:
  headers:
    Authorization: "Bearer your-secret-token"
    X-API-Key: "your-api-key"
```

### 2. HTTPS

For production use HTTPS:

```yaml
external_validation:
  url: "https://your-validation-server.com/validate-share"
```

### 3. Timeouts

Set reasonable timeouts:

```yaml
external_validation:
  timeout: 5s  # Not too long
```

## Debugging

### Enable debug logs

```yaml
# In zrok configuration
external_validation:
  enabled: true
  url: "http://localhost:8080/validate-share"
  timeout: 10s
```

### Test validation server

```bash
# Test request
curl -X POST http://localhost:8080/validate-share \
  -H "Content-Type: application/json" \
  -d '{
    "account_id": 123,
    "email": "test@example.com",
    "share_mode": "private",
    "backend_mode": "proxy",
    "reserved": false,
    "target": "http://localhost:8080",
    "timestamp": "2024-01-15T10:30:00Z"
  }'
```

## Disabling

To disable external validation:

```yaml
external_validation:
  enabled: false
```

or simply remove the `external_validation` section from configuration.

## Performance

- HTTP request is executed synchronously
- Default timeout: 10 seconds
- If network error occurs, share is rejected
- Recommended to use fast validation server 