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
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v4"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armsubscriptions"
)

type AzureProvider struct {
	client             *armcontainerservice.ManagedClustersClient
	subscriptionClient *armsubscriptions.Client
	credential         *azidentity.DefaultAzureCredential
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

	// Simple validation - if we can initialize clients, credentials are valid
	// The actual subscription listing will be done in ListClusters() to avoid duplication
	return nil
}

func (p *AzureProvider) ListClusters() ([]Cluster, error) {
	// Validate credentials first
	if err := p.ValidateCredentials(); err != nil {
		return nil, fmt.Errorf("azure credentials not valid: %w", err)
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

	fmt.Printf("🔍 Checking Azure AKS clusters across %d subscription(s): %v\n", len(subscriptions), subscriptions)

	// For each subscription, list clusters in parallel
	var wg sync.WaitGroup
	var mu sync.Mutex
	accessibleSubscriptions := 0

	// Channel to collect results from each subscription
	type subscriptionResult struct {
		subscription string
		clusters     []Cluster
		err          error
	}

	results := make(chan subscriptionResult, len(subscriptions))

	// Launch goroutines for each subscription
	for _, subscription := range subscriptions {
		wg.Add(1)
		go func(sub string) {
			defer wg.Done()
			fmt.Printf("🔍 Checking subscription: %s\n", sub)
			clusters, err := p.listClustersInSubscription(ctx, sub)
			results <- subscriptionResult{
				subscription: sub,
				clusters:     clusters,
				err:          err,
			}
		}(subscription)
	}

	// Close results channel when all goroutines complete
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	for result := range results {
		if result.err != nil {
			// Log warning but continue with other subscriptions
			fmt.Printf("Warning: Failed to access subscription %s: %v\n", result.subscription, result.err)
			continue
		}
		accessibleSubscriptions++
		if len(result.clusters) > 0 {
			fmt.Printf("   ✅ Found %d cluster(s) in subscription %s\n", len(result.clusters), result.subscription)
		}
		mu.Lock()
		allClusters = append(allClusters, result.clusters...)
		mu.Unlock()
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

	// Initialize subscription client for listing subscriptions
	subscriptionClient, err := armsubscriptions.NewClient(cred, nil)
	if err != nil {
		return fmt.Errorf("failed to create subscription client: %w", err)
	}
	p.subscriptionClient = subscriptionClient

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

	// Use ARM Subscription API to list subscriptions
	if p.subscriptionClient == nil {
		return nil, fmt.Errorf("subscription client not initialized")
	}

	var subscriptions []string
	pager := p.subscriptionClient.NewListPager(nil)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			// Handle specific error types gracefully (well... most of them)
			if respErr, ok := err.(*azcore.ResponseError); ok {
				switch respErr.StatusCode {
				case 403:
					return nil, fmt.Errorf("access denied to list subscriptions: %w", err)
				case 401:
					return nil, fmt.Errorf("authentication failed: %w", err)
				case 429:
					return nil, fmt.Errorf("rate limited: %w", err)
				}
			}
			return nil, fmt.Errorf("failed to list Azure subscriptions: %w", err)
		}

		// Extract subscription IDs from the response for checks
		for _, subscription := range page.Value {
			if subscription.SubscriptionID != nil {
				subscriptions = append(subscriptions, *subscription.SubscriptionID)
			}
		}
	}

	if len(subscriptions) == 0 {
		return nil, fmt.Errorf("no Azure subscriptions found")
	}

	fmt.Printf("Found %d Azure subscription(s) via ARM API\n", len(subscriptions))
	return subscriptions, nil
}

func (p *AzureProvider) listClustersInSubscription(ctx context.Context, subscriptionID string) ([]Cluster, error) {
	var clusters []Cluster

	// Create subscription-specific client
	client, err := armcontainerservice.NewManagedClustersClient(subscriptionID, p.credential, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create client for subscription %s: %w", subscriptionID, err)
	}

	// List all AKS clusters across the entire subscription
	// This is equivalent to "az aks list" - much more efficient than checking each resource group
	pager := client.NewListPager(nil)

	for pager.More() {
		page, err := pager.NextPage(ctx)
		if err != nil {
			// Handle specific error types gracefully
			if respErr, ok := err.(*azcore.ResponseError); ok {
				switch respErr.StatusCode {
				case 403:
					// Access denied to subscription
					return clusters, fmt.Errorf("access denied to subscription %s", subscriptionID)
				case 404:
					// Subscription not found
					return clusters, fmt.Errorf("subscription %s not found", subscriptionID)
				case 429:
					// Rate limited
					return clusters, fmt.Errorf("rate limited accessing subscription %s", subscriptionID)
				}
			}

			// For other errors, return them to be logged as warnings
			return clusters, fmt.Errorf("failed to list AKS clusters in subscription %s: %w", subscriptionID, err)
		}

		// Process all clusters in this page
		for _, cluster := range page.Value {
			// Extract resource group from the cluster's resource ID
			resourceGroup := extractResourceGroupFromResourceID(cluster)

			// Get cluster access profile to extract CA certificate
			certificate := ""
			if cluster.Name != nil {
				accessProfile, err := client.GetAccessProfile(ctx, resourceGroup, *cluster.Name, "clusterUser", nil)
				if err == nil && accessProfile.Properties != nil && accessProfile.Properties.KubeConfig != nil {
					// Extract CA certificate from kubeconfig
					kubeconfig := accessProfile.Properties.KubeConfig
					// Parse the kubeconfig to extract CA certificate
					// This is a base64-encoded kubeconfig YAML
					if len(kubeconfig) > 0 {
						certificate = extractCACertificateFromKubeconfig(kubeconfig)
					}
				}
			}

			clusterInfo := p.convertToCluster(cluster, subscriptionID, resourceGroup)
			// Update the certificate field
			clusterInfo.Certificate = certificate
			clusters = append(clusters, clusterInfo)
		}
	}

	return clusters, nil
}

func extractResourceGroupFromResourceID(cluster *armcontainerservice.ManagedCluster) string {
	if cluster.ID == nil {
		return "unknown"
	}

	// Resource ID format: /subscriptions/{subscription}/resourceGroups/{resourceGroup}/providers/Microsoft.ContainerService/managedClusters/{name}
	parts := strings.Split(*cluster.ID, "/")
	for i, part := range parts {
		if part == "resourceGroups" && i+1 < len(parts) {
			return parts[i+1]
		}
	}
	return "unknown"
}

// extractResourceGroupFromID extracts the resource group name from an Azure resource ID using regex
// Pattern: /subscriptions/{subscription}/resourceGroups/{resourceGroup}/providers/...
func extractResourceGroupFromID(resourceID string) string {
	// Use regex to match the pattern resourceGroups/*/providers where * is the resource group
	re := regexp.MustCompile(`(?i)resourcegroups/([^/\\\s]+)`)
	matches := re.FindStringSubmatch(resourceID)

	if len(matches) >= 2 {
		return matches[1]
	}

	return "unknown"
}

// extractSubscriptionFromID extracts the subscription ID from an Azure resource ID using regex
// Pattern: /subscriptions/{subscription}/resourceGroups/...
func extractSubscriptionFromID(resourceID string) string {
	// Use regex to match the subscription pattern
	re := regexp.MustCompile(`subscriptions/([^/]+)/`)
	matches := re.FindStringSubmatch(resourceID)

	if len(matches) >= 2 {
		return matches[1]
	}

	return "unknown"
}

// extractCACertificateFromKubeconfig extracts the CA certificate from a base64-encoded kubeconfig
func extractCACertificateFromKubeconfig(kubeconfigBytes []byte) string {
	// The kubeconfig is base64-encoded, so we need to decode it first
	// For now, we'll return an empty string and implement this in a future enhancement
	// This would require parsing the YAML and extracting the certificate-authority-data field
	return ""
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
		// Normalize Azure status to match AWS/GCP format (uppercase)
		rawStatus := string(*cluster.Properties.PowerState.Code)
		switch strings.ToUpper(rawStatus) {
		case "RUNNING":
			status = "RUNNING"
		case "STOPPED":
			status = "STOPPED"
		case "STOPPING":
			status = "STOPPING"
		case "STARTING":
			status = "STARTING"
		case "FAILED":
			status = "ERROR"
		default:
			status = strings.ToUpper(rawStatus)
		}
	}

	// Handle resource ID - store the complete Azure resource ID for later extraction
	// This follows the pattern: /subscriptions/{subscription}/resourceGroups/{resourceGroup}/providers/Microsoft.ContainerService/managedClusters/{name}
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
	// Note: Azure AKS CA certificates require an additional API call to get the cluster access profile
	// This would require calling the GetAccessProfile API for each cluster, which is expensive (and i cba lol)
	// In a future enhancement, we could implement certificate fetching for better matching but I think endpoit will work for now.

	// Determine if cluster is public or private
	isPublic := true // Default to public
	if cluster.Properties != nil && cluster.Properties.APIServerAccessProfile != nil &&
		cluster.Properties.APIServerAccessProfile.EnablePrivateCluster != nil {
		// If EnablePrivateCluster is true, then it's a private cluster
		isPublic = !*cluster.Properties.APIServerAccessProfile.EnablePrivateCluster
	}

	return Cluster{
		Name:        name,
		Provider:    "Azure AKS",
		Region:      region,
		Status:      status,
		Version:     version,
		CreatedAt:   createdAt,
		IsPublic:    isPublic,
		ResourceID:  resourceID, // Store complete resource ID for later parsing
		Endpoint:    endpoint,
		Certificate: certificate,
		Project:     resourceGroup,
		ContextName: name, // Azure CLI creates context names that match the cluster name
	}
}

// GenerateKubeconfig generates a proper kubeconfig for an AKS cluster using az CLI
func (p *AzureProvider) GenerateKubeconfig(clusterName, resourceID string) error {
	fmt.Printf("🔧 Generating kubeconfig for Azure AKS cluster: %s\n", clusterName)
	fmt.Printf("   Resource Group: %s\n", resourceID)
	fmt.Printf("   Subscription: %s\n", extractSubscriptionFromID(resourceID))

	// Use az CLI to get kubeconfig
	// #nosec G204
	cmd := exec.Command("az", "aks", "get-credentials",
		"--resource-group", extractResourceGroupFromID(resourceID),
		"--name", clusterName,
		"--subscription", extractSubscriptionFromID(resourceID))

	fmt.Printf("   Command: az aks get-credentials --resource-group %s --name %s --subscription %s\n",
		extractResourceGroupFromID(resourceID), clusterName, extractSubscriptionFromID(resourceID))

	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to get kubeconfig for cluster %s: %w", clusterName, err)
	}

	fmt.Printf("✅ Successfully generated kubeconfig for cluster: %s\n", clusterName)
	return nil
}
