package orbit

import (
	"fmt"
	"log"

	"github.com/rmjx1/orbit/internal/kubeconfig"
	"github.com/rmjx1/orbit/internal/providers"
	"github.com/rmjx1/orbit/internal/ui"
)

type OrbitApp struct {
	providers  []providers.Provider
	ui         *ui.OrbitUI
	kubeconfig *kubeconfig.KubeconfigManager
}

func NewOrbitApp(mockMode bool) *OrbitApp {
	kubeconfig, err := kubeconfig.NewKubeconfigManager()
	if err != nil {
		log.Printf("Warning: Failed to initialize kubeconfig manager: %v", err)
	}

	app := &OrbitApp{
		ui:         ui.NewOrbitUI(),
		kubeconfig: kubeconfig,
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
	fmt.Println("🚀 Starting Orbit CLI...")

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
	for _, cluster := range selectedClusters {
		if err := app.addClusterToKubeconfig(cluster); err != nil {
			log.Printf("Warning: Failed to add cluster %s: %v", cluster.Name, err)
		} else {
			fmt.Printf("✅ Added cluster: %s (%s)\n", cluster.Name, cluster.Provider)
		}
	}

	// Step 7: Optionally switch context
	if len(selectedClusters) == 1 {
		if err := app.switchContext(selectedClusters[0]); err != nil {
			log.Printf("Warning: Failed to switch context: %v", err)
		} else {
			fmt.Printf("🎯 Switched to context: %s\n", selectedClusters[0].Name)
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
	if app.kubeconfig == nil {
		return fmt.Errorf("kubeconfig manager not initialized")
	}

	return app.kubeconfig.AddCluster(cluster.ContextName, cluster.Endpoint, cluster.Certificate)
}

func (app *OrbitApp) switchContext(cluster providers.Cluster) error {
	if app.kubeconfig == nil {
		return fmt.Errorf("kubeconfig manager not initialized")
	}

	return app.kubeconfig.SetCurrentContext(cluster.ContextName)
}
