# Changelog

All changes to Orbit will be documented here!

## ALPHAS

## [0.0.2] - 2024-12-19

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

## [0.0.1] - Initial Release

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
- **0.0.2**: UI/UX improvements with responsive design and bottom-pinned instructions
- **0.0.1**: Initial release with core multi-cloud cluster management functionality
