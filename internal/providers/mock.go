package providers

import (
	"time"
)

// MockProvider provides sample cluster data for testing
type MockProvider struct {
	enabled bool
}

func NewMockProvider() *MockProvider {
	return &MockProvider{enabled: true}
}

func (p *MockProvider) Name() string {
	return "Mock Provider"
}

func (p *MockProvider) IsAvailable() bool {
	return p.enabled
}

func (p *MockProvider) ValidateCredentials() error {
	// Mock provider always validates successfully
	return nil
}

func (p *MockProvider) ListClusters() ([]Cluster, error) {
	// Return sample clusters for demonstration
	return []Cluster{
		{
			Name:        "demo-cluster-1",
			Provider:    "Mock Provider",
			Region:      "us-west-2",
			Status:      "RUNNING",
			Version:     "1.24.0",
			CreatedAt:   time.Now().AddDate(0, -1, 0), // 1 month ago
			ResourceID:  "mock-resource-1",
			Endpoint:    "https://demo-cluster-1.example.com",
			Certificate: "mock-certificate-1",
			ContextName: "mock-demo-cluster-1",
		},
		{
			Name:        "demo-cluster-2",
			Provider:    "Mock Provider",
			Region:      "us-east-1",
			Status:      "RUNNING",
			Version:     "1.25.0",
			CreatedAt:   time.Now().AddDate(0, -2, 0), // 2 months ago
			ResourceID:  "mock-resource-2",
			Endpoint:    "https://demo-cluster-2.example.com",
			Certificate: "mock-certificate-2",
			ContextName: "mock-demo-cluster-2",
		},
		{
			Name:        "demo-cluster-3",
			Provider:    "Mock Provider",
			Region:      "eu-west-1",
			Status:      "STOPPED",
			Version:     "1.23.0",
			CreatedAt:   time.Now().AddDate(0, -3, 0), // 3 months ago
			ResourceID:  "mock-resource-3",
			Endpoint:    "https://demo-cluster-3.example.com",
			Certificate: "mock-certificate-3",
			ContextName: "mock-demo-cluster-3",
		},
	}, nil
}

// EnableMockProvider enables the mock provider for testing
func EnableMockProvider() {
	// This function can be called to enable mock data for testing
}

// DisableMockProvider disables the mock provider
func (p *MockProvider) DisableMockProvider() {
	p.enabled = false
}
