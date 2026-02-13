package container

import (
	"capy/internal/database"
	"context"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/docker/docker/client"
	"github.com/docker/go-connections/nat"
)

func DeployDockerApplication(
	newApp *database.App,
) (resp container.CreateResponse, err error) {
	appName := newApp.Name
	appDomain := newApp.Domain
	imageName := newApp.Image
	appPort := newApp.Port

	if appPort == 0 {
		return resp, fmt.Errorf("application port is mandatory but was empty")
	}

	portStr := strconv.Itoa(newApp.Port)

	ctx := context.Background()

	// Connect to Docker
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		panic(err)
	}

	// Pull the Image
	// Essential: Fails if the image doesn't exist locally without this step
	fmt.Printf("⬇️ Pulling image %s...\n", imageName)
	reader, err := cli.ImagePull(ctx, imageName, image.PullOptions{})
	if err != nil {
		panic(err)
	}
	io.Copy(os.Stdout, reader) // Show download progress in terminal
	reader.Close()

	containerPort, err := nat.NewPort("tcp", portStr)
	if err != nil {
		return resp, fmt.Errorf("invalid port format '%s': %v", portStr, err)
	}

	// Configure the Container (TRAEFIK MAGIC HAPPENS HERE)
	// These labels tell Traefik: "Hey, route traffic from 'app.localhost' to me!"
	config := &container.Config{
		Image: imageName,
		ExposedPorts: nat.PortSet{
			containerPort: struct{}{},
		},
		Labels: map[string]string{
			"traefik.enable": "true",
			// Routing Rule: Host == app.localhost
			"traefik.http.routers." + appName + ".rule": "Host(`" + appDomain + "`)",
			// The container listens on port 80 internally
			"traefik.http.services." + appName + ".loadbalancer.server.port": "80",
		},
	}

	netName := os.Getenv("DOCKER_NETWORK")
	if netName == "" {
		netName = "web" // Único default que mantive (rede), conforme seu .env
	}

	// Configure Network
	// The container MUST be attached to the "web" network to talk to Traefik
	networkConfig := &network.NetworkingConfig{
		EndpointsConfig: map[string]*network.EndpointSettings{
			netName: {},
		},
	}

	// Create the Container
	fmt.Println("\n🔨 Creating container for " + appName + "...")

	// If the name exists, ContainerCreate returns a "Conflict" error.
	resp, err = cli.ContainerCreate(ctx, config, nil, networkConfig, nil, appName)
	if err != nil {
		panic(err)
	}

	// Start the Container
	if err := cli.ContainerStart(ctx, resp.ID, container.StartOptions{}); err != nil {
		panic(err)
	}

	return resp, err
}

func StopDockerApplication(appName string) error {
	ctx := context.Background()

	// Connect to Docker
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return err
	}

	fmt.Printf("\nStopping container %s...\n", appName)

	// Send Stop command (Default timeout is usually 10s)
	// You can pass a timeout duration inside StopOptions if needed
	if err := cli.ContainerStop(ctx, appName, container.StopOptions{}); err != nil {
		return fmt.Errorf("failed to stop container: %v", err)
	}

	fmt.Println("Container stopped successfully.")
	return nil
}

func RestartDockerApplication(appName string) error {
	ctx := context.Background()

	// Connect to Docker
	cli, err := client.NewClientWithOpts(client.FromEnv, client.WithAPIVersionNegotiation())
	if err != nil {
		return err
	}

	fmt.Printf("\nRestarting container %s...\n", appName)

	// Send Restart command
	// You can pass a timeout duration inside StopOptions if needed
	if err := cli.ContainerRestart(ctx, appName, container.StopOptions{}); err != nil {
		return fmt.Errorf("failed to stop container: %v", err)
	}

	fmt.Println("Container restarted successfully.")
	return nil
}
