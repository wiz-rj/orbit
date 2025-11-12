package providers

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/oauth2/google"
	"google.golang.org/api/cloudresourcemanager/v1"
	"google.golang.org/api/container/v1"
	"google.golang.org/api/oauth2/v2"
	"google.golang.org/api/option"
)

type GCPProvider struct {
	service                *container.Service
	oauth2Service          *oauth2.Service
	resourceManagerService *cloudresourcemanager.Service
	useResourceManager     bool
}

func NewGCPProvider(useResourceManager bool) *GCPProvider {
	return &GCPProvider{
		useResourceManager: useResourceManager,
	}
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

	// Get all projects the user has access to
	projects, err := p.listProjects(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list projects: %w", err)
	}

	fmt.Printf("🔍 Checking Google GKE clusters across %d project(s): %v\n", len(projects), projects)

	// List clusters in each project across different regions
	regions := []string{
		"us-central1", "us-east1", "us-west1", "us-west2", "us-east4",
		"europe-west1", "europe-west2", "europe-west3", "europe-west4", "europe-west6",
		"asia-east1", "asia-southeast1", "asia-northeast1", "asia-south1",
		"australia-southeast1", "southamerica-east1",
	}

	// Create a slice of all project-region combinations
	type projectRegion struct {
		projectID string
		region    string
	}

	var projectRegions []projectRegion
	for _, projectID := range projects {
		for _, region := range regions {
			projectRegions = append(projectRegions, projectRegion{projectID, region})
		}
	}

	// Process all project-region combinations in parallel
	var wg sync.WaitGroup
	var mu sync.Mutex

	// Channel to collect results from each project-region combination
	type regionResult struct {
		projectID string
		region    string
		clusters  []Cluster
		err       error
	}

	results := make(chan regionResult, len(projectRegions))

	// Launch goroutines for each project-region combination
	for _, pr := range projectRegions {
		wg.Add(1)
		go func(projectID, region string) {
			defer wg.Done()
			clusters, err := p.listClustersInRegion(ctx, projectID, region)
			results <- regionResult{
				projectID: projectID,
				region:    region,
				clusters:  clusters,
				err:       err,
			}
		}(pr.projectID, pr.region)
	}

	// Close results channel when all goroutines complete
	go func() {
		wg.Wait()
		close(results)
	}()

	// Track which projects we've seen to print project headers
	seenProjects := make(map[string]bool)

	// Collect results
	for result := range results {
		if result.err != nil {
			// Log error but continue with other regions/projects
			fmt.Printf("Warning: Failed to list clusters in project %s, region %s: %v\n", result.projectID, result.region, result.err)
			continue
		}

		// Print project header if this is the first region for this project
		if !seenProjects[result.projectID] {
			fmt.Printf("🔍 Checking project: %s\n", result.projectID)
			seenProjects[result.projectID] = true
		}

		if len(result.clusters) > 0 {
			fmt.Printf("   ✅ Found %d cluster(s) in region %s\n", len(result.clusters), result.region)
		}
		mu.Lock()
		allClusters = append(allClusters, result.clusters...)
		mu.Unlock()
	}

	return allClusters, nil
}

func (p *GCPProvider) getCurrentProject() (string, error) {
	// Try to get project from environment variable first (fastest)
	if projectID := os.Getenv("GOOGLE_CLOUD_PROJECT"); projectID != "" {
		return projectID, nil
	}
	if projectID := os.Getenv("GCLOUD_PROJECT"); projectID != "" {
		return projectID, nil
	}

	// Try to get project from gcloud config (slower but more reliable)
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

func (p *GCPProvider) listProjects(ctx context.Context) ([]string, error) {
	var projects []string

	// Check if Resource Manager API is enabled
	if !p.useResourceManager {
		// Use simple approach: just the current gcloud project
		return p.getFallbackProjects()
	}

	// Use Cloud Resource Manager API to discover all accessible projects
	// This is much more comprehensive than the previous approach which only
	// used the current gcloud project. This will find clusters across all
	// projects the user has access to.

	// Initialize Resource Manager service if not already done
	if p.resourceManagerService == nil {
		if err := p.initializeResourceManagerService(ctx); err != nil {
			// Fallback to current project if Resource Manager API fails
			fmt.Printf("Warning: Failed to initialize Resource Manager service: %v\n", err)
			return p.getFallbackProjects()
		}
	}

	// Use Cloud Resource Manager API to list all accessible projects
	req := p.resourceManagerService.Projects.List()

	// Filter for active projects only
	req.Filter("lifecycleState:ACTIVE")

	// Execute the request with pagination
	for {
		resp, err := req.Context(ctx).Do()
		if err != nil {
			// If Resource Manager API fails, fallback to current project
			fmt.Printf("Warning: Failed to list projects via Resource Manager API: %v\n", err)
			return p.getFallbackProjects()
		}

		// Extract project IDs
		for _, project := range resp.Projects {
			projects = append(projects, project.ProjectId)
		}

		// Check if there are more pages
		if resp.NextPageToken == "" {
			break
		}
		req.PageToken(resp.NextPageToken)
	}

	// If no projects found via API, fallback to current project
	if len(projects) == 0 {
		return p.getFallbackProjects()
	}

	return projects, nil
}

// getFallbackProjects returns the current gcloud project as fallback
func (p *GCPProvider) getFallbackProjects() ([]string, error) {
	var projects []string

	// Try to get the current project from gcloud
	if currentProject, err := p.getCurrentProject(); err == nil {
		projects = append(projects, currentProject)
	} else {
		// Last resort fallback
		projects = append(projects, "default")
	}

	return projects, nil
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

	// Only include Resource Manager scope if we're using the Resource Manager API
	scopes := []string{container.CloudPlatformScope, oauth2.UserinfoEmailScope}
	if p.useResourceManager {
		scopes = append(scopes, cloudresourcemanager.CloudPlatformScope)
	}

	// Try to use default credentials
	client, err := google.DefaultClient(ctx, scopes...)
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

func (p *GCPProvider) initializeResourceManagerService(ctx context.Context) error {
	// Try to use default credentials with Resource Manager scope
	client, err := google.DefaultClient(ctx, cloudresourcemanager.CloudPlatformScope)
	if err != nil {
		return fmt.Errorf("failed to create default client for Resource Manager: %w", err)
	}

	resourceManagerService, err := cloudresourcemanager.NewService(ctx, option.WithHTTPClient(client))
	if err != nil {
		return fmt.Errorf("failed to create Resource Manager service: %w", err)
	}

	p.resourceManagerService = resourceManagerService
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

	// Determine if cluster is public or private
	isPublic := true // Default to public
	if cluster.PrivateClusterConfig != nil {
		// If EnablePrivateEndpoint is true, the cluster endpoint is private only
		isPublic = !cluster.PrivateClusterConfig.EnablePrivateEndpoint
	}

	return Cluster{
		Name:        cluster.Name,
		Provider:    "Google GKE",
		Region:      region,
		Status:      status,
		Version:     version,
		CreatedAt:   createdAt,
		IsPublic:    isPublic,
		ResourceID:  fmt.Sprintf("projects/%s/locations/%s/clusters/%s", projectID, location, cluster.Name),
		Endpoint:    endpoint,
		Certificate: certificate,
		Project:     projectID,
		ContextName: fmt.Sprintf("gke_%s_%s_%s", projectID, location, cluster.Name),
	}
}

// GenerateKubeconfig generates a proper kubeconfig for a GKE cluster using gcloud CLI
func (p *GCPProvider) GenerateKubeconfig(clusterName, projectID, location string) error {
	// Extract project ID and location from the cluster's resource ID if available
	// Resource ID format: projects/{project}/locations/{location}/clusters/{name}
	if projectID == "default" || projectID == "" {
		// Try to extract from cluster name or use a fallback
		// For now, we'll use the provided projectID
	}

	// Use gcloud CLI to get kubeconfig
	// Try regional first, then zonal if that fails
	cmd := exec.Command("gcloud", "container", "clusters", "get-credentials",
		clusterName,
		"--project", projectID,
		"--region", location)
	fmt.Printf("gcloud container clusters get-credentials %s --project %s --region %s\n", clusterName, projectID, location)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	// Actually execute the command
	if err := cmd.Run(); err != nil {
		// If regional fails, try zonal
		fmt.Printf("Regional command failed, trying zonal: %v\n", err)
		cmd = exec.Command("gcloud", "container", "clusters", "get-credentials",
			clusterName,
			"--project", projectID,
			"--zone", location)
		fmt.Printf("gcloud container clusters get-credentials %s --project %s --zone %s\n", clusterName, projectID, location)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr

		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to get credentials for cluster %s: %w", clusterName, err)
		}
	}

	return nil
}
