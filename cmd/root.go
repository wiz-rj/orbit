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
  orbit                           # Run with default settings
  orbit --debug                  # Enable debug logging
  orbit -k ~/.kube/config       # Use custom kubeconfig path
  orbit --mock                   # Enable mock mode for testing
  orbit version                  # Show version information`,
	RunE: runOrbit,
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

	app := orbit.NewOrbitApp(mockMode, kubeconfigPath, debug, useResourceManager, awsRegion, version)
	return app.Run()
}

func init() {
	rootCmd.Flags().BoolVarP(&mockMode, "mock", "m", false, "Enable mock mode for testing (provides sample clusters)")
	rootCmd.Flags().StringVarP(&kubeconfigPath, "kubeconfig-path", "k", "~/.kube/config", "Path to kubeconfig file (default: ~/.kube/config)")
	rootCmd.Flags().BoolVarP(&debug, "debug", "d", false, "Enable debug mode")
	rootCmd.Flags().BoolVarP(&useResourceManager, "use-resource-manager", "r", false, "Use Cloud Resource Manager API to discover all accessible GCP projects (requires additional permissions)")
	rootCmd.Flags().StringVarP(&awsRegion, "aws-region", "a", "", "Override default region for AWS EKS clusters")
	// Add version command
	rootCmd.AddCommand(versionCmd)
}
