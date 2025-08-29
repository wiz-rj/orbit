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
- **Deletion**: Remove deselected clusters from kubeconfig (only initially pre-selected ones)
- **Context Management**: Set the current kubectl context
- **External Protection**: Never modify clusters not managed by Orbit

### ❌ **What's NOT Supported:**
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

### **Unlocking Clusters:**
Users can unlock locked clusters to enable deselection and deletion:

- **Press 'U'**: Toggle lock/unlock status for the selected cluster
- **Unlocked Clusters**: Can be freely selected/deselected like new clusters
- **Re-locking**: Press 'U' again to re-lock an unlocked cluster
- **Visual Feedback**: Clear indicators show lock/unlock status

### **Visual Indicators:**
- **🔒 Lock Icon**: Shows that a cluster cannot be deselected
- **🔓 Unlock Icon**: Shows that a cluster can be deselected
- **🔵🔒 Current Context**: Blue dot + lock for the active context
- **✓ Selected**: Checkmark shows the cluster is selected
- **Locked Message**: Clear feedback when trying to deselect locked clusters

### **Behavior:**
- **New Clusters**: Can be freely selected/deselected
- **Locked Existing Clusters**: Cannot be deselected (default state)
- **Unlocked Existing Clusters**: Can be freely selected/deselected
- **User Feedback**: Clear message when attempting to deselect locked clusters
- **No Data Loss**: Existing configurations are preserved until explicitly unlocked

## External Cluster Protection

Orbit uses several mechanisms to identify and protect external clusters:

1. **Naming Conventions**: Look for standard prefixes (`aws-`, `gcp-`, `azure-`)
2. **Discovery Matching**: Only clusters discovered by cloud providers are considered "managed"
3. **Context Tracking**: Maintain separate maps for pre-existing vs. newly added contexts
4. **Conservative Approach**: When in doubt, preserve the cluster

## Deletion Functionality

### **How Deletion Works:**
The deletion system uses a simple boolean-based approach for tracking cluster selection status:

1. **Initial State Tracking**: 
   - Each cluster has two boolean fields: `Preselected` and `Selected`
   - `Preselected = true` for clusters that exist in both CSP and kubeconfig at startup
   - `Preselected = false` for newly discovered clusters

2. **Selection Tracking**:
   - `Selected = true` for clusters that are currently selected by the user
   - `Selected = false` for clusters that are currently deselected by the user
   - UI automatically tracks selection changes in real-time

3. **Deletion Logic**:
   - **Preselected=true, Selected=false**: Cluster will be deleted (was pre-selected, now deselected)
   - **Preselected=false, Selected=true**: Cluster will be added (newly selected)
   - **Preselected=true, Selected=true**: No action (keep existing cluster)
   - **Preselected=false, Selected=false**: No action (ignore unselected new cluster)

4. **Safe Deletion Process**:
   - Creates automatic backups before any changes
   - Removes clusters, contexts, and orphaned users
   - Only deletes clusters that were explicitly deselected
   - Preserves external clusters and newly added ones

### **What Gets Deleted:**
- **Clusters**: The cluster configuration entries
- **Contexts**: Associated context entries
- **Users**: Orphaned user entries (only if not used by other contexts)
- **Current Context**: Automatically unset if it's being removed

### **Safety Features:**
- **Automatic Backups**: Timestamped backups before any deletion
- **Simple Boolean Logic**: Clear, predictable deletion rules
- **Orphaned Resource Cleanup**: Removes unused users and contexts
- **External Protection**: Never touches clusters not managed by Orbit
- **Current Context Protection**: Warns if removing the current context
- **User Confirmation**: Prompts for confirmation when removing the current context (which would leave no kubectl context)
- **Automatic Context Unsetting**: Automatically unsets the current context when it's removed

### **User Cleanup Process**
When removing clusters, Orbit also cleans up associated user entries:

1. **User Discovery**: Finds the user associated with each context being deleted
2. **Usage Check**: Verifies if the user is used by any other remaining contexts
3. **Safe Deletion**: Only deletes users that are no longer referenced by any contexts
4. **Orphaned Cleanup**: Removes users that would otherwise be left unused in kubeconfig

This ensures your kubeconfig stays clean without orphaned user entries while preserving users that are still needed by other clusters.

## Implementation Details

### **Key Data Structures**
```go
type Cluster struct {
    // ... existing fields ...
    
    // Selection tracking fields
    Preselected        bool   // Was initially pre-selected (exists in kubeconfig)
    Selected           bool   // Is currently selected by user
    IsUnlocked         bool   // Has user unlocked this cluster for modification
}

type OrbitApp struct {
    discoveredClusters  []providers.Cluster
    addedContexts       map[string]bool     // Newly added in current session
    debug               bool                // Enable debug logging
}
```

### **Key Functions**
- `discoverClusters()`: Find and match clusters
- `markExistingClusters()`: Set Preselected field based on kubeconfig existence
- `addClusterToKubeconfig()`: Add new clusters
- `setCurrentContext()`: Set kubectl current context
- `cleanupUnselectedClusters()`: Use boolean logic to determine deletions
- `deleteClustersFromKubeconfig()`: Perform safe deletion operations

### **Safety Features**
- **Backup Creation**: Automatic timestamped backups before modifications
- **Validation**: Credential validation before API calls
- **Error Handling**: Graceful fallbacks for failed operations
- **Logging**: Comprehensive debug output for troubleshooting
- **Simple Boolean Logic**: Clear, predictable deletion rules

## Usage Examples

### **Basic Usage**
```bash
# Run with debug mode to see detailed logging
./bin/orbit --debug

# Run normally
./bin/orbit
```

### **Deletion with Current Context**
When you deselect a cluster that is the current context, Orbit will prompt for confirmation:

```
⚠️  WARNING: You are about to remove the current kubectl context 'my-cluster'
   This will leave you with no kubectl context and may affect your kubectl configuration.
   A backup of your kubeconfig will be created before any changes.
   Are you sure you want to proceed? (y/N): y
✅ Confirmed. The current context will be removed.
   A backup of your kubeconfig will be created before any changes.

🗑️  Removing 1 deselected clusters from kubeconfig...
💾 Created backup: ~/.kube/config.backup.20241201-143022
✅ Successfully removed 1 deselected clusters from kubeconfig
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

### **Deleting Deselected Clusters**
```bash
# Deselect a pre-selected cluster in the UI
# Orbit will automatically remove it from kubeconfig on exit
# Uses CA certificate matching for safe deletion

# To deselect a locked cluster:
# 1. Navigate to the cluster
# 2. Press 'U' to unlock it
# 3. Deselect it using Space/Enter
# 4. Exit Orbit to apply changes
```

### **Unlocking and Managing Clusters**
```bash
# Unlock a locked cluster:
# - Navigate to the cluster
# - Press 'U' to toggle lock status
# - Unlocked clusters show 🔓 indicator
# - Can now be freely selected/deselected

# Re-lock an unlocked cluster:
# - Navigate to the cluster
# - Press 'U' again to re-lock
# - Locked clusters show 🔒 indicator
# - Cannot be deselected when locked
```

### **Preserving External Clusters**
```bash
# External clusters in kubeconfig are never modified
# Only clusters discovered by Orbit are managed
```

### **Debug Mode**
```
```