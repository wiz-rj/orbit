package providers

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/containerservice/armcontainerservice/v4"
	"github.com/Azure/azure-sdk-for-go/sdk/resourcemanager/resources/armresources"
)

type AzureProvider struct {
	client         *armcontainerservice.ManagedClustersClient
	resourceClient *armresources.Client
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

	p.client, err = armcontainerservice.NewManagedClustersClient("", cred, nil)
	if err != nil {
		return fmt.Errorf("failed to create Azure client: %w", err)
	}

	p.resourceClient, err = armresources.NewClient("", cred, nil)
	if err != nil {
		return fmt.Errorf("failed to create resource client: %w", err)
	}

	return nil
}

func (p *AzureProvider) listSubscriptions(ctx context.Context) ([]string, error) {
	// This is a simplified version - in a real implementation,
	// you would use the Azure Resource Manager client to list subscriptions
	// For now, we'll return a placeholder
	return []string{"subscription-id"}, nil
}

func (p *AzureProvider) listClustersInSubscription(ctx context.Context, subscriptionID string) ([]Cluster, error) {
	var clusters []Cluster

	// List resource groups first (simplified)
	resourceGroups := []string{"resource-group-1", "resource-group-2"}

	for _, resourceGroup := range resourceGroups {
		pager := p.client.NewListByResourceGroupPager(resourceGroup, nil)

		for pager.More() {
			page, err := pager.NextPage(ctx)
			if err != nil {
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

func (p *AzureProvider) convertToCluster(cluster *armcontainerservice.ManagedCluster, subscriptionID, resourceGroup string) Cluster {
	createdAt := time.Now()
	// Note: Azure SDK doesn't expose creation time directly in the current version
	// In a real implementation, you might need to use additional API calls

	version := ""
	if cluster.Properties.CurrentKubernetesVersion != nil {
		version = *cluster.Properties.CurrentKubernetesVersion
	}

	status := ""
	if cluster.Properties.PowerState != nil && cluster.Properties.PowerState.Code != nil {
		status = string(*cluster.Properties.PowerState.Code)
	}

	return Cluster{
		Name:        *cluster.Name,
		Provider:    "Azure AKS",
		Region:      *cluster.Location,
		Status:      status,
		Version:     version,
		CreatedAt:   createdAt,
		ResourceID:  *cluster.ID,
		Endpoint:    "", // Would be extracted from cluster properties
		Certificate: "", // Would be extracted from cluster properties
		ContextName: fmt.Sprintf("azure-%s-%s", subscriptionID, *cluster.Name),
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
