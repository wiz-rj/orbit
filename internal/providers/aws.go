package providers

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/eks"
	"github.com/aws/aws-sdk-go-v2/service/eks/types"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

type AWSProvider struct {
	client    *eks.Client
	stsClient *sts.Client
}

func NewAWSProvider() *AWSProvider {
	return &AWSProvider{}
}

func (p *AWSProvider) Name() string {
	return "AWS EKS"
}

func (p *AWSProvider) IsAvailable() bool {
	// Check for AWS credentials in standard locations
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return false
	}

	// Check for AWS credentials file
	credentialsPath := filepath.Join(homeDir, ".aws", "credentials")
	if _, err := os.Stat(credentialsPath); err == nil {
		return true
	}

	// Check for AWS config file
	configPath := filepath.Join(homeDir, ".aws", "config")
	if _, err := os.Stat(configPath); err == nil {
		return true
	}

	// Check for environment variables
	if os.Getenv("AWS_ACCESS_KEY_ID") != "" && os.Getenv("AWS_SECRET_ACCESS_KEY") != "" {
		return true
	}

	return false
}

func (p *AWSProvider) ValidateCredentials() error {
	if p.stsClient == nil {
		if err := p.initializeClients(); err != nil {
			return fmt.Errorf("failed to initialize AWS clients: %w", err)
		}
	}

	// Test credentials by calling GetCallerIdentity
	ctx := context.Background()
	_, err := p.stsClient.GetCallerIdentity(ctx, &sts.GetCallerIdentityInput{})
	if err != nil {
		return fmt.Errorf("AWS credentials validation failed: %w", err)
	}

	return nil
}

func (p *AWSProvider) ListClusters() ([]Cluster, error) {
	// Validate credentials first
	if err := p.ValidateCredentials(); err != nil {
		return nil, fmt.Errorf("AWS credentials not valid: %w", err)
	}

	if p.client == nil {
		if err := p.initializeClients(); err != nil {
			return nil, fmt.Errorf("failed to initialize AWS clients: %w", err)
		}
	}

	ctx := context.Background()
	var allClusters []Cluster

	// List clusters
	listOutput, err := p.client.ListClusters(ctx, &eks.ListClustersInput{})
	if err != nil {
		return nil, fmt.Errorf("failed to list EKS clusters: %w", err)
	}

	// Get details for each cluster
	for _, clusterName := range listOutput.Clusters {
		describeOutput, err := p.client.DescribeCluster(ctx, &eks.DescribeClusterInput{
			Name: aws.String(clusterName),
		})
		if err != nil {
			continue // Skip clusters we can't describe
		}

		cluster := p.convertToCluster(describeOutput.Cluster)
		allClusters = append(allClusters, cluster)
	}

	return allClusters, nil
}

func (p *AWSProvider) initializeClients() error {
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		return fmt.Errorf("failed to load AWS config: %w", err)
	}

	p.client = eks.NewFromConfig(cfg)
	p.stsClient = sts.NewFromConfig(cfg)
	return nil
}

func (p *AWSProvider) convertToCluster(cluster *types.Cluster) Cluster {
	createdAt := time.Now()
	if cluster.CreatedAt != nil {
		createdAt = *cluster.CreatedAt
	}

	return Cluster{
		Name:        aws.ToString(cluster.Name),
		Provider:    "AWS EKS",
		Region:      aws.ToString(cluster.Arn), // Extract region from ARN
		Status:      string(cluster.Status),
		Version:     aws.ToString(cluster.Version),
		CreatedAt:   createdAt,
		ResourceID:  aws.ToString(cluster.Arn),
		Endpoint:    aws.ToString(cluster.Endpoint),
		Certificate: aws.ToString(cluster.CertificateAuthority.Data),
		ContextName: fmt.Sprintf("%s-%s", "aws", aws.ToString(cluster.Name)),
	}
}
