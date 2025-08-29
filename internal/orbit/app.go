package orbit

import (
	"fmt"
	"log"
	"os/exec"
	"strings"

	"github.com/rmjx1/orbit/internal/providers"
	"github.com/rmjx1/orbit/internal/ui"
)

type OrbitApp struct {
	providers           []providers.Provider
	ui                  *ui.OrbitUI
	kubeconfigPath      string
	discoveredClusters  []providers.Cluster // Store discovered clusters for reference
	addedContexts       map[string]bool     // Track contexts added in current session
	preExistingContexts map[string]bool     // Track contexts that existed before current session
	debug               bool                // Enable debug logging
}

func NewOrbitApp(mockMode bool, kubeconfigPath string, debug bool) *OrbitApp {
	app := &OrbitApp{
		ui:                  ui.NewOrbitUI(),
		kubeconfigPath:      kubeconfigPath,
		addedContexts:       make(map[string]bool),
		preExistingContexts: make(map[string]bool),
		debug:               debug,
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

// debugLog outputs debug information only when debug mode is enabled
func (app *OrbitApp) debugLog(format string, args ...interface{}) {
	if app.debug {
		fmt.Printf(format, args...)
	}
}

func (app *OrbitApp) Run() error {
	fmt.Println("🚀 Entering Orbit...")
	fmt.Print(app.kubeconfigPath)

	// Step 2 Detect locally configured credentials
	fmt.Println("🔍 Detecting cloud credentials...")
	availableProviders := app.detectAvailableProviders()

	if len(availableProviders) == 0 {
		return fmt.Errorf("no cloud credentials detected. Please configure AWS, GCP, or Azure credentials")
	}
	// Step 3 - Ensure Kubeconfig exists
	fmt.Println("🔍 Checking local Kubeconfig file...")
	jsonData, err := providers.ParseKubeconfigCA(app.kubeconfigPath)
	if err != nil {
		log.Fatalf("Failed to parse kubeconfig at %s Did you specify using -k? - %v", app.kubeconfigPath, err)
	}

	fmt.Println(string(jsonData))

	// Step 4-5 List clusters from each provider and combine
	fmt.Println("📋 Discovering Kubernetes clusters...")
	allClusters := app.discoverClusters(availableProviders)

	if len(allClusters) == 0 {
		return fmt.Errorf("no Kubernetes clusters found in your cloud accounts")
	}

	// Log information about existing clusters
	existingCount := 0
	currentContextCount := 0
	for _, cluster := range allClusters {
		if cluster.ExistsInKubeconfig {
			existingCount++
			if cluster.IsCurrentContext {
				currentContextCount++
			}
		}
	}
	fmt.Printf("🔍 Found %d clusters, %d already in kubeconfig (%d as current context)\n",
		len(allClusters), existingCount, currentContextCount)
	if existingCount > 0 {
		fmt.Printf("💡 %d existing clusters are pre-selected. You can deselect them if you don't want to update them.\n", existingCount)
	}

	// Step 6 Present clusters in interactive GUI
	fmt.Printf("🎯 Found %d clusters across %d providers\n", len(allClusters), len(availableProviders))

	selectedClusters, err := app.ui.SelectClusters(allClusters)
	if err != nil {
		return fmt.Errorf("failed to select clusters: %w", err)
	}

	if len(selectedClusters) == 0 {
		fmt.Println("No clusters selected. Exiting.")
		return nil
	}

	// Step 7 - Fetch and merge kubeconfig entries
	fmt.Println("🔗 Processing selected clusters...")

	// Show summary of what will happen
	app.showKubeconfigSummary(allClusters, selectedClusters)

	// Handle single cluster case first to avoid duplicate processing
	if len(selectedClusters) == 1 {
		cluster := selectedClusters[0]

		// Only add/update if it doesn't already exist or if it needs updating
		if !cluster.ExistsInKubeconfig {
			// This is a new cluster, add it
			if err := app.addClusterToKubeconfig(cluster); err != nil {
				log.Printf("Warning: Failed to add cluster %s: %v", cluster.Name, err)
			} else {
				fmt.Printf("✅ Added cluster: %s (%s) - Set as current context\n", cluster.Name, cluster.Provider)
			}
		} else {
			// Cluster already exists, just set as current context if needed
			fmt.Printf("ℹ️  Cluster %s (%s) already exists in kubeconfig\n", cluster.Name, cluster.Provider)
			if err := app.setCurrentContext(cluster); err != nil {
				log.Printf("Warning: Failed to set current context for %s: %v", cluster.Name, err)
			}
		}

		fmt.Println("✨ Done! Your clusters have been processed.")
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

	// Process all clusters except the one to be set as current
	for _, cluster := range otherClusters {
		if !cluster.ExistsInKubeconfig {
			// This is a new cluster, add it
			if err := app.addClusterToKubeconfig(cluster); err != nil {
				log.Printf("Warning: Failed to add cluster %s: %v", cluster.Name, err)
			} else {
				fmt.Printf("✅ Added cluster: %s (%s)\n", cluster.Name, cluster.Provider)
			}
		} else {
			// Cluster already exists, no need to add/update
			fmt.Printf("ℹ️  Cluster %s (%s) already exists in kubeconfig\n", cluster.Name, cluster.Provider)
		}
	}

	// Handle the cluster that should be set as current
	if currentContextCluster != nil {
		if !currentContextCluster.ExistsInKubeconfig {
			// This is a new cluster, add it and set as current
			if err := app.addClusterToKubeconfig(*currentContextCluster); err != nil {
				log.Printf("Warning: Failed to add cluster %s: %v", currentContextCluster.Name, err)
			} else {
				fmt.Printf("✅ Added cluster: %s (%s) - Set as current context\n", currentContextCluster.Name, currentContextCluster.Provider)
			}
		} else {
			// Cluster already exists, just set as current context
			fmt.Printf("ℹ️  Cluster %s (%s) already exists, setting as current context\n", currentContextCluster.Name, currentContextCluster.Provider)
			if err := app.setCurrentContext(*currentContextCluster); err != nil {
				log.Printf("Warning: Failed to set current context for %s: %v", currentContextCluster.Name, err)
			}
		}
	}

	fmt.Println("✨ Done! Your clusters have been processed.")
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

	// Check for existing clusters in kubeconfig and mark them
	app.markExistingClusters(allClusters)

	// Store discovered clusters for reference in cleanup operations
	app.discoveredClusters = allClusters

	return allClusters
}

// markExistingClusters checks which discovered clusters already exist in the kubeconfig
// and automatically pre-selects them since they're already configured
func (app *OrbitApp) markExistingClusters(clusters []providers.Cluster) {
	existingClusters, err := providers.GetExistingClusters(app.kubeconfigPath)
	if err != nil {
		log.Printf("Warning: Failed to get existing clusters from kubeconfig: %v", err)
		return
	}

	app.debugLog("🔍 Marking existing clusters:\n")
	for i := range clusters {
		matchingCluster := providers.FindMatchingCluster(clusters[i], existingClusters)
		if matchingCluster != nil {
			// Mark as existing for UI display purposes
			clusters[i].ExistsInKubeconfig = true
			clusters[i].ExistingContext = matchingCluster.ContextName
			clusters[i].IsCurrentContext = matchingCluster.IsCurrent

			// Pre-select this cluster since it already exists in kubeconfig
			// The UI will handle the visual selection state
			app.preExistingContexts[matchingCluster.ContextName] = true

			app.debugLog("   ✅ Found existing: %s (context: %s) - marked as pre-existing and initially selected\n",
				clusters[i].Name, matchingCluster.ContextName)
		} else {
			app.debugLog("   ⚪ No match found: %s (context: %s)\n",
				clusters[i].Name, clusters[i].ContextName)
		}
	}
	app.debugLog("\n")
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

					// Only track the context if it wasn't already in kubeconfig
					// This prevents protecting pre-existing clusters that were deselected
					if !cluster.ExistsInKubeconfig {
						// Track the context that was added
						// AWS CLI creates context names that match the cluster name or ARN
						app.addedContexts[cluster.Name] = true
						// Also track the context name if it's different
						if cluster.ContextName != "" {
							app.addedContexts[cluster.ContextName] = true
						}
						// Track the resource ID as well (AWS ARN) since AWS CLI might use it as context name
						if cluster.ResourceID != "" {
							app.addedContexts[cluster.ResourceID] = true
						}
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

					// Only track the context if it wasn't already in kubeconfig
					if !cluster.ExistsInKubeconfig {
						// Track the context that was added
						app.addedContexts[cluster.Name] = true
						if cluster.ContextName != "" {
							app.addedContexts[cluster.ContextName] = true
						}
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

		for _, provider := range app.providers {
			if provider.Name() == "Azure AKS" {
				if azureProvider, ok := provider.(*providers.AzureProvider); ok {
					err := azureProvider.GenerateKubeconfig(cluster.Name, cluster.ResourceID)
					if err != nil {
						return fmt.Errorf("failed to generate kubeconfig for %s: %w", cluster.Name, err)
					}

					// Only track the context if it wasn't already in kubeconfig
					if !cluster.ExistsInKubeconfig {
						// Track the context that was added
						app.addedContexts[cluster.Name] = true
						if cluster.ContextName != "" {
							app.addedContexts[cluster.ContextName] = true
						}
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

// setCurrentContext sets the specified cluster as the current context in kubeconfig
func (app *OrbitApp) setCurrentContext(cluster providers.Cluster) error {
	// For AWS EKS clusters, the context is already set by the AWS CLI
	if cluster.Provider == "AWS EKS" {
		fmt.Printf("ℹ️  AWS CLI already handles context switching for EKS clusters\n")
		return nil
	}

	// For other providers, we can use kubectl to set the current context
	// Use the context name that was stored when the cluster was discovered
	if cluster.ExistingContext != "" {
		// Use kubectl to set the current context
		cmd := exec.Command("kubectl", "config", "use-context", cluster.ExistingContext)
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to set current context to %s: %w", cluster.ExistingContext, err)
		}
		fmt.Printf("✅ Set current context to: %s\n", cluster.ExistingContext)
		return nil
	}

	// If no existing context name, we can't set it
	return fmt.Errorf("no existing context name found for cluster %s", cluster.Name)
}

// cleanupUnselectedClusters removes clusters from kubeconfig that were initially pre-selected but then deselected
func (app *OrbitApp) cleanupUnselectedClusters(selectedClusters []providers.Cluster) {
	// Get all existing clusters from kubeconfig
	existingClusters, err := providers.GetExistingClusters(app.kubeconfigPath)
	if err != nil {
		log.Printf("Warning: Failed to get existing clusters for cleanup: %v", err)
		return
	}

	// Debug: Show what we're tracking
	app.debugLog("🔍 Cleanup Debug Info:\n")
	app.debugLog("   - Total existing clusters: %d\n", len(existingClusters))
	app.debugLog("   - Pre-existing contexts tracked: %d\n", len(app.preExistingContexts))
	app.debugLog("   - Added contexts tracked: %d\n", len(app.addedContexts))
	app.debugLog("   - Currently selected clusters: %d\n", len(selectedClusters))

	// Show what's in preExistingContexts
	if len(app.preExistingContexts) > 0 {
		app.debugLog("   - Pre-existing contexts: ")
		for contextName := range app.preExistingContexts {
			app.debugLog("%s ", contextName)
		}
		app.debugLog("\n")
	}

	// Show what's in addedContexts
	if len(app.addedContexts) > 0 {
		app.debugLog("   - Added contexts: ")
		for context := range app.addedContexts {
			app.debugLog("%s ", context)
		}
		app.debugLog("\n")
	}
	app.debugLog("\n")

	// Create a map of currently selected clusters by name for efficient lookup
	selectedClusterNames := make(map[string]bool)
	for _, cluster := range selectedClusters {
		selectedClusterNames[cluster.Name] = true
	}

	// Debug: Show what contexts are selected
	app.debugLog("🔍 Currently selected clusters: ")
	for clusterName := range selectedClusterNames {
		app.debugLog("%s ", clusterName)
	}
	app.debugLog("\n")

	// Debug: Show what contexts exist in kubeconfig
	app.debugLog("🔍 Existing kubeconfig contexts: ")
	for _, existing := range existingClusters {
		app.debugLog("%s ", existing.ContextName)
	}
	app.debugLog("\n\n")

	// No deletion functionality - only addition is supported
	fmt.Println("ℹ️  Deletion functionality has been disabled. Only cluster addition is supported.")
}

// isClusterManagedByOrbit checks if a cluster was originally added by Orbit
// This function is no longer used since deletion is disabled
func (app *OrbitApp) isClusterManagedByOrbit(existing providers.ExistingCluster) bool {
	// Deletion functionality is disabled, so this function is not used
	return false
}

// clustersMatch checks if a discovered cluster matches an existing kubeconfig cluster
// This function is no longer used since deletion is disabled
func (app *OrbitApp) clustersMatch(discovered providers.Cluster, existing providers.ExistingCluster) bool {
	// Deletion functionality is disabled, so this function is not used
	return false
}

// normalizeEndpoint normalizes server endpoints for comparison
// This function is no longer used since deletion is disabled
func (app *OrbitApp) normalizeEndpoint(endpoint string) string {
	// Deletion functionality is disabled, so this function is not used
	return endpoint
}

// showKubeconfigSummary displays a summary of what will happen to the kubeconfig
func (app *OrbitApp) showKubeconfigSummary(allClusters, selectedClusters []providers.Cluster) {
	fmt.Println("📋 Kubeconfig Summary:")

	// Count clusters by action
	var toAdd, toUpdate int
	selectedClusterNames := make(map[string]bool)

	for _, cluster := range selectedClusters {
		selectedClusterNames[cluster.Name] = true
		if cluster.ExistsInKubeconfig {
			toUpdate++
		} else {
			toAdd++
		}
	}

	// No deletion functionality - only addition is supported

	// Display summary
	if toAdd > 0 {
		fmt.Printf("   ➕ %d new clusters will be added\n", toAdd)
	}
	if toUpdate > 0 {
		fmt.Printf("   🔄 %d existing clusters will be updated\n", toUpdate)
	}
	if toAdd == 0 && toUpdate == 0 {
		fmt.Println("   ✨ No changes needed")
	}

	// Show info about deletion being disabled
	fmt.Println("   ℹ️  Deletion functionality is disabled - existing clusters will be preserved")

	// Show info about external clusters
	externalCount := 0
	fmt.Printf("   ℹ️  %d external clusters will be preserved\n", externalCount)

	// Show info about recently added contexts
	recentlyAddedCount := 0
	for _, added := range app.addedContexts {
		if added {
			recentlyAddedCount++
		}
	}
	if recentlyAddedCount > 0 {
		fmt.Printf("   🆕 %d contexts were added in this session\n", recentlyAddedCount)
	}

	// Show info about initially selected clusters
	initiallySelectedCount := len(app.preExistingContexts)
	if initiallySelectedCount > 0 {
		fmt.Printf("   📍 %d clusters were initially pre-selected\n", initiallySelectedCount)
	}

	fmt.Println()
}
