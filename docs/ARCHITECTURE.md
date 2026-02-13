# 🏛️ Technical Architecture - Capy PaaS

This document details the software architecture of Capy PaaS, design decisions, and implementation patterns.

## 📐 Architecture Overview

### Design Philosophy

Capy PaaS follows three fundamental architectural principles:

1. **Lateral Orchestration**: Capy PaaS doesn't execute applications "inside" it. It manages external Docker containers.
2. **Simplicity over Completeness**: We prefer smart conventions over infinite configurations.
3. **Performance First**: The system must consume minimal resources, leaving CPU/RAM for user apps.

### High-Level Diagram

```
┌──────────────────────────────────────────────────────────┐
│                     INTERNET                             │
└────────────────────┬─────────────────────────────────────┘
                     │ :80 / :443
          ┌──────────▼──────────┐
          │   Traefik v2        │
          │  Reverse Proxy      │
          │  + SSL (Let's Enc.) │
          └──────────┬──────────┘
                     │
     ┌───────────────┴────────────────┐
     │   Docker Network: "web"        │
     └───┬─────────────────────┬──────┘
         │                     │
    ┌────▼────────┐      ┌────▼──────────────┐
    │ Capy Server │      │  User Applications │
    │  (Go API)   │      │  (Nginx, Node,     │
    │             │      │   Postgres, etc.)  │
    └─────┬───────┘      └───────────────────┘
          │
    ┌─────▼───────┐
    │  SQLite DB  │
    │  (capy.db)  │
    └─────────────┘
          │
    ┌─────▼────────────┐
    │ /var/run/docker  │
    │    .sock         │
    │ (Docker Daemon)  │
    └──────────────────┘
```

---

## 🧩 System Components

### 1. Traefik (Reverse Proxy)

**Responsibilities:**
- Receive all HTTP/HTTPS traffic
- Automatic service discovery via Docker labels
- SSL termination (HTTPS)
- Load balancing (future)

**Current Configuration:**

```yaml
# docker-compose.yml (Traefik)
version: '3.8'
services:
  traefik:
    image: traefik:v2.10
    ports:
      - "80:80"
      - "443:443"
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
      - ./traefik.yml:/traefik.yml
      - ./acme.json:/acme.json
    networks:
      - web

networks:
  web:
    external: true
```

**How Service Discovery Works:**

When Capy PaaS creates a container, it injects specific labels:

```go
Labels: map[string]string{
    "traefik.enable": "true",
    "traefik.http.routers.app-name.rule": "Host(`app.localhost`)",
    "traefik.http.services.app-name.loadbalancer.server.port": "8080",
}
```

Traefik automatically detects these labels and creates the route.

---

### 2. Capy PaaS Server (Go Backend)

**Responsibilities:**
- Manage application metadata (SQLite)
- Orchestrate containers via Docker SDK
- Expose REST API for frontend
- Validate requests and handle errors

#### 2.1 Technology Stack

- **Language**: Go 1.21+
- **Web Framework**: Gin (HTTP Router)
- **ORM**: GORM
- **Docker Client**: `github.com/docker/docker/client`

#### 2.2 Directory Structure

```
capy/
├── cmd/
│   ├── server/
│   │   └── main.go              # Entry point, route setup
│   └── api/
│       └── handlers.go          # HTTP Handlers (Controllers)
├── internal/
│   ├── data/
│   │   ├── models.go            # GORM model definitions
│   │   ├── repository.go        # AppRepository interface
│   │   └── sqlite_repo.go       # SQLite implementation
│   └── services/
│       └── app_service.go       # Business logic (future)
├── utils/
│   └── docker.go                # Docker SDK wrapper
├── config/
│   └── config.go                # Load .env and configs
├── go.mod
├── go.sum
└── .env
```

#### 2.3 Request Flow

```
HTTP Request
    │
    ▼
┌────────────────┐
│  Gin Router    │  (cmd/server/main.go)
└───────┬────────┘
        │
        ▼
┌────────────────┐
│   Handler      │  (cmd/api/handlers.go)
│  - Validation  │
└───────┬────────┘
        │
        ▼
┌────────────────┐
│  Repository    │  (internal/data/sqlite_repo.go)
│  - Persist DB  │
└───────┬────────┘
        │
        ▼
┌────────────────┐
│  Docker Utils  │  (utils/docker.go)
│  - Create/Stop │
└────────────────┘
```

---

### 3. Database (SQLite)

**Why SQLite?**

- ✅ Zero configuration (single file)
- ✅ Trivial backups (copy `capy.db`)
- ✅ Sufficient for hundreds of apps
- ✅ ACID compliant
- ❌ Doesn't scale to multi-server (acceptable for self-hosted)

#### 3.1 Current Schema

```sql
-- Table: apps
CREATE TABLE apps (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name VARCHAR(255) UNIQUE NOT NULL,
    image VARCHAR(255) NOT NULL,
    domain VARCHAR(255),
    status VARCHAR(50),  -- deploying, running, stopped, failed
    port INTEGER,
    created_at DATETIME,
    updated_at DATETIME
);

-- Indexes
CREATE INDEX idx_apps_name ON apps(name);
CREATE INDEX idx_apps_status ON apps(status);
```

#### 3.2 GORM Model

```go
// internal/data/models.go
type App struct {
    gorm.Model
    Name   string `gorm:"uniqueIndex;not null"`
    Image  string `gorm:"not null"`
    Domain string
    Status string // deploying, running, stopped, failed
    Port   int
}
```

#### 3.3 Repository Pattern

```go
// internal/data/repository.go
type AppRepository interface {
    Create(app *App) error
    FindByName(name string) (*App, error)
    Update(app *App) error
    Delete(name string) error
    List() ([]App, error)
}

// internal/data/sqlite_repo.go
type SQLiteAppRepository struct {
    db *gorm.DB
}

func (r *SQLiteAppRepository) Create(app *App) error {
    return r.db.Create(app).Error
}
// ... other implementations
```

**Advantage**: We can switch SQLite for PostgreSQL in the future by only changing the implementation, not the interface.

---

### 4. Docker SDK Integration

**Library**: `github.com/docker/docker/client`

#### 4.1 Main Operations

```go
// utils/docker.go

// Connect to Docker Daemon
cli, err := client.NewClientWithOpts(client.FromEnv)

// 1. Image Pull
out, err := cli.ImagePull(ctx, imageName, types.ImagePullOptions{})

// 2. Create Container
resp, err := cli.ContainerCreate(ctx, &container.Config{
    Image: imageName,
    Labels: map[string]string{
        "traefik.enable": "true",
        "traefik.http.routers.app.rule": "Host(`app.localhost`)",
    },
}, &container.HostConfig{
    NetworkMode: "web",
}, nil, nil, containerName)

// 3. Start Container
err = cli.ContainerStart(ctx, resp.ID, types.ContainerStartOptions{})

// 4. Stop Container
timeout := 10
err = cli.ContainerStop(ctx, containerID, &timeout)

// 5. Remove Container
err = cli.ContainerRemove(ctx, containerID, types.ContainerRemoveOptions{
    Force: true,
})
```

#### 4.2 Docker Network Management

Capy PaaS uses the `web` network to connect all containers:

```bash
# Create the network (once, manually or via setup script)
docker network create web
```

All created containers are connected to this network via `NetworkMode: "web"`.

---

## 🔄 Main Data Flows

### Flow 1: Application Deploy

```
┌─────────┐
│  User   │
└────┬────┘
     │ POST /api/v1/app/deploy
     │ {"name":"app1", "image":"nginx:alpine", "domain":"app1.local", "port":80}
     ▼
┌──────────────┐
│ Gin Handler  │
└──────┬───────┘
       │ 1. Validate JSON
       ▼
┌──────────────┐
│ Repository   │
│ Create()     │
└──────┬───────┘
       │ 2. Save to SQLite (status: "deploying")
       ▼
┌──────────────┐
│ Docker Utils │
│ Deploy()     │
└──────┬───────┘
       │ 3. cli.ImagePull()
       │ 4. cli.ContainerCreate() + Traefik Labels
       │ 5. cli.ContainerStart()
       ▼
┌──────────────┐
│ Repository   │
│ Update()     │
└──────┬───────┘
       │ 6. Update status: "running"
       ▼
┌──────────────┐
│   Traefik    │
│ (Async)      │
└──────┬───────┘
       │ 7. Detects labels and creates route
       ▼
    ✅ App accessible via HTTP
```

### Flow 2: Stop Application

```
┌─────────┐
│  User   │
└────┬────┘
     │ PUT /api/v1/app/stop/app1
     ▼
┌──────────────┐
│ Gin Handler  │
└──────┬───────┘
       │ 1. Extract app name
       ▼
┌──────────────┐
│ Repository   │
│ FindByName() │
└──────┬───────┘
       │ 2. Find app in database
       ▼
┌──────────────┐
│ Docker Utils │
│ Stop()       │
└──────┬───────┘
       │ 3. cli.ContainerStop()
       ▼
┌──────────────┐
│ Repository   │
│ Update()     │
└──────┬───────┘
       │ 4. status = "stopped"
       ▼
    ✅ Container stopped
```

---

## 🎨 Frontend (Planned)

### Stack
- **Framework**: Next.js 16 (App Router)
- **Styling**: Tailwind CSS
- **State**: React Context API or Zustand
- **HTTP Client**: Axios

### Component Structure (Proposal)

```
frontend/
├── app/
│   ├── layout.tsx              # Main layout
│   ├── page.tsx                # Dashboard (app list)
│   ├── apps/
│   │   ├── new/
│   │   │   └── page.tsx        # New app form
│   │   └── [name]/
│   │       ├── page.tsx        # App details
│   │       ├── logs/
│   │       │   └── page.tsx    # Real-time logs
│   │       └── settings/
│   │           └── page.tsx    # Env vars, volumes
├── components/
│   ├── AppCard.tsx             # App card on dashboard
│   ├── DeployForm.tsx          # Deploy form
│   ├── LogViewer.tsx           # Log terminal
│   └── StatusBadge.tsx         # Status badge
├── lib/
│   └── api.ts                  # HTTP client (Axios)
└── types/
    └── app.ts                  # TypeScript interfaces
```

### API Client Example

```typescript
// lib/api.ts
import axios from 'axios';

const api = axios.create({
  baseURL: process.env.NEXT_PUBLIC_API_URL || 'http://localhost:8080/api/v1',
});

export const appService = {
  deploy: (data: DeployRequest) => api.post('/app/deploy', data),
  list: () => api.get('/app/list'),
  stop: (name: string) => api.put(`/app/stop/${name}`),
  start: (name: string) => api.put(`/app/start/${name}`),
  delete: (name: string) => api.delete(`/app/${name}`),
};
```

---

## 🔐 Security (Planned - Phase 6)

### Authentication
- JWT (JSON Web Tokens)
- Authentication middleware on all sensitive routes
- Password hashing with bcrypt

### HTTPS
- Let's Encrypt via Traefik
- Automatic certificate renewal
- Forced HTTP → HTTPS redirect

### Isolation
- Containers don't have access to Docker socket by default
- Network policies (future)

---

## 📊 Performance and Scalability

### Expected Benchmarks

With the current architecture, we expect:

| Metric | Value |
|--------|-------|
| RAM Usage (Capy PaaS Server) | ~20-50 MB |
| CPU Usage (Idle) | <1% |
| Deploy Time (small image) | ~5-10s |
| Deploy Time (large image) | ~30-60s |
| Apps per server (1GB RAM) | ~10-20 small apps |

### Known Limitations

1. **SQLite**: Doesn't support multiple Capy PaaS servers (Single-node only)
2. **No Load Balancing**: Each app runs in 1 container (future: replicas)
3. **Synchronous Builds**: In Phase 5, builds block (future: async queue)

---

## 🔮 Important Architectural Decisions

### Why Go instead of Node.js?

| Go | Node.js |
|----|----|
| ✅ Static binary (easy deploy) | ❌ Needs runtime |
| ✅ Low memory consumption (~20 MB) | ❌ High consumption (~100 MB+) |
| ✅ Native and robust Docker SDK | ⚠️ Less mature libraries |
| ✅ Superior performance | ❌ Inferior performance for intensive I/O |

### Why SQLite instead of PostgreSQL?

| SQLite | PostgreSQL |
|--------|------------|
| ✅ Zero configuration | ❌ Needs extra container |
| ✅ Backup = copy file | ❌ More complex backup |
| ✅ Sufficient for personal use | ✅ Better for multi-tenancy |
| ❌ Single-node only | ✅ Supports replication |

**Decision**: SQLite for v1.0, PostgreSQL as future option.

### Why Traefik instead of Nginx?

| Traefik | Nginx |
|---------|-------|
| ✅ Automatic service discovery | ❌ Manual configuration |
| ✅ Integrated Let's Encrypt | ⚠️ Needs certbot |
| ✅ Detects Docker labels | ❌ Needs config reload |
| ⚠️ Heavier | ✅ Lighter |

**Decision**: Traefik for automation, essential for "Zero Stress" UX.

---

## 🧪 Testing (Future)

### Testing Strategy

1. **Unit Tests (Go)**
   - Test isolated business logic
   - Docker SDK mocks
   - Minimum coverage: 70%

2. **Integration Tests**
   - Test complete flows (Deploy → Stop → Delete)
   - Use Docker-in-Docker (DinD) for CI/CD

3. **E2E Tests (Frontend)**
   - Playwright or Cypress
   - Test critical user flows

---

## 📚 References and Inspirations

### Similar Projects Analyzed

1. **CapRover**: Inspiration for simplicity and self-hosting
2. **Coolify**: Reference for modern interface
3. **Dokku**: Simplicity via Bash (avoided due to complexity)
4. **Railway**: Quick deploy UX

### Key Libraries

- [Gin](https://github.com/gin-gonic/gin): HTTP framework for Go
- [GORM](https://gorm.io/): ORM for Go
- [Docker SDK](https://pkg.go.dev/github.com/docker/docker/client): Official Docker client
- [Traefik](https://doc.traefik.io/traefik/): Modern reverse proxy

---

**Last Updated**: February 2026  
**Maintained by**: Capy PaaS Team
