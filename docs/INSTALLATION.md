# 🚀 Installation Guide - Capy PaaS

This guide covers Capy PaaS installation in different environments, from local development to production on VPS.

## 📋 Table of Contents

- [Requirements](#requirements)
- [Local Installation (Development)](#local-installation-development)
- [VPS Installation (Production)](#vps-installation-production)
- [Traefik Configuration](#traefik-configuration)
- [First Deploy](#first-deploy)
- [Troubleshooting](#troubleshooting)

---

## 📦 Requirements

### Operating System

- **Linux**: Ubuntu 20.04+, Debian 11+, CentOS 8+
- **macOS**: Monterey (12.0) or higher (development only)
- **Windows**: WSL2 with Ubuntu (development only)

**Recommended for Production**: Ubuntu 22.04 LTS

### Minimum Resources

| Environment | CPU | RAM | Disk |
|-------------|-----|-----|------|
| Development | 1 core | 2 GB | 10 GB |
| Production (5-10 apps) | 1 core | 2 GB | 20 GB |
| Production (20+ apps) | 2 cores | 4 GB | 40 GB |

### Required Software

- **Docker**: 24.0 or higher
- **Docker Compose**: 2.0 or higher
- **Go**: 1.21+ (development only)
- **Git**: 2.30+

---

## 🛠️ Local Installation (Development)

### 1. Install Docker

#### Ubuntu/Debian

```bash
# Remove old versions
sudo apt-get remove docker docker-engine docker.io containerd runc

# Install dependencies
sudo apt-get update
sudo apt-get install ca-certificates curl gnupg lsb-release

# Add Docker official repository
sudo mkdir -p /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg

echo \
  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/ubuntu \
  $(lsb_release -cs) stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

# Install Docker
sudo apt-get update
sudo apt-get install docker-ce docker-ce-cli containerd.io docker-compose-plugin

# Allow using Docker without sudo
sudo usermod -aG docker $USER
newgrp docker

# Verify installation
docker --version
docker compose version
```

#### macOS

```bash
# Install Docker Desktop via Homebrew
brew install --cask docker

# Or download from official website:
# https://www.docker.com/products/docker-desktop/
```

### 2. Install Go

```bash
# Download latest version
wget https://go.dev/dl/go1.21.6.linux-amd64.tar.gz

# Extract
sudo rm -rf /usr/local/go
sudo tar -C /usr/local -xzf go1.21.6.linux-amd64.tar.gz

# Add to PATH (add to ~/.bashrc or ~/.zshrc)
export PATH=$PATH:/usr/local/go/bin
export GOPATH=$HOME/go
export PATH=$PATH:$GOPATH/bin

# Reload shell
source ~/.bashrc

# Verify
go version
```

### 3. Clone Repository

```bash
# Clone project
git clone https://github.com/ericlimabr/capy-paas.git
cd capy

# Or via SSH
git clone git@github.com:ericlimabr/capy-paas.git
cd capy
```

### 4. Configure Environment

```bash
# Copy example file
cp .env.example .env

# Edit configurations (optional)
nano .env
```

**`.env` Example:**

```bash
# Server
SERVER_PORT=8080
SERVER_HOST=0.0.0.0

# Database
DATABASE_PATH=./capy.db

# Docker
DOCKER_SOCKET=/var/run/docker.sock
DOCKER_NETWORK=web

# Traefik
TRAEFIK_NETWORK=web
TRAEFIK_DOMAIN=localhost

# Log
LOG_LEVEL=debug
```

### 5. Create Docker Network

```bash
docker network create web
```

### 6. Start Traefik

```bash
# Via Docker Compose
docker compose up -d traefik

# Check if it's running
docker ps | grep traefik
```

**Expected:**

```
CONTAINER ID   IMAGE           STATUS         PORTS
abc123def456   traefik:v2.10   Up 10 seconds  0.0.0.0:80->80/tcp, 0.0.0.0:443->443/tcp
```

### 7. Install Go Dependencies

```bash
go mod download
```

### 8. Run Capy PaaS

```bash
# Development mode (with hot reload)
go run cmd/server/main.go

# Or compile and run
go build -o capy cmd/server/main.go
./capy
```

**Expected Output:**

```
[GIN-debug] [INFO] Capy PaaS v0.1.0
[GIN-debug] [INFO] Starting server on :8080
[GIN-debug] GET    /health          --> main.HealthCheck
[GIN-debug] POST   /api/v1/app/deploy --> handlers.DeployApp
[GIN-debug] PUT    /api/v1/app/stop/:name --> handlers.StopApp
[GIN-debug] Listening and serving HTTP on :8080
```

### 9. Verify Installation

```bash
# Test health check
curl http://localhost:8080/health

# Expected response:
# {"status":"ok","version":"0.1.0"}
```

✅ **Local installation complete!**

---

## 🌐 VPS Installation (Production)

### 1. Choose a Provider

**Recommendations:**

- [DigitalOcean](https://www.digitalocean.com/) - Droplet at $6/month (1 GB RAM)
- [Hetzner](https://www.hetzner.com/) - VPS at €4.51/month (2 GB RAM)
- [Linode](https://www.linode.com/) - Linode at $5/month (1 GB RAM)
- [Vultr](https://www.vultr.com/) - VPS at $6/month (1 GB RAM)

**Minimum Configuration**: 1 vCPU, 1-2 GB RAM, 20 GB SSD

### 2. Create and Access VPS

```bash
# Connect via SSH (replace IP)
ssh root@192.168.1.100

# Or using SSH key
ssh -i ~/.ssh/id_rsa root@192.168.1.100
```

### 3. Update System

```bash
# Ubuntu/Debian
sudo apt-get update && sudo apt-get upgrade -y

# CentOS/RHEL
sudo yum update -y
```

### 4. Install Docker (VPS)

```bash
# Quick installation script
curl -fsSL https://get.docker.com -o get-docker.sh
sudo sh get-docker.sh

# Enable Docker on boot
sudo systemctl enable docker
sudo systemctl start docker

# Verify
docker --version
```

### 5. Configure Firewall

```bash
# UFW (Ubuntu/Debian)
sudo ufw allow 22/tcp    # SSH
sudo ufw allow 80/tcp    # HTTP
sudo ufw allow 443/tcp   # HTTPS
sudo ufw enable

# Check rules
sudo ufw status
```

### 6. Clone Capy PaaS on VPS

```bash
# Create directory
mkdir -p /opt/capy
cd /opt/capy

# Clone repository
git clone https://github.com/ericlimabr/capy-paas.git .
```

### 7. Configure Domain (DNS)

**In your domain provider panel:**

1. Create an A record pointing to VPS IP:

```
Type: A
Host: @
Value: 192.168.1.100
TTL: 3600
```

2. (Optional) Create wildcard for subdomains:

```
Type: A
Host: *
Value: 192.168.1.100
TTL: 3600
```

**Verify DNS propagation:**

```bash
nslookup yourdomain.com
# Should return VPS IP
```

### 8. Configure Environment Variables (Production)

```bash
cd /opt/capy
nano .env
```

**Production `.env` Example:**

```bash
# Server
SERVER_PORT=8080
SERVER_HOST=0.0.0.0

# Database
DATABASE_PATH=/opt/capy/data/capy.db

# Docker
DOCKER_SOCKET=/var/run/docker.sock
DOCKER_NETWORK=web

# Traefik
TRAEFIK_NETWORK=web
TRAEFIK_DOMAIN=yourdomain.com
TRAEFIK_EMAIL=your@email.com

# HTTPS (Let's Encrypt)
ENABLE_HTTPS=true

# Log
LOG_LEVEL=info
```

### 9. Create Directory Structure

```bash
mkdir -p /opt/capy/data
mkdir -p /opt/capy/logs
mkdir -p /opt/capy/traefik
```

### 10. Configure Traefik (Production)

**Create `docker-compose.yml`:**

```yaml
version: '3.8'

services:
  traefik:
    image: traefik:v2.10
    container_name: capy-traefik
    restart: unless-stopped
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
      - ./traefik/traefik.yml:/traefik.yml:ro
      - ./traefik/acme.json:/acme.json
    networks:
      - web

networks:
  web:
    external: true
```

**Create `traefik/traefik.yml`:**

```yaml
api:
  dashboard: false

entryPoints:
  web:
    address: ":80"
    http:
      redirections:
        entryPoint:
          to: websecure
          scheme: https
  websecure:
    address: ":443"

providers:
  docker:
    exposedByDefault: false
    network: web

certificatesResolvers:
  letsencrypt:
    acme:
      email: your@email.com
      storage: /acme.json
      httpChallenge:
        entryPoint: web
```

**Create file for certificates:**

```bash
touch traefik/acme.json
chmod 600 traefik/acme.json
```

### 11. Start Services

```bash
# Create Docker network
docker network create web

# Start Traefik
docker compose up -d traefik

# Compile Capy PaaS
go build -o capy cmd/server/main.go

# Run Capy PaaS in background (via systemd - next step)
```

### 12. Configure Systemd (Run as Service)

**Create `/etc/systemd/system/capy.service`:**

```ini
[Unit]
Description=Capy PaaS Server
After=network.target docker.service
Requires=docker.service

[Service]
Type=simple
User=root
WorkingDirectory=/opt/capy
ExecStart=/opt/capy/capy
Restart=always
RestartSec=5

# Logs
StandardOutput=append:/opt/capy/logs/capy.log
StandardError=append:/opt/capy/logs/capy-error.log

[Install]
WantedBy=multi-user.target
```

**Enable and start service:**

```bash
# Reload systemd configuration
sudo systemctl daemon-reload

# Enable to start on boot
sudo systemctl enable capy

# Start service
sudo systemctl start capy

# Check status
sudo systemctl status capy

# View logs in real-time
sudo journalctl -u capy -f
```

### 13. Verify Production Installation

```bash
# Test locally
curl http://localhost:8080/health

# Test via domain
curl https://yourdomain.com/health
```

**Expected:**
```json
{ "status": "ok", "version": "0.1.0", "uptime": "up" }
```

✅ **Production installation complete!**

---

## 🔧 Traefik Configuration

### Traefik Dashboard (Optional)

To enable Traefik dashboard:

**Edit `traefik/traefik.yml`:**

```yaml
api:
  dashboard: true
  insecure: false  # Never use insecure in production!
```

**Add routing in `docker-compose.yml`:**

```yaml
services:
  traefik:
    # ... existing configuration ...
    labels:
      - "traefik.enable=true"
      - "traefik.http.routers.dashboard.rule=Host(`traefik.yourdomain.com`)"
      - "traefik.http.routers.dashboard.service=api@internal"
      - "traefik.http.routers.dashboard.tls.certresolver=letsencrypt"
      # Basic authentication
      - "traefik.http.routers.dashboard.middlewares=auth"
      - "traefik.http.middlewares.auth.basicauth.users=admin:$$apr1$$xyz..."
```

**Generate password for authentication:**

```bash
# Install htpasswd
sudo apt-get install apache2-utils

# Generate hash (replace 'your-password')
htpasswd -nb admin your-password
# Output: admin:$apr1$xyz...

# Copy and paste in label (escape $$ → $$$$)
```

---

## 🎯 First Deploy

Now that Capy PaaS is installed, let's make the first deploy!

### Via API (cURL)

```bash
curl -X POST http://localhost:8080/api/v1/app/deploy \
  -H "Content-Type: application/json" \
  -d '{
    "name": "hello-world",
    "image": "nginxdemos/hello",
    "domain": "hello.localhost",
    "port": 8080
  }'
```

**In production (with real domain):**

```bash
curl -X POST https://yourdomain.com/api/v1/app/deploy \
  -H "Content-Type: application/json" \
  -d '{
    "name": "blog",
    "image": "ghost:alpine",
    "domain": "blog.yourdomain.com",
    "port": 8080
  }'
```

### Access Application

**Development:**
```bash
curl http://hello.localhost
# Or open in browser: http://hello.localhost
```

**Production:**
```bash
curl https://blog.yourdomain.com
# Or open in browser: https://blog.yourdomain.com
```

If everything worked, you'll see the app page! 🎉

---

## 🐛 Troubleshooting

### Docker Doesn't Start

**Problem:** `Cannot connect to Docker daemon`

**Solution:**

```bash
# Check if Docker is running
sudo systemctl status docker

# If not, start it
sudo systemctl start docker

# Check permissions
sudo usermod -aG docker $USER
newgrp docker
```

---

### Traefik Doesn't Route Traffic

**Problem:** App doesn't respond on configured domain.

**Solution:**

```bash
# 1. Check if container is on 'web' network
docker inspect container-name | grep NetworkMode

# 2. Check Traefik logs
docker logs capy-traefik

# 3. Check container labels
docker inspect container-name | grep -A 10 Labels

# 4. Reconnect container to network
docker network connect web container-name
```

---

### SSL Certificate Not Generated

**Problem:** Let's Encrypt can't generate certificate.

**Solution:**

```bash
# 1. Check if port 80 is externally accessible
curl -I http://yourdomain.com

# 2. Check Traefik logs for ACME errors
docker logs capy-traefik | grep acme

# 3. Check acme.json permissions
ls -la traefik/acme.json
# Should be: -rw------- (chmod 600)

# 4. Check DNS
nslookup yourdomain.com
# Should return VPS IP

# 5. Clear cache and try again
rm traefik/acme.json
touch traefik/acme.json
chmod 600 traefik/acme.json
docker compose restart traefik
```

---

### Deploy Error

**Problem:** `Error response from daemon: No such image`

**Solution:**

```bash
# 1. Check if image exists on Docker Hub
docker search nginx

# 2. Manually pull image
docker pull nginx:alpine

# 3. Check Capy PaaS logs
tail -f /opt/capy/logs/capy.log

# 4. Check disk space
df -h
```

---

### App Doesn't Start

**Problem:** Container created but doesn't start.

**Solution:**

```bash
# 1. View container logs
docker logs container-name

# 2. Check if port is in use
sudo netstat -tulpn | grep :80

# 3. Inspect container
docker inspect container-name

# 4. Try starting manually
docker start container-name
```

---

### Database (SQLite) Corrupted

**Problem:** `database disk image is malformed`

**Solution:**

```bash
# 1. Backup database
cp /opt/capy/data/capy.db /opt/capy/data/capy.db.backup

# 2. Try to recover
sqlite3 /opt/capy/data/capy.db ".recover" | sqlite3 /opt/capy/data/capy.db.recovered

# 3. If it doesn't work, restore from backup (data loss)
rm /opt/capy/data/capy.db
# Restart Capy PaaS (will recreate empty database)
sudo systemctl restart capy
```

---

### Slow Performance

**Problem:** Capy PaaS or apps are slow.

**Solution:**

```bash
# 1. Check resource usage
htop
docker stats

# 2. Check disk space
df -h

# 3. Clean unused Docker resources
docker system prune -a --volumes

# 4. Check Capy PaaS logs for bottlenecks
tail -f /opt/capy/logs/capy.log

# 5. Consider VPS upgrade
```

---

## 📚 Next Steps

After installation:

1. **Configure Backups**: [Backup Guide](BACKUP.md) (future)
2. **Add Custom Domains**: [Domain Setup](DOMAINS.md) (future)
3. **Monitoring**: Configure alerts and metrics
4. **Security**: Enable authentication (Phase 6)

---

## 🆘 Need Help?

- **Complete Documentation**: [README.md](README.md)
- **Issues**: [GitHub Issues](https://github.com/ericlimabr/capy-paas/issues)
- **Discussions**: [GitHub Discussions](https://github.com/ericlimabr/capy-paas/discussions)
- **Discord**: [Server link] (coming soon)

---

**Last Updated**: February 2026  
**Maintained by**: Capy PaaS Team
