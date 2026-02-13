# 🦫 Capy PaaS

> **Zero Stress Deployment** - Transform your VPS into a deployment platform as simple as Heroku, but with fixed costs and full control.

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)
[![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://go.dev/)
[![Docker](https://img.shields.io/badge/Docker-Required-2496ED?logo=docker)](https://www.docker.com/)

## 📖 About the Project

**Capy PaaS** is a self-hosted Platform as a Service (PaaS) that allows developers to deploy web applications on their own servers with the same ease as Heroku or Vercel, while maintaining fixed costs and full control over the infrastructure.

### 🎯 The Problem We Solve

Developers today face a dilemma:

- **Managed PaaS** (Vercel/Heroku/Railway): Excellent Developer Experience, but costs grow exponentially with scale
- **"Raw" VPS** (DigitalOcean/Hetzner): Very cheap and powerful, but requires advanced DevOps knowledge (Nginx, SSL, Docker, CI/CD)

**Capy PaaS fills this gap:** It offers the ease of the first option with the cost and control of the second.

### ✨ Key Features

- 🚀 **Deploy in Seconds**: Connect your repository or provide a Docker image
- 🔒 **Automatic HTTPS**: SSL certificates via Let's Encrypt (Traefik)
- 💰 **Predictable Cost**: Run dozens of apps on a $5/month VPS
- 🏠 **Self-Hosted**: You own your data, logs, and infrastructure
- ⚡ **Performance**: Go backend consumes minimal resources
- 🎨 **Modern Interface**: Clean and intuitive dashboard (in development)

## 🏗️ Architecture

Capy PaaS works as a **lateral orchestrator** that manages Docker containers:

```
┌─────────────────────────────────────────────────┐
│                  Internet                       │
└───────────────────┬─────────────────────────────┘
                    │ HTTP/HTTPS
            ┌───────▼────────┐
            │  Traefik v2    │ (Reverse Proxy)
            │  :80 / :443    │
            └───────┬────────┘
                    │
        ┌───────────┴───────────┐
        │   Docker Network      │
        │       "web"           │
        └───┬───────────────┬───┘
            │               │
    ┌───────▼──────┐ ┌─────▼──────┐
    │ Capy Server  │ │  User Apps │
    │ (Go + Gin)   │ │ (Nginx, DB)│
    └──────────────┘ └────────────┘
            │
    ┌───────▼──────┐
    │  SQLite DB   │
    │  (capy.db)   │
    └──────────────┘
```

**Deploy Flow:**

1. User accesses web dashboard
2. Creates new app (name, Docker image, domain)
3. Capy PaaS saves metadata in SQLite
4. Backend uses Docker SDK to create container
5. Container receives Traefik labels
6. Traefik automatically detects and routes traffic
7. App available via HTTPS

## 🛠️ Technology Stack

### Backend
- **Language**: Go (Golang) 1.21+
- **Web Framework**: Gin
- **Database**: SQLite + GORM
- **Infrastructure**: Docker Engine + Docker SDK

### Frontend (Planned)
- **Framework**: Next.js 16+
- **Styling**: Tailwind CSS
- **API Client**: Axios/Fetch

### DevOps
- **Reverse Proxy**: Traefik v2
- **Containers**: Docker
- **SSL**: Let's Encrypt (via Traefik)

## 🚀 Quick Start

### Prerequisites

- Linux (Ubuntu 24.04+ recommended)
- Docker 28.0+
- Docker Compose 5.0+
- Go 1.21+ (for development only)

### Installation

```bash
# Clone the repository
git clone https://github.com/ericlimabr/capy-paas.git
cd capy

# Configure environment variables
cp .env.example .env

# Start Traefik
docker compose up -d traefik

# Run Capy PaaS server
go run cmd/server/main.go
```

### First Deploy

```bash
# Via API (Postman/cURL)
curl -X POST http://localhost:8080/api/v1/app/deploy \
  -H "Content-Type: application/json" \
  -d '{
    "name": "my-site",
    "image": "nginx:alpine",
    "domain": "site.localhost",
    "port": 80
  }'

# Access: http://site.localhost
```

## 📚 Documentation

- [Development Roadmap](docs/ROADMAP.md) - Planned phases and features
- [Technical Architecture](docs/ARCHITECTURE.md) - Implementation details

## 🗺️ Current Status

### ✅ Implemented (Phase 1 - Partial)

- [x] Application deployment via API
- [x] Container stop
- [x] SQLite persistence
- [x] Docker SDK integration
- [x] Service Discovery via Traefik

### 🚧 In Development

- [ ] Application restart
- [ ] App deletion
- [ ] App listing via API
- [ ] Web dashboard (Next.js)

See the [complete Roadmap](docs/ROADMAP.md) for more details.

### Areas That Need Help

- 🎨 **Frontend**: Dashboard development in Next.js
- 📝 **Documentation**: Improvements and translations
- 🐛 **Bug Reports**: Testing and issue reporting
- 💡 **Ideas**: Feature suggestions and improvements

## 📊 Comparison with Alternatives

| Feature | Capy PaaS | CapRover | Coolify | Dokku | Vercel/Heroku |
|---------|-----------|----------|---------|-------|---------------|
| Self-Hosted | ✅ | ✅ | ✅ | ✅ | ❌ |
| Fixed Cost | ✅ | ✅ | ✅ | ✅ | ❌ |
| Automatic HTTPS | ✅ | ✅ | ✅ | ⚠️ | ✅ |
| Backend Language | Go | Node.js | PHP | Bash | N/A |
| Web Interface | 🚧 | ✅ | ✅ | ❌ | ✅ |
| Resource Consumption | Very Low | Medium | High | Low | N/A |

## 📄 License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

Inspired by amazing projects like:
- [CapRover](https://caprover.com/) - For self-hosted simplicity
- [Coolify](https://coolify.io/) - For modern interface
- [Railway](https://railway.app/) - For deployment experience

## 📞 Contact

- **Issues**: [GitHub Issues](https://github.com/ericlimabr/capy-paas/issues)
- **Discussions**: [GitHub Discussions](https://github.com/ericlimabr/capy-paas/discussions)

---

<p align="center">
  Made with 💙 for the developer community
</p>
