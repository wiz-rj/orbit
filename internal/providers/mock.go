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
	// Return sample clusters for demonstration across all providers
	return []Cluster{
		// AWS EKS Clusters
		{
			Name:        "production-eks-cluster",
			Provider:    "AWS EKS",
			Region:      "andromeda-1",
			Status:      "RUNNING",
			Version:     "1.28.0",
			CreatedAt:   time.Now().AddDate(0, -2, -15),
			ResourceID:  "arn:aws:eks:andromeda-1:123456789012:cluster/production-eks-cluster",
			Endpoint:    "https://ABCDEF1234567890.gr7.andromeda-1.eks.amazonaws.com",
			Certificate: "UENlcnRpZmljYXRlQmFzZTY0LVBST0QtMDE=",
			ContextName: "arn:aws:eks:andromeda-1:123456789012:cluster/production-eks-cluster",
		},
		{
			Name:        "staging-eks-cluster",
			Provider:    "AWS EKS",
			Region:      "orion-2",
			Status:      "RUNNING",
			Version:     "1.27.0",
			CreatedAt:   time.Now().AddDate(0, -1, -10),
			ResourceID:  "arn:aws:eks:orion-2:123456789012:cluster/staging-eks-cluster",
			Endpoint:    "https://GHIJKL0987654321.gr7.orion-2.eks.amazonaws.com",
			Certificate: "UENlcnRpZmljYXRlQmFzZTY0LVNUQ0ctMDI=",
			ContextName: "arn:aws:eks:orion-2:123456789012:cluster/staging-eks-cluster",
		},
		{
			Name:        "dev-eks-cluster",
			Provider:    "AWS EKS",
			Region:      "pegasus-1",
			Status:      "STOPPED",
			Version:     "1.26.0",
			CreatedAt:   time.Now().AddDate(0, -3, -5),
			ResourceID:  "arn:aws:eks:pegasus-1:123456789012:cluster/dev-eks-cluster",
			Endpoint:    "https://MNOPQR5678901234.gr7.pegasus-1.eks.amazonaws.com",
			Certificate: "UENlcnRpZmljYXRlQmFzZTY0LURFVi0wMw==",
			ContextName: "arn:aws:eks:pegasus-1:123456789012:cluster/dev-eks-cluster",
		},
		{
			Name:        "test-eks-cluster",
			Provider:    "AWS EKS",
			Region:      "centauri-1",
			Status:      "ERROR",
			Version:     "1.25.0",
			CreatedAt:   time.Now().AddDate(0, -4, -20),
			ResourceID:  "arn:aws:eks:centauri-1:123456789012:cluster/test-eks-cluster",
			Endpoint:    "https://STUVWX1234567890.gr7.centauri-1.eks.amazonaws.com",
			Certificate: "UENlcnRpZmljYXRlQmFzZTY0LVRFU1QtMDQ=",
			ContextName: "arn:aws:eks:centauri-1:123456789012:cluster/test-eks-cluster",
		},
		{
			Name:        "production-gke-cluster",
			Provider:    "Google GKE",
			Region:      "nova-central1",
			Status:      "RUNNING",
			Version:     "1.28.0-gke.1234567",
			CreatedAt:   time.Now().AddDate(0, -1, -25),
			ResourceID:  "projects/my-project-123456/locations/nova-central1/clusters/production-gke-cluster",
			Endpoint:    "35.184.123.456",
			Certificate: "UENlcnRpZmljYXRlQmFzZTY0LUdLRS1QUk9E",
			ContextName: "gke_my-project-123456_nova-central1_production-gke-cluster",
		},
		{
			Name:        "staging-gke-cluster",
			Provider:    "Google GKE",
			Region:      "andromeda-east1",
			Status:      "RUNNING",
			Version:     "1.27.0-gke.9876543",
			CreatedAt:   time.Now().AddDate(0, -2, -12),
			ResourceID:  "projects/my-project-123456/locations/andromeda-east1/clusters/staging-gke-cluster",
			Endpoint:    "34.195.234.567",
			Certificate: "UENlcnRpZmljYXRlQmFzZTY0LUdLRS1TVEctMDY=",
			ContextName: "gke_my-project-123456_andromeda-east1_staging-gke-cluster",
		},
		{
			Name:        "dev-gke-cluster",
			Provider:    "Google GKE",
			Region:      "pegasus-west1",
			Status:      "STOPPED",
			Version:     "1.26.0-gke.4567890",
			CreatedAt:   time.Now().AddDate(0, -3, -8),
			ResourceID:  "projects/my-project-123456/locations/pegasus-west1/clusters/dev-gke-cluster",
			Endpoint:    "35.187.345.678",
			Certificate: "UENlcnRpZmljYXRlQmFzZTY0LUdLRS1ERVYtMDc=",
			ContextName: "gke_my-project-123456_pegasus-west1_dev-gke-cluster",
		},
		{
			Name:        "production-aks-cluster",
			Provider:    "Azure AKS",
			Region:      "andromedaeast",
			Status:      "RUNNING",
			Version:     "1.28.0",
			CreatedAt:   time.Now().AddDate(0, -1, -18),
			ResourceID:  "/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/production-rg/providers/Microsoft.ContainerService/managedClusters/production-aks-cluster",
			Endpoint:    "production-aks-cluster.hcp.andromedaeast.azmk8s.io",
			Certificate: "UENlcnRpZmljYXRlQmFzZTY0LUFLUy1QUk9E",
			ContextName: "production-aks-cluster",
		},
		{
			Name:        "staging-aks-cluster",
			Provider:    "Azure AKS",
			Region:      "orionwest2",
			Status:      "RUNNING",
			Version:     "1.27.0",
			CreatedAt:   time.Now().AddDate(0, -2, -5),
			ResourceID:  "/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/staging-rg/providers/Microsoft.ContainerService/managedClusters/staging-aks-cluster",
			Endpoint:    "staging-aks-cluster.hcp.orionwest2.azmk8s.io",
			Certificate: "UENlcnRpZmljYXRlQmFzZTY0LUFLUy1TVEctMDk=",
			ContextName: "staging-aks-cluster",
		},
		{
			Name:        "dev-aks-cluster",
			Provider:    "Azure AKS",
			Region:      "pegasusnorth",
			Status:      "STOPPED",
			Version:     "1.26.0",
			CreatedAt:   time.Now().AddDate(0, -4, -15),
			ResourceID:  "/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/dev-rg/providers/Microsoft.ContainerService/managedClusters/dev-aks-cluster",
			Endpoint:    "dev-aks-cluster.hcp.pegasusnorth.azmk8s.io",
			Certificate: "UENlcnRpZmljYXRlQmFzZTY0LUFLUy1ERVYtMTA=",
			ContextName: "dev-aks-cluster",
		},
		{
			Name:        "test-aks-cluster",
			Provider:    "Azure AKS",
			Region:      "centaurisouth",
			Status:      "ERROR",
			Version:     "1.25.0",
			CreatedAt:   time.Now().AddDate(0, -5, -3),
			ResourceID:  "/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/test-rg/providers/Microsoft.ContainerService/managedClusters/test-aks-cluster",
			Endpoint:    "test-aks-cluster.hcp.centaurisouth.azmk8s.io",
			Certificate: "UENlcnRpZmljYXRlQmFzZTY0LUFLUy1URVNULTEy",
			ContextName: "test-aks-cluster",
		},
		{
			Name:        "staging-oke-cluster",
			Provider:    "Oracle OKE",
			Region:      "orionwest2",
			Status:      "RUNNING",
			Version:     "1.27.0",
			CreatedAt:   time.Now().AddDate(0, -2, -5),
			ResourceID:  "ocid1.cluster.oc1.orionwest2.aaaaaaaahz54zceo5u3ht7d7jqdpifjz6p4y3mup4g3d5u7o7fjv6n5wq7pq",
			Endpoint:    "staging-oke-cluster.hcp.orionwest2.azmk8s.io",
			Certificate: "OCI-managed",
			Project:     "compartment-123456",
			ContextName: "oci-staging-oke-cluster",
		},
		{
			Name:        "dev-oke-cluster",
			Provider:    "Oracle OKE",
			Region:      "pegasusnorth",
			Status:      "STOPPED",
			Version:     "1.26.0",
			CreatedAt:   time.Now().AddDate(0, -3, -15),
			ResourceID:  "ocid1.cluster.oc1.pegasusnorth.aaaaaaaahz54zceo5u3ht7d7jqdpifjz6p4y3mup4g3d5u7o7fjv6n5wq7pq",
			Endpoint:    "dev-oke-cluster.hcp.pegasusnorth.azmk8s.io",
			Certificate: "OCI-managed",
			Project:     "compartment-123456",
			ContextName: "oci-dev-oke-cluster",
		},
		{
			Name:        "test-oke-cluster",
			Provider:    "Oracle OKE",
			Region:      "centaurisouth",
			Status:      "ERROR",
			Version:     "1.25.0",
			CreatedAt:   time.Now().AddDate(0, -1, -3),
			ResourceID:  "ocid1.cluster.oc1.centaurisouth.aaaaaaaahz54zceo5u3ht7d7jqdpifjz6p4y33mp4g3d5u7o7fjv6n5wq7pq",
			Endpoint:    "test-oke-cluster.hcp.centaurisouth.azmk8s.io",
			Certificate: "OCI-managed",
			Project:     "compartment-123456",
			ContextName: "oci-test-oke-cluster",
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
