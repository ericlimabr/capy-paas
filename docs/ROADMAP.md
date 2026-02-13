# 🗺️ Development Roadmap - Capy PaaS

This document describes the development phases of Capy PaaS, from the current state to the complete production-ready version.

## 📍 Current Status

**Version**: 0.1.0-alpha  
**Current Phase**: Phase 1 (Partial)  
**Last Updated**: February 2026

---

## 🏁 Phase 1: Container "CRUD"

**Objective**: Have full control over app lifecycle via REST API.

### ✅ Completed

- [x] **Deploy (Create)**: Endpoint `POST /api/v1/app/deploy`
  - Download image from Docker Hub
  - Create and start container
  - Inject Traefik labels
  - Connect to `web` network
  - Persist metadata in SQLite

- [x] **Stop**: Endpoint `PUT /api/v1/app/stop/:name`
  - Stop container via Docker SDK
  - Update database status to `stopped`

- [x] **List**: Endpoint `GET /api/v1/app/list`
  - Return JSON with all apps
  - Include real-time status (Docker query)
  - Pagination (optional for v1)

- [x] **Start/Restart**: Endpoint `PUT /api/v1/app/start/:name`
  - Logic to restart stopped apps
  - Distinguish between "start from stopped" and "restart running"
  - Avoid recreating container if not necessary

### 🚧 In Development

- [ ] **Delete**: Endpoint `DELETE /api/v1/app/:name`
  - Remove container from Docker
  - Delete SQLite record
  - Clean up associated volumes

### 📊 Completion Criteria

- ✅ All CRUD endpoints working
- ✅ Manual tests via Postman/cURL validated
- ✅ Updated API documentation
- ✅ Robust error handling

### 🎯 Phase 1 Checkpoint

> "You can manage entire apps (create, list, stop, restart, delete) using only Postman or cURL, without needing Docker CLI."

---

## 🖥️ Phase 2: The Face (Frontend Integration)

**Objective**: Replace terminal with a clickable, intuitive web interface.

### 📋 Tasks

#### 2.1 Initial Setup
- [ ] Configure Next.js 16 project with TypeScript
- [ ] Install and configure Tailwind CSS
- [ ] Create API client (Axios or Fetch)
- [ ] Configure CORS in Go backend

#### 2.2 Main Dashboard
- [ ] Create base layout (Navbar, Sidebar, Container)
- [ ] App listing screen
  - Cards with name, status, domain
  - Visual indicators (green = running, red = stopped)
  - Direct link to access the app
- [ ] Filters and search (optional for v1)

#### 2.3 Management Actions
- [ ] "Stop" app button (calls `/stop`)
- [ ] "Start" app button (calls `/start`)
- [ ] "Delete" app button with confirmation
- [ ] Visual feedback (loading, toast notifications)

#### 2.4 Deploy Form
- [ ] "New App" modal or page
- [ ] Fields: Name, Docker Image, Domain
- [ ] Input validation (frontend + backend)
- [ ] Deploy progress indicator

### 📊 Completion Criteria

- ✅ Dashboard accessible via `http://localhost:3000`
- ✅ All CRUD operations working via UI
- ✅ Responsive design (mobile-friendly)
- ✅ Error handling with clear messages

### 🎯 Phase 2 Checkpoint

> "You open `localhost:3000`, click 'New App', type `nginx`, and it appears in the list as 'Running' in seconds. Stop/start/delete buttons work perfectly."

---

## ⚙️ Phase 3: Real Life (Environment Variables)

**Objective**: Allow running real apps that need configurations (databases, APIs, passwords).

### 📋 Tasks

#### 3.1 Backend - Data Model
- [ ] Create `EnvVar` model in GORM
  ```go
  type EnvVar struct {
      ID     uint
      AppID  uint
      Key    string
      Value  string // Consider encryption
  }
  ```
- [ ] Relationship `App` → `[]EnvVar`
- [ ] Automatic migrations

#### 3.2 Backend - API Endpoints
- [ ] `POST /api/v1/app/:name/env` - Add variable
- [ ] `GET /api/v1/app/:name/env` - List variables
- [ ] `PUT /api/v1/app/:name/env/:key` - Update variable
- [ ] `DELETE /api/v1/app/:name/env/:key` - Remove variable

#### 3.3 Backend - Docker Injection
- [ ] Modify `container.DeployDockerApplication`
- [ ] Read `EnvVars` from database
- [ ] Inject into `container.Config.Env`
  ```go
  Env: []string{
      "DATABASE_URL=postgres://...",
      "API_KEY=secret123",
  }
  ```
- [ ] Test with PostgreSQL/MySQL

#### 3.4 Frontend - Env Interface
- [ ] "Environment Variables" tab on app page
- [ ] Form: Key + Value
- [ ] List of existing variables
- [ ] Edit/delete buttons
- [ ] Masks for sensitive values (e.g., `***`)

### 📊 Completion Criteria

- ✅ Apps can receive environment variables
- ✅ Variables persist in database
- ✅ Containers receive envs correctly
- ✅ Interface allows easy env management

### 🎯 Phase 3 Checkpoint

> "You can spin up a PostgreSQL container, define `POSTGRES_PASSWORD=myPassword` via interface, and connect another app to that database using the variable."

---

## 📝 Phase 4: Observability (Logs and Persistence)

**Objective**: Debug errors quickly and ensure data isn't lost when restarting apps.

### 📋 Tasks

#### 4.1 Live Logs
- [ ] Backend: Endpoint `/api/v1/app/:name/logs`
  - Stream via WebSocket or Server-Sent Events
  - Wrapper for `docker logs -f`
- [ ] Frontend: Terminal component
  - Real-time display
  - Auto-scroll
  - Line search/filter

#### 4.2 Volumes (Data Persistence)
- [ ] Backend: `Volume` model in GORM
  ```go
  type Volume struct {
      AppID      uint
      HostPath   string  // /home/capy/data/mysql
      MountPath  string  // /var/lib/mysql
  }
  ```
- [ ] Backend: CRUD endpoints for volumes
- [ ] Backend: Modify deploy to map volumes
  ```go
  Mounts: []mount.Mount{
      {
          Type:   mount.TypeBind,
          Source: "/home/capy/data/mysql",
          Target: "/var/lib/mysql",
      },
  }
  ```
- [ ] Frontend: Interface to add volumes

#### 4.3 Health Checks (Bonus)
- [ ] Endpoint `/api/v1/app/:name/health`
- [ ] Verify if container is responsive
- [ ] Visual indicator on dashboard

### 📊 Completion Criteria

- ✅ Logs visible in real-time in interface
- ✅ Data persists between restarts
- ✅ Manual volume backup possible

### 🎯 Phase 4 Checkpoint

> "You see your PostgreSQL app's error logs on Capy PaaS screen. After stopping and restarting the database, the data is still there because it's in a persistent volume."

---

## 🏗️ Phase 5: The "Build" System (The Big Leap)

**Objective**: Accept source code (Git) and build images automatically, eliminating Docker Hub dependency.

⚠️ **Note**: This is the most complex phase of the project.

### 📋 Tasks

#### 5.1 Language Detection
- [ ] Create "buildpacks" system
  - Detect Node.js (package.json)
  - Detect Python (requirements.txt)
  - Detect Go (go.mod)
  - Detect PHP (composer.json)
- [ ] Auto-generate Dockerfile

#### 5.2 Build Queue
- [ ] Backend: `Build` table in database
  ```go
  type Build struct {
      ID        uint
      AppID     uint
      Status    string // pending, building, success, failed
      LogPath   string
      StartedAt time.Time
  }
  ```
- [ ] Worker that processes builds in background
- [ ] Execute `docker build -t app-name:latest .`

#### 5.3 Git Integration
- [ ] Backend: Clone Git repository
- [ ] Support for GitHub, GitLab, Bitbucket
- [ ] Webhook for automatic deploy (CI/CD)

#### 5.4 Local Registry (Optional)
- [ ] Configure private Docker Registry
- [ ] Store built images
- [ ] Manage disk space

#### 5.5 Frontend
- [ ] "Deploy from Git" option in form
- [ ] Repository URL input
- [ ] Build progress visualization
- [ ] Real-time build logs

### 📊 Completion Criteria

- ✅ Deploy apps from Git repositories
- ✅ Automatic build detecting language
- ✅ Accessible build logs
- ✅ Rollback on failure

### 🎯 Phase 5 Checkpoint

> "You paste the URL `https://github.com/user/my-node-app.git`, Capy PaaS detects it's Node.js, runs `npm install`, creates a Docker image and puts the app live automatically."

---

## 🔒 Phase 6: Polish and Security

**Objective**: Prepare Capy PaaS for production use (cloud VPS).

### 📋 Tasks

#### 6.1 Authentication
- [ ] Login system (JWT)
- [ ] User registration (optional: single-user mode)
- [ ] Authentication middleware on all routes
- [ ] Frontend: Login/logout screen

#### 6.2 Automatic HTTPS
- [ ] Configure Traefik Let's Encrypt Resolver
  ```yaml
  certificatesResolvers:
    letsencrypt:
      acme:
        email: user@example.com
        storage: acme.json
        httpChallenge:
          entryPoint: web
  ```
- [ ] Test with real domain
- [ ] Automatic certificate renewal

#### 6.3 Custom Domains
- [ ] Frontend: Custom domain input
- [ ] Backend: Validate DNS pointing to server
- [ ] DNS configuration instructions
- [ ] Multiple domain support per app

#### 6.4 Backups
- [ ] Automatic SQLite backup script
- [ ] Volume backups
- [ ] Restore interface

#### 6.5 Metrics and Monitoring
- [ ] CPU/RAM usage per app
- [ ] Network traffic
- [ ] Analytics dashboard
- [ ] Prometheus integration (optional)

#### 6.6 Final Documentation
- [ ] Production installation guide
- [ ] Common troubleshooting
- [ ] Video tutorial

### 📊 Completion Criteria

- ✅ Secure system (authentication + HTTPS)
- ✅ Custom domains working
- ✅ Automatic backups configured
- ✅ Complete documentation
- ✅ Ready for public VPS deployment

### 🎯 Phase 6 Checkpoint

> "You install Capy PaaS on a DigitalOcean VPS, point `app.yourdomain.com`, and the system automatically generates SSL certificate. Your app is live with HTTPS, protected by authentication."

---

## 🎯 Milestones

### v0.2.0 - Functional MVP
- Complete Phase 1 + Phase 2
- **Goal**: System usable via web interface

### v0.5.0 - Feature Complete
- Complete Phases 3 and 4
- **Goal**: Ready for personal use/internal projects

### v0.8.0 - Public Beta
- Complete Phase 5
- **Goal**: Source code deployment working

### v1.0.0 - Production
- Complete Phase 6
- **Goal**: Secure and ready for public use

---

## 🤝 How to Contribute to the Roadmap

Want to help accelerate development? Here's how:

1. **Choose a task** marked as `[ ]` in any phase
2. **Comment on the Issue** that you're working on it
3. **Open a PR** when finished
4. **Update this document** marking the task as `[x]`

For questions about prioritization or architecture, open a [Discussion](https://github.com/ericlimabr/capy-paas/discussions).

---

**Last Updated**: February 2026  
**Maintained by**: Capy PaaS Team
