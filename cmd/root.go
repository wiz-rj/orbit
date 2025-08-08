package cmd

import (
	"github.com/rmjx1/orbit/internal/orbit"
	"github.com/spf13/cobra"
)

var (
	mockMode       bool
	kubeconfigPath string
)

var rootCmd = &cobra.Command{
	Use:   "orbit",
	Short: "Orbit - Kubernetes cluster manager for multi-cloud environments",
	Long: `Orbit is a CLI tool that helps you discover and manage Kubernetes clusters 
across multiple cloud providers (AWS EKS, Google GKE, Azure AKS).

It automatically detects your cloud credentials and lists available clusters,
allowing you to easily add them to your local kubeconfig.`,
	RunE: runOrbit,
}

func Execute() error {
	return rootCmd.Execute()
}

func runOrbit(cmd *cobra.Command, args []string) error {
	app := orbit.NewOrbitApp(mockMode, kubeconfigPath)
	return app.Run()
}

func init() {
	rootCmd.Flags().BoolVarP(&mockMode, "mock", "m", false, "Enable mock mode for testing (provides sample clusters)")
	rootCmd.Flags().StringVarP(&kubeconfigPath, "kubeconfig-path", "k", "", "Pass a non-default Kubeconfig file path")
}
