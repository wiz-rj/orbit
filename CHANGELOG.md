# Changelog

All changes to Orbit will be documented here!

# GA

## [1.0.1] - 2025-11-12

### Added

- **Oracle OKE Provider**: Enhanced cluster discovery with Oracle OKE Support! 
- **New CLI Operations**: Added flags to enable specific providers for faster workflows.
  - `--eks`: Enable only Amazon EKS Provider
  - `--gke`: Enable only Google GKE Provider
  - `--aks`: Enable only Azure AKS Provider
  - `--oke`: Enable only Oracle OKE Provider
  - Multiple flags can be combined (e.g., `--eks --gke`)
  - If no flags are specified, all providers are loaded by default
- **Public/Private Cluster Detection**: Added accurate public/private cluster identification across all providers
  - AWS EKS: Uses `EndpointPublicAccess` from VPC configuration
  - Azure AKS: Uses `EnablePrivateCluster` from API server access profile
  - Google GKE: Uses `EnablePrivateEndpoint` from private cluster configuration
  - Oracle OKE: Uses public endpoint availability detection
- **Enhanced Cluster Information**: Added Public/Private status display in cluster details pane
- **Dynamic UI Tab Management**: Tabs now dynamically show only enabled/available cloud providers

### Enhanced
- **Oracle OKE Provider Improvements**:
  - **Accurate Region Detection**: Now extracts actual region from cluster OCID instead of using config region
  - **Real Kubernetes Versions**: Displays actual Kubernetes versions from OCI API (`v1.30.1`, `v1.33.1`, etc.)
  - **Correct Creation Dates**: Shows actual cluster creation timestamps from metadata
  - **Proper Endpoint Priority**: Prioritizes public endpoints over private for better accessibility
  - **Config File Reading**: Automatically reads tenancy OCID and region from `~/.oci/config`
  - **Improved Authentication**: Uses `ListRegions()` for more reliable credential validation

### Fixed
- **Oracle OKE Authentication Issues**:
  - Fixed 401 NotAuthenticated errors by implementing proper credential validation
  - Fixed 404 NotAuthorizedOrNotFound errors by removing invalid `GetUser` API calls
  - Fixed 400 InvalidParameter errors by properly reading tenancy OCID from config
  - Fixed region detection to use actual cluster regions instead of config defaults
- **UI Provider Tab Management**: 
  - UI now only shows tabs for enabled providers with available clusters
  - Dynamic tab creation based on discovered clusters instead of hardcoded provider list
- **Cross-Provider IsPublic Logic**: 
  - Fixed AWS EKS to check actual public access configuration instead of endpoint existence
  - Fixed Azure AKS to check private cluster settings instead of FQDN availability  
  - Fixed Google GKE to check private endpoint configuration instead of endpoint existence
- **Mock Mode Version Check**:
  - Disabled the version check when in Mock Mode/Offline.

### Technical Improvements
- **Oracle OKE Provider**: Complete rewrite with proper OCI SDK integration
- **Enhanced Error Handling**: Better error messages and troubleshooting information
- **Improved Configuration Management**: Automatic config file parsing for OCI settings
- **Better Region Handling**: Accurate region extraction from cloud provider resource identifiers
- **Disabled Search Functionality Temporarily**: In favour of better functionality hopefully soon

## BETAS

## [0.1.0] - 2025-09-23 🎉

## ALPHAS

## [0.0.5] - 2025-09-21

### Added
- **Parallelism API Calls**: Enhanced cluster discovery with parallel API calls across all providers for significantly faster cluster detection and load times rather than sequential calls.
  - AWS EKS, Google GKE, and Azure AKS clusters are now discovered concurrently
  - Reduced discovery time from sequential to parallel execution
  - Improved debug logging to track parallel discovery progress
- **Quick CLI Operations**: New command-line flags for rapid cluster operations without interactive UI
  - `--eks-add cluster-name`: Quick add AWS EKS cluster to kubeconfig
  - `--eks-switch cluster-name`: Quick switch to AWS EKS cluster context
  - `--gke-add cluster-name`: Quick add Google GKE cluster to kubeconfig
  - `--gke-switch cluster-name`: Quick switch to Google GKE cluster context
  - `--aks-add cluster-name`: Quick add Azure AKS cluster to kubeconfig
  - `--aks-switch cluster-name`: Quick switch to Azure AKS cluster context
- **Enhanced Performance**: Optimized cluster discovery and operations for better user experience
- **CI/CD Integration**: Quick operations for automation and scripting workflows
- **Enhanced Mock Data**: Included a sample kubeconfig file to match the mock data to allow users to test before using with actual CSPs.

### Changed
- **Discovery Process**: Cluster discovery now uses goroutines for parallel execution across providers
- **Command Structure**: New quick operation flags
- **UI Scaling**: Fixed stupid scaling issue with the UI when enabling details pane (thanks Cursor)
- **User Summary**: Improved output of operations and action summaries as well as better formatting
- **Improved Context Switching**: Added improved cluster context switching with use of 'C' key


### Bug Squashing
- **Buggy Case Handling**: Fixed cases where the context detection, handling and updating would not reflect correctly in UI
- **Buggy Logging**: Fixed ambiguous error messages/logging where summaries would not accurately report to user

### Technical Details
- Implemented `discoverClustersParallel()` method with sync.WaitGroup and channels (speeeeeeeed)
- Added `QuickAddCluster()` and `QuickSwitchCluster()` methods for rapid operations
- Enhanced command-line flag handling in `cmd/root.go`
- Improved error handling and user feedback for quick operations
- Created matching kubeconfig file which mimicks the mock providers data under the mock.go providers file

## [0.0.4] - 2025-09-11

## Added
- **AWS Region Override**: Optional flag to override the default AWS Region is used compared to default set ENV Var.
  - Allows user to specify a region manually "-a us-east-2"
  - Checks if valid region, if not then defaults to us-east-1
- **Version Checks**: Allows users to be notified of available updates in the UI.
  - For Alpha it uses a test pastebin link with the hopes of using the GitRepo in future when GA/public.


## [0.0.3] - 2025-08-30

### Added
- **Enhanced GCP Project Discovery**: Optional Cloud Resource Manager API integration for comprehensive project discovery
  - New `--use-resource-manager` CLI flag for enhanced discovery mode
  - Falls back to current project when API is disabled or unavailable
  - Improved performance by avoiding unnecessary API calls in default mode
  - Better handling of service account scenarios

- **Azure ARM API Integration**: Upgraded Azure provider to use ARM Subscription API
  - Replaced `az account list` CLI calls with native ARM API
  - Improved reliability and performance for subscription discovery
  - Better error handling for access denied scenarios

- **Status Symbol Normalization**: Unified cluster status display across all providers
  - Azure statuses now normalized to uppercase format (e.g., "Running" → "RUNNING")
  - Consistent visual indicators: 🟢 for running, 🔴 for stopped/error, 🟡 for transitional states
  - Enhanced UI status handling for better user experience

- **Comprehensive Documentation**: Extensive README updates with security best practices
  - Detailed credential setup instructions for all providers
  - Security recommendations and permission requirements
  - Technical notes on Azure AKS certificate limitations
  - Provider-specific caveats and troubleshooting guides

### Changed
- **GCP Context Naming**: Fixed GKE context name generation to match `gcloud` output
  - Changed from `gcp-{project}-{location}-{name}` to `gke_{project}_{location}_{name}`
  - Improved compatibility with existing GKE contexts

- **Azure Context Naming**: Simplified AKS context names to match `az aks get-credentials` output
  - Changed from complex resource-based naming to simple cluster name
  - Better integration with existing Azure contexts

- **Enhanced Cluster Matching**: Improved cluster identification and cleanup logic
  - Multiple matching strategies: CA certificate, server endpoint, context name, cluster name
  - Better handling of Azure AKS clusters without CA certificates
  - More reliable cluster tracking and deletion

- **Context Switching**: Unified context switching logic across all providers
  - Consistent behavior for AWS, GCP, and Azure clusters
  - Proper handling of UI indicators in context names
  - Automatic context switching after cluster addition

### Fixed
- **GCP Credential Validation**: Improved error handling for expired or invalid credentials
- **Context Name Cleaning**: Removed UI indicators from context names during switching
- **Import Dependencies**: Fixed missing Azure SDK imports and Go module issues

### Technical Details
- **GCP Provider**: Added `cloudresourcemanager/v1` API integration with optional flag
- **Azure Provider**: Enhanced with `armsubscriptions` client for better API integration
- **UI Components**: Improved status symbol generation and context handling
- **Error Handling**: More graceful handling of API failures and credential issues
- **Performance**: Optimized default GCP discovery mode for faster operation

### Security
- **Credential Management**: Added comprehensive security recommendations
- **Permission Requirements**: Documented required IAM roles and API permissions
- **Best Practices**: Included service account and managed identity guidance


### Added
- **Responsive Logo Sizing**: Enhanced splash screen with adaptive logo sizing based on terminal width
  - Very small terminals (< 80 width): Compact ASCII art logo
  - Medium terminals (80-180 width): Medium ASCII art logo
  - Large terminals (> 180 width): Full detailed ASCII art logo (thanks patorjk!)

- **Bottom-Pinned Instructions**: Help text and legend are now pinned to the bottom of the screen
  - Instructions remain visible regardless of content length
  - Improved layout consistency across different terminal sizes
  - Better user experience on smaller screens

### Changed
- **UI Layout**: Restructured main interface to separate help section from main content flow
- **List Sizing**: Updated `updateListSize()` to account for pinned help section (increased height reservation from 8 to 12 lines)
- **Responsive Design**: Improved terminal size handling for better display across different screen sizes

### Technical Details
- Enhanced `renderSplash()` function with intelligent logo selection logic
- Modified `View()` function to use `lipgloss.JoinVertical()` for bottom-pinned layout
- Updated list height calculations to accommodate new layout structure
- Maintained backward compatibility with existing functionality

## [0.0.2] - 2025-08-15

### Added
- **Responsive Logo Sizing**: Enhanced splash screen with adaptive logo sizing based on terminal width
  - Very small terminals (< 80 width): Compact ASCII art logo
  - Medium terminals (80-180 width): Medium ASCII art logo
  - Large terminals (> 180 width): Full detailed ASCII art logo (thanks patorjk!)

- **Bottom-Pinned Instructions**: Help text and legend are now pinned to the bottom of the screen
  - Instructions remain visible regardless of content length
  - Improved layout consistency across different terminal sizes
  - Better user experience on smaller screens

### Changed
- **UI Layout**: Restructured main interface to separate help section from main content flow
- **List Sizing**: Updated `updateListSize()` to account for pinned help section (increased height reservation from 8 to 12 lines)
- **Responsive Design**: Improved terminal size handling for better display across different screen sizes

### Technical Details
- Enhanced `renderSplash()` function with intelligent logo selection logic
- Modified `View()` function to use `lipgloss.JoinVertical()` for bottom-pinned layout
- Updated list height calculations to accommodate new layout structure
- Maintained backward compatibility with existing functionality

## [0.0.1] - Initial Alpha - 2025-07-02

### Added
- **Multi-Cloud Cluster Discovery**: Automatic discovery of Kubernetes clusters across AWS EKS, Google GKE, and Azure AKS
- **Interactive Terminal UI**: Rich terminal-based interface with keyboard navigation
- **Smart Credential Detection**: Uses existing cloud credentials without additional setup
- **Kubeconfig Integration**: Seamless addition of selected clusters to local kubeconfig
- **Smart Matching**: Recognition of existing clusters to prevent duplication (utilises CA cert for cluster)
- **Context Management**: Optional automatic switching to selected cluster
- **Tab Navigation**: Switch between cloud provider tabs (AWS/GCP/Azure)
- **Cluster Details Panel**: Toggle detailed cluster information view
- **Lock/Unlock Functionality**: Prevent accidental deselection of existing clusters
- **Filtering**: Search and filter clusters by name
- **Splash Screen**: Startup screen with ASCII art logo

### Features
- **Keyboard Navigation**: Full keyboard-driven interface
  - ↑/↓: Navigate through clusters
  - Space/Enter: Select/deselect clusters
  - ←/→: Switch between cloud provider tabs
  - O: Toggle details panel
  - U: Unlock/lock clusters
  - /: Filter clusters
  - Ctrl+C: Quit
- **Visual Indicators**: Color-coded status and selection indicators
  - ✓: Selected clusters
  - 🔵: Current context
  - 🔒: Locked clusters (cannot be deselected)
  - 🔓: Unlocked clusters (can be deselected)
  - ⚪: Clusters not in kubeconfig
- **Provider-Specific Styling**: Color-coded display based on cloud provider
  - AWS EKS: Yellow/Orange
  - Google GKE: Green
  - Azure AKS: Blue
---

## Version History

**ALPHA**
- **0.0.5**: Quick CLI Commands, Parallelism for API Calls, UI buggy window fix
- **0.0.4**: AWS Region override and version check
- **0.0.3**: Enhanced GCP/Azure API integration, status normalization, comprehensive documentation, and improved cluster matching
- **0.0.2**: UI/UX improvements with responsive design and bottom-pinned instructions
- **0.0.1**: Initial release with core multi-cloud cluster management functionality
