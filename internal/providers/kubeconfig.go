package providers

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"time"

	"gopkg.in/yaml.v3"
)

type KubeConfig struct {
	Clusters []struct {
		Name    string `yaml:"name"`
		Cluster struct {
			CertificateAuthorityData string `yaml:"certificate-authority-data"`
			Server                   string `yaml:"server"`
		} `yaml:"cluster"`
	} `yaml:"clusters"`

	Contexts []struct {
		Name    string `yaml:"name"`
		Context struct {
			Cluster string `yaml:"cluster"`
		} `yaml:"context"`
	} `yaml:"contexts"`

	CurrentContext string `yaml:"current-context"`
}

type ContextCert struct {
	ContextName string `json:"contextName"`
	Cert        string `json:"cert"`
	ClusterName string `json:"clusterName"`
	Server      string `json:"server"`
}

type ExistingCluster struct {
	ContextName string `json:"contextName"`
	ClusterName string `json:"clusterName"`
	Cert        string `json:"cert"`
	Server      string `json:"server"`
	IsCurrent   bool   `json:"isCurrent"`
}

// KubeConfigFull represents the complete kubeconfig structure for modification
type KubeConfigFull struct {
	APIVersion     string                 `yaml:"apiVersion"`
	Kind           string                 `yaml:"kind"`
	Preferences    map[string]interface{} `yaml:"preferences,omitempty"`
	CurrentContext string                 `yaml:"current-context,omitempty"`
	Clusters       []ClusterConfig        `yaml:"clusters"`
	Contexts       []ContextConfig        `yaml:"contexts"`
	Users          []UserConfig           `yaml:"users"`
}

type ClusterConfig struct {
	Name    string                 `yaml:"name"`
	Cluster map[string]interface{} `yaml:"cluster"`
}

type ContextConfig struct {
	Name    string                 `yaml:"name"`
	Context map[string]interface{} `yaml:"context"`
}

type UserConfig struct {
	Name string                 `yaml:"name"`
	User map[string]interface{} `yaml:"user"`
}

// ParseKubeconfigCA fetches context names and corresponding base64 CA cert strings from a kubeconfig file.
// Returns JSON-marshaled []ContextCert or error.
func ParseKubeconfigCA(kubeconfigPath string) ([]byte, error) {

	if kubeconfigPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
		}

		kubeconfigPath = filepath.Join(home, ".kube", "config")
	}

	info, err := os.Stat(kubeconfigPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file does not exist: %s", kubeconfigPath)
		}
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("path is a directory, not a file: %s", kubeconfigPath)
	}
	// #nosec G304
	data, err := ioutil.ReadFile(kubeconfigPath)
	if err != nil {
		return nil, err
	}

	var config KubeConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	clusterCACertMap := make(map[string]string)
	clusterServerMap := make(map[string]string)
	for _, cluster := range config.Clusters {
		clusterCACertMap[cluster.Name] = cluster.Cluster.CertificateAuthorityData
		clusterServerMap[cluster.Name] = cluster.Cluster.Server
	}

	var output []ContextCert
	for _, ctx := range config.Contexts {
		ca, ok := clusterCACertMap[ctx.Context.Cluster]
		if !ok {
			log.Printf("Warning: cluster %q referenced by context %q not found", ctx.Context.Cluster, ctx.Name)
			continue
		}
		output = append(output, ContextCert{
			ContextName: ctx.Name,
			Cert:        ca,
			ClusterName: ctx.Context.Cluster,
			Server:      clusterServerMap[ctx.Context.Cluster],
		})
	}

	return json.MarshalIndent(output, "", "  ")
}

// GetExistingClusters returns a list of existing clusters from the kubeconfig file
// with their context names, cluster names, CA certificates, and server endpoints
func GetExistingClusters(kubeconfigPath string) ([]ExistingCluster, error) {
	if kubeconfigPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		kubeconfigPath = filepath.Join(home, ".kube", "config")
	}

	info, err := os.Stat(kubeconfigPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("file does not exist: %s", kubeconfigPath)
		}
		return nil, err
	}
	if info.IsDir() {
		return nil, fmt.Errorf("path is a directory, not a file: %s", kubeconfigPath)
	}

	// #nosec G304
	data, err := ioutil.ReadFile(kubeconfigPath)
	if err != nil {
		return nil, err
	}

	var config KubeConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	clusterCACertMap := make(map[string]string)
	clusterServerMap := make(map[string]string)
	for _, cluster := range config.Clusters {
		clusterCACertMap[cluster.Name] = cluster.Cluster.CertificateAuthorityData
		clusterServerMap[cluster.Name] = cluster.Cluster.Server
	}

	var existingClusters []ExistingCluster
	for _, ctx := range config.Contexts {
		ca, ok := clusterCACertMap[ctx.Context.Cluster]
		if !ok {
			log.Printf("Warning: cluster %q referenced by context %q not found", ctx.Context.Cluster, ctx.Name)
			continue
		}

		existingClusters = append(existingClusters, ExistingCluster{
			ContextName: ctx.Name,
			ClusterName: ctx.Context.Cluster,
			Cert:        ca,
			Server:      clusterServerMap[ctx.Context.Cluster],
			IsCurrent:   ctx.Name == config.CurrentContext,
		})
	}

	return existingClusters, nil
}

// FindMatchingCluster checks if a discovered cluster matches any existing cluster in the kubeconfig
// by comparing CA certificates and server endpoints
func FindMatchingCluster(cluster Cluster, existingClusters []ExistingCluster) *ExistingCluster {
	for _, existing := range existingClusters {
		// Compare CA certificates if available (primary method)
		if cluster.Certificate != "" && existing.Cert != "" {
			if cluster.Certificate == existing.Cert {
				return &existing
			}
		}

		// Compare server endpoints if available (secondary method)
		if cluster.Endpoint != "" && existing.Server != "" {
			// Normalize endpoints for comparison (remove protocol prefixes)
			clusterEndpoint := normalizeEndpoint(cluster.Endpoint)
			existingServer := normalizeEndpoint(existing.Server)
			if clusterEndpoint == existingServer {
				return &existing
			}
		}

		// Compare context names (fallback method)
		if cluster.ContextName != "" && existing.ContextName != "" {
			if cluster.ContextName == existing.ContextName {
				return &existing
			}
		}

		// For Azure clusters, also compare cluster names directly
		// since Azure CLI often creates context names that match cluster names
		if cluster.Provider == "Azure AKS" && cluster.Name != "" && existing.ClusterName != "" {
			if cluster.Name == existing.ClusterName {
				return &existing
			}
		}
	}

	return nil
}

// normalizeEndpoint removes protocol prefixes and normalizes endpoints for comparison
func normalizeEndpoint(endpoint string) string {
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

// LoadKubeconfig loads the complete kubeconfig structure for modification
func LoadKubeconfig(kubeconfigPath string) (*KubeConfigFull, error) {
	if kubeconfigPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, err
		}
		kubeconfigPath = filepath.Join(home, ".kube", "config")
	}
	// #nosec G304
	data, err := ioutil.ReadFile(kubeconfigPath)
	if err != nil {
		return nil, err
	}

	var config KubeConfigFull
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	return &config, nil
}

// SaveKubeconfig saves the modified kubeconfig back to file
func SaveKubeconfig(config *KubeConfigFull, kubeconfigPath string) error {
	if kubeconfigPath == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil
		}
		kubeconfigPath = filepath.Join(home, ".kube", "config")
	}

	// Create backup of original file
	backupPath := kubeconfigPath + ".backup." + fmt.Sprintf("%d", time.Now().Unix())
	// #nosec G304
	if err := copyFile(kubeconfigPath, backupPath); err != nil {
		return fmt.Errorf("failed to create backup: %w", err)
	}

	// Marshal and save the modified config
	data, err := yaml.Marshal(config)
	if err != nil {
		return fmt.Errorf("failed to marshal kubeconfig: %w", err)
	}
	// #nosec G306
	if err := ioutil.WriteFile(kubeconfigPath, data, 0644); err != nil {
		return fmt.Errorf("failed to write kubeconfig: %w", err)
	}

	return nil
}

// RemoveClustersFromKubeconfig removes specified clusters and their associated contexts from kubeconfig
func RemoveClustersFromKubeconfig(kubeconfigPath string, clustersToRemove []Cluster) error {
	config, err := LoadKubeconfig(kubeconfigPath)
	if err != nil {
		return fmt.Errorf("failed to load kubeconfig: %w", err)
	}

	// Create a map of clusters to remove for efficient lookup
	clustersToRemoveMap := make(map[string]bool)
	for _, cluster := range clustersToRemove {
		clustersToRemoveMap[cluster.Name] = true
	}

	// Find contexts that reference the clusters to remove
	contextsToRemove := make(map[string]bool)
	var newContexts []ContextConfig
	for _, ctx := range config.Contexts {
		clusterName, ok := ctx.Context["cluster"].(string)
		if !ok {
			continue
		}

		if clustersToRemoveMap[clusterName] {
			contextsToRemove[ctx.Name] = true
		} else {
			newContexts = append(newContexts, ctx)
		}
	}

	// Remove contexts
	config.Contexts = newContexts

	// Remove clusters
	var newClusters []ClusterConfig
	for _, cluster := range config.Clusters {
		if !clustersToRemoveMap[cluster.Name] {
			newClusters = append(newClusters, cluster)
		}
	}
	config.Clusters = newClusters

	// Remove users that are only referenced by removed contexts
	// This is a simplified approach - in a real implementation you might want to be more careful
	var newUsers []UserConfig
	for _, user := range config.Users {
		userName := user.Name
		userStillReferenced := false

		for _, ctx := range config.Contexts {
			if ctxName, ok := ctx.Context["user"].(string); ok && ctxName == userName {
				userStillReferenced = true
				break
			}
		}

		if userStillReferenced {
			newUsers = append(newUsers, user)
		}
	}
	config.Users = newUsers

	// Update current context if it was removed
	if config.CurrentContext != "" && contextsToRemove[config.CurrentContext] {
		if len(config.Contexts) > 0 {
			config.CurrentContext = config.Contexts[0].Name
		} else {
			config.CurrentContext = ""
		}
	}

	// Save the modified kubeconfig
	return SaveKubeconfig(config, kubeconfigPath)
}

// copyFile creates a copy of a file
func copyFile(src, dst string) error {
	// #nosec G304
	data, err := ioutil.ReadFile(src)
	if err != nil {
		return err
	}
	// #nosec G306
	return ioutil.WriteFile(dst, data, 0644)
}
