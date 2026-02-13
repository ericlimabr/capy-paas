# 📡 API Documentation - Capy PaaS

This documentation describes all REST API endpoints of Capy PaaS.

**Base URL**: `http://localhost:8080/api/v1`

**Format**: JSON  
**Authentication**: None (Phase 1-5), JWT (Phase 6)

---

## 📋 Table of Contents

- [Status Codes](#status-codes)
- [Data Models](#data-models)
- [Endpoints](#endpoints)
  - [Health Check](#health-check)
  - [Applications](#applications)
    - [Deploy](#deploy-application)
    - [List](#list-applications)
    - [Details](#application-details)
    - [Start/Restart](#start-application)
    - [Stop](#stop-application)
    - [Delete](#delete-application)
  - [Logs](#logs) (Phase 4)
  - [Environment Variables](#environment-variables) (Phase 3)

---

## 🚦 Status Codes

| Code | Meaning | When to Use |
|------|---------|-------------|
| `200` | OK | Successful request |
| `201` | Created | Resource created successfully |
| `204` | No Content | Success without response body |
| `400` | Bad Request | Invalid data |
| `404` | Not Found | Resource not found |
| `409` | Conflict | Conflict (e.g., app already exists) |
| `500` | Internal Server Error | Server error |

---

## 📦 Data Models

### App

```json
{
  "id": 1,
  "name": "my-app",
  "image": "nginx:alpine",
  "domain": "app.localhost",
  "status": "running",
  "port": 80,
  "created_at": "2026-02-11T10:30:00Z",
  "updated_at": "2026-02-11T10:30:05Z"
}
```

**Fields:**

| Field | Type | Description | Required |
|-------|------|-------------|----------|
| `id` | integer | Auto-generated unique ID | - |
| `name` | string | Unique app name (slug) | ✅ |
| `image` | string | Docker image (e.g., `nginx:alpine`) | ✅ |
| `domain` | string | Access domain (e.g., `app.localhost`) | ✅ |
| `status` | string | `deploying`, `running`, `stopped`, `failed` | - |
| `port` | integer | Container internal port | ✅ |
| `created_at` | datetime | Creation date | - |
| `updated_at` | datetime | Last update date | - |

### EnvVar (Phase 3)

```json
{
  "id": 1,
  "app_id": 5,
  "key": "DATABASE_URL",
  "value": "postgres://user:pass@localhost/db",
  "created_at": "2026-02-11T10:30:00Z"
}
```

---

## 🔌 Endpoints

### Health Check

Checks if the API is responding.

```http
GET /health
```

**Response:**

```json
{
  "status": "ok",
  "version": "0.1.0",
  "uptime": "up"
}
```

**Status Code**: `200 OK`

---

## 📦 Applications

### Deploy Application

Creates and starts a new application.

```http
POST /api/v1/app/deploy
```

**Request Body:**

```json
{
  "name": "my-website",
  "image": "nginx:alpine",
  "domain": "site.localhost",
  "port": 80
}
```

**Validations:**
- `name`: Only lowercase letters, numbers, and hyphens. Max 50 characters.
- `image`: Valid Docker image format (`name:tag` or `registry/name:tag`)
- `domain`: Valid domain or `*.localhost`

**Success Response:**

```json
{
  "id": 1,
  "name": "my-website",
  "image": "nginx:alpine",
  "domain": "site.localhost",
  "status": "running",
  "port": 80,
  "created_at": "2026-02-11T10:30:00Z",
  "updated_at": "2026-02-11T10:30:05Z"
}
```

**Status Code**: `201 Created`

**Error Response (App already exists):**

```json
{
  "error": "Application with name 'my-website' already exists"
}
```

**Status Code**: `409 Conflict`

**cURL Example:**

```bash
curl -X POST http://localhost:8080/api/v1/app/deploy \
  -H "Content-Type: application/json" \
  -d '{
    "name": "blog",
    "image": "ghost:alpine",
    "domain": "blog.localhost",
    "port": 2368
  }'
```

---

### List Applications

Returns all registered applications.

```http
GET /api/v1/app/list
```

**Query Parameters (Future):**

| Parameter | Type | Description | Default |
|-----------|------|-------------|---------|
| `status` | string | Filter by status (`running`, `stopped`) | - |
| `page` | integer | Page number | 1 |
| `limit` | integer | Items per page | 20 |

**Success Response:**

```json
{
  "apps": [
    {
      "id": 1,
      "name": "my-website",
      "image": "nginx:alpine",
      "domain": "site.localhost",
      "status": "running",
      "created_at": "2026-02-11T10:30:00Z"
    },
    {
      "id": 2,
      "name": "api-backend",
      "image": "node:18-alpine",
      "domain": "api.localhost",
      "status": "stopped",
      "created_at": "2026-02-11T11:00:00Z"
    }
  ],
  "total": 2
}
```

**Status Code**: `200 OK`

**cURL Example:**

```bash
curl http://localhost:8080/api/v1/app/list
```

---

### Application Details (coming soon)

Returns detailed information about a specific app.

```http
GET /api/v1/app/:name
```

**Path Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| `name` | string | Unique app name |

**Success Response:**

```json
{
  "id": 1,
  "name": "my-website",
  "image": "nginx:alpine",
  "domain": "site.localhost",
  "status": "running",
  "port": 80,
  "container_id": "abc123def456",
  "created_at": "2026-02-11T10:30:00Z",
  "updated_at": "2026-02-11T10:30:05Z"
}
```

**Status Code**: `200 OK`

**Error Response (App not found):**

```json
{
  "error": "Application 'my-website' not found"
}
```

**Status Code**: `404 Not Found`

**cURL Example:**

```bash
curl http://localhost:8080/api/v1/app/blog
```

---

### Start Application

Starts or restarts a stopped application.

```http
PUT /api/v1/app/start/:name
```

**Path Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| `name` | string | Unique app name |

**Behavior:**
- If `status == stopped`: Starts existing container
- If `status == running`: Returns error `409 Conflict`

**Success Response:**

```json
{
  "id": 1,
  "name": "my-website",
  "status": "running",
  "updated_at": "2026-02-11T12:00:00Z"
}
```

**Status Code**: `200 OK`

**Error Response (App already running):**

```json
{
  "error": "Application 'my-website' is already running"
}
```

**Status Code**: `409 Conflict`

**cURL Example:**

```bash
curl -X PUT http://localhost:8080/api/v1/app/start/blog
```

---

### Stop Application

Stops a running application.

```http
PUT /api/v1/app/stop/:name
```

**Path Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| `name` | string | Unique app name |

**Behavior:**
- Sends `SIGTERM` signal to container
- Waits up to 30 seconds for graceful shutdown
- If it doesn't stop, forces with `SIGKILL`

**Success Response:**

```json
{
  "id": 1,
  "name": "my-website",
  "status": "stopped",
  "updated_at": "2026-02-11T12:05:00Z"
}
```

**Status Code**: `200 OK`

**Error Response (App already stopped):**

```json
{
  "error": "Application 'my-website' is already stopped"
}
```

**Status Code**: `409 Conflict`

**cURL Example:**

```bash
curl -X PUT http://localhost:8080/api/v1/app/stop/blog
```

---

### Delete Application (coming soon)

Completely removes an application (container + database data).

```http
DELETE /api/v1/app/:name
```

**Path Parameters:**

| Parameter | Type | Description |
|-----------|------|-------------|
| `name` | string | Unique app name |

**Query Parameters:**

| Parameter | Type | Description | Default |
|-----------|------|-------------|---------|
| `force` | boolean | Force removal even if running | false |

**Behavior:**
1. Stops container (if running and `force=true`)
2. Removes container from Docker
3. Deletes SQLite record
4. Removes associated volumes (if configured)

**Success Response:**

```json
{
  "message": "Application 'my-website' deleted successfully"
}
```

**Status Code**: `204 No Content`

**Error Response (App running without force):**

```json
{
  "error": "Cannot delete running application. Stop it first or use ?force=true"
}
```

**Status Code**: `400 Bad Request`

**cURL Example:**

```bash
# Delete stopped app
curl -X DELETE http://localhost:8080/api/v1/app/blog

# Force deletion of running app
curl -X DELETE "http://localhost:8080/api/v1/app/blog?force=true"
```

---

## 📝 Logs (Phase 4)

### Get Logs

Returns logs from an application.

```http
GET /api/v1/app/:name/logs
```

**Query Parameters:**

| Parameter | Type | Description | Default |
|-----------|------|-------------|---------|
| `tail` | integer | Last N lines | 100 |
| `follow` | boolean | Continuous stream (WebSocket) | false |
| `since` | string | Logs since timestamp (ISO 8601) | - |

**Response (tail):**

```json
{
  "logs": [
    "2026-02-11T10:30:00Z [INFO] Server started on port 3000",
    "2026-02-11T10:30:05Z [INFO] Connected to database",
    "2026-02-11T10:31:00Z [ERROR] Failed to fetch user: timeout"
  ]
}
```

**Status Code**: `200 OK`

**Response (follow via WebSocket):**

```javascript
// Client connects via WebSocket
const ws = new WebSocket('ws://localhost:8080/api/v1/app/blog/logs?follow=true');

ws.onmessage = (event) => {
  console.log(event.data); // "2026-02-11T10:32:00Z [INFO] New request"
};
```

**cURL Example:**

```bash
# Last 50 lines
curl "http://localhost:8080/api/v1/app/blog/logs?tail=50"

# Logs since yesterday
curl "http://localhost:8080/api/v1/app/blog/logs?since=2026-02-10T00:00:00Z"
```

---

## 🔐 Environment Variables (Phase 3)

### Add Variable

Adds an environment variable to an app.

```http
POST /api/v1/app/:name/env
```

**Request Body:**

```json
{
  "key": "DATABASE_URL",
  "value": "postgres://user:pass@localhost/mydb"
}
```

**Validations:**
- `key`: Cannot contain spaces or special characters (except `_`)
- `value`: Maximum 1000 characters

**Success Response:**

```json
{
  "id": 1,
  "app_id": 5,
  "key": "DATABASE_URL",
  "value": "postgres://user:pass@localhost/mydb",
  "created_at": "2026-02-11T10:30:00Z"
}
```

**Status Code**: `201 Created`

**Note**: Variable will only be injected on next app restart.

---

### List Variables

Lists all variables from an app.

```http
GET /api/v1/app/:name/env
```

**Response:**

```json
{
  "env_vars": [
    {
      "id": 1,
      "key": "DATABASE_URL",
      "value": "postgres://..." // Can be masked: "***"
    },
    {
      "id": 2,
      "key": "API_KEY",
      "value": "***"
    }
  ]
}
```

**Status Code**: `200 OK`

---

### Update Variable

Updates the value of an existing variable.

```http
PUT /api/v1/app/:name/env/:key
```

**Request Body:**

```json
{
  "value": "new-secret-value"
}
```

**Response:**

```json
{
  "id": 1,
  "key": "API_KEY",
  "value": "new-secret-value",
  "updated_at": "2026-02-11T12:00:00Z"
}
```

**Status Code**: `200 OK`

---

### Delete Variable

Removes an environment variable.

```http
DELETE /api/v1/app/:name/env/:key
```

**Response:**

```json
{
  "message": "Environment variable 'API_KEY' deleted successfully"
}
```

**Status Code**: `204 No Content`

---

## 🔒 Authentication (Phase 6)

**Status**: Not implemented

**Future Plan:**

All routes (except `/health`) will require a JWT token in the header:

```http
Authorization: Bearer <token>
```

**Login:**

```http
POST /api/v1/auth/login
```

```json
{
  "username": "admin",
  "password": "secret123"
}
```

**Response:**

```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_at": "2026-02-12T10:30:00Z"
}
```

---

## 📊 Rate Limiting (Future)

**Plan**: Limit requests per IP/user

- Deploy: 10 req/min
- Start/Stop: 30 req/min
- Listing: 60 req/min

**Response Header:**

```http
X-RateLimit-Limit: 10
X-RateLimit-Remaining: 7
X-RateLimit-Reset: 1644579000
```

---

## 🐛 Error Handling

All errors follow the format:

```json
{
  "error": "Descriptive error message",
  "code": "APP_NOT_FOUND",
  "details": {
    "app_name": "my-website"
  }
}
```

**Common Error Codes:**

| Code | Description |
|------|-------------|
| `APP_NOT_FOUND` | Application doesn't exist |
| `APP_ALREADY_EXISTS` | Name already in use |
| `INVALID_INPUT` | Invalid data |
| `DOCKER_ERROR` | Error communicating with Docker |
| `DATABASE_ERROR` | SQLite error |

---

## 📚 Usage Examples

### Complete Application Lifecycle

```bash
# 1. Deploy
curl -X POST http://localhost:8080/api/v1/app/deploy \
  -H "Content-Type: application/json" \
  -d '{
    "name": "my-blog",
    "image": "ghost:alpine",
    "domain": "blog.localhost",
    "port": 2368
  }'

# 2. Check status (coming soon)
curl http://localhost:8080/api/v1/app/my-blog

# 3. Add environment variable
curl -X POST http://localhost:8080/api/v1/app/my-blog/env \
  -H "Content-Type: application/json" \
  -d '{
    "key": "url",
    "value": "http://blog.localhost"
  }'

# 4. Restart to apply envs
curl -X PUT http://localhost:8080/api/v1/app/stop/my-blog
curl -X PUT http://localhost:8080/api/v1/app/start/my-blog

# 5. View logs
curl "http://localhost:8080/api/v1/app/my-blog/logs?tail=20"

# 6. Delete when no longer needed
curl -X DELETE "http://localhost:8080/api/v1/app/my-blog?force=true"
```

---

## 🔮 Future Endpoints (Phase 5+)

### Source Code Build

```http
POST /api/v1/app/build
```

```json
{
  "name": "my-app",
  "repository": "https://github.com/user/repo.git",
  "branch": "main",
  "domain": "app.localhost"
}
```

### Webhooks (CI/CD)

```http
POST /api/v1/webhooks/:app_name
```

Receives webhook from GitHub/GitLab for automatic deploy.

---

**Last Updated**: February 2026  
**API Version**: v1  
**Maintained by**: Capy PaaS Team
