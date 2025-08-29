# Kubeconfig Matching Feature

## Overview

This feature enables Orbit to intelligently manage kubeconfig entries by:

1. **Matching existing kubeconfig entries** against discovered cloud clusters using CA certificates
2. **Pre-selecting existing clusters** in the UI to indicate they're already configured
3. **Adding new clusters** to kubeconfig when selected
4. **Setting current context** for selected clusters
5. **Preserving external clusters** that weren't added by Orbit

## Key Features

### ✅ **What's Supported:**
- **Cluster Discovery**: Find clusters across AWS EKS, GCP GKE, and Azure AKS
- **CA Certificate Matching**: Use base64 encoded CA certificates for accurate cluster identification
- **Pre-selection**: Automatically select clusters that already exist in kubeconfig
- **Locked Clusters**: Pre-selected clusters cannot be deselected (they're locked)
- **Addition**: Add newly selected clusters to kubeconfig
- **Context Management**: Set the current kubectl context
- **External Protection**: Never modify clusters not managed by Orbit

### ❌ **What's NOT Supported:**
- **Deletion**: Removing clusters from kubeconfig is currently disabled
- **Updates**: Modifying existing cluster configurations
- **Deselection of Existing**: Pre-selected clusters are locked and cannot be deselected

## How It Works

### **1. Discovery Phase**
- Scan cloud providers for available clusters
- Extract CA certificates and server endpoints
- Parse local kubeconfig file for existing entries

### **2. Matching Phase**
- Compare discovered clusters with existing kubeconfig entries
- Use CA certificate matching for accurate identification
- Normalize server endpoints for comparison
- Mark matching clusters as "existing"

### **3. UI Phase**
- Display all discovered clusters
- Pre-select clusters that already exist in kubeconfig
- Allow users to select/deselect any cluster
- Show visual indicators for existing vs. new clusters

### **4. Processing Phase**
- **New clusters**: Add to kubeconfig using cloud provider APIs
- **Existing clusters**: Skip addition, only set as current context if needed
- **External clusters**: Never touched or modified

## Context Management Logic

### **Pre-Session State**
- **Pre-Existing Contexts**: Tracked in `preExistingContexts` map
- **Orbit-Managed**: Identified by naming patterns and discovery matching
- **External**: Preserved and never modified

### **During Session**
- **New Additions**: Track contexts that are actually newly created
- **Updates**: Existing contexts can be updated without being marked as "newly added"
- **User Selections**: Users can select/deselect any discovered cluster

### **Processing Phase**
- **Newly Selected**: Added to kubeconfig
- **Pre-Existing + Selected**: Kept in kubeconfig (no action needed)
- **Pre-Existing + Deselected**: Kept in kubeconfig (deletion disabled)
- **External**: Always preserved

This logic ensures that:
- **New clusters** are properly added
- **Existing clusters** are never duplicated
- **External clusters** are never touched
- **User intent** is properly respected
- **No data loss** occurs

## Locked Clusters

### **Why Clusters Are Locked:**
Pre-selected clusters (those that already exist in kubeconfig) are automatically locked to prevent accidental deselection. This makes sense because:

1. **Data Integrity**: These clusters represent your current kubeconfig state
2. **User Intent**: If they exist, you likely want to keep them
3. **Prevents Confusion**: No risk of accidentally removing existing configurations
4. **Simplified Workflow**: Focus on adding new clusters, not managing existing ones

### **Visual Indicators:**
- **🔒 Lock Icon**: Shows that a cluster cannot be deselected
- **🔵🔒 Current Context**: Blue dot + lock for the active context
- **✓ Selected**: Checkmark shows the cluster is selected
- **Locked Message**: Clear feedback when trying to deselect

### **Behavior:**
- **New Clusters**: Can be freely selected/deselected
- **Existing Clusters**: Are pre-selected and locked (cannot be deselected)
- **User Feedback**: Clear message when attempting to deselect locked clusters
- **No Data Loss**: Existing configurations are always preserved

## External Cluster Protection

Orbit uses several mechanisms to identify and protect external clusters:

1. **Naming Conventions**: Look for standard prefixes (`aws-`, `gcp-`, `azure-`)
2. **Discovery Matching**: Only clusters discovered by cloud providers are considered "managed"
3. **Context Tracking**: Maintain separate maps for pre-existing vs. newly added contexts
4. **Conservative Approach**: When in doubt, preserve the cluster

## Implementation Details

### **Key Data Structures**
```go
type OrbitApp struct {
    discoveredClusters  []providers.Cluster
    addedContexts       map[string]bool     // Newly added in current session
    preExistingContexts map[string]bool     // Existed before session
}
```

### **Key Functions**
- `discoverClusters()`: Find and match clusters
- `markExistingClusters()`: Identify existing kubeconfig entries
- `addClusterToKubeconfig()`: Add new clusters
- `setCurrentContext()`: Set kubectl current context

### **Safety Features**
- **Backup Creation**: Automatic timestamped backups before modifications
- **Validation**: Credential validation before API calls
- **Error Handling**: Graceful fallbacks for failed operations
- **Logging**: Comprehensive debug output for troubleshooting

## Usage Examples

### **Basic Usage**
```bash
# Start Orbit with default settings
./bin/orbit

# Enable debug logging for troubleshooting
./bin/orbit --debug

# Use custom kubeconfig path
./bin/orbit -k ~/.kube/config

# Enable mock mode for testing
./bin/orbit --mock
```

### **Adding New Clusters**
```bash
# Start Orbit
./bin/orbit

# Select clusters in the UI
# New clusters will be added to kubeconfig
# Existing clusters will be skipped
```

### **Setting Current Context**
```bash
# Select a cluster and mark it as "(current)"
# Orbit will run: kubectl config use-context <context-name>
```

### **Preserving External Clusters**
```bash
# External clusters in kubeconfig are never modified
# Only clusters discovered by Orbit are managed
```

### **Debug Mode**
```bash
# Enable verbose logging for troubleshooting
./bin/orbit --debug

# This will show:
# - Cluster discovery details
# - Matching decisions
# - Context tracking information
# - Processing summaries
# - Detailed debug information
```

## Troubleshooting

### **Debug Mode**
The `--debug` flag provides extensive logging for troubleshooting:

```bash
# Enable debug mode
./bin/orbit --debug
```

**Debug output includes:**
- Cluster discovery results and matching decisions
- Context tracking information (pre-existing vs. newly added)
- Processing summaries and action plans
- Detailed information about what's happening internally

### **Common Issues**
1. **Cluster Not Found**: Check cloud provider credentials and permissions
2. **CA Certificate Mismatch**: Verify cluster endpoint and certificate validity
3. **Context Name Conflicts**: Check for duplicate context names in kubeconfig

### **Debug Output**
Orbit provides extensive debug logging when `--debug` is enabled:
- Cluster discovery results
- Matching decisions
- Context tracking information
- Processing summaries

### **Manual Verification**
```bash
# Check kubeconfig contents
kubectl config view

# Verify current context
kubectl config current-context

# List all contexts
kubectl config get-contexts
```

## Future Enhancements

While deletion is currently disabled, potential future features include:
- **Smart Cleanup**: Remove only Orbit-managed clusters that are deselected
- **Configuration Updates**: Update existing cluster configurations
- **Bulk Operations**: Support for multiple cluster operations
- **Policy Management**: Configurable rules for cluster management
