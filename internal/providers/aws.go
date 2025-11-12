package providers

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/eks"
	"github.com/aws/aws-sdk-go-v2/service/eks/types"
	"github.com/aws/aws-sdk-go-v2/service/sts"
)

type AWSProvider struct {
	client         *eks.Client
	stsClient      *sts.Client
	regionOverride string
}

var validRegions = map[string]struct{}{
	"us-east-1":      {},
	"us-east-2":      {},
	"us-west-1":      {},
	"us-west-2":      {},
	"af-south-1":     {},
	"ap-east-1":      {},
	"ap-south-1":     {},
	"ap-south-2":     {},
	"ap-southeast-1": {},
	"ap-southeast-2": {},
	"ap-southeast-3": {},
	"ap-southeast-4": {},
	"ap-northeast-1": {},
	"ap-northeast-2": {},
	"ap-northeast-3": {},
	"ca-central-1":   {},
	"ca-west-1":      {},
	"eu-central-1":   {},
	"eu-central-2":   {},
	"eu-west-1":      {},
	"eu-west-2":      {},
	"eu-west-3":      {},
	"eu-north-1":     {},
	"eu-south-1":     {},
	"eu-south-2":     {},
	"il-central-1":   {},
	"me-south-1":     {},
	"me-central-1":   {},
	"sa-east-1":      {},
	"us-gov-east-1":  {},
	"us-gov-west-1":  {},
	"cn-north-1":     {},
	"cn-northwest-1": {},
}

func IsValidRegion(region string) bool {
	_, ok := validRegions[region]
	return ok
}

func NewAWSProvider(regionOverride string) *AWSProvider {
	return &AWSProvider{regionOverride: regionOverride}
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
	// validate credentials first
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

	// Get the current region for display
	region := p.getCurrentRegion()
	fmt.Printf("🔍 Checking AWS EKS clusters in region: %s\n", region)

	// List clusters
	listOutput, err := p.client.ListClusters(ctx, &eks.ListClustersInput{})
	if err != nil {
		return nil, fmt.Errorf("failed to list EKS clusters: %w", err)
	}

	// Get details for each cluster in parallel
	var wg sync.WaitGroup
	var mu sync.Mutex

	// Channel to collect results from each cluster detail call
	type clusterResult struct {
		clusterName string
		cluster     Cluster
		err         error
	}

	results := make(chan clusterResult, len(listOutput.Clusters))

	// Launch goroutines for each cluster detail call
	for _, clusterName := range listOutput.Clusters {
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			describeOutput, err := p.client.DescribeCluster(ctx, &eks.DescribeClusterInput{
				Name: aws.String(name),
			})
			if err != nil {
				results <- clusterResult{clusterName: name, err: err}
				return
			}

			cluster := p.convertToCluster(describeOutput.Cluster)
			results <- clusterResult{clusterName: name, cluster: cluster, err: nil}
		}(clusterName)
	}

	// Close results channel when all goroutines complete
	go func() {
		wg.Wait()
		close(results)
	}()

	// Collect results
	for result := range results {
		if result.err != nil {
			// Skip clusters we can't describe
			continue
		}

		mu.Lock()
		allClusters = append(allClusters, result.cluster)
		mu.Unlock()
	}

	return allClusters, nil
}

func (p *AWSProvider) getCurrentRegion() string {
	// Try to get region from environment or config, default to us-east-1
	region := p.regionOverride

	if region != "" && !IsValidRegion(region) {
		region = ""
	}

	if region == "" {
		region = os.Getenv("AWS_DEFAULT_REGION")
	}
	if region == "" {
		region = os.Getenv("AWS_REGION")
	}
	if region == "" {
		region = "us-east-1" // Default region
	}

	return region
}

func (p *AWSProvider) initializeClients() error {
	// Try to get region from environment or config, default to us-east-1
	region := p.getCurrentRegion()

	cfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion(region),
	)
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

	// Extract region from ARN
	region := "unknown"
	if cluster.Arn != nil {
		arn := aws.ToString(cluster.Arn)
		// ARN format: arn:aws:eks:region:account:cluster/name
		parts := strings.Split(arn, ":")
		if len(parts) >= 4 {
			region = parts[3]
		}
	}

	// Determine if cluster has public access
	isPublic := false
	if cluster.ResourcesVpcConfig != nil {
		isPublic = cluster.ResourcesVpcConfig.EndpointPublicAccess
	}

	return Cluster{
		Name:        aws.ToString(cluster.Name),
		Provider:    "AWS EKS",
		Region:      region,
		Status:      string(cluster.Status),
		Version:     aws.ToString(cluster.Version),
		CreatedAt:   createdAt,
		ResourceID:  aws.ToString(cluster.Arn),
		IsPublic:    isPublic,
		Endpoint:    aws.ToString(cluster.Endpoint),
		Certificate: aws.ToString(cluster.CertificateAuthority.Data),
		ContextName: fmt.Sprintf("%s-%s", "aws", aws.ToString(cluster.Name)),
	}
}

//god this was so much easier than gcp/azure lol

func (p *AWSProvider) GenerateKubeconfig(clusterName, region string, kubeconfigPath string) error {
	//  aws cli to update kubeconfig

	if kubeconfigPath != "" {
		cmd := exec.Command("aws", "eks", "update-kubeconfig",
			"--region", region,
			"--name", clusterName,
			"--kubeconfig", kubeconfigPath)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to update kubeconfig for cluster %s: %w", clusterName, err)
		}
	} else {
		cmd := exec.Command("aws", "eks", "update-kubeconfig",
			"--region", region,
			"--name", clusterName)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("failed to update kubeconfig for cluster %s: %w", clusterName, err)
		}
	}

	return nil
}
