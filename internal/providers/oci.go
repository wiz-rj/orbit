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

	"github.com/oracle/oci-go-sdk/v65/common"
	"github.com/oracle/oci-go-sdk/v65/containerengine"
	"github.com/oracle/oci-go-sdk/v65/identity"
)

type OCIProvider struct {
	containerClient *containerengine.ContainerEngineClient
	identityClient  *identity.IdentityClient
}

// Create NewOCIProvider
func NewOCIProvider() *OCIProvider {
	return &OCIProvider{}
}

// Set Name for OCI Provider
func (p *OCIProvider) Name() string {
	return "Oracle OKE"
}

// Check for OCI Provider Creds locally
func (p *OCIProvider) IsAvailable() bool {
	// Check for OCI credentials in standard locations
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return false
	}

	// Check for OCI config file
	configPath := filepath.Join(homeDir, ".oci", "config")
	if _, err := os.Stat(configPath); err == nil {
		return true
	}

	// Check for environment variables
	if os.Getenv("OCI_CLI_USER") != "" && os.Getenv("OCI_CLI_TENANCY") != "" && os.Getenv("OCI_CLI_FINGERPRINT") != "" {
		return true
	}

	// Check for instance principal (running on OCI instance)
	if os.Getenv("OCI_RESOURCE_PRINCIPAL_VERSION") != "" {
		return true
	}

	return false
}

// Validate oci creds
func (p *OCIProvider) ValidateCredentials() error {
	if p.identityClient == nil {
		if err := p.initializeClients(); err != nil {
			return fmt.Errorf("failed to initialize OCI clients: %w", err)
		}
	}

	// Test credentials by calling ListRegions (simpler and more reliable than GetUser)
	ctx := context.Background()
	_, err := p.identityClient.ListRegions(ctx)
	if err != nil {
		return fmt.Errorf("OCI credentials validation failed: %w", err)
	}

	return nil
}

// Fetch clusters
func (p *OCIProvider) ListClusters() ([]Cluster, error) {
	// validate credentials first
	if err := p.ValidateCredentials(); err != nil {
		return nil, fmt.Errorf("OCI credentials not valid: %w", err)
	}

	if p.containerClient == nil {
		if err := p.initializeClients(); err != nil {
			return nil, fmt.Errorf("failed to initialize OCI clients: %w", err)
		}
	}

	ctx := context.Background()
	var allClusters []Cluster

	// Get the current region for display
	region := p.getCurrentRegion()
	fmt.Printf("🔍 Checking Oracle OKE clusters in region: %s\n", region)

	// Get tenancy OCID for compartment ID
	tenancyOCID := os.Getenv("OCI_CLI_TENANCY")
	if tenancyOCID == "" {
		tenancyOCID = p.getTenancyFromConfig()
	}
	if tenancyOCID == "" {
		return nil, fmt.Errorf("tenancy OCID not found in environment variable OCI_CLI_TENANCY or ~/.oci/config file")
	}

	// List clusters
	listOutput, err := p.containerClient.ListClusters(ctx, containerengine.ListClustersRequest{
		CompartmentId: common.String(tenancyOCID),
	})
	if err != nil {
		return nil, fmt.Errorf("failed to list OKE clusters: %w", err)
	}

	// Get details for each cluster in parallel
	var wg sync.WaitGroup
	var mu sync.Mutex

	// Channel to collect results from each cluster detail call
	type clusterResult struct {
		clusterId string
		cluster   Cluster
		err       error
	}

	results := make(chan clusterResult, len(listOutput.Items))

	// Launch goroutines for each cluster detail call
	for _, clusterSummary := range listOutput.Items {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			describeOutput, err := p.containerClient.GetCluster(ctx, containerengine.GetClusterRequest{
				ClusterId: common.String(id),
			})
			if err != nil {
				results <- clusterResult{clusterId: id, err: err}
				return
			}

			cluster := p.convertToCluster(&describeOutput.Cluster)
			results <- clusterResult{clusterId: id, cluster: cluster, err: nil}
		}(*clusterSummary.Id)
	}

	// Close results channel when all goroutines complete
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	for result := range results {
		if result.err != nil {
			// Skip clusters we can't describe
			continue
		}

		mu.Lock()
		allClusters = append(allClusters, result.cluster)
		mu.Unlock()
	}

	return allClusters, nil
}

func (p *OCIProvider) getCurrentRegion() string {
	region := "us-ashburn-1"

	if region == "" {
		region = os.Getenv("OCI_CLI_REGION")
	}
	if region == "" {
		region = os.Getenv("OCI_REGION")
	}

	// Try to read region from OCI config file if environment variables are not set
	if region == "" {
		if configRegion := p.getRegionFromConfig(); configRegion != "" {
			region = configRegion
		}
	}

	return region
}

// getTenancyFromConfig reads the tenancy OCID from ~/.oci/config file
func (p *OCIProvider) getTenancyFromConfig() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	configPath := filepath.Join(homeDir, ".oci", "config")
	// #nosec G304
	content, err := os.ReadFile(configPath)
	if err != nil {
		return ""
	}

	// Simple parsing to find tenancy= line in [DEFAULT] section
	lines := strings.Split(string(content), "\n")
	inDefaultSection := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Check for section headers
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inDefaultSection = strings.ToUpper(line) == "[DEFAULT]"
			continue
		}

		// Look for tenancy= in DEFAULT section
		if inDefaultSection && strings.HasPrefix(line, "tenancy=") {
			return strings.TrimSpace(strings.TrimPrefix(line, "tenancy="))
		}
	}

	return ""
}

// getRegionFromConfig reads the region from ~/.oci/config file
func (p *OCIProvider) getRegionFromConfig() string {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return ""
	}

	configPath := filepath.Join(homeDir, ".oci", "config")
	// #nosec G304
	content, err := os.ReadFile(configPath)
	if err != nil {
		return ""
	}

	// Simple parsing to find region= line in [DEFAULT] section
	lines := strings.Split(string(content), "\n")
	inDefaultSection := false

	for _, line := range lines {
		line = strings.TrimSpace(line)

		// Check for section headers
		if strings.HasPrefix(line, "[") && strings.HasSuffix(line, "]") {
			inDefaultSection = strings.ToUpper(line) == "[DEFAULT]"
			continue
		}

		// Look for region= in DEFAULT section
		if inDefaultSection && strings.HasPrefix(line, "region=") {
			return strings.TrimSpace(strings.TrimPrefix(line, "region="))
		}
	}

	return ""
}

// Initialize OCI Client
func (p *OCIProvider) initializeClients() error {
	// Try to get region from environment or config, default to us-phoenix-1
	region := p.getCurrentRegion()

	// Create OCI configuration provider
	configProvider := common.DefaultConfigProvider()

	// Initialize Container Engine client
	containerClient, err := containerengine.NewContainerEngineClientWithConfigurationProvider(configProvider)
	if err != nil {
		return fmt.Errorf("failed to create OCI Container Engine client: %w", err)
	}
	containerClient.SetRegion(region)
	p.containerClient = &containerClient

	// Initialize Identity client
	identityClient, err := identity.NewIdentityClientWithConfigurationProvider(configProvider)
	if err != nil {
		return fmt.Errorf("failed to create OCI Identity client: %w", err)
	}
	identityClient.SetRegion(region)
	p.identityClient = &identityClient

	return nil
}

func (p *OCIProvider) convertToCluster(cluster *containerengine.Cluster) Cluster {
	// Get creation time from metadata, fallback to current time
	createdAt := time.Now()
	if cluster.Metadata != nil && cluster.Metadata.TimeCreated != nil {
		createdAt = cluster.Metadata.TimeCreated.Time
	}

	// Extract region from OCID (more reliable than using current region)
	region := p.getCurrentRegion() // fallback
	if cluster.Id != nil {
		ocid := *cluster.Id
		// OCID format: ocid1.cluster.oc1.region.unique_id
		parts := strings.Split(ocid, ".")
		if len(parts) >= 4 {
			region = string(common.StringToRegion(parts[3]))
		}
	}

	// Get cluster endpoint
	endpoint := ""
	if cluster.Endpoints != nil && cluster.Endpoints.PublicEndpoint != nil {
		endpoint = *cluster.Endpoints.PublicEndpoint
	} else if cluster.Endpoints != nil && cluster.Endpoints.PrivateEndpoint != nil {
		endpoint = *cluster.Endpoints.PrivateEndpoint
	}

	// For OCI, we'll use a placeholder for certificate as it's handled differently
	certificate := "OCI-managed"

	// Get Kubernetes version from cluster
	version := ""
	if cluster.KubernetesVersion != nil {
		version = *cluster.KubernetesVersion
	}

	return Cluster{
		Name:        *cluster.Name,
		Provider:    "Oracle OKE",
		Region:      region,
		Status:      string(cluster.LifecycleState),
		Version:     version,
		CreatedAt:   createdAt,
		ResourceID:  *cluster.Id,
		Endpoint:    endpoint,
		Project:     *cluster.CompartmentId,
		IsPublic:    cluster.Endpoints.PublicEndpoint != nil,
		Certificate: certificate,
		ContextName: fmt.Sprintf("%s-%s", "oci", *cluster.Name),
	}
}

func (p *OCIProvider) GenerateKubeconfig(clusterName, region string, kubeconfigPath string) error {
	// Use OCI CLI to update kubeconfig
	if kubeconfigPath != "" {
		cmd := exec.Command("oci", "ce", "cluster", "create-kubeconfig",
			"--cluster-id", clusterName,
			"--region", region,
			"--file", kubeconfigPath)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to update kubeconfig for cluster %s: %w", clusterName, err)
		}
	} else {
		cmd := exec.Command("oci", "ce", "cluster", "create-kubeconfig",
			"--cluster-id", clusterName,
			"--region", region)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to update kubeconfig for cluster %s: %w: %s", clusterName, err, region)
		}
	}

	return nil
}
