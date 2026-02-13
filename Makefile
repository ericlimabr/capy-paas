# ==============================================================================
# 🧘 CAPY PAAS - AUTOMATION
# ==============================================================================

PROJECT_NAME := capy
MODULE_NAME  := capy
BINARY_NAME  := capy-server
WEB_DIR      := ./web

# ==============================================================================
# 🛠️ SCAFFOLDING (Backend & Infra)
# ==============================================================================

define MAIN_GO_CONTENT
package main

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
)

func main() {
	ctx := context.Background()
	fmt.Println("🦦 Capy Backend: Starting Test Deploy...")

	// 1. Connect to Docker
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		panic(err)
	}

	// ---------------------------------------------------------
	// APP CONFIGURATION (What the user would choose on the screen)
	// ---------------------------------------------------------
	appName := "my-amazing-site"
	imageName := "nginx:alpine"  // Lightweight web server
	appDomain := "app.localhost" // The domain we will access

	// 2. Pull the Image
	// Essential: Fails if the image doesn't exist locally without this step
	fmt.Printf("⬇️  Pulling image %s...\n", imageName)
	reader, err := cli.ImagePull(ctx, imageName, image.PullOptions{})
	if err != nil {
		panic(err)
	}
	io.Copy(os.Stdout, reader) // Show download progress in terminal
	reader.Close()

	// 3. Configure the Container (TRAEFIK MAGIC HAPPENS HERE)
	// These labels tell Traefik: "Hey, route traffic from 'app.localhost' to me!"
	config := &container.Config{
		Image: imageName,
		ExposedPorts: nat.PortSet{
			"80/tcp": struct{}{},
		},
		Labels: map[string]string{
			"traefik.enable": "true",
			// Routing Rule: Host == app.localhost
			"traefik.http.routers." + appName + ".rule": "Host(`" + appDomain + "`)",
			// The container listens on port 80 internally
			"traefik.http.services." + appName + ".loadbalancer.server.port": "80",
		},
	}

	// 4. Configure Network
	// The container MUST be attached to the "web" network to talk to Traefik
	networkConfig := &network.NetworkingConfig{
		EndpointsConfig: map[string]*network.EndpointSettings{
			"web": {},
		},
	}

	// 5. Create the Container
	fmt.Println("\n🔨 Creating container...")

	// Remove old container if it exists (avoids duplicate name error during testing)
	_ = cli.ContainerRemove(ctx, appName, container.RemoveOptions{Force: true})

	resp, err := cli.ContainerCreate(ctx, config, nil, networkConfig, nil, appName)
	if err != nil {
		panic(err)
	}

	// 6. Start the Container
	if err := cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		panic(err)
	}

	fmt.Printf("✅ SUCCESS! Container %s is running.\n", resp.ID[:10])
	fmt.Printf("🚀 Access now: http://%s\n", appDomain)
}
endef
export MAIN_GO_CONTENT

define COMPOSE_CONTENT
services:
  traefik:
    image: traefik:v2.10
    command: ["--api.insecure=true", "--providers.docker=true", "--entrypoints.web.address=:80"]
    ports: ["80:80", "8080:8080"]
    volumes: ["/var/run/docker.sock:/var/run/docker.sock:ro"]
    networks: ["web"]
networks:
  web:
    external: true
endef
export COMPOSE_CONTENT

.PHONY: scaffold-backend
scaffold-backend:
	@mkdir -p cmd/server internal/orchestrator web deploy data
	@if [ ! -f cmd/server/main.go ]; then echo "$$MAIN_GO_CONTENT" > cmd/server/main.go; fi
	@if [ ! -f deploy/compose.yml ]; then echo "$$COMPOSE_CONTENT" > deploy/compose.yml; fi

# ==============================================================================
# 📦 INSTALLATION (Backend & Frontend Real)
# ==============================================================================

.PHONY: install-backend
install-backend: scaffold-backend
	@echo "📦 [Backend] Checking Go modules..."
	@if [ ! -f go.mod ]; then \
		go mod init $(MODULE_NAME); \
		go get github.com/docker/docker@latest; \
		go get github.com/docker/go-connections@latest; \
		go mod tidy; \
	fi

.PHONY: install-frontend
install-frontend:
	@echo "📦 [Frontend] Installing Next.js + Tailwind (This may take some time)..."
	@if [ ! -d "$(WEB_DIR)/package.json" ]; then \
		npx create-next-app@latest $(WEB_DIR) \
			--typescript \
			--tailwind \
			--eslint \
			--app \
			--use-npm \
			--src-dir \
			--import-alias "@/*" \
			--no-git \
			--yes; \
		echo "✅ Next.js successfully installed!"; \
	else \
		echo "✅ Frontend seems to be already installed."; \
	fi

.PHONY: setup
setup: install-backend install-frontend
	@echo "🌱 Setup Complete! O Capy is ready."
	@echo "👉 Use 'make dev-backend' in a terminal."
	@echo "👉 Use 'make dev-frontend' in another terminal."

# ==============================================================================
# 🚀 RUN
# ==============================================================================

.PHONY: dev-backend
dev-backend:
	@go run cmd/server/main.go

.PHONY: update-backend
update-backend:
	@go mod tidy

.PHONY: dev-frontend
dev-frontend:
	@cd $(WEB_DIR) && npm run dev

.PHONY: update-frontend
update-frontend:
	@cd $(WEB_DIR) && npm install

.PHONY: infra
infra:
	@docker network create web > /dev/null 2>&1 || true
	@docker compose -f deploy/compose.yml up -d
