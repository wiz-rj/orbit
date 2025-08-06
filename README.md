# Orbit - Kubernetes Cluster Manager

🚀 **Orbit** is a powerful CLI tool that helps you discover and manage Kubernetes clusters across multiple cloud providers (AWS EKS, Google GKE, Azure AKS) with an interactive terminal-based GUI similar to K9s.

## Features

- **Multi-Cloud Support**: Automatically detects and lists clusters from AWS EKS, Google GKE, and Azure AKS
- **Interactive GUI**: Beautiful terminal-based interface for cluster selection and management
- **Credential Detection**: Automatically detects cloud credentials from standard locations
- **Kubeconfig Integration**: Seamlessly adds selected clusters to your local kubeconfig
- **Context Switching**: Optionally switch to selected clusters automatically
- **Cross-Platform**: Works on Linux, macOS, and Windows

## Quick Start

### Prerequisites

- Go 1.21 or later
- Cloud credentials configured for at least one provider:
  - **AWS**: `~/.aws/credentials` or environment variables
  - **GCP**: `~/.config/gcloud/` or `GOOGLE_APPLICATION_CREDENTIALS`
  - **Azure**: `~/.azure/` or environment variables

### Installation

1. **Clone the repository**:
   ```bash
   git clone https://gitlab.com/RMJx1/orbit.git
   cd orbit
   ```

2. **Install dependencies**:
   ```bash
   make deps
   ```

3. **Build the application**:
   ```bash
   make build
   ```

4. **Run Orbit**:
   ```bash
   ./bin/orbit
   ```

### Usage

Simply run the `orbit` command to start the interactive cluster discovery and management process:

```bash
./bin/orbit
```

The tool will:

1. 🔍 **Detect your cloud credentials** from standard locations
2. 📋 **Discover Kubernetes clusters** across all configured providers
3. 🎯 **Present an interactive GUI** for cluster selection
4. 🔗 **Add selected clusters** to your local kubeconfig
5. 🎯 **Optionally switch context** to the selected cluster

## Interactive Interface

Orbit features a beautiful terminal-based GUI with the following controls:

- **↑/↓**: Navigate through clusters
- **Space/Enter**: Select/deselect clusters
- **/**: Filter clusters by name
- **Ctrl+C**: Quit the application

The interface shows:
- ✅ Selection status
- 🟢🟡🔴 Cluster status indicators
- Cluster name and provider
- Region, version, and creation date

## Cloud Provider Support

### AWS EKS
- Detects credentials from `~/.aws/credentials`, `~/.aws/config`, or environment variables
- Lists all EKS clusters in your AWS account
- Supports multiple regions

### Google GKE
- Detects credentials from `~/.config/gcloud/` or `GOOGLE_APPLICATION_CREDENTIALS`
- Lists all GKE clusters across all accessible projects
- Supports both zonal and regional clusters

### Azure AKS
- Detects credentials from `~/.azure/` or environment variables
- Lists all AKS clusters across all accessible subscriptions
- Supports multiple resource groups

## Development

### Project Structure

```
orbit/
├── cmd/                    # CLI commands
│   └── root.go            # Root command
├── internal/
│   ├── orbit/             # Main application logic
│   │   └── app.go         # Application orchestrator
│   ├── providers/         # Cloud provider implementations
│   │   ├── provider.go    # Provider interface
│   │   ├── aws.go         # AWS EKS provider
│   │   ├── gcp.go         # Google GKE provider
│   │   └── azure.go       # Azure AKS provider
│   ├── ui/                # User interface
│   │   └── ui.go          # Interactive terminal UI
│   └── kubeconfig/        # Kubeconfig management
│       └── kubeconfig.go  # Kubeconfig operations
├── main.go                # Application entry point
├── go.mod                 # Go module file
├── Makefile               # Build and development tasks
└── README.md              # This file
```

### Building

```bash
# Build for current platform
make build

# Build for all platforms
make build-all

# Install globally
make install
```

### Testing

```bash
# Run tests
make test

# Run tests with coverage
make test-coverage
```

### Code Quality

```bash
# Format code
make fmt

# Lint code
make lint
```

## Configuration

Orbit automatically detects cloud credentials from standard locations. No additional configuration is required for basic usage.

### AWS Configuration
- `~/.aws/credentials` - AWS credentials file
- `~/.aws/config` - AWS configuration file
- Environment variables: `AWS_ACCESS_KEY_ID`, `AWS_SECRET_ACCESS_KEY`

### GCP Configuration
- `~/.config/gcloud/application_default_credentials.json` - Application default credentials
- `~/.config/gcloud/service-account-key.json` - Service account key
- Environment variable: `GOOGLE_APPLICATION_CREDENTIALS`

### Azure Configuration
- `~/.azure/` - Azure CLI credentials
- Environment variables: `AZURE_CLIENT_ID`, `AZURE_CLIENT_SECRET`, `AZURE_TENANT_ID`

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## Roadmap

- [ ] Support for additional cloud providers (DigitalOcean, Linode, etc.)
- [ ] Cluster health monitoring
- [ ] Resource usage metrics
- [ ] Cluster scaling operations
- [ ] Backup and restore functionality
- [ ] Multi-cluster operations
- [ ] Plugin system for custom providers

## Support

If you encounter any issues or have questions, please:

1. Check the [Issues](https://gitlab.com/RMJx1/orbit/-/issues) page
2. Create a new issue with detailed information
3. Include your operating system, Go version, and cloud provider details

---

**Happy clustering! 🚀**
