package providers

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"
)

type KubeConfig struct {
	Clusters []struct {
		Name    string `yaml:"name"`
		Cluster struct {
			CertificateAuthorityData string `yaml:"certificate-authority-data"`
		} `yaml:"cluster"`
	} `yaml:"clusters"`

	Contexts []struct {
		Name    string `yaml:"name"`
		Context struct {
			Cluster string `yaml:"cluster"`
		} `yaml:"context"`
	} `yaml:"contexts"`
}

type ContextCert struct {
	ContextName string `json:"contextName"`
	Cert        string `json:"cert"`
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

	data, err := ioutil.ReadFile(kubeconfigPath)
	if err != nil {
		return nil, err
	}

	var config KubeConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, err
	}

	clusterCACertMap := make(map[string]string)
	for _, cluster := range config.Clusters {
		clusterCACertMap[cluster.Name] = cluster.Cluster.CertificateAuthorityData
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
		})
	}

	return json.MarshalIndent(output, "", "  ")
}
