package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/rmjx1/orbit/internal/orbit"
	"github.com/spf13/cobra"
)

var (
	mockMode           bool
	kubeconfigPath     string
	debug              bool
	useResourceManager bool
	version            = "dev" // This is updated during build process
	awsRegion          string

	// Quick operation flags
	awsAddCluster      string
	awsSwitchCluster   string
	gcpAddCluster      string
	gcpSwitchCluster   string
	azureAddCluster    string
	azureSwitchCluster string

	// Enable flags - if any are specified, only those providers will be loaded
	eksEnable bool
	gkeEnable bool
	aksEnable bool
	okeEnable bool
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number of Orbit",
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Printf("Orbit version %s\n", version)
	},
}

var rootCmd = &cobra.Command{
	Use:   "orbit",
	Short: "Orbit - Kubernetes cluster manager for multi-cloud environments",
	Long: `Orbit is a CLI tool that helps you discover and manage Kubernetes clusters 
across multiple cloud providers (AWS EKS, Google GKE, Azure AKS).

It automatically detects your cloud credentials and lists available clusters,
allowing you to easily add them to your local kubeconfig.

Examples:
  orbit                           # Run with default settings (interactive mode)
  orbit --debug                  # Enable debug logging
  orbit -k ~/.kube/config       # Use custom kubeconfig path
  orbit --mock                   # Enable mock mode for testing
  orbit version                  # Show version information
  
Quick Operations (bypass interactive UI):
  orbit --aws-add my-cluster     # Quick add AWS EKS cluster to kubeconfig
  orbit --aws-switch my-cluster  # Quick switch to AWS EKS cluster context
  orbit --gcp-add my-cluster     # Quick add Google GKE cluster to kubeconfig
  orbit --gcp-switch my-cluster  # Quick switch to Google GKE cluster context
  orbit --aks-add my-cluster     # Quick add Azure AKS cluster to kubeconfig
  orbit --aks-switch my-cluster  # Quick switch to Azure AKS cluster context
  
Enable Specific Providers (only load specified providers):
  orbit --eks             # Only load Amazon EKS Provider
  orbit --gke             # Only load Google GKE Provider
  orbit --aks             # Only load Azure AKS Provider
  orbit --oke             # Only load Oracle OKE Provider
  orbit --eks --gke       # Only load EKS and GKE Providers
  orbit                    # Load all providers (default)`,
	RunE:          runOrbit,
	SilenceUsage:  true,
	SilenceErrors: true,
}

func Execute() error {
	return rootCmd.Execute()
}

func runOrbit(cmd *cobra.Command, args []string) error {
	// Expand tilde in kubeconfig path to user's home directory
	if kubeconfigPath == "~/.kube/config" {
		homeDir, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		kubeconfigPath = filepath.Join(homeDir, ".kube", "config")
	}

	app := orbit.NewOrbitApp(mockMode, kubeconfigPath, debug, useResourceManager, awsRegion, version, awsAddCluster, awsSwitchCluster, gcpAddCluster, gcpSwitchCluster, azureAddCluster, azureSwitchCluster, eksEnable, gkeEnable, aksEnable, okeEnable)

	// Handle quick operations first
	if awsAddCluster != "" {
		return app.QuickAddCluster("AWS EKS", awsAddCluster)
	}
	if awsSwitchCluster != "" {
		return app.QuickSwitchCluster("AWS EKS", awsSwitchCluster)
	}
	if gcpAddCluster != "" {
		return app.QuickAddCluster("Google GKE", gcpAddCluster)
	}
	if gcpSwitchCluster != "" {
		return app.QuickSwitchCluster("Google GKE", gcpSwitchCluster)
	}
	if azureAddCluster != "" {
		return app.QuickAddCluster("Azure AKS", azureAddCluster)
	}
	if azureSwitchCluster != "" {
		return app.QuickSwitchCluster("Azure AKS", azureSwitchCluster)
	}

	// If no quick operations, run the normal interactive mode
	return app.Run()
}

func init() {
	rootCmd.Flags().BoolVarP(&mockMode, "mock", "m", false, "Enable mock mode for testing (provides sample clusters)")
	rootCmd.Flags().StringVarP(&kubeconfigPath, "kubeconfig-path", "k", "~/.kube/config", "Path to kubeconfig file (default: ~/.kube/config)")
	rootCmd.Flags().BoolVarP(&debug, "debug", "d", false, "Enable debug mode")
	rootCmd.Flags().BoolVarP(&useResourceManager, "use-resource-manager", "r", false, "Use Cloud Resource Manager API to discover all accessible GCP projects (requires additional permissions)")
	rootCmd.Flags().StringVarP(&awsRegion, "aws-region", "a", "", "Override default region for AWS EKS clusters")

	// Quick operation flags
	rootCmd.Flags().StringVar(&awsAddCluster, "eks-add", "", "Quick add AWS EKS cluster to kubeconfig (e.g., --eks-add my-cluster)")
	rootCmd.Flags().StringVar(&awsSwitchCluster, "eks-switch", "", "Quick switch to AWS EKS cluster context (e.g., --eks-switch my-cluster)")
	rootCmd.Flags().StringVar(&gcpAddCluster, "gke-add", "", "Quick add Google GKE cluster to kubeconfig (e.g., --gke-add my-cluster)")
	rootCmd.Flags().StringVar(&gcpSwitchCluster, "gke-switch", "", "Quick switch to Google GKE cluster context (e.g., --gke-switch my-cluster)")
	rootCmd.Flags().StringVar(&azureAddCluster, "aks-add", "", "Quick add Azure AKS cluster to kubeconfig (e.g., --aks-add my-cluster)")
	rootCmd.Flags().StringVar(&azureSwitchCluster, "aks-switch", "", "Quick switch to Azure AKS cluster context (e.g., --aks-switch my-cluster)")

	rootCmd.Flags().BoolVarP(&eksEnable, "eks", "", false, "Enable only the Amazon EKS Provider (if specified, only this provider will be loaded)")
	rootCmd.Flags().BoolVarP(&gkeEnable, "gke", "", false, "Enable only the Google GKE Provider (if specified, only this provider will be loaded)")
	rootCmd.Flags().BoolVarP(&aksEnable, "aks", "", false, "Enable only the Azure AKS Provider (if specified, only this provider will be loaded)")
	rootCmd.Flags().BoolVarP(&okeEnable, "oke", "", false, "Enable only the Oracle OKE Provider (if specified, only this provider will be loaded)")

	// Add version command
	rootCmd.AddCommand(versionCmd)
}
