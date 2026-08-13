# Troubleshooting Guide

## Common Issues and Solutions

### Connection Issues

#### Error: "Connection refused"
```
Error: failed to get project: connection refused
```

**Causes**: 
- SonarQube is not running
- Wrong URL
- Network firewall blocking connection
- Wrong port

**Solutions**:
```bash
# Check if SonarQube is running
curl http://localhost:9000/api/system/status

# Try with explicit port
./sonar-reporter --url http://localhost:9000

# Check if service is listening
lsof -i :9000

# Test network connectivity
ping localhost
telnet localhost 9000
```

#### Error: "Connection timeout"
```
Error: context deadline exceeded
```

**Causes**:
- Network latency
- SonarQube is slow to respond
- Firewall packet dropping

**Solutions**:
- Check SonarQube status via UI
- Verify network connectivity
- Check if SonarQube is under heavy load
- Try from a different network

---

### Authentication Issues

#### Error: "authentication failed: check token"
```
Error: authentication failed: check token
```

**Causes**:
- Token is expired
- Token is invalid/revoked
- Token has wrong permissions
- Token was copied incorrectly

**Solutions**:
```bash
# Generate a new token in SonarQube UI
# 1. Go to http://localhost:9000
# 2. Click avatar → My Account → Security
# 3. Click "Generate Tokens"
# 4. Create new token

# Verify token is correctly set
echo $SONAR_TOKEN

# Try with explicit token
./sonar-reporter \
  --url http://localhost:9000 \
  --project my-api \
  --token "squ_1234567890..."  # Use the exact token

# Check token permissions in SonarQube UI
# User must have "Browse" permission
```

#### Error: "access forbidden: insufficient permissions"
```
Error: access forbidden: insufficient permissions
```

**Causes**:
- User doesn't have Browse permission on project
- Token belongs to a user without permissions
- Project is private and user can't access it

**Solutions**:
```bash
# In SonarQube UI:
# 1. Go to Administration → Projects
# 2. Select your project
# 3. Click "Users"
# 4. Add your user with "Browse" permission

# Or check current permissions
# In Administration → Security → Users
# Verify the user has required permissions
```

---

### Project Issues

#### Error: "project not found"
```
Error: project not found
```

**Causes**:
- Project key is incorrect
- Project hasn't been analyzed yet
- Project was deleted
- Project is in a different SonarQube instance

**Solutions**:
```bash
# List all available projects
curl -s http://localhost:9000/api/projects/search \
  -u "YOUR_TOKEN:" | jq '.components[].key'

# Use exact project key
./sonar-reporter --project correct-project-key

# Verify project exists
curl -s http://localhost:9000/api/projects/search?projects=my-api

# Make sure project has been analyzed at least once
# Run analysis first if needed
```

---

### Output/Report Issues

#### Reports directory not created
```
Error: Failed to create output directory
```

**Causes**:
- No write permission in directory
- Parent directory doesn't exist
- Disk is full
- File permission denied

**Solutions**:
```bash
# Use home directory
./sonar-reporter --output ~/reports

# Use absolute path
./sonar-reporter --output /tmp/reports

# Check permissions
ls -la ./
chmod 755 .

# Check disk space
df -h
```

#### HTML report won't open
```
Report generated but HTML file won't display in browser
```

**Causes**:
- File is too large (unlikely)
- Browser security restrictions
- Missing file

**Solutions**:
```bash
# Verify file exists
ls -la ./reports/*.html

# Try opening with different browser
open ./reports/my-api-*.html

# Check file size
du -h ./reports/*.html

# Try viewing in text editor first
cat ./reports/my-api-*.html | head -50
```

#### JSON file corrupted or invalid
```
Error: Invalid JSON in report
```

**Causes**:
- Report generation interrupted
- Special characters in issue messages
- Unicode encoding issues

**Solutions**:
```bash
# Validate JSON syntax
jq . ./reports/*.json

# Check file size (should be > 1KB)
ls -la ./reports/*.json

# Regenerate report
./sonar-reporter --project my-api --format json

# Check if encoding is UTF-8
file ./reports/*.json
```

---

### Performance Issues

#### Reporter is slow / hangs
```
Reporter appears to hang or is very slow
```

**Causes**:
- Large project with many issues
- Slow network connection
- SonarQube server is slow
- API timeout reached

**Solutions**:
```bash
# Enable verbose mode to see progress
./sonar-reporter --verbose

# Check SonarQube performance
curl http://localhost:9000/api/system/status

# Monitor network
# On macOS: Network Utility
# On Linux: nethogs, iftop
# On Windows: Task Manager → Performance

# Check server load
# In SonarQube UI: Administration → System

# Increase timeout (modify client.go):
# Change httpClient timeout from 30s to 60s

# Try smaller reports first
# Generate for single component instead of whole project
```

#### Out of memory
```
Runtime error: memory allocation failed
```

**Causes**:
- Project is extremely large (100k+ issues)
- Not enough RAM available
- Memory leak in application

**Solutions**:
```bash
# Check available RAM
free -h  # Linux
vm_stat  # macOS
systeminfo | find "Available"  # Windows

# Close other applications
# Free up RAM

# Rebuild with optimizations
go build -ldflags="-s -w" -o sonar-reporter ./cmd/sonar-reporter/

# Report memory usage
/usr/bin/time -v ./sonar-reporter  # Linux/macOS
```

---

### Docker Issues

#### Docker build fails
```
Error during docker build
```

**Solutions**:
```bash
# Check Docker is running
docker ps

# Clear Docker cache
docker system prune

# Rebuild without cache
docker build --no-cache -t sonar-reporter:latest .

# Check Docker disk space
docker system df

# View build logs in detail
docker build -v -t sonar-reporter:latest .
```

#### Docker compose fails
```
Error with docker compose
```

**Solutions**:
```bash
# Check docker-compose.yml syntax
docker compose config

# View service logs
docker compose logs sonar-reporter

# Rebuild services
docker compose up --build

# Remove old containers
docker compose down
docker volume prune
```

#### Cannot reach SonarQube from Docker
```
Docker container cannot connect to SonarQube
```

**Solutions**:
```bash
# On Docker Desktop (macOS/Windows):
# Use host.docker.internal instead of localhost
./sonar-reporter --url http://host.docker.internal:9000

# On Linux, find gateway IP:
docker run -it alpine sh
# Inside container:
/sbin/ip route | grep default | awk '{print $3}'
# Use that IP with port 9000

# Or create custom Docker network:
docker network create sonar-net
docker run --network sonar-net ...
```

---

### CLI/Flag Issues

#### Flag parsing errors
```
Error: flag provided but not defined
```

**Causes**:
- Typo in flag name
- Wrong flag format
- Missing value for flag

**Solutions**:
```bash
# Check valid flags
./sonar-reporter -help

# Use correct format
--flag value    # Correct
--flag=value    # Also correct
--flag  # Wrong for flags that need values

# Example:
./sonar-reporter --url http://localhost:9000
./sonar-reporter --url=http://localhost:9000  # Also works
```

#### Format flag invalid
```
Unknown format: invalid-format
```

**Causes**:
- Typo in format name
- Unsupported format

**Solutions**:
```bash
# Valid formats are:
--format markdown
--format json
--format html
--format markdown,json,html

# Use lowercase
--format markdown  # Correct
--format Markdown  # Wrong
```

---

### SonarQube Compatibility

#### API endpoint not found
```
Error: API error: 404
```

**Causes**:
- SonarQube version doesn't have endpoint
- Endpoint was removed in newer version
- API path changed

**Solutions**:
```bash
# Check SonarQube version
curl http://localhost:9000/api/system/status | jq '.version'

# Verify API availability
curl http://localhost:9000/api/projects/search

# Check SonarQube API documentation
# For your version at docs.sonarqube.org
```

#### Unexpected API response
```
Error: JSON unmarshaling error
```

**Causes**:
- API response format changed
- SonarQube version incompatible
- Custom SonarQube modifications

**Solutions**:
```bash
# Check actual API response
curl http://localhost:9000/api/projects/search | jq .

# Compare with expected format
# Check internal/model/models.go

# Report issue with:
# - SonarQube version
# - Exact error message
# - API response (sanitized)
```

---

### Development Issues

#### Tests failing
```
go test ./... fails
```

**Solutions**:
```bash
# Run with verbose output
go test -v ./...

# Run specific test
go test -v -run TestName ./...

# Check test coverage
go test -cover ./...

# Run with race detector
go test -race ./...
```

#### Build failing
```
go build fails
```

**Solutions**:
```bash
# Clean build cache
go clean -cache

# Download dependencies
go mod download

# Tidy dependencies
go mod tidy

# Update dependencies
go get -u

# Check for syntax errors
go vet ./...
```

---

## Getting Help

If you can't resolve the issue:

1. **Enable verbose mode**:
   ```bash
   ./sonar-reporter --verbose
   ```

2. **Collect information**:
   - SonarQube version
   - Reporter version/commit
   - Go version (`go version`)
   - OS and architecture
   - Full error message
   - Steps to reproduce

3. **Check logs**:
   - SonarQube logs: `/opt/sonarqube/logs/`
   - System logs: `journalctl` (Linux), `Console.app` (macOS)

4. **Review documentation**:
   - [README.md](README.md) - Full documentation
   - [EXAMPLES.md](EXAMPLES.md) - Usage patterns
   - [IMPLEMENTATION.md](IMPLEMENTATION.md) - Technical details

5. **Report the issue**:
   Include all information from "Collect information" above

---

## Performance Tuning

### For Large Projects

```bash
# Increase Go garbage collection
export GOGC=50

# Run with CPU profiling
go run -cpuprofile=cpu.prof ./cmd/sonar-reporter/

# Analyze profile
go tool pprof cpu.prof
```

### For Memory Constrained Systems

```bash
# Build with optimizations
go build -ldflags="-s -w" ./cmd/sonar-reporter/

# This strips debug symbols, reduces size from 8.5MB to ~5MB
```

### For Network Bottlenecks

- Increase connection timeout in `internal/sonar/client.go`
- Run reporter close to SonarQube server
- Check network bandwidth: `iperf` or `speedtest`

---

## Debugging Tips

### Enable all logging

```bash
./sonar-reporter \
  --url http://localhost:9000 \
  --project my-api \
  --token "$SONAR_TOKEN" \
  --verbose
```

### Capture API responses

```bash
# Modify client.go to log responses
// In get() function, add:
// fmt.Printf("Response: %s\n", string(body))
```

### Use curl to test APIs

```bash
# Test system status
curl -u "TOKEN:" http://localhost:9000/api/system/status

# Test project search
curl -u "TOKEN:" http://localhost:9000/api/projects/search

# Pretty print JSON
curl -s -u "TOKEN:" ... | jq .
```

### Monitor HTTP traffic

```bash
# Using mitmproxy on macOS
brew install mitmproxy
mitmproxy -p 8080

# Configure reporter to use proxy
# or use tcpdump/wireshark
```
