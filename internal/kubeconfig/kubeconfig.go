package kubeconfig

import (
	"fmt"
	"os"
	"path/filepath"

	"k8s.io/client-go/tools/clientcmd"
	"k8s.io/client-go/tools/clientcmd/api"
)

type KubeconfigManager struct {
	configPath string
	config     *api.Config
}

func NewKubeconfigManager() (*KubeconfigManager, error) {
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("failed to get home directory: %w", err)
	}

	configPath := filepath.Join(homeDir, ".kube", "config")
	
	// Load existing config or create new one
	config, err := clientcmd.LoadFromFile(configPath)
	if err != nil {
		if os.IsNotExist(err) {
			config = api.NewConfig()
		} else {
			return nil, fmt.Errorf("failed to load kubeconfig: %w", err)
		}
	}

	return &KubeconfigManager{
		configPath: configPath,
		config:     config,
	}, nil
}

func (k *KubeconfigManager) AddCluster(clusterName, endpoint, certificate string) error {
	// Add cluster
	if k.config.Clusters == nil {
		k.config.Clusters = make(map[string]*api.Cluster)
	}
	
	k.config.Clusters[clusterName] = &api.Cluster{
		Server:                   endpoint,
		CertificateAuthorityData: []byte(certificate),
	}

	// Add context
	if k.config.Contexts == nil {
		k.config.Contexts = make(map[string]*api.Context)
	}
	
	k.config.Contexts[clusterName] = &api.Context{
		Cluster:  clusterName,
		AuthInfo: clusterName,
	}

	// Add auth info (using client certificate or token)
	if k.config.AuthInfos == nil {
		k.config.AuthInfos = make(map[string]*api.AuthInfo)
	}
	
	k.config.AuthInfos[clusterName] = &api.AuthInfo{
		// This would be populated based on the authentication method
		// For now, we'll leave it empty and let kubectl handle auth
	}

	return k.Save()
}

func (k *KubeconfigManager) SetCurrentContext(contextName string) error {
	k.config.CurrentContext = contextName
	return k.Save()
}

func (k *KubeconfigManager) Save() error {
	// Ensure the directory exists
	configDir := filepath.Dir(k.configPath)
	if err := os.MkdirAll(configDir, 0755); err != nil {
		return fmt.Errorf("failed to create kubeconfig directory: %w", err)
	}

	// Write the config
	if err := clientcmd.WriteToFile(*k.config, k.configPath); err != nil {
		return fmt.Errorf("failed to write kubeconfig: %w", err)
	}

	return nil
}

func (k *KubeconfigManager) GetConfig() *api.Config {
	return k.config
} 