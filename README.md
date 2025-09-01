# 🛰️ Orbit - Kubernetes Cluster Manager

🚀 **Orbit** is a powerful CLI tool that helps you discover and manage Kubernetes clusters across multiple cloud providers with an interactive terminal-based GUI. Think of it as a "K9s for cluster discovery" - it automatically finds all your clusters across AWS EKS, Google GKE, and Azure AKS, then lets you pick which ones to add to your kubeconfig.

## What Orbit Does

Orbit solves a common problem: you have Kubernetes clusters scattered across different cloud providers, and you want to easily access them all from your local machine. Instead of manually running `aws eks get-token`, `gcloud container clusters get-credentials`, or `az aks get-credentials` for each cluster, Orbit does the heavy lifting for you.

## Why Orbit?

noun
1.
the curved path of a celestial object or spacecraft round a star, planet, or moon, especially a periodic elliptical revolution.

Think of it as managing all your floating clusters in the cloud :) 

### Key Features

- **🔍 Multi-Cloud Discovery**: Automatically finds clusters across AWS EKS, Google GKE, and Azure AKS
- **🔐 Smart Credential Detection**: Uses your existing cloud credentials (no extra setup needed!)
- **🔗 Kubeconfig Integration**: Seamlessly adds selected clusters to your local kubeconfig via CSP CLI tools
- **🔒 Smart Matching**: Recognizes clusters you've already added and won't duplicate them
- **🎮 Context Management**: Optionally switch to your selected cluster automatically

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
Orbit looks for credentials in:
- `~/.aws/credentials` and `~/.aws/config`
- Environment variables (`AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`, etc.)
- IAM roles (if running on EC2)

#### Google GKE
Orbit looks for credentials in:
- `~/.config/gcloud/` (from `gcloud auth login`)
- `GOOGLE_APPLICATION_CREDENTIALS` environment variable
- Default service account (if running on GCP)

#### Azure AKS
Orbit looks for credentials in:
- `~/.azure/` (from `az login`)
- Environment variables (`AZURE_CLIENT_ID`, `AZURE_CLIENT_SECRET`, etc.)
- Managed identity (if running on Azure)

## How to Use Orbit

### Basic Usage

Orbit will:

1. **Detect your credentials** from standard locations
2. **Discover clusters** across all your cloud providers
3. **Show an interactive interface** with all your clusters
4. **Let you select** which clusters to add to kubeconfig
5. **Add the clusters** and optionally set one as current context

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

The interface uses clear visual cues:
- **✓**: Selected cluster
- **🟢**: Running/Active cluster
- **🟡**: Stopping cluster
- **🔴**: Stopped cluster
- **⚠️**: Error/unknown state
- **🔒**: Locked cluster (can't be deselected)
- **🔓**: Unlocked cluster (can be deselected)
- **🔵**: Current kubectl context

### Cluster Information

Each cluster shows:
- **Name and provider** 
- **Region and version**
- **Status** (running, stopped, error, etc.)
- **Resource ID** (compact format for Azure, O will display full)
- **Kubeconfig status** (new, existing, current context)

## Advanced Features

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

If you find Orbit useful, consider giving it a star or contributing to the project.

Follow me on [LinkedIn](https://www.linkedin.com/in/ryanjohnstonn/) for more cloud tools and Kubernetes blogs!