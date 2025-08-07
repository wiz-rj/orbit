package providers

/*
Azure Provider Environment Variables:

Authentication:
- AZURE_CLIENT_ID: Azure service principal client ID
- AZURE_CLIENT_SECRET: Azure service principal client secret (for service principal auth)
- AZURE_CLIENT_CERTIFICATE_PATH: Path to certificate file (for certificate-based auth)
- AZURE_TENANT_ID: Azure tenant ID
- AZURE_SUBSCRIPTION_ID: Single Azure subscription ID to use
- AZURE_SUBSCRIPTION_IDS: Comma-separated list of Azure subscription IDs to use

Example usage:
  export AZURE_CLIENT_ID="your-client-id"
  export AZURE_CLIENT_SECRET="your-client-secret"
  export AZURE_TENANT_ID="your-tenant-id"
  export AZURE_SUBSCRIPTION_ID="your-subscription-id"

Or for multiple subscriptions:
  export AZURE_SUBSCRIPTION_IDS="sub1,sub2,sub3"
*/

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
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

	// Check for environment variables (service principal with secret)
	if os.Getenv("AZURE_CLIENT_ID") != "" && os.Getenv("AZURE_CLIENT_SECRET") != "" && os.Getenv("AZURE_TENANT_ID") != "" {
		return true
	}

	// Check for managed identity environment variables
	if os.Getenv("AZURE_CLIENT_ID") != "" && os.Getenv("AZURE_TENANT_ID") != "" {
		return true
	}

	// Check for certificate-based authentication
	if os.Getenv("AZURE_CLIENT_ID") != "" && os.Getenv("AZURE_CLIENT_CERTIFICATE_PATH") != "" && os.Getenv("AZURE_TENANT_ID") != "" {
		return true
	}

	// Check for subscription ID environment variables (indicates intent to use Azure)
	if len(p.getSubscriptionsFromEnv()) > 0 {
		// If subscription is provided, try to authenticate using default credential chain
		cred, err := azidentity.NewDefaultAzureCredential(nil)
		if err == nil && cred != nil {
			return true
		}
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
	if p.credential == nil {
		if err := p.initializeClients(); err != nil {
			return fmt.Errorf("failed to initialize Azure clients: %w", err)
		}
	}

	// Get a valid subscription ID for validation
	ctx := context.Background()
	subscriptions, err := p.listSubscriptions(ctx)
	if err != nil {
		return fmt.Errorf("failed to list subscriptions for validation: %w", err)
	}

	if len(subscriptions) == 0 {
		return fmt.Errorf("no accessible Azure subscriptions found")
	}

	// Use the first subscription for validation
	subscriptionID := subscriptions[0]

	// Create a resource client with a valid subscription ID for validation
	resourceClient, err := armresources.NewClient(subscriptionID, p.credential, nil)
	if err != nil {
		return fmt.Errorf("failed to create resource client for validation: %w", err)
	}

	// Test credentials by listing resource groups (this is a lightweight operation)
	pager := resourceClient.NewListPager(nil)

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

	if len(subscriptions) == 0 {
		return nil, fmt.Errorf("no accessible Azure subscriptions found")
	}

	// For each subscription, list clusters
	var accessibleSubscriptions int
	for _, subscription := range subscriptions {
		clusters, err := p.listClustersInSubscription(ctx, subscription)
		if err != nil {
			// Log warning but continue with other subscriptions
			fmt.Printf("Warning: Failed to access subscription %s: %v\n", subscription, err)
			continue
		}
		accessibleSubscriptions++
		allClusters = append(allClusters, clusters...)
	}

	if accessibleSubscriptions == 0 {
		return nil, fmt.Errorf("no accessible Azure subscriptions found - all subscriptions failed")
	}

	fmt.Printf("Successfully accessed %d out of %d Azure subscriptions\n", accessibleSubscriptions, len(subscriptions))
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
	// No need to create a dummy resource client here anymore

	return nil
}

func (p *AzureProvider) getSubscriptionsFromEnv() []string {
	var subscriptions []string

	// Check for AZURE_SUBSCRIPTION_ID (single subscription)
	if subID := os.Getenv("AZURE_SUBSCRIPTION_ID"); subID != "" {
		subscriptions = append(subscriptions, subID)
	}

	// Check for AZURE_SUBSCRIPTION_IDS (comma-separated multiple subscriptions)
	if subIDs := os.Getenv("AZURE_SUBSCRIPTION_IDS"); subIDs != "" {
		for _, subID := range strings.Split(subIDs, ",") {
			subID = strings.TrimSpace(subID)
			if subID != "" {
				subscriptions = append(subscriptions, subID)
			}
		}
	}

	return subscriptions
}

func (p *AzureProvider) listSubscriptions(ctx context.Context) ([]string, error) {
	// First, check if subscription IDs are provided via environment variables
	if envSubscriptions := p.getSubscriptionsFromEnv(); len(envSubscriptions) > 0 {
		fmt.Printf("Using Azure subscription(s) from environment variables: %v\n", envSubscriptions)
		return envSubscriptions, nil
	}

	// Use Azure CLI to list subscriptions
	cmd := exec.Command("az", "account", "list", "--query", "[].id", "--output", "tsv")
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to list Azure subscriptions: %w", err)
	}

	var subscriptions []string
	subscriptionIDs := strings.Split(strings.TrimSpace(string(output)), "\n")

	for _, subID := range subscriptionIDs {
		subID = strings.TrimSpace(subID)
		if subID != "" {
			subscriptions = append(subscriptions, subID)
		}
	}

	if len(subscriptions) == 0 {
		return nil, fmt.Errorf("no Azure subscriptions found")
	}

	return subscriptions, nil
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
		rgClusters, err := p.listClustersInResourceGroup(ctx, client, resourceGroup)
		if err != nil {
			// Log warning but continue with next resource group
			fmt.Printf("Warning: Failed to access resource group %s: %v\n", resourceGroup, err)
			continue
		}
		clusters = append(clusters, rgClusters...)
	}

	return clusters, nil
}

func (p *AzureProvider) listClustersInResourceGroup(ctx context.Context, client *armcontainerservice.ManagedClustersClient, resourceGroup string) ([]Cluster, error) {
	var clusters []Cluster

	pager := client.NewListByResourceGroupPager(resourceGroup, nil)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			// Handle specific error types gracefully
			if respErr, ok := err.(*azcore.ResponseError); ok {
				switch respErr.StatusCode {
				case 404:
					if strings.Contains(respErr.Error(), "ResourceGroupNotFound") {
						// Resource group doesn't exist - return empty result
						return clusters, nil
					}
				case 403:
					// Access denied - return error to be logged as warning
					return clusters, fmt.Errorf("access denied to resource group %s", resourceGroup)
				case 429:
					// Rate limited - return error to be logged as warning
					return clusters, fmt.Errorf("rate limited accessing resource group %s", resourceGroup)
				}
			}

			// For other errors, return them to be logged as warnings
			return clusters, fmt.Errorf("failed to list clusters in resource group %s: %w", resourceGroup, err)
		}

		// Process the clusters in this page
		for _, cluster := range page.Value {
			// Extract subscription ID from resource group context
			subscriptionID := extractSubscriptionFromResourceID(cluster)
			clusterInfo := p.convertToCluster(cluster, subscriptionID, resourceGroup)
			clusters = append(clusters, clusterInfo)
		}
	}

	return clusters, nil
}

func extractSubscriptionFromResourceID(cluster *armcontainerservice.ManagedCluster) string {
	if cluster.ID == nil {
		return "unknown"
	}

	// Resource ID format: /subscriptions/{subscription}/resourceGroups/{resourceGroup}/...
	parts := strings.Split(*cluster.ID, "/")
	for i, part := range parts {
		if part == "subscriptions" && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return "unknown"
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
			// Handle specific error types gracefully
			if respErr, ok := err.(*azcore.ResponseError); ok {
				switch respErr.StatusCode {
				case 403:
					// Access denied to subscription - return what we have so far
					fmt.Printf("Warning: Access denied to subscription %s\n", subscriptionID)
					return resourceGroups, nil
				case 404:
					// Subscription not found - return empty list
					fmt.Printf("Warning: Subscription %s not found\n", subscriptionID)
					return resourceGroups, nil
				case 429:
					// Rate limited - return what we have so far
					fmt.Printf("Warning: Rate limited for subscription %s\n", subscriptionID)
					return resourceGroups, nil
				}
			}

			// For other errors, return them
			return nil, fmt.Errorf("failed to list resource groups in subscription %s: %w", subscriptionID, err)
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
