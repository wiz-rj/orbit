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

	// Check if gcloud is installed and authenticated
	if _, err := exec.LookPath("gcloud"); err == nil {
		// Try to get current project to verify authentication
		cmd := exec.Command("gcloud", "config", "get-value", "project")
		if err := cmd.Run(); err == nil {
			return true
		}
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

	ctx := context.Background()
	var allClusters []Cluster

	// First, get the current project from gcloud config
	projectID, err := p.getCurrentProject()
	if err != nil {
		return nil, fmt.Errorf("failed to get current project: %w", err)
	}

	// List clusters in the current project across different regions
	regions := []string{
		"us-central1", "us-east1", "us-west1", "us-west2", "us-east4",
		"europe-west1", "europe-west2", "europe-west3", "europe-west4", "europe-west6",
		"asia-east1", "asia-southeast1", "asia-northeast1", "asia-south1",
		"australia-southeast1", "southamerica-east1",
	}

	for _, region := range regions {
		clusters, err := p.listClustersInRegion(ctx, projectID, region)
		if err != nil {
			// Log error but continue with other regions
			fmt.Printf("Warning: Failed to list clusters in region %s: %v\n", region, err)
			continue
		}
		allClusters = append(allClusters, clusters...)
	}

	return allClusters, nil
}

func (p *GCPProvider) getCurrentProject() (string, error) {
	// Use gcloud CLI to get the current project
	cmd := exec.Command("gcloud", "config", "get-value", "project")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current project: %w", err)
	}

	projectID := strings.TrimSpace(string(output))
	if projectID == "" {
		return "", fmt.Errorf("no project configured in gcloud")
	}

	return projectID, nil
}

func (p *GCPProvider) listClustersInRegion(ctx context.Context, projectID, region string) ([]Cluster, error) {
	var clusters []Cluster

	// List clusters in the region
	req := p.service.Projects.Locations.Clusters.List(fmt.Sprintf("projects/%s/locations/%s", projectID, region))

	resp, err := req.Context(ctx).Do()
	if err != nil {
		return nil, fmt.Errorf("failed to list clusters in region %s: %w", region, err)
	}

	// Convert clusters to our format
	for _, cluster := range resp.Clusters {
		clusterObj := p.convertToCluster(cluster, projectID)
		clusters = append(clusters, clusterObj)
	}

	return clusters, nil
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

	// Extract zone/region from location
	location := cluster.Location
	if location == "" {
		location = "unknown"
	}

	// Determine if it's regional or zonal
	var region string
	if strings.Contains(location, "-") {
		parts := strings.Split(location, "-")
		if len(parts) >= 2 {
			region = strings.Join(parts[:2], "-")
		} else {
			region = location
		}
	} else {
		region = location
	}

	// Handle status
	status := cluster.Status
	if status == "" {
		status = "UNKNOWN"
	}

	// Handle version
	version := cluster.CurrentMasterVersion
	if version == "" {
		version = "unknown"
	}

	// Handle endpoint
	endpoint := cluster.Endpoint
	if endpoint == "" {
		endpoint = "unknown"
	}

	// Handle certificate
	certificate := ""
	if cluster.MasterAuth != nil && cluster.MasterAuth.ClusterCaCertificate != "" {
		certificate = cluster.MasterAuth.ClusterCaCertificate
	}

	return Cluster{
		Name:        cluster.Name,
		Provider:    "Google GKE",
		Region:      region,
		Status:      status,
		Version:     version,
		CreatedAt:   createdAt,
		ResourceID:  fmt.Sprintf("projects/%s/locations/%s/clusters/%s", projectID, location, cluster.Name),
		Endpoint:    endpoint,
		Certificate: certificate,
		ContextName: fmt.Sprintf("gcp-%s-%s", projectID, cluster.Name),
	}
}

// GenerateKubeconfig generates a proper kubeconfig for a GKE cluster using gcloud CLI
func (p *GCPProvider) GenerateKubeconfig(clusterName, projectID, location string) error {
	// Use gcloud CLI to get kubeconfig
	// Try regional first, then zonal if that fails
	cmd := exec.Command("gcloud", "container", "clusters", "get-credentials",
		clusterName,
		"--project", projectID,
		"--region", location)
	fmt.Printf("gcloud container clusters get-credentials %s --project %s --region %s\n", clusterName, projectID, location)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		// If regional fails, try zonal
		cmd = exec.Command("gcloud", "container", "clusters", "get-credentials",
			clusterName,
			"--project", projectID,
			"--zone", location)

		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to get kubeconfig for cluster %s in location %s: %w", clusterName, location, err)
		}
	}

	return nil
}
