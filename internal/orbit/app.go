package orbit

import (
	"fmt"
	"io/ioutil"
	"log"
	"net/http"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"k8s.io/client-go/tools/clientcmd"

	"github.com/rmjx1/orbit/internal/providers"
	"github.com/rmjx1/orbit/internal/ui"
)

type OrbitApp struct {
	providers          []providers.Provider
	ui                 *ui.OrbitUI
	kubeconfigPath     string
	discoveredClusters []providers.Cluster // Store discovered clusters for reference
	addedContexts      map[string]bool     // Track contexts added in current session
	debug              bool                // Enable debug logging
	useResourceManager bool                // Enable Cloud Resource Manager API for GCP
	awsRegion          string              // Override default region for AWS EKS clusters
	eksEnable          bool
	gkeEnable          bool
	aksEnable          bool
	okeEnable          bool
	originalContext    string // Store original current context to restore if needed
}

func NewOrbitApp(mockMode bool, kubeconfigPath string, debug bool, useResourceManager bool, awsRegion string, version string, awsAddCluster string, awsSwitchCluster string, gcpAddCluster string, gcpSwitchCluster string, azureAddCluster string, azureSwitchCluster string, eksEnable bool, gkeEnable bool, aksEnable bool, okeEnable bool) *OrbitApp {
	// Check version first to get update message
	tempApp := &OrbitApp{}

	updateMsg := "🧪 Mock mode"

	if !mockMode {
		updateMsg = tempApp.checkVersion(version)
	}

	app := &OrbitApp{
		ui:                 ui.NewOrbitUI(debug, updateMsg, version),
		kubeconfigPath:     kubeconfigPath,
		addedContexts:      make(map[string]bool),
		debug:              debug,
		useResourceManager: useResourceManager,
		awsRegion:          awsRegion,
		eksEnable:          eksEnable,
		gkeEnable:          gkeEnable,
		aksEnable:          aksEnable,
		okeEnable:          okeEnable,
	}

	if mockMode {
		// Use mock provider for testing
		app.providers = []providers.Provider{
			providers.NewMockProvider(),
		}
	} else if awsAddCluster != "" || awsSwitchCluster != "" {
		// Use AWS provider for testing
		app.providers = []providers.Provider{
			providers.NewAWSProvider(app.awsRegion),
		}
	} else if gcpAddCluster != "" || gcpSwitchCluster != "" {
		// Use GCP provider for testing
		app.providers = []providers.Provider{
			providers.NewGCPProvider(app.useResourceManager),
		}
	} else if azureAddCluster != "" || azureSwitchCluster != "" {
		// Use Azure provider for testing
		app.providers = []providers.Provider{
			providers.NewAzureProvider(),
		}
	} else {
		// Determine which providers to load based on enable flags
		// If any enable flag is set, only load those providers
		// If none are set, load all providers
		hasAnyEnableFlag := app.eksEnable || app.gkeEnable || app.aksEnable || app.okeEnable
		
		if hasAnyEnableFlag {
			// Only load explicitly enabled providers
			app.providers = []providers.Provider{} // Initialize empty slice
			if app.eksEnable {
				app.providers = append(app.providers, providers.NewAWSProvider(app.awsRegion))
			}
			if app.gkeEnable {
				app.providers = append(app.providers, providers.NewGCPProvider(app.useResourceManager))
			}
			if app.aksEnable {
				app.providers = append(app.providers, providers.NewAzureProvider())
			}
			if app.okeEnable {
				app.providers = append(app.providers, providers.NewOCIProvider())
			}
		} else {
			// No flags specified, load all providers
			app.providers = []providers.Provider{
				providers.NewAWSProvider(app.awsRegion),
				providers.NewGCPProvider(app.useResourceManager),
				providers.NewAzureProvider(),
				providers.NewOCIProvider(),
			}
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

// captureOriginalContext captures the current context before making any changes
func (app *OrbitApp) captureOriginalContext() error {
	// Get the current context from kubeconfig
	existingClusters, err := providers.GetExistingClusters(app.kubeconfigPath)
	if err != nil {
		return fmt.Errorf("failed to get existing clusters: %w", err)
	}

	// Find the current context
	for _, existing := range existingClusters {
		if existing.IsCurrent {
			app.originalContext = existing.ContextName
			app.debugLog("🔍 Captured original current context: %s\n", app.originalContext)
			return nil
		}
	}

	app.debugLog("🔍 No current context found in kubeconfig\n")
	return nil
}

// restoreOriginalContext restores the original current context if it was changed
func (app *OrbitApp) restoreOriginalContext() error {
	if app.originalContext == "" {
		app.debugLog("🔍 No original context to restore\n")
		return nil
	}

	// Check if the current context is still the original one
	existingClusters, err := providers.GetExistingClusters(app.kubeconfigPath)
	if err != nil {
		return fmt.Errorf("failed to get existing clusters: %w", err)
	}

	var currentContextName string
	for _, existing := range existingClusters {
		if existing.IsCurrent {
			currentContextName = existing.ContextName
			break
		}
	}

	// If the current context is still the original one, no need to restore
	if currentContextName == app.originalContext {
		app.debugLog("🔍 Current context is still the original: %s\n", app.originalContext)
		return nil
	}

	// Restore the original context
	app.debugLog("🔍 Restoring original current context: %s\n", app.originalContext)
	// #nosec G204
	cmd := exec.Command("kubectl", "config", "use-context", app.originalContext)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to restore original context %s: %w", app.originalContext, err)
	}

	app.debugLog("✅ Restored original current context: %s\n", app.originalContext)
	return nil
}

func (app *OrbitApp) Run() error {
	fmt.Println("\n🚀 Entering Orbit...")

	// Step 2 Detect locally configured credentials
	fmt.Println("🔍 Detecting cloud credentials...")
	availableProviders := app.detectAvailableProviders()

	if len(availableProviders) == 0 {
		return fmt.Errorf("no cloud credentials detected. Please configure AWS, GCP, Azure, or Oracle credentials")
	}
	// Step 3 - Ensure Kubeconfig exists
	fmt.Println("🔍 Checking local Kubeconfig file...")
	jsonData, err := providers.ParseKubeconfigCA(app.kubeconfigPath)
	if err != nil {
		log.Fatalf("Failed to parse kubeconfig at %s Did you specify using -k? - %v", app.kubeconfigPath, err)
	}

	app.debugLog(string(jsonData))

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
	fmt.Printf("\n🔍 Found %d clusters, %d already in kubeconfig (%d as current context)\n",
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

	// Debug: Show selection status of all clusters
	app.debugLog("🔍 Selection Status After UI:\n")
	for _, cluster := range selectedClusters.AllClusters {
		status := "❌"
		if cluster.Selected {
			status = "✅"
		}
		preselected := "No"
		if cluster.Preselected {
			preselected = "Yes"
		}
		app.debugLog("   %s %s: Preselected=%s, Selected=%v\n", status, cluster.Name, preselected, cluster.Selected)
	}
	app.debugLog("\n")

	// Check if we have any clusters to process (either selected or pre-selected that need cleanup)
	hasSelectedClusters := len(selectedClusters.SelectedClusters) > 0
	hasPreselectedClusters := false
	for _, cluster := range selectedClusters.AllClusters {
		if cluster.Preselected {
			hasPreselectedClusters = true
			break
		}
	}

	if !hasSelectedClusters && !hasPreselectedClusters {
		fmt.Println("\n🫙 No clusters selected. Exiting.")
		return nil
	}

	if !hasSelectedClusters {
		fmt.Println("No clusters selected, but running cleanup for pre-selected clusters...")
		// Run cleanup to remove deselected pre-selected clusters
		app.cleanupUnselectedClusters(selectedClusters.SelectedClusters, selectedClusters.AllClusters)
		fmt.Println("✨ Cleanup completed.")
		return nil
	}

	// Step 7 - Fetch and merge kubeconfig entries
	fmt.Println("🔗 Processing selected clusters...")

	// Show summary of what will happen
	app.showKubeconfigSummary(selectedClusters.AllClusters, selectedClusters.SelectedClusters)

	// Capture the original current context before making any changes
	if err := app.captureOriginalContext(); err != nil {
		log.Printf("Warning: Failed to capture original context: %v", err)
	}

	// Handle single cluster case first to avoid duplicate processing
	if len(selectedClusters.SelectedClusters) == 1 {
		// Display Terraform-style plan and get user confirmation
		if !app.showPlanAndGetConfirmation(selectedClusters.SelectedClusters, selectedClusters.AllClusters) {
			fmt.Println("❌ Plan cancelled by user. No changes will be made.")
			return nil
		}

		cluster := selectedClusters.SelectedClusters[0]

		// Only add/update if it doesn't already exist or if it needs updating
		if !cluster.ExistsInKubeconfig {
			// This is a new cluster, add it
			if err := app.addClusterToKubeconfig(cluster); err != nil {
				log.Printf("Warning: Failed to add cluster %s: %v", cluster.Name, err)
			} else {
				fmt.Printf("✅ Added cluster: %s (%s)\n", cluster.Name, cluster.Provider)

				// Handle context setting based on provider
				if cluster.Provider == "AWS EKS" {
					// AWS EKS automatically sets the context when adding the cluster
					fmt.Printf("🎯 AWS EKS automatically set %s as current context\n", cluster.Name)
					// Update the IsCurrentContext flag for all clusters after AWS auto-set
					app.updateCurrentContextFlags()
					// Only restore original context if user didn't explicitly choose to set this as current
					if !strings.Contains(cluster.ContextName, "(current)") {
						if err := app.restoreOriginalContext(); err != nil {
							log.Printf("Warning: Failed to restore original context: %v", err)
						}
					} else {
						// Clear the original context since user explicitly chose to set this as current
						app.originalContext = ""
					}
				} else {
					// For GKE/AKS, only set as current context if explicitly marked
					if strings.Contains(cluster.ContextName, "(current)") {
						fmt.Printf("🎯 Setting %s as current context\n", cluster.Name)
						if err := app.switchContext(cluster); err != nil {
							log.Printf("Warning: Failed to set current context for %s: %v", cluster.Name, err)
						}
						// Update the IsCurrentContext flag for all clusters after setting current context
						app.updateCurrentContextFlags()
						// Clear the original context since user explicitly chose to set this as current
						app.originalContext = ""
					} else {
						fmt.Printf("ℹ️  %s has been added to kubeconfig. Use 'C' keybinding or CLI flag to set it as current context.\n", cluster.Name)
					}
				}
			}
		} else {
			// Cluster already exists
			app.debugLog("ℹ️  Cluster %s (%s) already exists in kubeconfig\n", cluster.Name, cluster.Provider)

			// Only set as current context if explicitly marked
			if strings.Contains(cluster.ContextName, "(current)") {
				fmt.Printf("🎯 Setting %s as current context\n", cluster.Name)
				if err := app.switchContext(cluster); err != nil {
					log.Printf("Warning: Failed to set current context for %s: %v", cluster.Name, err)
				}
				// Update the IsCurrentContext flag for all clusters after setting current context
				app.updateCurrentContextFlags()
				// Clear the original context since user explicitly chose to set this as current
				app.originalContext = ""
			} else {
				if cluster.Provider != "AWS EKS" {
					fmt.Printf("ℹ️  Use 'C' keybinding or CLI flag to set %s as current context.\n", cluster.Name)
				}
			}
		}

		// Clean up unselected clusters from kubeconfig
		app.cleanupUnselectedClusters(selectedClusters.SelectedClusters, selectedClusters.AllClusters)

		fmt.Println("\n🪐 Done! Your clusters have been processed.")
		return nil
	}

	// Handle multiple clusters case
	// Display Terraform-style plan and get user confirmation
	if !app.showPlanAndGetConfirmation(selectedClusters.SelectedClusters, selectedClusters.AllClusters) {
		fmt.Println("❌ Plan cancelled by user. No changes will be made.")
		return nil
	}

	var currentContextCluster *providers.Cluster
	var otherClusters []providers.Cluster

	for _, cluster := range selectedClusters.SelectedClusters {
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
				// For AWS EKS clusters, restore original context since they auto-set as current
				if cluster.Provider == "AWS EKS" {
					if err := app.restoreOriginalContext(); err != nil {
						log.Printf("Warning: Failed to restore original context: %v", err)
					}
				}
			}
		} else {
			// Cluster already exists, no need to add/update
			app.debugLog("ℹ️  Cluster %s (%s) already exists in kubeconfig\n", cluster.Name, cluster.Provider)
		}
	}

	// Handle the cluster that should be set as current
	if currentContextCluster != nil {
		if !currentContextCluster.ExistsInKubeconfig {
			// This is a new cluster, add it and set as current
			if err := app.addClusterToKubeconfig(*currentContextCluster); err != nil {
				log.Printf("Warning: Failed to add cluster %s: %v", currentContextCluster.Name, err)
			} else {
				if currentContextCluster.Provider == "AWS EKS" {
					fmt.Printf("✅ Added cluster: %s (%s) - AWS EKS automatically set as current context\n", currentContextCluster.Name, currentContextCluster.Provider)
				} else {
					fmt.Printf("✅ Added cluster: %s (%s) - Set as current context\n", currentContextCluster.Name, currentContextCluster.Provider)
					// Set as current context after adding (for GKE/AKS)
					if err := app.switchContext(*currentContextCluster); err != nil {
						log.Printf("Warning: Failed to set current context for %s: %v", currentContextCluster.Name, err)
					}
				}
			}
		} else {
			// Cluster already exists, just set as current context
			app.debugLog("ℹ️  Cluster %s (%s) already exists, setting as current context\n", currentContextCluster.Name, currentContextCluster.Provider)
			if err := app.switchContext(*currentContextCluster); err != nil {
				log.Printf("Warning: Failed to set current context for %s: %v", currentContextCluster.Name, err)
			}
		}

		// Update the IsCurrentContext flag for all clusters after setting current context
		app.updateCurrentContextFlags()

		// Clear the original context since user explicitly chose to set a new current context
		app.originalContext = ""
	} else {
		// No current context was explicitly set, but we may need to restore original context
		// if any AWS EKS clusters were added (they auto-set as current)
		hasAWSClusters := false
		for _, cluster := range selectedClusters.SelectedClusters {
			if cluster.Provider == "AWS EKS" && !cluster.ExistsInKubeconfig {
				hasAWSClusters = true
				break
			}
		}

		if hasAWSClusters {
			// Restore original context since AWS clusters auto-set as current
			if err := app.restoreOriginalContext(); err != nil {
				log.Printf("Warning: Failed to restore original context: %v", err)
			}
		}

		fmt.Println("\nℹ️  No current context was explicitly set. Your kubectl context remains unchanged.")
	}

	// Clean up unselected clusters from kubeconfig
	app.cleanupUnselectedClusters(selectedClusters.SelectedClusters, selectedClusters.AllClusters)

	fmt.Println("\n🪐 Done! Your clusters have been processed.")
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
	return app.discoverClustersParallel(availableProviders)
}

// discoverClustersParallel discovers clusters from all providers in parallel for faster execution
func (app *OrbitApp) discoverClustersParallel(availableProviders []providers.Provider) []providers.Cluster {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var allClusters []providers.Cluster

	// Channel to collect results from each provider
	type providerResult struct {
		provider string
		clusters []providers.Cluster
		err      error
	}

	results := make(chan providerResult, len(availableProviders))

	// Launch goroutines for each provider
	for _, provider := range availableProviders {
		wg.Add(1)
		go func(p providers.Provider) {
			defer wg.Done()

			app.debugLog("🔍 Starting cluster discovery for %s...\n", p.Name())
			clusters, err := p.ListClusters()

			results <- providerResult{
				provider: p.Name(),
				clusters: clusters,
				err:      err,
			}
		}(provider)
	}

	// Close results channel when all goroutines complete
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	for result := range results {
		if result.err != nil {
			log.Printf("Warning: Failed to list clusters from %s: %v", result.provider, result.err)
			continue
		}

		app.debugLog("✅ Completed cluster discovery for %s: found %d clusters\n", result.provider, len(result.clusters))

		mu.Lock()
		allClusters = append(allClusters, result.clusters...)
		mu.Unlock()
	}

	app.debugLog("🔍 Total clusters discovered: %d\n", len(allClusters))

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
			clusters[i].Preselected = true // This cluster was initially pre-selected

			app.debugLog("   ✅ Found existing: %s (context: %s) - marked as pre-existing and initially selected\n",
				clusters[i].Name, matchingCluster.ContextName)
		} else {
			clusters[i].Preselected = false // This cluster was not initially pre-selected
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
					err := awsProvider.GenerateKubeconfig(cluster.Name, cluster.Region, app.kubeconfigPath)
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

	// For Oracle OKE clusters, use OCI CLI to get kubeconfig
	if cluster.Provider == "Oracle OKE" {
		for _, provider := range app.providers {
			if provider.Name() == "Oracle OKE" {
				if ociProvider, ok := provider.(*providers.OCIProvider); ok {
					err := ociProvider.GenerateKubeconfig(cluster.ResourceID, cluster.Region, app.kubeconfigPath)
					if err != nil {
						return fmt.Errorf("failed to generate kubeconfig for %s: %w", cluster.ResourceID, err)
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
	// Determine the context name to use
	var contextName string

	if cluster.Provider == "AWS EKS" {
		// For AWS EKS, prioritize the existing context name (which should be the ARN)
		contextName = cluster.ExistingContext
		if contextName == "" {
			// If no existing context, try to find it by cluster name
			existingClusters, err := providers.GetExistingClusters(app.kubeconfigPath)
			if err == nil {
				for _, existing := range existingClusters {
					if existing.ClusterName == cluster.Name {
						contextName = existing.ContextName
						break
					}
				}
			}
			// Last resort fallback
			if contextName == "" {
				contextName = cluster.Name
			}
		}
	} else if cluster.Provider == "Google GKE" {
		// For GKE, use the generated context name
		contextName = cluster.ContextName
		if contextName == "" {
			// Fallback to the actual GKE context name pattern
			contextName = fmt.Sprintf("gke_%s_%s_%s", cluster.Project, cluster.Region, cluster.Name)
		}
	} else if cluster.Provider == "Azure AKS" {
		// For AKS, use the existing context name or cluster name
		contextName = cluster.ExistingContext
		if contextName == "" {
			contextName = cluster.Name
		}
	} else if cluster.Provider == "Oracle OKE" {
		// For OKE, use the existing context name or cluster name
		contextName = cluster.ExistingContext
		if contextName == "" {
			contextName = cluster.Name
		}
	} else {
		// For other providers, try to use existing context name
		contextName = cluster.ExistingContext
		if contextName == "" {
			contextName = cluster.Name
		}
	}

	// Clean the context name by removing UI indicators like "(current)"
	cleanContextName := strings.TrimSuffix(contextName, " (current)")
	cleanContextName = strings.TrimSpace(cleanContextName)

	app.debugLog("🔍 Attempting to switch to context: %s\n", cleanContextName)

	// Use kubectl to set the current context for all providers
	// #nosec G204
	cmd := exec.Command("kubectl", "config", "use-context", cleanContextName)
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to set current context to %s: %w", cleanContextName, err)
	}
	fmt.Printf("✅ Set current context to: %s\n", cleanContextName)
	return nil
}

// updateCurrentContextFlags updates the IsCurrentContext flag for all discovered clusters
// based on the current kubeconfig state
func (app *OrbitApp) updateCurrentContextFlags() {
	// Get the current context from kubeconfig
	existingClusters, err := providers.GetExistingClusters(app.kubeconfigPath)
	if err != nil {
		log.Printf("Warning: Failed to get existing clusters for current context update: %v", err)
		return
	}

	// Find the current context
	var currentContextName string
	for _, existing := range existingClusters {
		if existing.IsCurrent {
			currentContextName = existing.ContextName
			break
		}
	}

	if currentContextName == "" {
		app.debugLog("🔍 No current context found in kubeconfig\n")
		return
	}

	app.debugLog("🔍 Current context in kubeconfig: %s\n", currentContextName)

	// Update the IsCurrentContext flag for all discovered clusters
	for i := range app.discoveredClusters {
		// Reset the flag first
		app.discoveredClusters[i].IsCurrentContext = false

		// Check if this cluster matches the current context by multiple methods
		matches := false

		// Method 1: Check by ExistingContext
		if app.discoveredClusters[i].ExistingContext == currentContextName {
			matches = true
		}

		// Method 2: Check by ContextName (for newly added clusters)
		if !matches && app.discoveredClusters[i].ContextName == currentContextName {
			matches = true
		}

		// Method 3: Check by cluster name matching (for AWS EKS clusters)
		if !matches && app.discoveredClusters[i].Provider == "AWS EKS" {
			// For AWS EKS, the context name might be the ARN, so check if cluster name matches
			if strings.Contains(currentContextName, app.discoveredClusters[i].Name) {
				matches = true
			}
		}

		// Method 4: Check by CA certificate matching
		if !matches {
			for _, existing := range existingClusters {
				if existing.ContextName == currentContextName &&
					existing.Cert != "" &&
					app.discoveredClusters[i].Certificate != "" &&
					existing.Cert == app.discoveredClusters[i].Certificate {
					matches = true
					break
				}
			}
		}

		if matches {
			app.discoveredClusters[i].IsCurrentContext = true
			app.discoveredClusters[i].ExistingContext = currentContextName // Update this for future reference
			app.debugLog("🔍 Updated cluster %s as current context (matched by %s)\n",
				app.discoveredClusters[i].Name, currentContextName)
		}
	}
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
		// #nosec G204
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
func (app *OrbitApp) cleanupUnselectedClusters(selectedClusters []providers.Cluster, allClusters []providers.Cluster) {
	// Get all existing clusters from kubeconfig
	existingClusters, err := providers.GetExistingClusters(app.kubeconfigPath)
	if err != nil {
		log.Printf("Warning: Failed to get existing clusters for cleanup: %v", err)
		return
	}

	// Debug: Show what we're tracking
	app.debugLog("🔍 Cleanup Debug Info:\n")
	app.debugLog("   - Total existing clusters: %d\n", len(existingClusters))
	app.debugLog("   - Total discovered clusters: %d\n", len(allClusters))

	// Show selection status for each cluster
	app.debugLog("🔍 Cluster Selection Status:\n")
	for _, cluster := range allClusters {
		status := "❌"
		if cluster.Selected {
			status = "✅"
		}
		preselected := "No"
		if cluster.Preselected {
			preselected = "Yes"
		}
		app.debugLog("   %s %s: Preselected=%s, Selected=%v\n", status, cluster.Name, preselected, cluster.Selected)
	}
	app.debugLog("\n")

	// Find clusters that were initially pre-selected but are now deselected
	var clustersToRemove []providers.Cluster
	var currentContextCluster *providers.Cluster

	// Simple logic based on the two boolean fields
	for _, cluster := range allClusters {
		if cluster.Preselected && !cluster.Selected {
			// This cluster was initially pre-selected but is now deselected
			// It should be removed from kubeconfig

			app.debugLog("🗑️  Cluster %s: Preselected=true, Selected=false -> Marking for removal\n", cluster.Name)
			app.debugLog("   - Cluster Name: %s\n", cluster.Name)
			app.debugLog("   - Existing Context: %s\n", cluster.ExistingContext)
			if cluster.Certificate != "" {
				preview := cluster.Certificate
				if len(cluster.Certificate) > 20 {
					preview = cluster.Certificate[:20] + "..."
				}
				app.debugLog("   - CA Certificate: %s\n", preview)
			} else {
				app.debugLog("   - CA Certificate: (empty)\n")
			}

			// Find the corresponding kubeconfig entry using multiple matching strategies
			var found bool
			for _, existing := range existingClusters {
				app.debugLog("   - Checking kubeconfig entry: Cluster='%s', Context='%s'\n",
					existing.ClusterName, existing.ContextName)
				if existing.Cert != "" {
					preview := existing.Cert
					if len(existing.Cert) > 20 {
						preview = existing.Cert[:20] + "..."
					}
					app.debugLog("     - CA Certificate: %s\n", preview)
				} else {
					app.debugLog("     - CA Certificate: (empty)\n")
				}

				// Try multiple matching strategies
				matched := false
				matchReason := ""

				// 1. CA certificate matching (primary for most providers)
				if existing.Cert != "" && cluster.Certificate != "" && existing.Cert == cluster.Certificate {
					matched = true
					matchReason = "CA certificate"
				}

				// 2. Server endpoint matching (secondary, works for Azure)
				if !matched && existing.Server != "" && cluster.Endpoint != "" {
					normalizedServer := app.normalizeEndpoint(existing.Server)
					normalizedEndpoint := app.normalizeEndpoint(cluster.Endpoint)
					if normalizedServer == normalizedEndpoint {
						matched = true
						matchReason = "server endpoint"
					}
				}

				// 3. Context name matching (fallback)
				if !matched && existing.ContextName != "" && cluster.ContextName != "" {
					if existing.ContextName == cluster.ContextName {
						matched = true
						matchReason = "context name"
					}
				}

				// 4. Cluster name matching (especially for Azure)
				if !matched && existing.ClusterName != "" && cluster.Name != "" {
					if existing.ClusterName == cluster.Name {
						matched = true
						matchReason = "cluster name"
					}
				}

				if matched {
					app.debugLog("   ✅ MATCH by %s!\n", matchReason)
					found = true

					// Skip if this context was just added in the current session
					if app.addedContexts[existing.ContextName] {
						app.debugLog("ℹ️  Skipping recently added context: %s (context: %s)\n",
							existing.ClusterName, existing.ContextName)
						continue
					}

					app.debugLog("🗑️  Found kubeconfig entry: %s (context: %s)\n",
						existing.ClusterName, existing.ContextName)

					// Create a Cluster struct for the removal function
					clusterToRemove := providers.Cluster{
						Name:        existing.ClusterName,
						ContextName: existing.ContextName,
					}

					// Check if this is the current context
					if existing.IsCurrent {
						currentContextCluster = &clusterToRemove
					} else {
						clustersToRemove = append(clustersToRemove, clusterToRemove)
					}
					break
				}
			}

			if !found {
				app.debugLog("⚠️  WARNING: No matching kubeconfig entry found for cluster %s\n", cluster.Name)
				app.debugLog("   - This cluster should exist in kubeconfig but couldn't be found\n")
				app.debugLog("   - Available kubeconfig entries:\n")
				for _, existing := range existingClusters {
					app.debugLog("     - Cluster: '%s', Context: '%s'\n", existing.ClusterName, existing.ContextName)
				}
			}
		} else if cluster.Preselected && cluster.Selected {
			app.debugLog("✅ Keeping cluster %s: Preselected=true, Selected=true\n", cluster.Name)
		} else if !cluster.Preselected && cluster.Selected {
			app.debugLog("➕ Cluster %s: Preselected=false, Selected=true -> Will be added\n", cluster.Name)
		} else {
			app.debugLog("ℹ️  Cluster %s: Preselected=false, Selected=false -> No action needed\n", cluster.Name)
		}
	}

	// Safety check: Don't remove the current context if it would leave no contexts
	if currentContextCluster != nil && len(selectedClusters) == 0 {
		// Check if this is the only cluster and it was explicitly deselected
		// Ask user for confirmation since this will leave them with no kubectl context
		fmt.Printf("\n⚠️  WARNING: You are about to remove the current kubectl context '%s'\n", currentContextCluster.ContextName)
		fmt.Printf("   This will leave you with no kubectl context and may affect your kubectl configuration.\n")
		fmt.Printf("   A backup of your kubeconfig will be created before any changes.\n")
		fmt.Printf("   Are you sure you want to proceed? (y/N): ")

		var response string
		// #nosec G104
		fmt.Scanln(&response)

		if response == "y" || response == "Y" {
			app.debugLog("⚠️  User confirmed removal of current context '%s'\n", currentContextCluster.ContextName)
			app.debugLog("   - This will leave you with no kubectl context\n")
			app.debugLog("   - You can add clusters back later or restore from backup if needed\n")
			clustersToRemove = append(clustersToRemove, *currentContextCluster)

			fmt.Printf("✅ Confirmed. The current context will be removed.\n")
			fmt.Printf("   A backup of your kubeconfig will be created before any changes.\n\n")
		} else {
			app.debugLog("ℹ️  User cancelled removal of current context '%s'\n", currentContextCluster.ContextName)
			app.debugLog("   - Keeping current context in kubeconfig\n")
			app.debugLog("   - No clusters will be removed\n")

			fmt.Printf("❌ Cancelled. No changes will be made to your kubeconfig.\n\n")
		}
	} else if currentContextCluster != nil {
		app.debugLog("⚠️  Warning: Current context '%s' will be removed. This may affect your kubectl configuration.\n",
			currentContextCluster.ContextName)
		clustersToRemove = append(clustersToRemove, *currentContextCluster)
	}

	// Remove unselected clusters from kubeconfig
	if len(clustersToRemove) > 0 {
		app.debugLog("🗑️  Summary of clusters to remove:\n")
		for _, cluster := range clustersToRemove {
			status := ""
			if currentContextCluster != nil && cluster.ContextName == currentContextCluster.ContextName {
				status = " (current context)"
			}
			app.debugLog("   - %s (context: %s)%s\n", cluster.Name, cluster.ContextName, status)
		}
		app.debugLog("\n")

		app.debugLog("🗑️  Removing %d deselected clusters from kubeconfig...\n", len(clustersToRemove))

		if err := app.deleteClustersFromKubeconfig(clustersToRemove); err != nil {
			log.Printf("Warning: Failed to remove deselected clusters: %v", err)
		} else {
			app.debugLog("✅ Successfully removed %d deselected clusters from kubeconfig\n", len(clustersToRemove))
		}
	} else {
		app.debugLog("✨ No deselected clusters to remove from kubeconfig\n")
	}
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

// normalizeEndpoint removes protocol prefixes and normalizes endpoints for comparison
func (app *OrbitApp) normalizeEndpoint(endpoint string) string {
	// Remove https:// or http:// prefixes
	if len(endpoint) > 8 && endpoint[:8] == "https://" {
		endpoint = endpoint[8:]
	} else if len(endpoint) > 7 && endpoint[:7] == "http://" {
		endpoint = endpoint[7:]
	}

	// Remove trailing slashes
	if len(endpoint) > 0 && endpoint[len(endpoint)-1] == '/' {
		endpoint = endpoint[:len(endpoint)-1]
	}

	return endpoint
}

// showKubeconfigSummary displays a summary of what will happen to the kubeconfig
func (app *OrbitApp) showKubeconfigSummary(allClusters, selectedClusters []providers.Cluster) {
	fmt.Println("\n📋 Kubeconfig Summary:")

	// Count clusters by action
	var toAdd, toUpdate, toRemove int
	selectedClusterNames := make(map[string]bool)

	for _, cluster := range selectedClusters {
		selectedClusterNames[cluster.Name] = true
		if cluster.ExistsInKubeconfig {
			// Check if this cluster actually needs updating or just needs to be set as current context
			if cluster.IsCurrentContext {
				// Already current context, no action needed
				app.debugLog("   ℹ️  Cluster %s: Already current context, no update needed\n", cluster.Name)
			} else {
				// Check if this cluster is marked to become the current context
				if strings.Contains(cluster.ContextName, "(current)") {
					// This specific cluster will be set as current context
					toUpdate++
					app.debugLog("   🔄 Cluster %s: Will be set as current context\n", cluster.Name)
				}
				// Note: Other existing clusters don't count as "update" since only one can be current
			}
		} else {
			toAdd++
			app.debugLog("   ➕ Cluster %s: Will be added\n", cluster.Name)
		}
	}

	// Count clusters that will be removed (only initially pre-selected ones that were deselected)
	toRemove = 0
	for _, cluster := range allClusters {
		if cluster.Preselected && !cluster.Selected {
			toRemove++
		}
	}

	// Display summary
	if toAdd > 0 {
		fmt.Printf("   ➕ %d new clusters will be added\n", toAdd)
	}
	if toUpdate > 0 {
		fmt.Printf("   🔄 %d existing clusters will be set as current context\n", toUpdate)
	}
	if toRemove > 0 {
		fmt.Printf("   🗑️  %d initially selected clusters will be removed (deselected)\n", toRemove)
	}
	//if toAdd == 0 && toUpdate == 0 && toRemove == 0 {
	//	fmt.Println("   ✨ No changes needed")
	//}

	// Show detailed summary of what will happen to each selected cluster
	app.debugLog("\n🔍 Debug: Action Summary for Selected Clusters:\n")
	for _, cluster := range selectedClusters {
		if cluster.ExistsInKubeconfig {
			if cluster.IsCurrentContext {
				app.debugLog("   ℹ️  %s: Already current context, no action needed\n", cluster.Name)
			} else {
				app.debugLog("   🔄 %s: Will be set as current context\n", cluster.Name)
			}
		} else {
			app.debugLog("   ➕ %s: Will be added to kubeconfig\n", cluster.Name)
		}
	}

	// Show info about external clusters (clusters in kubeconfig not discovered by Orbit)
	externalCount := 0
	var externalClusterNames []string

	// Get existing clusters from kubeconfig to find external ones
	existingClusters, err := providers.GetExistingClusters(app.kubeconfigPath)
	if err == nil {
		for _, existing := range existingClusters {
			// Check if this existing cluster is managed by Orbit (found in our discovery)
			found := false
			for _, discovered := range allClusters {
				if existing.Cert != "" && discovered.Certificate != "" && existing.Cert == discovered.Certificate {
					found = true
					break
				}
			}

			if !found {
				externalCount++
				externalClusterNames = append(externalClusterNames, existing.ClusterName)
			}
		}
	}

	if externalCount > 0 {
		fmt.Printf("   ℹ️  %d external clusters will be preserved (not managed by Orbit):\n", externalCount)
		for _, name := range externalClusterNames {
			fmt.Printf("      ℹ️  %s\n", name)
		}
	} else {
		fmt.Printf("   ℹ️  %d external clusters will be preserved\n", externalCount)
	}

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
	initiallySelectedCount := 0
	for _, cluster := range allClusters {
		if cluster.Preselected {
			initiallySelectedCount++
		}
	}
	if initiallySelectedCount > 0 {
		fmt.Printf("   📍 %d clusters were initially pre-selected\n", initiallySelectedCount)
		fmt.Printf("         AWS EKS:\n")
		for _, cluster := range allClusters {
			if cluster.Preselected && cluster.Provider == "AWS EKS" {
				fmt.Printf("         - %s\n", cluster.Name)
			}
		}
		fmt.Printf("         Google GKE:\n")
		for _, cluster := range allClusters {
			if cluster.Preselected && cluster.Provider == "Google GKE" {
				fmt.Printf("          - %s\n", cluster.Name)
			}
		}
		fmt.Printf("         Azure AKS:\n")
		for _, cluster := range allClusters {
			if cluster.Preselected && cluster.Provider == "Azure AKS" {
				fmt.Printf("          - %s\n", cluster.Name)
			}
		}
		fmt.Printf("         Oracle OKE:\n")
		for _, cluster := range allClusters {
			if cluster.Preselected && cluster.Provider == "Oracle OKE" {
				fmt.Printf("          - %s\n", cluster.Name)
			}
		}
	}

	// Debug: Show detailed selection status
	app.debugLog("\n🔍 Debug: Detailed Selection Status:\n")
	for _, cluster := range allClusters {
		status := "❌"
		if cluster.Selected {
			status = "✅"
		}
		preselected := "No"
		if cluster.Preselected {
			preselected = "Yes"
		}
		app.debugLog("   %s %s: Preselected=%s, Selected=%v\n", status, cluster.Name, preselected, cluster.Selected)
	}

	fmt.Println()
}

// showPlanAndGetConfirmation displays a Terraform-style plan and gets user confirmation
func (app *OrbitApp) showPlanAndGetConfirmation(selectedClusters, allClusters []providers.Cluster) bool {
	fmt.Println("\n📋 Changes to Kubeconfig:")
	fmt.Println("   This plan will make the following changes to your kubeconfig:")

	// Count and categorize changes
	var toAdd, toUpdate, toRemove int
	var addClusters, updateClusters, removeClusters []string

	// Analyze selected clusters
	for _, cluster := range selectedClusters {
		if cluster.ExistsInKubeconfig {
			if cluster.IsCurrentContext {
				// Already current context, no action needed
				app.debugLog("   ℹ️  %s: Already current context, no action needed\n", cluster.Name)
			} else {
				// Check if this cluster is marked to become the current context
				if strings.Contains(cluster.ContextName, "(current)") {
					// This specific cluster will be set as current context
					toUpdate++
					updateClusters = append(updateClusters, cluster.Name)
				}
				// Note: Other existing clusters don't count as "update" since only one can be current
			}
		} else {
			// New cluster to add
			toAdd++
			addClusters = append(addClusters, cluster.Name)
		}
	}

	// Analyze clusters to remove (deselected pre-selected clusters)
	for _, cluster := range allClusters {
		if cluster.Preselected && !cluster.Selected {
			toRemove++
			removeClusters = append(removeClusters, cluster.Name)
		}
	}

	// Display the plan
	if toAdd > 0 {
		fmt.Printf("   ➕ %d clusters will be added:\n", toAdd)
		for _, name := range addClusters {
			fmt.Printf("      + %s\n", name)
		}
	}

	if toUpdate > 0 {
		fmt.Printf("   🔄 %d clusters will be set as current context:\n", toUpdate)
		for _, name := range updateClusters {
			fmt.Printf("      ~ %s\n", name)
		}
	}

	if toRemove > 0 {
		fmt.Printf("   🗑️  %d clusters will be removed:\n", toRemove)
		for _, name := range removeClusters {
			fmt.Printf("      - %s\n", name)
		}
	}

	if toAdd == 0 && toUpdate == 0 && toRemove == 0 {
		fmt.Println("   ✨ No changes needed")
		return true
	}

	// Show current context deletion warning if applicable
	hasCurrentContextRemoval := false
	for _, cluster := range allClusters {
		if cluster.Preselected && !cluster.Selected && cluster.IsCurrentContext {
			hasCurrentContextRemoval = true
			break
		}
	}

	if hasCurrentContextRemoval {
		fmt.Printf("\n⚠️  WARNING: Current context will be removed!\n")
		fmt.Printf("   This will leave you with no kubectl context.\n")
		fmt.Printf("   A backup of your kubeconfig will be created at: %s.backup.[timestamp]\n", app.kubeconfigPath)
	}

	// Get user confirmation
	fmt.Printf("\nDo you want to apply this plan? (y/N): ")
	var response string
	// #nosec G104
	fmt.Scanln(&response)

	return response == "y" || response == "Y"
}

// deleteClustersFromKubeconfig removes clusters from kubeconfig using CA certificate matching
func (app *OrbitApp) deleteClustersFromKubeconfig(clustersToRemove []providers.Cluster) error {
	// Load the kubeconfig file
	config, err := clientcmd.LoadFromFile(app.kubeconfigPath)
	if err != nil {
		return fmt.Errorf("failed to load kubeconfig: %w", err)
	}

	// Create a backup before making changes
	backupPath := fmt.Sprintf("%s.backup.%s", app.kubeconfigPath, time.Now().Format("20060102-150405"))
	if err := clientcmd.WriteToFile(*config, backupPath); err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}
	app.debugLog("💾 Created backup: %s\n", backupPath)

	// Track what we're deleting for logging
	var deletedClusters []string
	var deletedContexts []string
	var deletedUsers []string
	var currentContextUnset bool

	// Check if we're removing the current context
	if config.CurrentContext != "" {
		for _, clusterToRemove := range clustersToRemove {
			if clusterToRemove.ContextName == config.CurrentContext {
				app.debugLog("⚠️  Warning: Current context '%s' will be unset\n", config.CurrentContext)
				currentContextUnset = true
				break
			}
		}
	}

	// For each cluster to remove, find and delete it using CA certificate matching
	for _, clusterToRemove := range clustersToRemove {
		app.debugLog("🔍 Looking for cluster to remove: %s (context: %s)\n", clusterToRemove.Name, clusterToRemove.ContextName)

		// Find the cluster and user information BEFORE deletion
		var clusterName, userName string
		for ctxName, ctx := range config.Contexts {
			if ctxName == clusterToRemove.ContextName {
				clusterName = ctx.Cluster
				userName = ctx.AuthInfo
				break
			}
		}

		if clusterName == "" {
			app.debugLog("⚠️  Warning: Could not find cluster for context: %s\n", clusterToRemove.ContextName)
			continue
		}

		app.debugLog("   - Found cluster: %s\n", clusterName)
		if userName != "" {
			app.debugLog("   - Found user: %s\n", userName)
		} else {
			app.debugLog("   - No user found for this context\n")
		}

		app.debugLog("🗑️  Deleting cluster: %s\n", clusterName)
		delete(config.Clusters, clusterName)
		deletedClusters = append(deletedClusters, clusterName)

		// Delete the context
		app.debugLog("🗑️  Deleting context: %s\n", clusterToRemove.ContextName)
		delete(config.Contexts, clusterToRemove.ContextName)
		deletedContexts = append(deletedContexts, clusterToRemove.ContextName)

		// Check if this user is used by any other contexts (before we delete the current context)
		userStillInUse := false
		if userName != "" {
			for ctxName, ctx := range config.Contexts {
				if ctxName != clusterToRemove.ContextName && ctx.AuthInfo == userName {
					userStillInUse = true
					break
				}
			}

			// Only delete the user if it's not used by other contexts
			if !userStillInUse {
				app.debugLog("🗑️  Deleting orphaned user: %s\n", userName)
				delete(config.AuthInfos, userName)
				deletedUsers = append(deletedUsers, userName)
			} else {
				app.debugLog("ℹ️  Keeping user: %s (still used by other contexts)\n", userName)
			}
		}
	}

	// Write the updated kubeconfig
	if err := clientcmd.WriteToFile(*config, app.kubeconfigPath); err != nil {
		return fmt.Errorf("failed to write updated kubeconfig: %w", err)
	}

	// Handle current context if it was removed
	if currentContextUnset {
		app.debugLog("🗑️  Current context was removed, attempting to set a new one\n")

		// Try to set a new current context from remaining contexts
		if len(config.Contexts) > 0 {
			var newCurrentContext string
			var fallbackContext string

			// First, try to find a context that corresponds to an existing Orbit-managed cluster
			for contextName := range config.Contexts {
				// Check if this context corresponds to any of our discovered clusters
				for _, cluster := range app.discoveredClusters {
					if cluster.ExistingContext == contextName || cluster.ContextName == contextName {
						newCurrentContext = contextName
						app.debugLog("🎯 Found Orbit-managed cluster context: %s (cluster: %s)\n", contextName, cluster.Name)
						break
					}
				}
				if newCurrentContext != "" {
					break
				}

				// Keep track of first available context as fallback
				if fallbackContext == "" {
					fallbackContext = contextName
				}
			}

			// If no Orbit-managed cluster found, use fallback
			if newCurrentContext == "" && fallbackContext != "" {
				newCurrentContext = fallbackContext
				app.debugLog("⚠️  No Orbit-managed cluster found, using fallback context: %s\n", fallbackContext)
			}

			if newCurrentContext != "" {
				config.CurrentContext = newCurrentContext
				app.debugLog("✅ Set new current context to: %s\n", newCurrentContext)

				// Write the updated kubeconfig with new current context
				if err := clientcmd.WriteToFile(*config, app.kubeconfigPath); err != nil {
					return fmt.Errorf("failed to write updated kubeconfig with new current context: %w", err)
				}

				if newCurrentContext == fallbackContext && fallbackContext != "" {
					fmt.Printf("✅ Current context has been automatically set to: %s (fallback)\n", newCurrentContext)
				} else {
					fmt.Printf("✅ Current context has been automatically set to: %s\n", newCurrentContext)
				}
			} else {
				// No contexts available, unset current context
				config.CurrentContext = ""
				app.debugLog("⚠️  No contexts available, unsetting current context\n")

				// Write the updated kubeconfig with unset current context
				if err := clientcmd.WriteToFile(*config, app.kubeconfigPath); err != nil {
					return fmt.Errorf("failed to write updated kubeconfig with unset current context: %w", err)
				}

				fmt.Printf("⚠️  Current context has been unset from kubeconfig\n")
				fmt.Printf("   You can set a new current context with: kubectl config use-context <context-name>\n\n")
			}
		} else {
			// No contexts available, unset current context
			config.CurrentContext = ""
			app.debugLog("⚠️  No contexts available, unsetting current context\n")

			// Write the updated kubeconfig with unset current context
			if err := clientcmd.WriteToFile(*config, app.kubeconfigPath); err != nil {
				return fmt.Errorf("failed to write updated kubeconfig with unset current context: %w", err)
			}

			fmt.Printf("⚠️  Current context has been unset from kubeconfig\n")
			fmt.Printf("   You can set a new current context with: kubectl config use-context <context-name>\n\n")
		}
	}

	// Log summary of what was deleted
	app.debugLog("✅ Deletion summary:\n")
	app.debugLog("   - Clusters deleted: %d\n", len(deletedClusters))
	app.debugLog("   - Contexts deleted: %d\n", len(deletedContexts))
	app.debugLog("   - Users deleted: %d\n", len(deletedUsers))
	if currentContextUnset {
		app.debugLog("   - Current context unset: Yes\n")
	}

	// Show backup information
	fmt.Printf("💾 Backup saved: %s\n", backupPath)
	fmt.Printf("   You can restore from this backup if needed\n")

	return nil
}

// QuickClusterOperation represents a quick cluster operation
type QuickClusterOperation struct {
	Provider    string
	Action      string // "add" or "switch"
	ClusterName string
}

// QuickAddCluster adds a specific cluster to kubeconfig without UI interaction
func (app *OrbitApp) QuickAddCluster(provider, clusterName string) error {
	fmt.Printf("🚀 Quick adding cluster %s from %s...\n", clusterName, provider)

	// Detect available providers
	availableProviders := app.detectAvailableProviders()
	if len(availableProviders) == 0 {
		return fmt.Errorf("⛔️  No cloud credentials detected")
	}

	// Find the specific provider
	var targetProvider providers.Provider
	for _, p := range availableProviders {
		if p.Name() == provider {
			targetProvider = p
			break
		}
	}

	if targetProvider == nil {
		return fmt.Errorf("⛔️  Provider %s not available or not authenticated", provider)
	}

	// Discover clusters from the specific provider
	clusters, err := targetProvider.ListClusters()
	if err != nil {
		return fmt.Errorf("⛔️  Failed to list clusters from %s: %w", provider, err)
	}

	// Find the specific cluster
	var targetCluster *providers.Cluster
	for _, cluster := range clusters {
		if cluster.Name == clusterName {
			targetCluster = &cluster
			break
		}
	}

	if targetCluster == nil {
		return fmt.Errorf("⛔️  Cluster %s not found in %s", clusterName, provider)
	}

	// Check for potential conflicts with other providers
	app.debugLog("🔍 Checking for cluster name conflicts across providers...\n")
	conflictClusters := app.findClusterNameConflicts(clusterName, provider)
	if len(conflictClusters) > 0 {
		fmt.Printf("⚠️  Warning: Found %d other cluster(s) with the same name '%s':\n", len(conflictClusters), clusterName)
		for _, conflict := range conflictClusters {
			fmt.Printf("   - %s in %s (region: %s)\n", conflict.Name, conflict.Provider, conflict.Region)
		}
		fmt.Printf("   This operation will target the %s cluster specifically.\n\n", provider)
	}

	// Check if cluster already exists in kubeconfig
	existingClusters, err := providers.GetExistingClusters(app.kubeconfigPath)
	if err != nil {
		log.Printf("Warning: Failed to check existing clusters: %v", err)
	} else {
		for _, existing := range existingClusters {
			// For AWS EKS, the cluster name in kubeconfig is the ARN, so we need to extract the cluster name
			var matches bool
			if provider == "AWS EKS" {
				// Extract cluster name from ARN: arn:aws:eks:region:account:cluster/name
				if strings.HasPrefix(existing.ClusterName, "arn:aws:eks:") {
					parts := strings.Split(existing.ClusterName, "/")
					if len(parts) >= 2 {
						arnClusterName := parts[len(parts)-1]
						matches = arnClusterName == clusterName
					}
				}
			} else {
				// For other providers, direct name comparison
				matches = existing.ClusterName == clusterName
			}

			if matches {
				fmt.Printf("ℹ️  Cluster %s already exists in kubeconfig as context: %s\n", clusterName, existing.ContextName)
				return nil
			}
		}
	}

	// Add cluster to kubeconfig
	if err := app.addClusterToKubeconfig(*targetCluster); err != nil {
		return fmt.Errorf("failed to add cluster %s: %w", clusterName, err)
	}

	fmt.Printf("✅ Successfully added cluster %s from %s to kubeconfig\n", clusterName, provider)
	return nil
}

// QuickSwitchCluster switches to a specific cluster context
func (app *OrbitApp) QuickSwitchCluster(provider, clusterName string) error {
	fmt.Printf("🔄 Quick switching to cluster %s from %s...\n", clusterName, provider)

	// Detect available providers
	availableProviders := app.detectAvailableProviders()
	if len(availableProviders) == 0 {
		return fmt.Errorf("no cloud credentials detected")
	}

	// Find the specific provider
	var targetProvider providers.Provider
	for _, p := range availableProviders {
		if p.Name() == provider {
			targetProvider = p
			break
		}
	}

	if targetProvider == nil {
		return fmt.Errorf("provider %s not available or not authenticated", provider)
	}

	// Discover clusters from the specific provider
	clusters, err := targetProvider.ListClusters()
	if err != nil {
		return fmt.Errorf("failed to list clusters from %s: %w", provider, err)
	}

	// Find the specific cluster
	var targetCluster *providers.Cluster
	for _, cluster := range clusters {
		if cluster.Name == clusterName {
			targetCluster = &cluster
			break
		}
	}

	if targetCluster == nil {
		return fmt.Errorf("⚠️ Cluster %s not found in %s", clusterName, provider)
	}

	// Check for potential conflicts with other providers
	app.debugLog("🔍 Checking for cluster name conflicts across providers...\n")
	conflictClusters := app.findClusterNameConflicts(clusterName, provider)
	if len(conflictClusters) > 0 {
		fmt.Printf("⚠️  Warning: Found %d other cluster(s) with the same name '%s':\n", len(conflictClusters), clusterName)
		for _, conflict := range conflictClusters {
			fmt.Printf("   - %s in %s (region: %s)\n", conflict.Name, conflict.Provider, conflict.Region)
		}
		fmt.Printf("   This operation will target the %s cluster specifically.\n\n", provider)
	}

	// Check if cluster already exists in kubeconfig
	existingClusters, err := providers.GetExistingClusters(app.kubeconfigPath)
	if err != nil {
		log.Printf("Warning: Failed to check existing clusters: %v", err)
	} else {
		for _, existing := range existingClusters {
			// For AWS EKS, the cluster name in kubeconfig is the ARN, so we need to extract the cluster name
			var matches bool
			if provider == "AWS EKS" {
				// Extract cluster name from ARN: arn:aws:eks:region:account:cluster/name
				if strings.HasPrefix(existing.ClusterName, "arn:aws:eks:") {
					parts := strings.Split(existing.ClusterName, "/")
					if len(parts) >= 2 {
						arnClusterName := parts[len(parts)-1]
						matches = arnClusterName == clusterName
					}
				}
			} else {
				// For other providers, direct name comparison
				matches = existing.ClusterName == clusterName
			}

			if matches {
				fmt.Printf("ℹ️  Cluster %s already exists in kubeconfig as context: %s\n", clusterName, existing.ContextName)
				// Update the target cluster with existing context info for switching
				targetCluster.ExistingContext = existing.ContextName
				targetCluster.ExistsInKubeconfig = true
				app.debugLog("🔍 Set ExistingContext to: %s\n", existing.ContextName)
				break
			}
		}
	}

	// Add cluster to kubeconfig if it doesn't exist
	if !targetCluster.ExistsInKubeconfig {
		fmt.Printf("➕ Adding cluster %s to kubeconfig...\n", clusterName)
		if err := app.addClusterToKubeconfig(*targetCluster); err != nil {
			return fmt.Errorf("failed to add cluster %s: %w", clusterName, err)
		}
		fmt.Printf("✅ Successfully added cluster %s from %s to kubeconfig\n", clusterName, provider)

		// After adding, get the actual context name that was created
		existingClusters, err := providers.GetExistingClusters(app.kubeconfigPath)
		if err != nil {
			log.Printf("Warning: Failed to get updated cluster list: %v", err)
		} else {
			for _, existing := range existingClusters {
				// For AWS EKS, the cluster name in kubeconfig is the ARN, so we need to extract the cluster name
				var matches bool
				if provider == "AWS EKS" {
					// Extract cluster name from ARN: arn:aws:eks:region:account:cluster/name
					if strings.HasPrefix(existing.ClusterName, "arn:aws:eks:") {
						parts := strings.Split(existing.ClusterName, "/")
						if len(parts) >= 2 {
							arnClusterName := parts[len(parts)-1]
							matches = arnClusterName == clusterName
						}
					}
				} else {
					// For other providers, direct name comparison
					matches = existing.ClusterName == clusterName
				}

				if matches {
					targetCluster.ExistingContext = existing.ContextName
					targetCluster.ExistsInKubeconfig = true
					app.debugLog("🔍 After adding, set ExistingContext to: %s\n", existing.ContextName)
					break
				}
			}
		}
	}

	// Switch to the cluster context
	if err := app.switchContext(*targetCluster); err != nil {
		return fmt.Errorf("failed to switch to cluster %s: %w", clusterName, err)
	}

	fmt.Printf("✅ Successfully switched to cluster %s from %s\n", clusterName, provider)
	return nil
}

// findClusterNameConflicts discovers clusters with the same name across all providers
func (app *OrbitApp) findClusterNameConflicts(clusterName, excludeProvider string) []providers.Cluster {
	var conflicts []providers.Cluster

	// Get all available providers
	availableProviders := app.detectAvailableProviders()

	for _, provider := range availableProviders {
		// Skip the provider we're already targeting
		if provider.Name() == excludeProvider {
			continue
		}

		// Discover clusters from this provider
		clusters, err := provider.ListClusters()
		if err != nil {
			app.debugLog("Warning: Failed to check %s for conflicts: %v\n", provider.Name(), err)
			continue
		}

		// Look for clusters with the same name
		for _, cluster := range clusters {
			if cluster.Name == clusterName {
				conflicts = append(conflicts, cluster)
			}
		}
	}

	return conflicts
}

// checkVersion checks for the latest version and returns the update message
func (app *OrbitApp) checkVersion(version string) string {
	url := "https://gitlab.com/RMJx1/orbit/-/raw/main/version.txt?ref_type=heads"
	var body []byte
	var err error

	resp, e := http.Get(url)

	// #nosec G104
	if e == nil && resp.StatusCode == http.StatusOK {
		body, err = ioutil.ReadAll(resp.Body)
		resp.Body.Close()
	}

	if err != nil || body == nil {
		fmt.Printf("Could not check for updates ⚠️ - %v", err)
		return "Could not check for updates ⚠️" // failed to fetch
	}

	latestVersion := strings.TrimSpace(string(body))

	// Validate that the version string matches semantic versioning pattern (x.y.z)
	versionRegex := regexp.MustCompile(`^\d+\.\d+\.\d+$`)
	if !versionRegex.MatchString(latestVersion) {
		fmt.Printf("Invalid version format received: %s\n", latestVersion)
		return "Could not check for updates ⚠️"
	}

	if latestVersion != version {
		return "New version available! 🚨 v" + latestVersion
	} else {
		return "Up to date! 🎉"
	}
}
