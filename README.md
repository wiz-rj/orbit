# 🛰️ Orbit - Kubernetes Cluster Manager

🚀 **Orbit** is a powerful CLI tool that helps you discover and manage Kubernetes clusters across multiple cloud providers with an interactive terminal-based GUI. Think of it as a "K9s for cluster discovery" - it automatically finds all your clusters across AWS EKS, Google GKE, and Azure AKS, then lets you pick which ones to add to your kubeconfig.

![orbit](https://rmjj.co.uk/cv/images/orbit1.png)

## What Orbit Does

Orbit solves a common problem: you have Kubernetes clusters scattered across different cloud providers, and you want to easily access them all from your local machine. Instead of manually running `aws eks update-kubeconfig`, `gcloud container clusters get-credentials`, or `az aks get-credentials` for each cluster, Orbit does the heavy lifting for you.

## Why Orbit?

noun
1.
the curved path of a celestial object or spacecraft round a star, planet, or moon, especially a periodic elliptical revolution.

Think of it as managing all your floating clusters in the cloud :) 

### Key Features

- **🔍 Multi-Cloud Discovery**: Automatically finds clusters across AWS EKS, Google GKE, and Azure AKS
- **🔐 Smart Credential Detection**: Uses your existing cloud credentials (no extra setup needed!)
- **📝 Changes Summary**: Similar to Terraform, Orbit will display the changes you wish to make before you make them.
- **🔗 Kubeconfig Integration**: Seamlessly adds selected clusters to your local kubeconfig via CSP CLI tools
- **🔒 Smart Matching**: Recognizes clusters you've already added and won't duplicate them
- **🎮 Context Management**: Optionally switch to your selected cluster automatically

![orbit](https://rmjj.co.uk/cv/images/orbit3.png)

## Quick Start

### Prerequisites

You'll need:
- **Go 1.21+** (for building from source)
- **Cloud credentials** for at least one provider (see setup below)

### Installation

1. **Clone and build**:
   ```bash
   git clone https://gitlab.com/RMJx1/orbit.git
   cd orbit
   make build
   ```
   OR you can install via make install locally to your bin path.
   ```bash
   git clone https://gitlab.com/RMJx1/orbit.git
   cd orbit
   make install
   ```


2. **Run Orbit**:
   ```bash
   ./bin/orbit
   ```
   OR if installed
   ```bash
   orbit
   ```

That's it! Orbit will automatically detect your cloud credentials and start discovering clusters.

### Cloud Provider Setup

Orbit works with your existing cloud credentials - no additional setup required!

#### AWS EKS
**Recommended (Most Secure):** IAM roles or environment variables
- **IAM roles** (if running on EC2) - No credentials stored locally
- **Environment variables** (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, etc.) - For CI/CD and automation

**Fallback:** Local credential files
- `~/.aws/credentials` and `~/.aws/config` - Less secure, not recommended for production

**Required IAM Permissions:**
- `eks:ListClusters` - List EKS clusters in regions
- `eks:DescribeCluster` - Get cluster details (endpoint, certificate, etc.)
- `sts:GetCallerIdentity` - Validate credentials

**API Requirements:**
- EKS API enabled in AWS regions where clusters exist

- https://docs.aws.amazon.com/IAM/latest/UserGuide/id_users_create.html

#### Google GKE
**Recommended (Most Secure):** Service Account with Application Default Credentials
- **Service Account Key** via `GOOGLE_APPLICATION_CREDENTIALS` environment variable - Most secure for automation
- **Service Account Key** at `~/.config/gcloud/service-account-key.json` - Secure for local development
- **Application Default Credentials** at `~/.config/gcloud/application_default_credentials.json` - Good for development

**Fallback:** User credentials (less secure)
- `gcloud auth login` - Interactive user authentication, not recommended for automation
- Default service account (if running on GCP) - Automatic but limited scope

**Setup for Service Account (Recommended):**
```bash
# Download service account key from GCP Console
export GOOGLE_APPLICATION_CREDENTIALS="/path/to/service-account-key.json"
```

- https://cloud.google.com/iam/docs/service-accounts-create

**GCP Project Discovery Options:**
- **Default Mode** (fast): Discovers clusters in your current gcloud project only
- **Enhanced Mode** (`orbit -r`): Discovers clusters across all accessible GCP projects

| Mode | Projects Scanned | API Calls | Speed | Permissions Required |
|------|------------------|-----------|-------|---------------------|
| **Default** | 1 (current) | ~16 | **Very Fast** | `container.clusters.list`, `oauth2.userinfo.email` |
| **Enhanced** (`-r`) | All accessible | ~80+ | Slower | Default + `cloudresourcemanager.projects.list` |

**Performance Notes:**
- **Default Mode**: Optimized for speed - uses environment variables when available, minimal API calls
- **Enhanced Mode**: Comprehensive discovery but requires additional permissions and API calls

**Usage Examples:**
```bash
orbit                    # Fast: Uses current gcloud project only
orbit -r                 # Enhanced: Discovers all accessible GCP projects
orbit --use-resource-manager  # Same as above
```

**How Default Projects Work with Service Accounts:**
- **Service Account Key**: Uses the project ID from the service account key file
- **gcloud configured**: Uses the project set via `gcloud config set project`
- **No configuration**: Falls back to "default" project

#### Azure AKS
**Recommended (Most Secure):** Managed Identity or Service Principal
- **Managed Identity** - Automatically provided when running on Azure resources (VMs, AKS nodes) - Most secure, no secrets stored
- **Service Principal** via environment variables (`AZURE_CLIENT_ID`, `AZURE_CLIENT_SECRET`, `AZURE_TENANT_ID`) - Secure for CI/CD

- https://learn.microsoft.com/en-us/cli/azure/azure-cli-sp-tutorial-1?view=azure-cli-latest&tabs=bash

**Fallback:** User credentials (less secure)
- `~/.azure/` from `az login` - Interactive user authentication, not recommended for production

**Required Azure Permissions:**
- `Microsoft.Resources/subscriptions/read` - List accessible subscriptions
- `Microsoft.ContainerService/managedClusters/read` - List AKS clusters
- `Microsoft.ContainerService/managedClusters/listClusterUserCredential/action` - Get cluster credentials

**API Requirements:**
- Azure Resource Manager API enabled
- Container Service API enabled in subscriptions

**Cluster Matching Strategy:**
- **Primary**: Endpoint matching (FQDN comparison) - Very reliable for Azure AKS
- **Secondary**: Context name matching
- **Fallback**: Cluster name matching
- **Note**: CA certificate matching is not implemented for Azure due to API limitations (requires expensive `GetAccessProfile` calls per cluster)

**Setup for Service Principal (Recommended):**
```bash
export AZURE_CLIENT_ID="your-client-id"
export AZURE_CLIENT_SECRET="your-client-secret"
export AZURE_TENANT_ID="your-tenant-id"
```

### Permission Requirements Summary

| Provider | Required Permissions | API Requirements | Discovery Scope | Cluster Matching |
|----------|---------------------|------------------|-----------------|------------------|
| **AWS EKS** | `eks:ListClusters`, `eks:DescribeCluster`, `sts:GetCallerIdentity` | EKS API enabled | All regions in account | CA Certificate (primary) |
| **Google GKE** | `container.clusters.list`, `oauth2.userinfo.email` | Kubernetes Engine API | Current project (default) or all projects (`-r`) | CA Certificate (primary) |
| **Google GKE** (`-r` flag) | Above + `cloudresourcemanager.projects.list` | Above + Resource Manager API | All accessible projects | CA Certificate (primary) |
| **Azure AKS** | `Microsoft.Resources/subscriptions/read`, `Microsoft.ContainerService/managedClusters/read`, `Microsoft.ContainerService/managedClusters/listClusterUserCredential/action` | Resource Manager + Container Service APIs | All accessible subscriptions | **Endpoint (primary)** - CA certs require expensive API calls |

## Technical Notes



### Cluster Matching Strategies

Orbit uses different strategies to match discovered clusters with existing kubeconfig entries:

**AWS EKS & Google GKE:**
- **Primary**: CA Certificate matching (most reliable)
- **Secondary**: Server endpoint matching
- **Fallback**: Context name matching

**Azure AKS:**
- **Primary**: Endpoint matching (FQDN comparison) - Very reliable due to unique Azure FQDNs
- **Secondary**: Context name matching
- **Fallback**: Cluster name matching
- **Note**: CA certificate matching is not implemented for Azure due to API cost considerations

**Why Azure Uses Endpoint Matching:**
Azure AKS CA certificates require an additional `GetAccessProfile` API call per cluster, which:
- Increases API costs significantly
- Slows down cluster discovery
- Provides minimal benefit since Azure FQDNs are unique and stable

The endpoint matching strategy provides excellent reliability for Azure AKS clusters while maintaining performance and cost efficiency.

## How to Use Orbit

### Basic Usage

Orbit will:

1. **Detect your credentials** from standard locations
2. **Discover clusters** across all your cloud providers
3. **Show an interactive interface** with all your clusters
4. **Let you select** which clusters to add to kubeconfig
5. **Add the clusters** and optionally set one as current context

### Command Line Options

```bash
orbit                           # Basic usage with default settings (interactive mode)
orbit --debug                   # Enable debug logging
orbit -k ~/.kube/config        # Use custom kubeconfig path
orbit -r                        # Enhanced GCP discovery (all projects)
orbit --use-resource-manager    # Same as -r flag
orbit --mock                    # Enable mock mode for testing
orbit version                   # Show version information

# Quick Operations (bypass interactive UI)
orbit --aws-add my-cluster      # Quick add AWS EKS cluster to kubeconfig
orbit --aws-switch my-cluster   # Quick switch to AWS EKS cluster context
orbit --gcp-add my-cluster      # Quick add Google GKE cluster to kubeconfig
orbit --gcp-switch my-cluster   # Quick switch to Google GKE cluster context
orbit --aks-add my-cluster      # Quick add Azure AKS cluster to kubeconfig
orbit --aks-switch my-cluster   # Quick switch to Azure AKS cluster context
```

**GCP Discovery Modes:**
- **Default**: Fast discovery of clusters in current gcloud project
- **Enhanced** (`-r`): Comprehensive discovery across all accessible GCP projects (requires additional permissions)

### Interactive Interface

The interface is intuitive and keyboard-driven:

- **↑/↓**: Navigate through clusters
- **Space/Enter**: Select/deselect clusters
- **←/→**: Switch between cloud provider tabs (AWS/GCP/Azure)
- **O**: Toggle detailed cluster information
- **U**: Unlock/lock pre-selected clusters
- **/**: Filter clusters by name
- **Ctrl+C**: Quit

### Visual Indicators

![](https://rmjj.co.uk/cv/images/orbit3.png)

The interface uses clear visual cues:
- **✓**: Selected cluster
- **🟢**: Running/Active cluster
- **🟡**: Stopping cluster
- **🔴**: Stopped cluster
- **⚠️**: Error/unknown state
- **🔒**: Locked cluster (can't be deselected)
- **🔓**: Unlocked cluster (can be deselected)
- **🔵**: Current kubectl context

![](https://rmjj.co.uk/cv/images/orbit7.png)

### Cluster Information

![](https://rmjj.co.uk/cv/images/orbit6.png)

Each cluster shows:
- **Name and provider** 
- **Region and version**
- **Status** (running, stopped, error, etc.)
- **Resource ID** (compact format for Azure, O will display full)
- **Kubeconfig status** (new, existing, current context)

### Planned Changes

Orbit displays Terraform style outputs in order to provide clarity over changes on cluster and allows user to confirm or deny changes with 'y/N'.

![](https://rmjj.co.uk/cv/images/orbit4.png)

#### Changes Made

```bash
📋 Kubeconfig Summary:
   🗑️  1 initially selected clusters will be removed (deselected)
   ℹ️  1 external clusters will be preserved (not managed by Orbit):
      ℹ️  arn:aws:eks:mars-north-1:000000000000:cluster/RJ-Cluster
   📍 9 clusters were initially pre-selected
         AWS EKS:
           production-eks-cluster
           staging-eks-cluster
           dev-eks-cluster
           test-eks-cluster
         Google GKE:
           production-gke-cluster
           staging-gke-cluster
           dev-gke-cluster
         Azure AKS:
           production-aks-cluster
           staging-aks-cluster


📋 Changes to Kubeconfig:
   This plan will make the following changes to your kubeconfig:
   🗑️  1 clusters will be removed:
      - staging-eks-cluster

Do you want to apply this plan? (y/N): 
```

#### No Changes Made

```bash
📋 Kubeconfig Summary:
   ℹ️  1 external clusters will be preserved (not managed by Orbit):
      ℹ️  arn:aws:eks:mars-north-1:000000000000:cluster/RJ-Cluster
   📍 9 clusters were initially pre-selected
         AWS EKS:
           production-eks-cluster
           staging-eks-cluster
           dev-eks-cluster
           test-eks-cluster
         Google GKE:
           production-gke-cluster
           staging-gke-cluster
           dev-gke-cluster
         Azure AKS:
           production-aks-cluster
           staging-aks-cluster


📋 Changes to Kubeconfig:
   This plan will make the following changes to your kubeconfig:
   ✨ No changes needed

ℹ️  No current context was explicitly set. Your kubectl context remains unchanged.

🪐 Done! Your clusters have been processed.
```

## Advanced Features

### Quick Operations

Orbit now supports quick cluster operations that bypass the interactive UI for faster workflows:

**Quick Add Operations:**
- `orbit --eks-add cluster-name` - Add AWS EKS cluster to kubeconfig
- `orbit --gke-add cluster-name` - Add Google GKE cluster to kubeconfig  
- `orbit --aks-add cluster-name` - Add Azure AKS cluster to kubeconfig

**Quick Switch Operations:**
- `orbit --eks-switch cluster-name` - Switch to AWS EKS cluster context
- `orbit --gke-switch cluster-name` - Switch to Google GKE cluster context
- `orbit --aks-switch cluster-name` - Switch to Azure AKS cluster context

These operations automatically:
- Detect and validate cloud credentials
- Find the specified cluster
- Add it to kubeconfig if not already present
- Switch to the cluster context (for switch operations)
- Provide clear feedback on success/failure

Perfect for quick cluster access!

### Smart Kubeconfig Matching

Orbit is smart about your existing kubeconfig:
- **Recognizes existing clusters** by matching CA certificates
- **Pre-selects existing clusters** so you know they're already configured
- **Locks existing clusters** to prevent accidental removal
- **Never touches external clusters** (ones you didn't add via Orbit)

### Multi-Cluster Selection

When you select multiple clusters:
- **All selected clusters** are added to your kubeconfig
- **One cluster** can be set as the current context
- **Context selection prompt** appears if you select multiple clusters

### Cluster Locking

Pre-selected clusters (existing in kubeconfig) are locked by default:
- **Press 'U'** to unlock a cluster and allow deselection
- **Press 'U' again** to re-lock it
- **Unlocked clusters** can be removed from kubeconfig if deselected

### Testing with Mock Data

Want to try Orbit without real credentials?

```bash
orbit --mock
```

#### Sample Kubeconfig File

I have also included a sample kubeconfig file which mocks the mock provider's cluster's information, this means you can test removal and change of context for the mock data (add does not work as it uses actual CSP commands which fail).

To use this simply run:

```bash
orbit --mock -k sample-kubeconfig
```

This runs with sample data so you can explore the interface.

## Troubleshooting

### Common Issues

**"No cloud credentials detected"**
- Make sure you have credentials configured for at least one provider
- Try running `aws configure`, `gcloud auth login`, or `az login`

**"Validation failed"**
- Check that your credentials are valid and have the right permissions
- For AWS: try `aws sts get-caller-identity`
- For GCP: try `gcloud auth list`
- For Azure: try `az account show`

**"No clusters found"**
- Verify you have clusters in your cloud accounts
- Check that your credentials have permission to list clusters
- Some regions might not have clusters - Orbit checks all regions

### Debug Mode

Run with debug output to see what's happening:

```bash
orbit --debug
```

This shows detailed logs about credential detection, cluster discovery, and kubeconfig operations.

## Development

### Building from Source

```bash
git clone https://gitlab.com/RMJx1/orbit.git
cd orbit
make deps
make build
```

### Install from Source

```bash
git clone https://gitlab.com/RMJx1/orbit.git
cd orbit
make deps
make install
```

### Project Structure

```
orbit/
├── cmd/                    # CLI commands
├── internal/
│   ├── orbit/             # Main application logic
│   ├── providers/         # Cloud provider implementations
│   ├── ui/                # Interactive terminal UI
├── main.go                # Entry point
└── Makefile               # Build tasks
```

### Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is open source. See the LICENSE file for details.

---

**Happy clustering! 🚀**

If you find Orbit useful, consider giving it a star or even contributing to the project!

Follow me on [LinkedIn](https://www.linkedin.com/in/ryanjohnstonn/) for more cloud tools and Kubernetes blogs!
