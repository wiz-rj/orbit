package providers

import (
	"os"
	"testing"
)

func TestNormalizeEndpoint(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"https://example.com", "example.com"},
		{"http://example.com", "example.com"},
		{"https://example.com/", "example.com"},
		{"http://example.com/", "example.com"},
		{"example.com", "example.com"},
		{"example.com/", "example.com"},
		{"https://cluster.example.com:6443", "cluster.example.com:6443"},
		{"http://cluster.example.com:8080/", "cluster.example.com:8080"},
	}

	for _, test := range tests {
		result := normalizeEndpoint(test.input)
		if result != test.expected {
			t.Errorf("normalizeEndpoint(%q) = %q, expected %q", test.input, result, test.expected)
		}
	}
}

func TestFindMatchingCluster(t *testing.T) {
	existingClusters := []ExistingCluster{
		{
			ContextName: "existing-context-1",
			ClusterName: "existing-cluster-1",
			Cert:        "cert-data-1",
			Server:      "https://cluster1.example.com",
		},
		{
			ContextName: "existing-context-2",
			ClusterName: "existing-cluster-2",
			Cert:        "cert-data-2",
			Server:      "https://cluster2.example.com",
		},
	}

	tests := []struct {
		name            string
		cluster         Cluster
		expectedMatch   bool
		expectedContext string
	}{
		{
			name: "match by certificate",
			cluster: Cluster{
				Name:        "test-cluster",
				Certificate: "cert-data-1",
			},
			expectedMatch:   true,
			expectedContext: "existing-context-1",
		},
		{
			name: "match by endpoint",
			cluster: Cluster{
				Name:     "test-cluster",
				Endpoint: "https://cluster2.example.com",
			},
			expectedMatch:   true,
			expectedContext: "existing-context-2",
		},
		{
			name: "match by context name",
			cluster: Cluster{
				Name:        "test-cluster",
				ContextName: "existing-context-1",
			},
			expectedMatch:   true,
			expectedContext: "existing-context-1",
		},
		{
			name: "no match",
			cluster: Cluster{
				Name:        "test-cluster",
				Certificate: "different-cert",
				Endpoint:    "https://different.example.com",
				ContextName: "different-context",
			},
			expectedMatch:   false,
			expectedContext: "",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			match := FindMatchingCluster(test.cluster, existingClusters)

			if test.expectedMatch {
				if match == nil {
					t.Errorf("Expected to find a match but got nil")
					return
				}
				if match.ContextName != test.expectedContext {
					t.Errorf("Expected context %q but got %q", test.expectedContext, match.ContextName)
				}
			} else {
				if match != nil {
					t.Errorf("Expected no match but got context %q", match.ContextName)
				}
			}
		})
	}
}

func TestLoadKubeconfig(t *testing.T) {
	// Create a temporary test kubeconfig file
	testConfig := `apiVersion: v1
kind: Config
current-context: test-context
clusters:
- name: test-cluster
  cluster:
    server: https://test.example.com
    certificate-authority-data: test-cert-data
contexts:
- name: test-context
  context:
    cluster: test-cluster
    user: test-user
users:
- name: test-user
  user:
    token: test-token`

	tmpFile, err := os.CreateTemp("", "test-kubeconfig-*.yaml")
	if err != nil {
		t.Fatalf("Failed to create temp file: %v", err)
	}
	defer os.Remove(tmpFile.Name())

	if _, err := tmpFile.WriteString(testConfig); err != nil {
		t.Fatalf("Failed to write test config: %v", err)
	}
	tmpFile.Close()

	// Test loading the kubeconfig
	config, err := LoadKubeconfig(tmpFile.Name())
	if err != nil {
		t.Fatalf("Failed to load kubeconfig: %v", err)
	}

	// Verify the loaded configuration
	if config.APIVersion != "v1" {
		t.Errorf("Expected APIVersion 'v1', got '%s'", config.APIVersion)
	}
	if config.Kind != "Config" {
		t.Errorf("Expected Kind 'Config', got '%s'", config.Kind)
	}
	if config.CurrentContext != "test-context" {
		t.Errorf("Expected CurrentContext 'test-context', got '%s'", config.CurrentContext)
	}
	if len(config.Clusters) != 1 {
		t.Errorf("Expected 1 cluster, got %d", len(config.Clusters))
	}
	if len(config.Contexts) != 1 {
		t.Errorf("Expected 1 context, got %d", len(config.Contexts))
	}
	if len(config.Users) != 1 {
		t.Errorf("Expected 1 user, got %d", len(config.Users))
	}
}
