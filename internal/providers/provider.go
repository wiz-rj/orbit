package providers

import (
	"time"

	"k8s.io/client-go/tools/clientcmd/api"
)

// Provider defines the interface for cloud providers
type Provider interface {
	Name() string
	IsAvailable() bool
	ValidateCredentials() error
	ListClusters() ([]Cluster, error)
}

// Cluster represents a Kubernetes cluster from any provider
type Cluster struct {
	Name        string    `json:"name"`
	Provider    string    `json:"provider"`
	Region      string    `json:"region"`
	Status      string    `json:"status"`
	Version     string    `json:"version"`
	CreatedAt   time.Time `json:"created_at"`
	ResourceID  string    `json:"resource_id"`
	Endpoint    string    `json:"endpoint"`
	IsPublic    bool      `json:"is_public"`
	Certificate string    `json:"certificate"`
	ContextName string    `json:"context_name"`
	Project     string    `json:"project"`
	// New fields for tracking existing kubeconfig entries
	ExistsInKubeconfig bool   `json:"exists_in_kubeconfig"`
	ExistingContext    string `json:"existing_context"`
	IsCurrentContext   bool   `json:"is_current_context"`
	IsUnlocked         bool   `json:"is_unlocked"` // Track if user has unlocked this cluster
	Preselected        bool   `json:"preselected"` // Track if cluster was initially pre-selected
	Selected           bool   `json:"selected"`    // Track final selection status
}

// AddToKubeconfig adds the cluster to the local kubeconfig
func (c *Cluster) AddToKubeconfig() error {
	// This would integrate with kubectl to add the cluster
	// Implementation would vary by provider
	return nil
}

// SwitchContext switches the current kubectl context to this cluster
func (c *Cluster) SwitchContext() error {
	// This would use kubectl to switch the current context
	// Implementation would vary by provider
	return nil
}

// GetKubeconfigData returns the kubeconfig data for this cluster
func (c *Cluster) GetKubeconfigData() ([]byte, error) {
	// This would return the kubeconfig data for the cluster
	// Implementation would vary by provider
	return nil, nil
}

// GetKubeconfigConfig returns the kubeconfig config object for this cluster
func (c *Cluster) GetKubeconfigConfig() (*api.Config, error) {
	// This would return the kubeconfig config object for the cluster
	// Implementation would vary by provider
	return nil, nil
}
