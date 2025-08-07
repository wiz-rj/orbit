package providers

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"golang.org/x/oauth2/google"
	"google.golang.org/api/container/v1"
	"google.golang.org/api/oauth2/v2"
	"google.golang.org/api/option"
)

type GCPProvider struct {
	service       *container.Service
	oauth2Service *oauth2.Service
}

func NewGCPProvider() *GCPProvider {
	return &GCPProvider{}
}

func (p *GCPProvider) Name() string {
	return "Google GKE"
}

func (p *GCPProvider) IsAvailable() bool {
	// Check for GCP credentials in standard locations
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return false
	}

	// Check for application default credentials
	adcPath := filepath.Join(homeDir, ".config", "gcloud", "application_default_credentials.json")
	if _, err := os.Stat(adcPath); err == nil {
		return true
	}

	// Check for service account key
	saPath := filepath.Join(homeDir, ".config", "gcloud", "service-account-key.json")
	if _, err := os.Stat(saPath); err == nil {
		return true
	}

	// Check for environment variable
	if os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") != "" {
		return true
	}

	// Try to use default credentials
	ctx := context.Background()
	if _, err := google.DefaultClient(ctx, container.CloudPlatformScope); err == nil {
		return true
	}

	return false
}

func (p *GCPProvider) ValidateCredentials() error {
	if p.oauth2Service == nil {
		if err := p.initializeServices(); err != nil {
			return fmt.Errorf("failed to initialize GCP services: %w", err)
		}
	}

	// Test credentials by calling userinfo
	ctx := context.Background()
	_, err := p.oauth2Service.Userinfo.Get().Context(ctx).Do()
	if err != nil {
		return fmt.Errorf("GCP credentials validation failed: %w", err)
	}

	return nil
}

func (p *GCPProvider) ListClusters() ([]Cluster, error) {
	// Validate credentials first
	if err := p.ValidateCredentials(); err != nil {
		return nil, fmt.Errorf("GCP credentials not valid: %w", err)
	}

	if p.service == nil {
		if err := p.initializeServices(); err != nil {
			return nil, fmt.Errorf("failed to initialize GCP services: %w", err)
		}
	}

	var allClusters []Cluster

	// For now, we'll use a simplified approach
	// In a real implementation, you would list all projects first
	// and then iterate through them to find clusters

	// This is a placeholder - in a real implementation you would:
	// 1. List all projects the user has access to
	// 2. For each project, list clusters in different zones/regions
	// 3. Handle pagination and errors appropriately

	// For demonstration purposes, we'll return an empty list
	// You would replace this with actual cluster discovery logic

	return allClusters, nil
}

func (p *GCPProvider) initializeServices() error {
	ctx := context.Background()

	// Try to use default credentials
	client, err := google.DefaultClient(ctx, container.CloudPlatformScope, oauth2.UserinfoEmailScope)
	if err != nil {
		return fmt.Errorf("failed to create default client: %w", err)
	}

	service, err := container.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return fmt.Errorf("failed to create container service: %w", err)
	}

	oauth2Service, err := oauth2.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return fmt.Errorf("failed to create oauth2 service: %w", err)
	}

	p.service = service
	p.oauth2Service = oauth2Service
	return nil
}

func (p *GCPProvider) convertToCluster(cluster *container.Cluster, projectID string) Cluster {
	createdAt := time.Now()
	if cluster.CreateTime != "" {
		if parsed, err := time.Parse(time.RFC3339, cluster.CreateTime); err == nil {
			createdAt = parsed
		}
	}

	// Extract zone from location
	zone := cluster.Location
	if strings.Contains(cluster.Location, "-") {
		parts := strings.Split(cluster.Location, "-")
		if len(parts) >= 2 {
			zone = strings.Join(parts[:2], "-")
		}
	}

	return Cluster{
		Name:        cluster.Name,
		Provider:    "Google GKE",
		Region:      zone,
		Status:      cluster.Status,
		Version:     cluster.CurrentMasterVersion,
		CreatedAt:   createdAt,
		ResourceID:  fmt.Sprintf("projects/%s/locations/%s/clusters/%s", projectID, cluster.Location, cluster.Name),
		Endpoint:    cluster.Endpoint,
		Certificate: cluster.MasterAuth.ClusterCaCertificate,
		ContextName: fmt.Sprintf("gcp-%s-%s", projectID, cluster.Name),
	}
}

// GenerateKubeconfig generates a proper kubeconfig for a GKE cluster using gcloud CLI
func (p *GCPProvider) GenerateKubeconfig(clusterName, projectID, location string) error {
	// Use gcloud CLI to get kubeconfig
	cmd := exec.Command("gcloud", "container", "clusters", "get-credentials",
		clusterName,
		"--project", projectID,
		"--region", location)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to get kubeconfig for cluster %s: %w", clusterName, err)
	}

	return nil
}
