# 🚀 DEPLOYMENT GUIDE - Neuropulse X6-V1.0.0

## Pre-Deployment Checklist

- [ ] Go 1.21 or later installed
- [ ] Source code cloned from repository
- [ ] All dependencies resolved (`go mod tidy`)
- [ ] Code compiled successfully (`go build -o neuropulse-x6 main.go`)
- [ ] Tests pass (`make test`)
- [ ] Documentation reviewed (README.md, EXAMPLES.md)
- [ ] Configuration reviewed (config.env)

---

## Development Deployment

### Local Development Environment

```bash
# 1. Clone repository
cd /path/to/projects
git clone https://github.com/neuropulse/x6-v1.git Neuropulse-X6-V1.0.0
cd Neuropulse-X6-V1.0.0

# 2. Install dependencies
go mod tidy

# 3. Build locally
make build

# 4. Test locally
make test

# 5. Run with sample
echo "Your text here..." | ./neuropulse-x6 -compression 0.5
```

---

## Production Deployment

### Option 1: Direct Binary Installation

```bash
# 1. Build optimized binary
GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o neuropulse-x6 main.go

# 2. Copy to production server
scp neuropulse-x6 user@prod-server:/opt/neuropulse/bin/

# 3. Make executable
chmod +x /opt/neuropulse/bin/neuropulse-x6

# 4. Create symlink for easy access
ln -s /opt/neuropulse/bin/neuropulse-x6 /usr/local/bin/neuropulse-x6

# 5. Verify installation
neuropulse-x6 -version
```

### Option 2: System Package Installation

```bash
# Using Makefile
make install

# Verify installation
which neuropulse-x6
neuropulse-x6 -version
```

### Option 3: Docker Deployment

Create `Dockerfile`:
```dockerfile
FROM golang:1.21-alpine

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY main.go .
RUN go build -ldflags="-s -w" -o neuropulse-x6 main.go

ENTRYPOINT ["./neuropulse-x6"]
```

Build and run:
```bash
docker build -t neuropulse-x6:v1.0.0 .
docker run -v /data:/data neuropulse-x6:v1.0.0 -input /data/document.txt -compression 0.5
```

### Option 4: Kubernetes Deployment

Create `kubernetes.yaml`:
```yaml
apiVersion: v1
kind: Pod
metadata:
  name: neuropulse-x6
spec:
  containers:
  - name: neuropulse
    image: neuropulse-x6:v1.0.0
    command: ["./neuropulse-x6"]
    args: ["-input", "/data/document.txt", "-compression", "0.5"]
    volumeMounts:
    - name: data
      mountPath: /data
  volumes:
  - name: data
    hostPath:
      path: /path/to/data
```

Deploy:
```bash
kubectl apply -f kubernetes.yaml
```

---

## Configuration for Production

### Edit config.env

```bash
# Set environment for production
DEPLOYMENT_ENV=production

# Increase resource limits if needed
MEMORY_LIMIT=200
CPU_THREADS=4

# Disable verbose logging
LOG_LEVEL=error
VERBOSE_OUTPUT=false

# Enable caching for better performance
ENABLE_CACHING=true
CONCEPT_CACHE_SIZE=5000
```

### Environment Variables

```bash
export NEUROPULSE_MODE=production
export NEUROPULSE_LOG_LEVEL=error
export NEUROPULSE_MAX_MEMORY=200MB
```

---

## API Server Deployment

For REST API integration:

```go
// server.go (example)
package main

import (
	"encoding/json"
	"http"
	"net/http"
	"strconv"
)

func summarizeHandler(w http.ResponseWriter, r *http.Request) {
	text := r.FormValue("text")
	compression, _ := strconv.ParseFloat(r.FormValue("compression"), 64)
	mode := r.FormValue("mode")
	
	if mode == "" {
		mode = "auto"
	}
	
	engine := NewSummaryEngine(compression, mode)
	result := engine.Summarize(text)
	
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

func main() {
	http.HandleFunc("/api/summarize", summarizeHandler)
	http.ListenAndServe(":8080", nil)
}
```

Start server:
```bash
go run server.go
# API available at http://localhost:8080/api/summarize
```

---

## Monitoring and Logging

### Setup Logging

```bash
# Create log directory
mkdir -p /var/log/neuropulse

# Configure log rotation
cat > /etc/logrotate.d/neuropulse << 'EOF'
/var/log/neuropulse/*.log {
    daily
    rotate 7
    compress
    delaycompress
    notifempty
    create 0640 neuropulse neuropulse
}
EOF
```

### Health Check Script

```bash
#!/bin/bash
# health_check.sh

BINARY="/usr/local/bin/neuropulse-x6"

# Test binary exists
if [ ! -f "$BINARY" ]; then
    echo "FAIL: Binary not found"
    exit 1
fi

# Test functionality
TEST_TEXT="Test document for health check"
RESULT=$($BINARY -input <(echo "$TEST_TEXT") -compression 0.5)

if [ -z "$RESULT" ]; then
    echo "FAIL: No output"
    exit 1
fi

echo "OK: Health check passed"
exit 0
```

### Monitoring Metrics

```bash
#!/bin/bash
# monitor.sh

while true; do
    echo "=== $(date) ==="
    
    # Memory usage
    ps aux | grep neuropulse-x6 | grep -v grep | awk '{print "Memory:", $6 "KB"}'
    
    # CPU usage
    ps aux | grep neuropulse-x6 | grep -v grep | awk '{print "CPU:", $3 "%"}'
    
    # Process count
    echo "Processes: $(ps aux | grep neuropulse-x6 | grep -v grep | wc -l)"
    
    sleep 60
done
```

---

## Performance Tuning

### System Optimization

```bash
# Increase file descriptor limit
ulimit -n 65535

# Adjust TCP buffer sizes
sysctl -w net.core.rmem_max=134217728
sysctl -w net.core.wmem_max=134217728
sysctl -w net.core.rmem_default=134217728
sysctl -w net.core.wmem_default=134217728
```

### Go Runtime Optimization

```bash
# Enable profiling
GODEBUG=gctrace=1 ./neuropulse-x6 -input file.txt

# Adjust garbage collection
GOGC=200 ./neuropulse-x6 -input file.txt

# Optimize memory allocation
GOMEMLIMIT=100MiB ./neuropulse-x6 -input file.txt
```

---

## Troubleshooting

### Issue: Binary not executable
```bash
chmod +x /path/to/neuropulse-x6
```

### Issue: Permission denied
```bash
# Check permissions
ls -la /opt/neuropulse/bin/neuropulse-x6

# Fix permissions
sudo chown root:root /opt/neuropulse/bin/neuropulse-x6
sudo chmod 755 /opt/neuropulse/bin/neuropulse-x6
```

### Issue: Out of memory
```bash
# Reduce atomic network size or enable swap
swapon /swap_file

# Monitor memory
watch -n 1 'free -h'
```

### Issue: Slow performance
```bash
# Check system resources
top -n 1

# Enable caching in config.env
ENABLE_CACHING=true

# Increase cache sizes
CONCEPT_CACHE_SIZE=10000
PATTERN_CACHE_SIZE=5000
```

---

## Rollback Procedure

```bash
# 1. Keep previous version
cp neuropulse-x6 neuropulse-x6.backup.v1.0.0

# 2. Deploy new version
cp neuropulse-x6.new neuropulse-x6

# 3. If issues occur, rollback
cp neuropulse-x6.backup.v1.0.0 neuropulse-x6

# 4. Restart service
systemctl restart neuropulse
```

---

## Systemd Service Setup

Create `/etc/systemd/system/neuropulse.service`:

```ini
[Unit]
Description=Neuropulse X6 Text Summarization Service
After=network.target

[Service]
Type=simple
User=neuropulse
ExecStart=/usr/local/bin/neuropulse-x6
Restart=always
RestartSec=10
StandardOutput=journal
StandardError=journal

[Install]
WantedBy=multi-user.target
```

Enable and start:
```bash
sudo systemctl daemon-reload
sudo systemctl enable neuropulse
sudo systemctl start neuropulse
sudo systemctl status neuropulse
```

---

## Backup and Recovery

```bash
# Backup binary
tar czf neuropulse-x6-v1.0.0.tar.gz /opt/neuropulse/

# Backup configuration
tar czf neuropulse-config-backup-$(date +%Y%m%d).tar.gz /etc/neuropulse/

# Restore from backup
tar xzf neuropulse-x6-v1.0.0.tar.gz -C /
```

---

## Security Considerations

### File Permissions
```bash
# Restrict access to configuration
chmod 600 /etc/neuropulse/config.env
chown neuropulse:neuropulse /etc/neuropulse/config.env
```

### Input Validation
- Always validate input file size
- Sanitize user input
- Use resource limits

### Logging Security
- Don't log sensitive data
- Secure log file access
- Regular log rotation

---

## Compliance and Audit

### Audit Trail
```bash
# Enable comprehensive logging
LOG_LEVEL=debug
VERBOSE_OUTPUT=true

# Archive logs regularly
tar czf logs-archive-$(date +%Y%m%d).tar.gz /var/log/neuropulse/
```

---

## Support and Maintenance

- **Update Frequency**: Monitor for security patches
- **Backups**: Daily backups of critical configurations
- **Monitoring**: 24/7 system monitoring recommended
- **Documentation**: Keep deployment documentation updated

---

**Deployment completed successfully! ✅**

For issues or questions, refer to:
- README.md - General information
- TROUBLESHOOTING.md - Common issues
- GitHub Issues - Report bugs
