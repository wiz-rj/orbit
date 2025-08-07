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
			Region:      "us-east-1",
			Status:      "RUNNING",
			Version:     "1.28.0",
			CreatedAt:   time.Now().AddDate(0, -2, -15), // 2.5 months ago
			ResourceID:  "arn:aws:eks:us-east-1:123456789012:cluster/production-eks-cluster",
			Endpoint:    "https://ABCDEF1234567890.gr7.us-east-1.eks.amazonaws.com",
			Certificate: "LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUMwekRDQmFRWURWUVFLRXpWc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgKQ0JBUURBZ0VBTUEwR0NTcUdTSWIzRFFFQkN3VUFNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTQpNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTURBd0N3WURWUVFLRXhKc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgDQkFUQU5CZ2txaGtpRzl3MEJBUUVGQUFPQmpRQXdnWWtDZ1lFQTJzYUJuSmtIMjVnWkh3b1pXeFo5M0NzNlZ0ekk1aG5LbUc3emE1OWpObUdmTk9PM0liT2hFT0Z0Ry9MQnd2QS8xSUNiS0VxMVBXZWRMa0FRinY2eC8wUWFMbmJ3NWNqeTl4NTI2Z2o5RZGhjTzVrM0w5YVpkT1h5Vg==",
			ContextName: "arn:aws:eks:us-east-1:123456789012:cluster/production-eks-cluster",
		},
		{
			Name:        "staging-eks-cluster",
			Provider:    "AWS EKS",
			Region:      "us-west-2",
			Status:      "RUNNING",
			Version:     "1.27.0",
			CreatedAt:   time.Now().AddDate(0, -1, -10), // 1.3 months ago
			ResourceID:  "arn:aws:eks:us-west-2:123456789012:cluster/staging-eks-cluster",
			Endpoint:    "https://GHIJKL0987654321.gr7.us-west-2.eks.amazonaws.com",
			Certificate: "LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUMwekRDQmFRWURWUVFLRXpWc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgKQ0JBUURBZ0VBTUEwR0NTcUdTSWIzRFFFQkN3VUFNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTQpNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTURBd0N3WURWUVFLRXhKc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgDQkFUQU5CZ2txaGtpRzl3MEJBUUVGQUFPQmpRQXdnWWtDZ1lFQTJzYUJuSmtIMjVnWkh3b1pXeFo5M0NzNlZ0ekk1aG5LbUc3emE1OWpObUdmTk9PM0liT2hFT0Z0Ry9MQnd2QS8xSUNiS0VxMVBXZWRMa0FRinY2eC8wUWFMbmJ3NWNqeTl4NTI2Z2o5RZGhjTzVrM0w5YVpkT1h5Vg==",
			ContextName: "arn:aws:eks:us-west-2:123456789012:cluster/staging-eks-cluster",
		},
		{
			Name:        "dev-eks-cluster",
			Provider:    "AWS EKS",
			Region:      "eu-west-1",
			Status:      "STOPPED",
			Version:     "1.26.0",
			CreatedAt:   time.Now().AddDate(0, -3, -5), // 3.2 months ago
			ResourceID:  "arn:aws:eks:eu-west-1:123456789012:cluster/dev-eks-cluster",
			Endpoint:    "https://MNOPQR5678901234.gr7.eu-west-1.eks.amazonaws.com",
			Certificate: "LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUMwekRDQmFRWURWUVFLRXpWc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgKQ0JBUURBZ0VBTUEwR0NTcUdTSWIzRFFFQkN3VUFNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTQpNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTURBd0N3WURWUVFLRXhKc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgDQkFUQU5CZ2txaGtpRzl3MEJBUUVGQUFPQmpRQXdnWWtDZ1lFQTJzYUJuSmtIMjVnWkh3b1pXeFo5M0NzNlZ0ekk1aG5LbUc3emE1OWpObUdmTk9PM0liT2hFT0Z0Ry9MQnd2QS8xSUNiS0VxMVBXZWRMa0FRinY2eC8wUWFMbmJ3NWNqeTl4NTI2Z2o5RZGhjTzVrM0w5YVpkT1h5Vg==",
			ContextName: "arn:aws:eks:eu-west-1:123456789012:cluster/dev-eks-cluster",
		},
		{
			Name:        "test-eks-cluster",
			Provider:    "AWS EKS",
			Region:      "ap-southeast-1",
			Status:      "ERROR",
			Version:     "1.25.0",
			CreatedAt:   time.Now().AddDate(0, -4, -20), // 4.7 months ago
			ResourceID:  "arn:aws:eks:ap-southeast-1:123456789012:cluster/test-eks-cluster",
			Endpoint:    "https://STUVWX1234567890.gr7.ap-southeast-1.eks.amazonaws.com",
			Certificate: "LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUMwekRDQmFRWURWUVFLRXpWc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgKQ0JBUURBZ0VBTUEwR0NTcUdTSWIzRFFFQkN3VUFNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTQpNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTURBd0N3WURWUVFLRXhKc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgDQkFUQU5CZ2txaGtpRzl3MEJBUUVGQUFPQmpRQXdnWWtDZ1lFQTJzYUJuSmtIMjVnWkh3b1pXeFo5M0NzNlZ0ekk1aG5LbUc3emE1OWpObUdmTk9PM0liT2hFT0Z0Ry9MQnd2QS8xSUNiS0VxMVBXZWRMa0FRinY2eC8wUWFMbmJ3NWNqeTl4NTI2Z2o5RZGhjTzVrM0w5YVpkT1h5Vg==",
			ContextName: "arn:aws:eks:ap-southeast-1:123456789012:cluster/test-eks-cluster",
		},

		// Google GKE Clusters
		{
			Name:        "production-gke-cluster",
			Provider:    "Google GKE",
			Region:      "us-central1",
			Status:      "RUNNING",
			Version:     "1.28.0-gke.1234567",
			CreatedAt:   time.Now().AddDate(0, -1, -25), // 1.8 months ago
			ResourceID:  "projects/my-project-123456/locations/us-central1/clusters/production-gke-cluster",
			Endpoint:    "35.184.123.456",
			Certificate: "LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUMwekRDQmFRWURWUVFLRXpWc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgKQ0JBUURBZ0VBTUEwR0NTcUdTSWIzRFFFQkN3VUFNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTQpNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTURBd0N3WURWUVFLRXhKc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgDQkFUQU5CZ2txaGtpRzl3MEJBUUVGQUFPQmpRQXdnWWtDZ1lFQTJzYUJuSmtIMjVnWkh3b1pXeFo5M0NzNlZ0ekk1aG5LbUc3emE1OWpObUdmTk9PM0liT2hFT0Z0Ry9MQnd2QS8xSUNiS0VxMVBXZWRMa0FRinY2eC8wUWFMbmJ3NWNqeTl4NTI2Z2o5RZGhjTzVrM0w5YVpkT1h5Vg==",
			ContextName: "gke_my-project-123456_us-central1_production-gke-cluster",
		},
		{
			Name:        "staging-gke-cluster",
			Provider:    "Google GKE",
			Region:      "us-east1",
			Status:      "RUNNING",
			Version:     "1.27.0-gke.9876543",
			CreatedAt:   time.Now().AddDate(0, -2, -12), // 2.4 months ago
			ResourceID:  "projects/my-project-123456/locations/us-east1/clusters/staging-gke-cluster",
			Endpoint:    "34.195.234.567",
			Certificate: "LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUMwekRDQmFRWURWUVFLRXpWc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgKQ0JBUURBZ0VBTUEwR0NTcUdTSWIzRFFFQkN3VUFNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTQpNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTURBd0N3WURWUVFLRXhKc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgDQkFUQU5CZ2txaGtpRzl3MEJBUUVGQUFPQmpRQXdnWWtDZ1lFQTJzYUJuSmtIMjVnWkh3b1pXeFo5M0NzNlZ0ekk1aG5LbUc3emE1OWpObUdmTk9PM0liT2hFT0Z0Ry9MQnd2QS8xSUNiS0VxMVBXZWRMa0FRinY2eC8wUWFMbmJ3NWNqeTl4NTI2Z2o5RZGhjTzVrM0w5YVpkT1h5Vg==",
			ContextName: "gke_my-project-123456_us-east1_staging-gke-cluster",
		},
		{
			Name:        "dev-gke-cluster",
			Provider:    "Google GKE",
			Region:      "europe-west1",
			Status:      "STOPPED",
			Version:     "1.26.0-gke.4567890",
			CreatedAt:   time.Now().AddDate(0, -3, -8), // 3.3 months ago
			ResourceID:  "projects/my-project-123456/locations/europe-west1/clusters/dev-gke-cluster",
			Endpoint:    "35.187.345.678",
			Certificate: "LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUMwekRDQmFRWURWUVFLRXpWc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgKQ0JBUURBZ0VBTUEwR0NTcUdTSWIzRFFFQkN3VUFNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTQpNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTURBd0N3WURWUVFLRXhKc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgDQkFUQU5CZ2txaGtpRzl3MEJBUUVGQUFPQmpRQXdnWWtDZ1lFQTJzYUJuSmtIMjVnWkh3b1pXeFo5M0NzNlZ0ekk1aG5LbUc3emE1OWpObUdmTk9PM0liT2hFT0Z0Ry9MQnd2QS8xSUNiS0VxMVBXZWRMa0FRinY2eC8wUWFMbmJ3NWNqeTl4NTI2Z2o5RZGhjTzVrM0w5YVpkT1h5Vg==",
			ContextName: "gke_my-project-123456_europe-west1_dev-gke-cluster",
		},

		// Azure AKS Clusters
		{
			Name:        "production-aks-cluster",
			Provider:    "Azure AKS",
			Region:      "eastus",
			Status:      "RUNNING",
			Version:     "1.28.0",
			CreatedAt:   time.Now().AddDate(0, -1, -18), // 1.6 months ago
			ResourceID:  "/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/production-rg/providers/Microsoft.ContainerService/managedClusters/production-aks-cluster",
			Endpoint:    "production-aks-cluster.hcp.eastus.azmk8s.io",
			Certificate: "LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUMwekRDQmFRWURWUVFLRXpWc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgKQ0JBUURBZ0VBTUEwR0NTcUdTSWIzRFFFQkN3VUFNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTQpNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTURBd0N3WURWUVFLRXhKc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgDQkFUQU5CZ2txaGtpRzl3MEJBUUVGQUFPQmpRQXdnWWtDZ1lFQTJzYUJuSmtIMjVnWkh3b1pXeFo5M0NzNlZ0ekk1aG5LbUc3emE1OWpObUdmTk9PM0liT2hFT0Z0Ry9MQnd2QS8xSUNiS0VxMVBXZWRMa0FRinY2eC8wUWFMbmJ3NWNqeTl4NTI2Z2o5RZGhjTzVrM0w5YVpkT1h5Vg==",
			ContextName: "production-aks-cluster",
		},
		{
			Name:        "staging-aks-cluster",
			Provider:    "Azure AKS",
			Region:      "westus2",
			Status:      "RUNNING",
			Version:     "1.27.0",
			CreatedAt:   time.Now().AddDate(0, -2, -5), // 2.2 months ago
			ResourceID:  "/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/staging-rg/providers/Microsoft.ContainerService/managedClusters/staging-aks-cluster",
			Endpoint:    "staging-aks-cluster.hcp.westus2.azmk8s.io",
			Certificate: "LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUMwekRDQmFRWURWUVFLRXpWc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgKQ0JBUURBZ0VBTUEwR0NTcUdTSWIzRFFFQkN3VUFNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTQpNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTURBd0N3WURWUVFLRXhKc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgDQkFUQU5CZ2txaGtpRzl3MEJBUUVGQUFPQmpRQXdnWWtDZ1lFQTJzYUJuSmtIMjVnWkh3b1pXeFo5M0NzNlZ0ekk1aG5LbUc3emE1OWpObUdmTk9PM0liT2hFT0Z0Ry9MQnd2QS8xSUNiS0VxMVBXZWRMa0FRinY2eC8wUWFMbmJ3NWNqeTl4NTI2Z2o5RZGhjTzVrM0w5YVpkT1h5Vg==",
			ContextName: "staging-aks-cluster",
		},
		{
			Name:        "dev-aks-cluster",
			Provider:    "Azure AKS",
			Region:      "northeurope",
			Status:      "STOPPED",
			Version:     "1.26.0",
			CreatedAt:   time.Now().AddDate(0, -4, -15), // 4.5 months ago
			ResourceID:  "/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/dev-rg/providers/Microsoft.ContainerService/managedClusters/dev-aks-cluster",
			Endpoint:    "dev-aks-cluster.hcp.northeurope.azmk8s.io",
			Certificate: "LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUMwekRDQmFRWURWUVFLRXpWc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgKQ0JBUURBZ0VBTUEwR0NTcUdTSWIzRFFFQkN3VUFNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTQpNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTURBd0N3WURWUVFLRXhKc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgDQkFUQU5CZ2txaGtpRzl3MEJBUUVGQUFPQmpRQXdnWWtDZ1lFQTJzYUJuSmtIMjVnWkh3b1pXeFo5M0NzNlZ0ekk1aG5LbUc3emE1OWpObUdmTk9PM0liT2hFT0Z0Ry9MQnd2QS8xSUNiS0VxMVBXZWRMa0FRinY2eC8wUWFMbmJ3NWNqeTl4NTI2Z2o5RZGhjTzVrM0w5YVpkT1h5Vg==",
			ContextName: "dev-aks-cluster",
		},
		{
			Name:        "test-aks-cluster",
			Provider:    "Azure AKS",
			Region:      "southcentralus",
			Status:      "ERROR",
			Version:     "1.25.0",
			CreatedAt:   time.Now().AddDate(0, -5, -3), // 5.1 months ago
			ResourceID:  "/subscriptions/12345678-1234-1234-1234-123456789012/resourceGroups/test-rg/providers/Microsoft.ContainerService/managedClusters/test-aks-cluster",
			Endpoint:    "test-aks-cluster.hcp.southcentralus.azmk8s.io",
			Certificate: "LS0tLS1CRUdJTiBDRVJUSUZJQ0FURS0tLS0tCk1JSUMwekRDQmFRWURWUVFLRXpWc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgKQ0JBUURBZ0VBTUEwR0NTcUdTSWIzRFFFQkN3VUFNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTQpNQjBHQTFVZEpRUVdNQlFHQ0NzR0FRVUJNTVFJQ0VqTURBd0N3WURWUVFLRXhKc2IzSnBkakVTTUJjR0ExVUVDaE1RUTIxd2NtbHVkR1Z6YVhKemFYTXgDQkFUQU5CZ2txaGtpRzl3MEJBUUVGQUFPQmpRQXdnWWtDZ1lFQTJzYUJuSmtIMjVnWkh3b1pXeFo5M0NzNlZ0ekk1aG5LbUc3emE1OWpObUdmTk9PM0liT2hFT0Z0Ry9MQnd2QS8xSUNiS0VxMVBXZWRMa0FRinY2eC8wUWFMbmJ3NWNqeTl4NTI2Z2o5RZGhjTzVrM0w5YVpkT1h5Vg==",
			ContextName: "test-aks-cluster",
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
