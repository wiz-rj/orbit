package providers

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v4"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources"
)

type AzureProvider struct {
	client         *armcontainerservice.ManagedClustersClient
	resourceClient *armresources.Client
	credential     *azidentity.DefaultAzureCredential
}

func NewAzureProvider() *AzureProvider {
	return &AzureProvider{}
}

func (p *AzureProvider) Name() string {
	return "Azure AKS"
}

func (p *AzureProvider) IsAvailable() bool {
	// Check for Azure credentials in standard locations
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return false
	}

	// Check for Azure CLI credentials
	azurePath := filepath.Join(homeDir, ".azure")
	if _, err := os.Stat(azurePath); err == nil {
		return true
	}

	// Check for environment variables
	if os.Getenv("AZURE_CLIENT_ID") != "" && os.Getenv("AZURE_CLIENT_SECRET") != "" && os.Getenv("AZURE_TENANT_ID") != "" {
		return true
	}

	// Check for service principal file
	spPath := filepath.Join(homeDir, ".azure", "servicePrincipal.json")
	if _, err := os.Stat(spPath); err == nil {
		return true
	}

	// Check if Azure CLI is installed and authenticated
	if _, err := exec.LookPath("az"); err == nil {
		// Try to list subscriptions to verify authentication
		cmd := exec.Command("az", "account", "list", "--query", "[].id", "--output", "tsv")
		if err := cmd.Run(); err == nil {
			return true
		}
	}

	return false
}

func (p *AzureProvider) ValidateCredentials() error {
	if p.resourceClient == nil {
		if err := p.initializeClients(); err != nil {
			return fmt.Errorf("failed to initialize Azure clients: %w", err)
		}
	}

	// Test credentials by listing resource groups (this is a lightweight operation)
	ctx := context.Background()
	pager := p.resourceClient.NewListPager(nil)

	// Just try to get the first page to validate credentials
	if pager.More() {
		_, err := pager.NextPage(ctx)
		if err != nil {
			return fmt.Errorf("Azure credentials validation failed: %w", err)
		}
	}

	return nil
}

func (p *AzureProvider) ListClusters() ([]Cluster, error) {
	// Validate credentials first
	if err := p.ValidateCredentials(); err != nil {
		return nil, fmt.Errorf("Azure credentials not valid: %w", err)
	}

	if p.client == nil {
		if err := p.initializeClients(); err != nil {
			return nil, fmt.Errorf("failed to initialize Azure clients: %w", err)
		}
	}

	ctx := context.Background()
	var allClusters []Cluster

	// List all subscriptions first
	subscriptions, err := p.listSubscriptions(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to list Azure subscriptions: %w", err)
	}

	// For each subscription, list clusters
	for _, subscription := range subscriptions {
		clusters, err := p.listClustersInSubscription(ctx, subscription)
		if err != nil {
			continue // Skip subscriptions we can't access
		}
		allClusters = append(allClusters, clusters...)
	}

	return allClusters, nil
}

func (p *AzureProvider) initializeClients() error {
	// Use default Azure credential chain
	cred, err := azidentity.NewDefaultAzureCredential(nil)
	if err != nil {
		return fmt.Errorf("failed to create Azure credential: %w", err)
	}

	p.credential = cred

	// We'll create subscription-specific clients when needed
	// For validation, create a dummy resource client with empty subscription
	p.resourceClient, err = armresources.NewClient("", cred, nil)
	if err != nil {
		return fmt.Errorf("failed to create resource client: %w", err)
	}

	return nil
}

func (p *AzureProvider) listSubscriptions(ctx context.Context) ([]string, error) {
	// Use Azure CLI to list subscriptions
	cmd := exec.Command("az", "account", "list", "--query", "[].id", "--output", "tsv")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list Azure subscriptions: %w", err)
	}

	subscriptionIDs := strings.Split(strings.TrimSpace(string(output)), "\n")
	var validSubscriptions []string

	for _, subID := range subscriptionIDs {
		subID = strings.TrimSpace(subID)
		if subID != "" {
			validSubscriptions = append(validSubscriptions, subID)
		}
	}

	if len(validSubscriptions) == 0 {
		return nil, fmt.Errorf("no Azure subscriptions found")
	}

	return validSubscriptions, nil
}

func (p *AzureProvider) listClustersInSubscription(ctx context.Context, subscriptionID string) ([]Cluster, error) {
	var clusters []Cluster

	// Create subscription-specific client
	client, err := armcontainerservice.NewManagedClustersClient(subscriptionID, p.credential, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create client for subscription %s: %w", subscriptionID, err)
	}

	// List all resource groups in the subscription
	resourceGroups, err := p.listResourceGroups(ctx, subscriptionID)
	if err != nil {
		return nil, fmt.Errorf("failed to list resource groups: %w", err)
	}

	// For each resource group, list AKS clusters
	for _, resourceGroup := range resourceGroups {
		pager := client.NewListByResourceGroupPager(resourceGroup, nil)

		for pager.More() {
			page, err := pager.NextPage(ctx)
			if err != nil {
				fmt.Printf("Warning: Failed to list clusters in resource group %s: %v\n", resourceGroup, err)
				continue
			}

			for _, cluster := range page.Value {
				clusterInfo := p.convertToCluster(cluster, subscriptionID, resourceGroup)
				clusters = append(clusters, clusterInfo)
			}
		}
	}

	return clusters, nil
}

func (p *AzureProvider) listResourceGroups(ctx context.Context, subscriptionID string) ([]string, error) {
	// Create subscription-specific resource client
	resourceClient, err := armresources.NewClient(subscriptionID, p.credential, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create resource client for subscription %s: %w", subscriptionID, err)
	}

	var resourceGroups []string
	pager := resourceClient.NewListPager(nil)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to list resource groups: %w", err)
		}

		for _, rg := range page.Value {
			if rg.Name != nil {
				resourceGroups = append(resourceGroups, *rg.Name)
			}
		}
	}

	return resourceGroups, nil
}

func (p *AzureProvider) convertToCluster(cluster *armcontainerservice.ManagedCluster, subscriptionID, resourceGroup string) Cluster {
	createdAt := time.Now()
	// Note: Azure SDK doesn't expose creation time directly in the current version
	// In a real implementation, you might need to use additional API calls

	// Handle cluster name
	name := "unknown"
	if cluster.Name != nil {
		name = *cluster.Name
	}

	// Handle location/region
	region := "unknown"
	if cluster.Location != nil {
		region = *cluster.Location
	}

	// Handle version
	version := "unknown"
	if cluster.Properties != nil && cluster.Properties.CurrentKubernetesVersion != nil {
		version = *cluster.Properties.CurrentKubernetesVersion
	}

	// Handle status
	status := "UNKNOWN"
	if cluster.Properties != nil && cluster.Properties.PowerState != nil && cluster.Properties.PowerState.Code != nil {
		status = string(*cluster.Properties.PowerState.Code)
	}

	// Handle resource ID
	resourceID := ""
	if cluster.ID != nil {
		resourceID = *cluster.ID
	}

	// Handle endpoint
	endpoint := ""
	if cluster.Properties != nil && cluster.Properties.Fqdn != nil {
		endpoint = *cluster.Properties.Fqdn
	}

	// Handle certificate (if available)
	certificate := ""
	// Note: Certificate extraction might require additional API calls

	return Cluster{
		Name:        name,
		Provider:    "Azure AKS",
		Region:      region,
		Status:      status,
		Version:     version,
		CreatedAt:   createdAt,
		ResourceID:  resourceID,
		Endpoint:    endpoint,
		Certificate: certificate,
		ContextName: fmt.Sprintf("azure-%s-%s", subscriptionID, name),
	}
}

// GenerateKubeconfig generates a proper kubeconfig for an AKS cluster using az CLI
func (p *AzureProvider) GenerateKubeconfig(clusterName, resourceGroup, subscriptionID string) error {
	// Use az CLI to get kubeconfig
	cmd := exec.Command("az", "aks", "get-credentials",
		"--resource-group", resourceGroup,
		"--name", clusterName,
		"--subscription", subscriptionID)

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to get kubeconfig for cluster %s: %w", clusterName, err)
	}

	return nil
}
