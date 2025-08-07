package orbit

import (
	"fmt"
	"log"
	"regexp"
	"strings"

	"github.com/rmjx1/orbit/internal/providers"
	"github.com/rmjx1/orbit/internal/ui"
)

type OrbitApp struct {
	providers []providers.Provider
	ui        *ui.OrbitUI
}

func NewOrbitApp(mockMode bool) *OrbitApp {
	app := &OrbitApp{
		ui: ui.NewOrbitUI(),
	}

	if mockMode {
		// Use mock provider for testing
		app.providers = []providers.Provider{
			providers.NewMockProvider(),
		}
	} else {
		// Use real cloud providers
		app.providers = []providers.Provider{
			providers.NewAWSProvider(),
			providers.NewGCPProvider(),
			providers.NewAzureProvider(),
		}
	}

	return app
}

func (app *OrbitApp) Run() error {
	fmt.Println("🚀 Entering Orbit...")

	// Step 2: Detect locally configured credentials
	fmt.Println("🔍 Detecting cloud credentials...")
	availableProviders := app.detectAvailableProviders()

	if len(availableProviders) == 0 {
		return fmt.Errorf("no cloud credentials detected. Please configure AWS, GCP, or Azure credentials")
	}

	// Step 3-4: List clusters from each provider and combine
	fmt.Println("📋 Discovering Kubernetes clusters...")
	allClusters := app.discoverClusters(availableProviders)

	if len(allClusters) == 0 {
		return fmt.Errorf("no Kubernetes clusters found in your cloud accounts")
	}

	// Step 5: Present clusters in interactive GUI
	fmt.Printf("🎯 Found %d clusters across %d providers\n", len(allClusters), len(availableProviders))

	selectedClusters, err := app.ui.SelectClusters(allClusters)
	if err != nil {
		return fmt.Errorf("failed to select clusters: %w", err)
	}

	if len(selectedClusters) == 0 {
		fmt.Println("No clusters selected. Exiting.")
		return nil
	}

	// Step 6: Fetch and merge kubeconfig entries
	fmt.Println("🔗 Adding selected clusters to kubeconfig...")

	// Handle single cluster case first to avoid duplicate processing
	if len(selectedClusters) == 1 {
		// If only one cluster selected, it becomes the current context
		if err := app.addClusterToKubeconfig(selectedClusters[0]); err != nil {
			log.Printf("Warning: Failed to add cluster %s: %v", selectedClusters[0].Name, err)
		} else {
			fmt.Printf("✅ Added cluster: %s (%s) - Set as current context\n", selectedClusters[0].Name, selectedClusters[0].Provider)
		}
		fmt.Println("✨ Done! Your clusters have been added to kubeconfig.")
		return nil
	}

	// Handle multiple clusters case
	var currentContextCluster *providers.Cluster
	var otherClusters []providers.Cluster

	for _, cluster := range selectedClusters {
		// Check if this cluster is marked as the current context
		if strings.Contains(cluster.ContextName, "(current)") {
			currentContextCluster = &cluster
		} else {
			otherClusters = append(otherClusters, cluster)
		}
	}

	// First, add all clusters except the one to be set as current
	for _, cluster := range otherClusters {
		if err := app.addClusterToKubeconfig(cluster); err != nil {
			log.Printf("Warning: Failed to add cluster %s: %v", cluster.Name, err)
		} else {
			fmt.Printf("✅ Added cluster: %s (%s)\n", cluster.Name, cluster.Provider)
		}
	}

	// Then, add the cluster that should be set as current (this will make it the current context)
	if currentContextCluster != nil {
		if err := app.addClusterToKubeconfig(*currentContextCluster); err != nil {
			log.Printf("Warning: Failed to add cluster %s: %v", currentContextCluster.Name, err)
		} else {
			fmt.Printf("✅ Added cluster: %s (%s) - Set as current context\n", currentContextCluster.Name, currentContextCluster.Provider)
		}
	}

	fmt.Println("✨ Done! Your clusters have been added to kubeconfig.")
	return nil
}

func (app *OrbitApp) detectAvailableProviders() []providers.Provider {
	var available []providers.Provider

	for _, provider := range app.providers {
		if provider.IsAvailable() {
			fmt.Printf("🔍 Validating %s credentials...\n", provider.Name())

			// Validate credentials before adding to available providers
			if err := provider.ValidateCredentials(); err != nil {
				fmt.Printf("⚠️  %s credentials detected but validation failed: %v\n", provider.Name(), err)
				continue
			}

			available = append(available, provider)
			fmt.Printf("✅ %s credentials validated successfully\n", provider.Name())
		}
	}

	return available
}

func (app *OrbitApp) discoverClusters(availableProviders []providers.Provider) []providers.Cluster {
	var allClusters []providers.Cluster

	for _, provider := range availableProviders {
		clusters, err := provider.ListClusters()
		if err != nil {
			log.Printf("Warning: Failed to list clusters from %s: %v", provider.Name(), err)
			continue
		}

		allClusters = append(allClusters, clusters...)
	}

	return allClusters
}

func (app *OrbitApp) addClusterToKubeconfig(cluster providers.Cluster) error {
	// For AWS EKS clusters, use AWS CLI to update kubeconfig
	if cluster.Provider == "AWS EKS" {
		// Get the AWS provider to generate proper kubeconfig
		for _, provider := range app.providers {
			if provider.Name() == "AWS EKS" {
				if awsProvider, ok := provider.(*providers.AWSProvider); ok {
					err := awsProvider.GenerateKubeconfig(cluster.Name, cluster.Region)
					if err != nil {
						return fmt.Errorf("failed to generate kubeconfig for %s: %w", cluster.Name, err)
					}
					return nil
				}
			}
		}
	}

	// For Google GKE clusters, use gcloud CLI to get kubeconfig
	if cluster.Provider == "Google GKE" {
		// Extract project ID from resource ID
		// Resource ID format: projects/{project}/locations/{location}/clusters/{name}
		projectID := "default"
		if cluster.ResourceID != "" {
			parts := strings.Split(cluster.ResourceID, "/")
			if len(parts) >= 2 && parts[0] == "projects" {
				projectID = parts[1]
			}
		}

		for _, provider := range app.providers {
			if provider.Name() == "Google GKE" {
				if gcpProvider, ok := provider.(*providers.GCPProvider); ok {
					err := gcpProvider.GenerateKubeconfig(cluster.Name, projectID, cluster.Region)
					if err != nil {
						return fmt.Errorf("failed to generate kubeconfig for %s: %w", cluster.Name, err)
					}
					return nil
				}
			}
		}
	}

	// For Azure AKS clusters, use az CLI to get kubeconfig
	if cluster.Provider == "Azure AKS" {
		// Extract resource group and subscription from resource ID using regex
		// Resource ID format: /subscriptions/{subscription}/resourceGroups/{resourceGroup}/providers/Microsoft.ContainerService/managedClusters/{name}
		resourceGroup := "default"
		subscriptionID := "default"

		if cluster.ResourceID != "" {
			// Use regex to extract resource group (pattern: resourceGroups/*/providers)
			rgRegex := regexp.MustCompile(`resourceGroups/([^/]+)/providers`)
			if matches := rgRegex.FindStringSubmatch(cluster.ResourceID); len(matches) >= 2 {
				resourceGroup = matches[1]
			}

			// Use regex to extract subscription ID (pattern: subscriptions/*/resourceGroups)
			subRegex := regexp.MustCompile(`subscriptions/([^/]+)/`)
			if matches := subRegex.FindStringSubmatch(cluster.ResourceID); len(matches) >= 2 {
				subscriptionID = matches[1]
			}
		}

		for _, provider := range app.providers {
			if provider.Name() == "Azure AKS" {
				if azureProvider, ok := provider.(*providers.AzureProvider); ok {
					err := azureProvider.GenerateKubeconfig(cluster.Name, resourceGroup, subscriptionID)
					if err != nil {
						return fmt.Errorf("failed to generate kubeconfig for %s: %w", cluster.Name, err)
					}
					return nil
				}
			}
		}
	}

	// For other providers, use their respective CLI commands
	return fmt.Errorf("unsupported provider: %s", cluster.Provider)
}

func (app *OrbitApp) switchContext(cluster providers.Cluster) error {
	// The AWS CLI update-kubeconfig command already sets the current context
	// No need to manually switch context for AWS EKS clusters
	if cluster.Provider == "AWS EKS" {
		fmt.Printf("✅ Context already set by AWS CLI for cluster: %s\n", cluster.Name)
		return nil
	}

	// For other providers, we would need to implement their context switching
	// For now, just return success since the CLI commands handle context switching
	fmt.Printf("✅ Context switching handled by %s CLI for cluster: %s\n", cluster.Provider, cluster.Name)
	return nil
}
