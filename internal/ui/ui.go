package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rmjx1/orbit/internal/providers"
)

type OrbitUI struct {
	list                 list.Model
	clusters             []providers.Cluster
	tabIndex             int
	tabs                 []string
	showingSplash        bool
	showDetails          bool
	selectedCluster      *providers.Cluster
	showingContextPrompt bool
	selectedClusters     []providers.Cluster // needed
	contextSelectionList list.Model
	// Add persistent selection tracking
	selectedClusterIDs map[string]bool // Track selected clusters by unique ID
	message            string          // Temporary message for user feedback
	messageTimer       int             // Timer for message display
	unlockedClusters   map[string]bool // Track clusters that have been unlocked by user
	debug              bool            // Enable debug logging
	updateMsg          string          // Version update message
	version            string          // Version number
	// Terminal dimensions for responsive design
	windowWidth  int
	windowHeight int
}

func NewOrbitUI(debug bool, updateMsg string, version string) *OrbitUI {
	return &OrbitUI{
		tabs:                 []string{}, // Will be set dynamically based on available providers
		showingSplash:        true,
		showDetails:          false,
		showingContextPrompt: false,
		selectedClusterIDs:   make(map[string]bool),
		message:              "",
		messageTimer:         0,
		unlockedClusters:     make(map[string]bool),
		debug:                debug,
		updateMsg:            updateMsg,
		version:              version,
	}
}

// debugLog outputs debug information only when debug mode is enabled
func (ui *OrbitUI) debugLog(format string, args ...interface{}) {
	if ui.debug {
		fmt.Printf(format, args...)
	}
}

// Helper function to generate unique cluster ID
func (ui *OrbitUI) getClusterID(cluster providers.Cluster) string {
	return fmt.Sprintf("%s-%s-%s", cluster.Provider, cluster.Name, cluster.ResourceID)
}

// createTabsFromClusters dynamically creates tabs based on available providers
func (ui *OrbitUI) createTabsFromClusters(clusters []providers.Cluster) {
	// Get unique providers from clusters
	providerSet := make(map[string]bool)
	for _, cluster := range clusters {
		providerSet[cluster.Provider] = true
	}

	// Create tabs in a consistent order
	var tabs []string
	providerOrder := []string{"AWS EKS", "Google GKE", "Azure AKS", "Oracle OKE"}

	for _, provider := range providerOrder {
		if providerSet[provider] {
			tabs = append(tabs, provider)
		}
	}

	ui.tabs = tabs

	// Reset tab index if it's out of bounds
	if ui.tabIndex >= len(ui.tabs) {
		ui.tabIndex = 0
	}
}

// ClusterSelectionResult contains the result of cluster selection
type ClusterSelectionResult struct {
	SelectedClusters []providers.Cluster // Clusters that are currently selected
	AllClusters      []providers.Cluster // All clusters with their selection status
}

func (ui *OrbitUI) SelectClusters(clusters []providers.Cluster) (*ClusterSelectionResult, error) {
	if len(clusters) == 0 {
		return nil, fmt.Errorf("no clusters to select from")
	}

	ui.clusters = clusters

	// Dynamically create tabs based on available providers in clusters
	ui.createTabsFromClusters(clusters)

	// Ensure we have at least one tab
	if len(ui.tabs) == 0 {
		return nil, fmt.Errorf("no provider tabs available")
	}

	// Pre-select clusters that already exist in kubeconfig
	ui.debugLog("🔍 DEBUG: Pre-selecting clusters that exist in kubeconfig:\n")
	for _, cluster := range clusters {
		if cluster.ExistsInKubeconfig {
			clusterID := ui.getClusterID(cluster)
			ui.selectedClusterIDs[clusterID] = true
			// Also update the cluster object's Selected field
			cluster.Selected = true
			ui.debugLog("   ✅ Pre-selected: %s (ID: %s)\n", cluster.Name, clusterID)
		} else {
			ui.debugLog("   ⚪ Not pre-selected: %s (doesn't exist in kubeconfig)\n", cluster.Name)
		}
	}
	ui.debugLog("\n")

	// Filter clusters for current tab
	filteredClusters := ui.getClustersForCurrentTab()
	if len(filteredClusters) == 0 {
		return nil, fmt.Errorf("no clusters found for %s", ui.tabs[ui.tabIndex])
	}

	// Convert clusters to list items with persistent selection state
	items := make([]list.Item, len(filteredClusters))
	for i, cluster := range filteredClusters {
		clusterID := ui.getClusterID(cluster)
		selected := ui.selectedClusterIDs[clusterID]
		unlocked := ui.unlockedClusters[clusterID]

		// Set the selection tracking fields
		cluster.Preselected = cluster.ExistsInKubeconfig
		cluster.Selected = selected
		cluster.IsUnlocked = unlocked

		// Create cluster item
		item := clusterItem{cluster: cluster, selected: selected, isUnlocked: unlocked}
		items[i] = item
	}

	// Create a custom delegate for wider descriptions and multi-line support
	delegate := list.NewDefaultDelegate()
	delegate.Styles.SelectedTitle = delegate.Styles.SelectedTitle.Copy().Foreground(lipgloss.Color("170"))
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Copy().Foreground(lipgloss.Color("240"))

	// Use absolutely fixed width to prevent any shifting
	delegate.Styles.SelectedDesc = delegate.Styles.SelectedDesc.Copy().Width(120).MaxWidth(120)
	delegate.Styles.NormalDesc = delegate.Styles.NormalDesc.Copy().Width(120).MaxWidth(120)

	// Create the list with custom delegate
	l := list.New(items, delegate, 0, 0)
	l.Title = fmt.Sprintf("Select %s Clusters", ui.tabs[ui.tabIndex])
	l.SetShowHelp(true)
	l.SetShowStatusBar(true)
	l.SetShowTitle(true)
	l.SetFilteringEnabled(false) // Disable search/filtering completely
	// Set default size, will be updated by updateListSize when window dimensions are known
	// Use a stable default size that matches the delegate width
	l.SetSize(120, 20)

	ui.list = l

	// Run the program
	p := tea.NewProgram(ui, tea.WithAltScreen())
	_, err := p.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to run UI: %w", err)
	}

	// Get selected items from persistent tracking across all tabs
	var selectedClusters []providers.Cluster
	var allClustersWithStatus []providers.Cluster // Track all clusters with their selection status

	// Debug: Show final state of all clusters
	ui.debugLog("🔍 DEBUG: Final cluster states before returning:\n")
	for _, cluster := range ui.clusters {
		clusterID := ui.getClusterID(cluster)
		selected := ui.selectedClusterIDs[clusterID]
		unlocked := ui.unlockedClusters[clusterID]
		ui.debugLog("   - %s: ExistsInKubeconfig=%v, Selected=%v, Unlocked=%v\n",
			cluster.Name, cluster.ExistsInKubeconfig, selected, unlocked)
	}
	ui.debugLog("\n")

	for _, cluster := range ui.clusters {
		clusterID := ui.getClusterID(cluster)
		selected := ui.selectedClusterIDs[clusterID]
		unlocked := ui.unlockedClusters[clusterID]

		// Create a copy of the cluster with selection status
		clusterWithStatus := cluster
		clusterWithStatus.Preselected = cluster.ExistsInKubeconfig
		clusterWithStatus.Selected = selected
		clusterWithStatus.IsUnlocked = unlocked

		// Add to all clusters list
		allClustersWithStatus = append(allClustersWithStatus, clusterWithStatus)

		// Add to selected clusters if selected
		if selected {
			selectedClusters = append(selectedClusters, clusterWithStatus)
		}
	}

	// Store unlocked cluster names in the clusters for the main app to access
	for i := range selectedClusters {
		if ui.unlockedClusters[ui.getClusterID(selectedClusters[i])] {
			selectedClusters[i].IsUnlocked = true
		}
	}

	// Do not automatically set any cluster as current context
	// Only clusters explicitly marked with "(current)" will be set as current context

	return &ClusterSelectionResult{
		SelectedClusters: selectedClusters,
		AllClusters:      allClustersWithStatus,
	}, nil
}

// ContextSelectionUI for handling context selection
type ContextSelectionUI struct {
	list list.Model
}

// Implement tea.Model interface
func (c *ContextSelectionUI) Init() tea.Cmd {
	return nil
}

func (c *ContextSelectionUI) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "q":
			return c, tea.Quit
		case "enter", " ":
			return c, tea.Quit
		}
	}

	var cmd tea.Cmd
	c.list, cmd = c.list.Update(msg)
	return c, cmd
}

func (c *ContextSelectionUI) View() string {
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Padding(1, 0)
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("170")).Padding(0, 1)

	title := titleStyle.Render("🎯 Select Context to Set as Current")
	help := helpStyle.Render("↑/↓: Navigate • Enter/Space: Select")

	mainContent := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		c.list.View(),
		help,
	)

	return mainContent
}

func (ui *OrbitUI) showContextSelectionPrompt(clusters []providers.Cluster) (providers.Cluster, error) {
	// Create context selection items
	items := make([]list.Item, len(clusters))
	for i, cluster := range clusters {
		items[i] = contextSelectionItem{cluster: cluster}
	}

	// Create context selection list with responsive sizing
	contextWidth := 80
	contextHeight := 20
	if ui.windowWidth > 0 {
		contextWidth = ui.windowWidth - 20 // Leave some padding
		if contextWidth < 40 {
			contextWidth = 40
		}
		if contextWidth > 100 {
			contextWidth = 100 // Max width for readability
		}
	}
	if ui.windowHeight > 0 {
		contextHeight = ui.windowHeight - 10
		if contextHeight < 10 {
			contextHeight = 10
		}
		if contextHeight > 25 {
			contextHeight = 25 // Max height
		}
	}

	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Select Context to Set as Current"
	l.SetShowHelp(true)
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.SetShowTitle(true)
	l.SetSize(contextWidth, contextHeight)

	contextUI := &ContextSelectionUI{
		list: l,
	}

	// Run context selection program
	p := tea.NewProgram(contextUI, tea.WithAltScreen())
	m, err := p.Run()
	if err != nil {
		return providers.Cluster{}, fmt.Errorf("failed to run context selection: %w", err)
	}

	// Get selected context
	model := m.(*ContextSelectionUI)
	if len(model.list.Items()) > 0 {
		selectedIndex := model.list.Index()
		if selectedIndex < len(model.list.Items()) {
			item := model.list.Items()[selectedIndex].(contextSelectionItem)
			return item.cluster, nil
		}
	}

	// Default to first cluster if none selected
	return clusters[0], nil
}

// Helper function to update list items with persistent selection state
func (ui *OrbitUI) updateListWithPersistentSelections() {
	filteredClusters := ui.getClustersForCurrentTab()
	items := make([]list.Item, len(filteredClusters))
	for i, cluster := range filteredClusters {
		clusterID := ui.getClusterID(cluster)
		selected := ui.selectedClusterIDs[clusterID]
		unlocked := ui.unlockedClusters[clusterID]

		// Create cluster item
		item := clusterItem{cluster: cluster, selected: selected, isUnlocked: unlocked}
		items[i] = item
	}
	ui.list.SetItems(items)
	ui.list.Title = fmt.Sprintf("Select %s Clusters", ui.tabs[ui.tabIndex])

	// Update selected cluster for details if details are shown
	if ui.showDetails {
		if len(items) > 0 {
			selectedIndex := ui.list.Index()
			if selectedIndex < len(items) {
				item := items[selectedIndex].(clusterItem)
				ui.selectedCluster = &item.cluster
			}
		} else {
			// Clear selected cluster if no items in the current tab
			ui.selectedCluster = nil
		}
	}
}

func (ui *OrbitUI) getClustersForCurrentTab() []providers.Cluster {
	var filteredClusters []providers.Cluster
	currentTab := ui.tabs[ui.tabIndex]

	for _, cluster := range ui.clusters {
		if cluster.Provider == currentTab {
			filteredClusters = append(filteredClusters, cluster)
		}
	}

	return filteredClusters
}

// updateListSize adjusts the list size based on terminal dimensions
func (ui *OrbitUI) updateListSize() {
	if ui.windowWidth == 0 || ui.windowHeight == 0 {
		return // No dimensions available yet
	}

	// Use a completely fixed width that never changes regardless of details pane state
	// This prevents any shifting by keeping the list width constant
	listWidth := ui.windowWidth - 2 // Always use full width minus minimal padding

	// Only adjust for very small screens
	if ui.windowWidth < 160 {
		listWidth = ui.windowWidth - 2
	}

	listHeight := ui.windowHeight - 12 // Leave space for title, tabs, help section (2 lines), and spacer
	// Account for multi-line descriptions (each item now takes 2 lines)
	// Reduce the number of visible items to accommodate the extra line per item
	if listHeight > 10 {
		listHeight = listHeight - 5 // Leave more space for multi-line descriptions
	}

	// Ensure minimum sizes
	if listWidth < 80 {
		listWidth = 80
	}
	if listHeight < 5 {
		listHeight = 5
	}

	// Update list size with fixed dimensions that never change
	ui.list.SetSize(listWidth, listHeight)
}

// Bubble Tea model methods
func (ui OrbitUI) Init() tea.Cmd {
	if ui.showingSplash {
		return tea.Tick(time.Second*3, func(t time.Time) tea.Msg {
			return splashFinishedMsg{}
		})
	}
	return nil
}

func (ui OrbitUI) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		// Update terminal dimensions
		ui.windowWidth = msg.Width
		ui.windowHeight = msg.Height

		// Update list size based on terminal dimensions
		if !ui.showingSplash {
			ui.updateListSize()
		}
		return ui, nil
	case splashFinishedMsg:
		ui.showingSplash = false
		return ui, nil
	case messageTimeoutMsg:
		ui.messageTimer--
		if ui.messageTimer <= 0 {
			ui.message = ""
		}
		return ui, tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
			return messageTimeoutMsg{}
		})
	case tea.KeyMsg:
		if ui.showingSplash {
			// Allow skipping splash with any key
			ui.showingSplash = false
			return ui, nil
		}

		switch keypress := msg.String(); keypress {
		case "ctrl+c", "q":
			return ui, tea.Quit
		case "/":
			// Disable search functionality completely
			return ui, nil
		case "o":
			// Toggle details pane
			ui.showDetails = !ui.showDetails
			if ui.showDetails && len(ui.list.Items()) > 0 {
				selectedIndex := ui.list.Index()
				if selectedIndex < len(ui.list.Items()) {
					item := ui.list.Items()[selectedIndex].(clusterItem)
					ui.selectedCluster = &item.cluster
				}
			}
			// Force a complete re-render without any list resizing
			// This prevents any shifting by maintaining the exact same list dimensions
			return ui, nil
		case "u":
			// Unlock/lock cluster
			if len(ui.list.Items()) > 0 {
				selectedIndex := ui.list.Index()
				if selectedIndex < len(ui.list.Items()) {
					item := ui.list.Items()[selectedIndex].(clusterItem)
					clusterID := ui.getClusterID(item.cluster)

					if item.cluster.ExistsInKubeconfig {
						if ui.unlockedClusters[clusterID] {
							// Re-lock the cluster
							delete(ui.unlockedClusters, clusterID)
							ui.message = "🔒 Cluster locked again - cannot be deselected"
						} else {
							// Unlock the cluster
							ui.unlockedClusters[clusterID] = true
							ui.message = "🔓 Cluster unlocked - can now be deselected"
						}
						ui.messageTimer = 50 // Show message for ~5 seconds

						// Update the list to reflect the new lock status
						ui.updateListWithPersistentSelections()
					} else {
						ui.message = "ℹ️  This cluster is not locked (new clusters are always selectable)"
						ui.messageTimer = 50
					}
				}
			}
		case "c":
			// Set current context
			if len(ui.list.Items()) > 0 {
				selectedIndex := ui.list.Index()
				if selectedIndex < len(ui.list.Items()) {
					item := ui.list.Items()[selectedIndex].(clusterItem)
					clusterID := ui.getClusterID(item.cluster)

					// Check if this cluster is already selected
					if !item.selected {
						ui.message = "⚠️  Please select this cluster first before setting it as current context"
						ui.messageTimer = 50
						return ui, tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
							return messageTimeoutMsg{}
						})
					}

					// Mark this cluster as the current context
					// First, clear any existing current context markers
					for i := range ui.clusters {
						ui.clusters[i].ContextName = strings.TrimSuffix(ui.clusters[i].ContextName, " (current)")
					}

					// Set the selected cluster as current context
					for i := range ui.clusters {
						if ui.getClusterID(ui.clusters[i]) == clusterID {
							ui.clusters[i].ContextName = ui.clusters[i].ContextName + " (current)"
							break
						}
					}

					ui.message = fmt.Sprintf("🎯 Set %s as current context", item.cluster.Name)
					ui.messageTimer = 50

					// Update the list to reflect the new current context
					ui.updateListWithPersistentSelections()
				}
			}
		case "left":
			// Switch to previous tab
			ui.tabIndex = (ui.tabIndex - 1 + len(ui.tabs)) % len(ui.tabs)
			// Update list with filtered clusters
			ui.updateListWithPersistentSelections()
			// Update selected cluster for details if details are shown
			if ui.showDetails {
				if len(ui.list.Items()) > 0 {
					selectedIndex := ui.list.Index()
					if selectedIndex < len(ui.list.Items()) {
						item := ui.list.Items()[selectedIndex].(clusterItem)
						ui.selectedCluster = &item.cluster
					}
				} else {
					// Clear selected cluster if no items in the new tab
					ui.selectedCluster = nil
				}
			}
		case "right":
			// Switch to next tab
			ui.tabIndex = (ui.tabIndex + 1) % len(ui.tabs)
			// Update list with filtered clusters
			ui.updateListWithPersistentSelections()
			// Update selected cluster for details if details are shown
			if ui.showDetails {
				if len(ui.list.Items()) > 0 {
					selectedIndex := ui.list.Index()
					if selectedIndex < len(ui.list.Items()) {
						item := ui.list.Items()[selectedIndex].(clusterItem)
						ui.selectedCluster = &item.cluster
					}
				} else {
					// Clear selected cluster if no items in the new tab
					ui.selectedCluster = nil
				}
			}
		case "enter":
			// Toggle selection
			if len(ui.list.Items()) > 0 {
				selectedIndex := ui.list.Index()
				if selectedIndex < len(ui.list.Items()) {
					item := ui.list.Items()[selectedIndex].(clusterItem)

					// Prevent deselection of pre-selected clusters that already exist in kubeconfig
					// UNLESS they have been unlocked by the user
					if item.cluster.ExistsInKubeconfig && item.selected && !ui.unlockedClusters[ui.getClusterID(item.cluster)] {
						// This cluster already exists and is selected - don't allow deselection unless unlocked
						ui.message = "🔒 This cluster is locked and cannot be deselected. Press 'U' to unlock it first."
						ui.messageTimer = 50 // Show message for ~5 seconds
						return ui, tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
							return messageTimeoutMsg{}
						})
					}

					item.selected = !item.selected
					// Update persistent selection tracking
					clusterID := ui.getClusterID(item.cluster)
					ui.selectedClusterIDs[clusterID] = item.selected

					// Update the cluster object's Selected field
					item.cluster.Selected = item.selected

					// Update the main clusters slice so the main app can see the selection status
					for i, mainCluster := range ui.clusters {
						if ui.getClusterID(mainCluster) == clusterID {
							ui.clusters[i].Selected = item.selected
							break
						}
					}

					// Debug logging
					ui.debugLog("🔍 DEBUG: Cluster %s selection changed to: %v\n", item.cluster.Name, item.selected)

					// Update the item in the list
					ui.list.Items()[selectedIndex] = item
					// Update selected cluster for details
					if ui.showDetails {
						ui.selectedCluster = &item.cluster
					}
				}
			}
		case " ":
			// Space to select/deselect
			if len(ui.list.Items()) > 0 {
				selectedIndex := ui.list.Index()
				if selectedIndex < len(ui.list.Items()) {
					item := ui.list.Items()[selectedIndex].(clusterItem)

					// Prevent deselection of pre-selected clusters that already exist in kubeconfig
					// UNLESS they have been unlocked by the user
					if item.cluster.ExistsInKubeconfig && item.selected && !ui.unlockedClusters[ui.getClusterID(item.cluster)] {
						// This cluster already exists and is selected - don't allow deselection unless unlocked
						ui.message = "🔒 This cluster is locked and cannot be deselected. Press 'U' to unlock it first."
						ui.messageTimer = 50 // Show message for ~5 seconds
						return ui, tea.Tick(time.Millisecond*100, func(t time.Time) tea.Msg {
							return messageTimeoutMsg{}
						})
					}

					item.selected = !item.selected
					// Update persistent selection tracking
					clusterID := ui.getClusterID(item.cluster)
					ui.selectedClusterIDs[clusterID] = item.selected

					// Update the cluster object's Selected field
					item.cluster.Selected = item.selected

					// Update the main clusters slice so the main app can see the selection status
					for i, mainCluster := range ui.clusters {
						if ui.getClusterID(mainCluster) == clusterID {
							ui.clusters[i].Selected = item.selected
							break
						}
					}

					// Update the item in the list
					ui.list.Items()[selectedIndex] = item
					// Update selected cluster for details
					if ui.showDetails {
						ui.selectedCluster = &item.cluster
					}
				}
			}
		}
	}

	var cmd tea.Cmd
	ui.list, cmd = ui.list.Update(msg)

	// Update selected cluster for details when navigating
	if ui.showDetails {
		if len(ui.list.Items()) > 0 {
			selectedIndex := ui.list.Index()
			if selectedIndex < len(ui.list.Items()) {
				item := ui.list.Items()[selectedIndex].(clusterItem)
				ui.selectedCluster = &item.cluster
			}
		} else {
			// Clear selected cluster if no items available
			ui.selectedCluster = nil
		}
	}

	return ui, cmd
}

func (ui OrbitUI) View() string {
	if ui.showingSplash {
		return ui.renderSplash()
	}

	// If showing context prompt, render that instead
	if ui.showingContextPrompt {
		helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Padding(1, 0)
		titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("170")).Padding(0, 1)

		title := titleStyle.Render("🎯 Select Context to Set as Current")
		help := helpStyle.Render("↑/↓: Navigate • Enter: Select • Ctrl+C: Cancel")

		mainContent := lipgloss.JoinVertical(
			lipgloss.Left,
			title,
			ui.contextSelectionList.View(),
			help,
		)

		return mainContent
	}

	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Padding(1, 0)
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("170")).Padding(0, 1)

	title := titleStyle.Render("🪐 Orbit - Multi-Cloud Provider Kubernetes Cluster Manager v" + ui.version + " - " + ui.updateMsg)
	help := helpStyle.Render("↑/↓: Navigate • Space/Enter: Select • ←/→: Switch Tabs • O: Toggle Details • U: Unlock/Lock Cluster • C: Set Current Context • Ctrl+C: Quit")
	legend := helpStyle.Render("✓: Selected • 🎯: Current context • 🔒: Locked (cannot be deselected) • 🔓: Unlocked (can be deselected) • ⚪: Not in kubeconfig • (Press 'U' to unlock locked clusters)")

	// Create tabs
	tabs := ui.renderTabs()

	// Show message if there is one
	messageDisplay := ""
	if ui.message != "" {
		messageStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("208")).Padding(0, 1) // Orange color for warnings
		messageDisplay = messageStyle.Render(ui.message)
	}

	// Create main content without help and legend (they will be pinned to bottom)
	mainContent := lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		tabs,
		messageDisplay,
		ui.list.View(),
	)

	// Create the help and legend section to be pinned at the bottom
	helpSection := lipgloss.JoinVertical(
		lipgloss.Left,
		help,
		legend,
	)

	if ui.showDetails && ui.selectedCluster != nil {
		// Create details pane with fixed width
		detailsPaneWidth := 120
		if ui.windowWidth < 160 {
			detailsPaneWidth = 80
		}

		// Create details pane with proper styling
		detailsPane := ui.renderDetailsPane()

		// Create a bordered details pane with fixed width
		borderedDetails := lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240")).
			Padding(1, 2).
			Width(detailsPaneWidth).
			MaxWidth(detailsPaneWidth).
			Render(detailsPane)

		// Create the main content area with details using absolute positioning
		// The list maintains its full width, and details pane is positioned to the right
		mainWithDetails := lipgloss.JoinHorizontal(
			lipgloss.Top,
			mainContent, // Keep the original mainContent unchanged
			"  ",        // Small gap between panes
			borderedDetails,
		)

		// Combine main content with help section pinned at bottom
		return lipgloss.JoinVertical(
			lipgloss.Left,
			mainWithDetails,
			"", // Spacer
			helpSection,
		)
	}

	// Combine main content with help section pinned at bottom
	return lipgloss.JoinVertical(
		lipgloss.Left,
		mainContent,
		"", // Spacer
		helpSection,
	)
}

func (ui *OrbitUI) renderSplash() string {
	// Responsive logo sizing based on terminal width:
	// - < 80 chars: Very compact ASCII art logo
	// - 80-120 chars: Medium ASCII art logo
	// - > 120 chars: Full detailed ASCII art logo
	var logo string
	if ui.windowWidth > 0 && ui.windowWidth < 80 {
		// Very compact logo for small terminals
		logo = `
  ██████╗ ██████╗ ██████╗ ██╗████████╗
 ██╔═══██╗██╔══██╗██╔══██╗██║╚══██╔══╝
 ██║   ██║██████╔╝██████╔╝██║   ██║   
 ██║   ██║██╔══██╗██╔══██╗██║   ██║   
 ╚██████╔╝██║  ██║██████╔╝██║   ██║   
  ╚═════╝ ╚═╝  ╚═╝╚═════╝ ╚═╝   ╚═╝   
`
	} else if ui.windowWidth > 0 && ui.windowWidth < 180 {
		// Medium logo for medium terminals
		logo = `
    ██████╗ ██████╗ ██████╗ ██╗████████╗
   ██╔═══██╗██╔══██╗██╔══██╗██║╚══██╔══╝
   ██║   ██║██████╔╝██████╔╝██║   ██║   
   ██║   ██║██╔══██╗██╔══██╗██║   ██║   
   ╚██████╔╝██║  ██║██████╔╝██║   ██║   
    ╚═════╝ ╚═╝  ╚═╝╚═════╝ ╚═╝   ╚═╝   
`
	} else {
		// Full logo for larger terminals
		logo = `
	                .                                            .	                .                                            .
     *   .                  .              .        .   *          .     *   .                  .              .        .   *      
            _______                    _____                     _____                     _____                _____                     
           /::\    \                  /\    \ .                 /\    \                   /\    \              /\    \              
          /::::\    \                /::\    \ .          .    /::\    \                 /::\    \            /::\    \      *      
   '     /::::::\    \              /::::\    \               /::::\    \                \:::\    \           \:::\    \           .
        /::::::::\    \            /::::::\    \        .    /::::::\    \                \:::\    \           \:::\    \   .       
  *    /:::/~~\:::\    \          /:::/\:::\    \   .       /:::/\:::\    \                \:::\    \           \:::\    \       .  
 .    /:::/    \:::\    \        /:::/__\:::\    \     .   /:::/__\:::\    \                \:::\    \           \:::\    \        
     /:::/    / \:::\    \      /::::\   \:::\    \    .  /::::\   \:::\    \               /::::\    \          /::::\    \    .   
.   /:::/____/   \:::\____\    /::::::\   \:::\    \     /::::::\   \:::\    \     ____    /::::::\    \        /::::::\    \      
   |:::|    |     |:::|    |  /:::/\:::\   \:::\____\   /:::/\:::\   \:::\ ___\   /\   \  /:::/\:::\    \      /:::/\:::\    \     .
   |:::|____|     |:::|    | /:::/  \:::\   \:::|    | /:::/__\:::\   \:::|    | /::\   \/:::/  \:::\____\    /:::/  \:::\____\    
    \:::\    \   /:::/    /  \::/   |::::\  /:::|____| \:::\   \:::\  /:::|____| \:::\  /:::/    \::/    /   /:::/    \::/    /  . 
 .   \:::\    \ /:::/    /    \/____|:::::\/:::/    /   \:::\   \:::\/:::/    /   \:::\/:::/    / \/____/   /:::/    / \/____/   
      \:::\    /:::/    /           |:::::::::/    /   . \:::\   \::::::/    /     \::::::/    /           /:::/    /            *  
  *    \:::\__/:::/    /            |::|\::::/    /       \:::\   \::::/    /       \::::/____/           /:::/    /     .          
        \::::::::/    /             |::| \::/____/         \:::\  /:::/    /         \:::\    \          /:::/    /          *  .    
         \::::::/    /              |::|  ~|         .      \:::\/:::/    /           \:::\    \        /:::/    /    .       .        
.   *     \::::/    /       *       |::|   |                 \::::::/    /             \:::\    \      /:::/    /      .         .                
           \__/____/           .    \::|   |      .     .     \::::/    /               \:::\____\     \::/    /                          
  .             *      *             \:|   |        .          \__/____/                 \::/    /      \/____/        .          *                
      .          .      '             \|___|                                              \/____/                           .       
	                .                                            .	                .                             .              . 
     *   .                  .              .        .   *          .     *   .                  .              .        .   *      
	                       \          .                         .    	                       \          .                         .
____^/\___^--____/\____O______________/\/\---/\___________---__________________^/\___^--____/\____O______________/\/\---/\__________
   /\^   ^  ^    ^                  ^^ ^  '\ ^          ^       ---   /\^   ^  ^    ^                  ^^ ^  '\ ^          ^       --
         --           -            --  -      -         ---  __       ^         --           -            --  -      -         ---  _
   --  __                      ___--  ^  ^                         --  __   --  __                      ___--  ^  ^                  
`
	}

	title := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("255")).
		Render("Orbit🪐")

	subtitle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Render("Multi-Cloud Kubernetes Cluster Management")
	subsubsubtitle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Render("v" + ui.version)
	subsubtitle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Render("by Ryan J - GitLab/RMJx1")
	loading := lipgloss.NewStyle().
		Foreground(lipgloss.Color("240")).
		Render("Loading... Press any key to skip")
	logoRender := lipgloss.NewStyle().
		Foreground(lipgloss.Color("255")). // Bright blue
		Render(logo)

	content := lipgloss.JoinVertical(
		lipgloss.Center,
		logoRender,
		"",
		title,
		subtitle,
		subsubsubtitle,
		subsubtitle,
		"",
		loading,
	)

	// Get terminal dimensions and center perfectly
	// Use actual terminal dimensions if available, otherwise default
	width := ui.windowWidth
	height := ui.windowHeight
	if width == 0 {
		width = 120 // Default width
	}
	if height == 0 {
		height = 30 // Default height
	}

	return lipgloss.Place(
		width,  // Use actual or default terminal width
		height, // Use actual or default terminal height
		lipgloss.Center,
		lipgloss.Center,
		content,
	)
}

func (ui *OrbitUI) renderTabs() string {
	baseTabStyle := lipgloss.NewStyle().
		Padding(0, 1).
		Border(lipgloss.RoundedBorder())

	var tabs []string
	for i, tab := range ui.tabs {
		// Get CSP brand color for each tab
		var brandColor lipgloss.Color
		switch tab {
		case "AWS EKS":
			brandColor = lipgloss.Color("#FF9900") // AWS Orange
		case "Google GKE":
			brandColor = lipgloss.Color("#00d75f") // Google Blue
		case "Azure AKS":
			brandColor = lipgloss.Color("#0078D4") // Azure Blue
		case "Oracle OKE":
			brandColor = lipgloss.Color("#FF0000") // Oracle Red
		default:
			brandColor = lipgloss.Color("240") // Gray fallback
		}

		if i == ui.tabIndex {
			// Active tab with CSP brand color
			activeTabStyle := baseTabStyle.Copy().
				BorderForeground(brandColor).
				Foreground(brandColor)
			tabs = append(tabs, activeTabStyle.Render(tab))
		} else {
			// Inactive tab with CSP brand color border
			inactiveTabStyle := baseTabStyle.Copy().
				BorderForeground(brandColor).
				Foreground(lipgloss.Color("240"))
			tabs = append(tabs, inactiveTabStyle.Render(tab))
		}
	}

	return lipgloss.JoinHorizontal(lipgloss.Left, tabs...)
}

func (ui *OrbitUI) renderDetailsPane() string {
	if ui.selectedCluster == nil {
		return "No cluster selected\n\nSwitch to a tab with clusters\nor select a cluster to view details"
	}

	cluster := *ui.selectedCluster

	// Color code based on provider
	var color lipgloss.Color
	switch cluster.Provider {
	case "AWS EKS":
		color = lipgloss.Color("214") // Yellow/Orange
	case "Google GKE":
		color = lipgloss.Color("#00d75f") // Green
	case "Azure AKS":
		color = lipgloss.Color("39") // Blue
	case "Oracle OKE":
		color = lipgloss.Color("#FF0000") // Red (124)
	default:
		color = lipgloss.Color("240") // Gray
	}

	// Helper function for word wrapping
	wrapText := func(text string, maxWidth int) string {
		if len(text) <= maxWidth {
			return text
		}

		var lines []string
		currentLine := ""

		// Split by common delimiters to break at logical points
		parts := strings.FieldsFunc(text, func(r rune) bool {
			return r == '/' || r == ':' || r == '-' || r == '_' || r == ' '
		})

		for i, part := range parts {
			// Add delimiter back (except for the last part)
			if i < len(parts)-1 {
				// Find the delimiter that was used
				delimiter := ""
				for _, char := range text {
					if char == '/' || char == ':' || char == '-' || char == '_' || char == ' ' {
						delimiter = string(char)
						break
					}
				}
				part += delimiter
			}

			if len(currentLine)+len(part) <= maxWidth {
				currentLine += part
			} else {
				if currentLine != "" {
					lines = append(lines, currentLine)
				}
				currentLine = part
			}
		}

		if currentLine != "" {
			lines = append(lines, currentLine)
		}

		return strings.Join(lines, "\n")
	}

	// Create a more compact and organized details view
	header := lipgloss.NewStyle().Bold(true).Foreground(color).Render("📋 CLUSTER DETAILS")

	// Basic info section
	basicInfo := []string{
		lipgloss.NewStyle().Bold(true).Render("Name:") + " " + lipgloss.NewStyle().Foreground(color).Render(cluster.Name),
		lipgloss.NewStyle().Bold(true).Render("Provider:") + " " + lipgloss.NewStyle().Foreground(color).Render(cluster.Provider),
		lipgloss.NewStyle().Bold(true).Render("Region:") + " " + lipgloss.NewStyle().Foreground(color).Render(cluster.Region),
		lipgloss.NewStyle().Bold(true).Render("Status:") + " " + lipgloss.NewStyle().Foreground(color).Render(cluster.Status),
		lipgloss.NewStyle().Bold(true).Render("Version:") + " " + lipgloss.NewStyle().Foreground(color).Render(cluster.Version),
		lipgloss.NewStyle().Bold(true).Render("Created:") + " " + lipgloss.NewStyle().Foreground(color).Render(cluster.CreatedAt.Format("2006-01-02")),
	}

	// Add subscription/project information based on provider
	var subscriptionInfo []string
	switch cluster.Provider {
	case "AWS EKS":
		// For AWS, show the account ID from the ARN
		if strings.HasPrefix(cluster.ResourceID, "arn:aws:eks:") {
			parts := strings.Split(strings.TrimPrefix(cluster.ResourceID, "arn:aws:eks:"), ":")
			if len(parts) >= 2 {
				accountID := parts[1]
				subscriptionInfo = append(subscriptionInfo, lipgloss.NewStyle().Bold(true).Render("Account:")+" "+lipgloss.NewStyle().Foreground(color).Render(accountID))
			}
		}
	case "Google GKE":
		// For GCP, show the project ID
		if cluster.Project != "" {
			subscriptionInfo = append(subscriptionInfo, lipgloss.NewStyle().Bold(true).Render("Project:")+" "+lipgloss.NewStyle().Foreground(color).Render(cluster.Project))
		}
	case "Oracle OKE":
		// For OKE, show the compartment ID
		if cluster.Project != "" {
			subscriptionInfo = append(subscriptionInfo, lipgloss.NewStyle().Bold(true).Render("Compartment:")+" "+lipgloss.NewStyle().Foreground(color).Render(cluster.Project))
		}
	case "Azure AKS":
		// For Azure, show the subscription ID from the resource ID
		if strings.HasPrefix(cluster.ResourceID, "/subscriptions/") {
			parts := strings.Split(strings.TrimPrefix(cluster.ResourceID, "/subscriptions/"), "/")
			if len(parts) >= 1 {
				subscriptionID := parts[0]
				subscriptionInfo = append(subscriptionInfo, lipgloss.NewStyle().Bold(true).Render("Subscription:")+" "+lipgloss.NewStyle().Foreground(color).Render(subscriptionID))
			}
		}
		// Also show resource group
		if cluster.Project != "" {
			subscriptionInfo = append(subscriptionInfo, lipgloss.NewStyle().Bold(true).Render("Resource Group:")+" "+lipgloss.NewStyle().Foreground(color).Render(cluster.Project))
		}
	}

	// Resource ID section with full display
	resourceHeader := lipgloss.NewStyle().Bold(true).Foreground(color).Render("🔗 RESOURCE ID")
	resourceID := lipgloss.NewStyle().Foreground(color).Render(wrapText(cluster.ResourceID, 120))

	// Public/Private section
	publicPrivateHeader := lipgloss.NewStyle().Bold(true).Foreground(color).Render("📡 PUBLIC/PRIVATE")
	publicPrivateStatus := "Private"
	if cluster.IsPublic {
		publicPrivateStatus = "Public"
	}
	publicPrivate := lipgloss.NewStyle().Foreground(color).Render(publicPrivateStatus)

	// Endpoint section
	endpointHeader := lipgloss.NewStyle().Bold(true).Foreground(color).Render("🌐 ENDPOINT")
	endpoint := lipgloss.NewStyle().Foreground(color).Render(wrapText(cluster.Endpoint, 120))

	// Context section
	contextHeader := lipgloss.NewStyle().Bold(true).Foreground(color).Render("📝 CONTEXT")
	context := lipgloss.NewStyle().Foreground(color).Render(wrapText(cluster.ContextName, 120))

	// Kubeconfig section
	kubeconfigHeader := lipgloss.NewStyle().Bold(true).Foreground(color).Render("🛰️ KUBECONFIG STATUS")
	var kubeconfigStatus string
	if cluster.ExistsInKubeconfig {
		if cluster.IsCurrentContext {
			kubeconfigStatus = lipgloss.NewStyle().Foreground(lipgloss.Color("#00d75f")).Render("🔵 CURRENT CONTEXT") // Green
		} else {
			kubeconfigStatus = lipgloss.NewStyle().Foreground(lipgloss.Color("214")).Render("✓ EXISTS AS: " + cluster.ExistingContext) // Yellow/Orange
		}
	} else {
		kubeconfigStatus = lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("⚪ NOT IN KUBECONFIG") // Gray
	}

	// Combine all sections with consistent spacing
	sections := []string{
		header,
		"",
		strings.Join(basicInfo, "\n"),
	}

	// Add subscription/project information if available
	if len(subscriptionInfo) > 0 {
		sections = append(sections, "", strings.Join(subscriptionInfo, "\n"))
	}

	sections = append(sections,
		"",
		resourceHeader,
		resourceID,
		"",
		endpointHeader,
		endpoint,
		"",
		contextHeader,
		context,
		"",
		kubeconfigHeader,
		kubeconfigStatus,
		"",
		publicPrivateHeader,
		publicPrivate,
	)

	return lipgloss.JoinVertical(lipgloss.Left, sections...)
}

// Message types
type splashFinishedMsg struct{}
type messageTimeoutMsg struct{}

// List item implementation
type clusterItem struct {
	cluster    providers.Cluster
	selected   bool
	isUnlocked bool // Track if this cluster has been unlocked by the user
}

type contextSelectionItem struct {
	cluster providers.Cluster
}

func (i clusterItem) Title() string {
	// Color-coded status based on provider
	var status string
	switch i.cluster.Status {
	case "RUNNING", "ACTIVE":
		status = "🟢" // Green for active
	case "STOPPED":
		status = "🔴" // Red for stopped
	case "STOPPING", "STARTING":
		status = "🟡" // Yellow for stopping/starting state
	case "ERROR", "FAILED":
		status = "🔴" // Red for error states
	default:
		status = "⚠️ " // Warning for other/unknown states
	}

	selected := " "
	if i.selected {
		selected = "✓"
	}

	// Show current context indicator
	existingIndicator := ""
	if i.cluster.IsCurrentContext {
		// This cluster is the current context in kubeconfig
		existingIndicator = " 🎯" // Target icon for current context
	} else if strings.Contains(i.cluster.ContextName, "(current)") {
		// This cluster is marked as current in this session
		existingIndicator = " 🎯" // Target icon for current context (user-selected in this session)
	} else if i.cluster.ExistsInKubeconfig {
		// This cluster exists in kubeconfig but is not current
		existingIndicator = " 🔒" // Lock for pre-selected clusters
	}

	// Use plain cluster name without color styling
	return fmt.Sprintf("%s %s %s%s (%s)", selected, status, i.cluster.Name, existingIndicator, i.cluster.Provider)
}

func (i clusterItem) Description() string {
	// Display a very compact version of the resource identifier without ANSI colors
	var resourceID string
	switch i.cluster.Provider {
	case "AWS EKS":
		// For AWS EKS, compact to: region/cluster-name
		if strings.HasPrefix(i.cluster.ResourceID, "arn:aws:eks:") {
			parts := strings.Split(strings.TrimPrefix(i.cluster.ResourceID, "arn:aws:eks:"), ":")
			if len(parts) >= 3 {
				region := parts[0]
				clusterName := strings.TrimPrefix(parts[2], "cluster/")
				resourceID = fmt.Sprintf("%s/%s", region, clusterName)
			} else {
				resourceID = i.cluster.ResourceID
			}
		} else {
			resourceID = i.cluster.ResourceID
		}
	case "Oracle OKE":
		// For OKE, compact to: realm/region/unique-id
		if strings.Contains(i.cluster.ResourceID, "ocid1") {
			parts := strings.Split(i.cluster.ResourceID, ".")
			if len(parts) >= 5 {
				region := parts[3]
				realm := parts[2]
				uuid := parts[4]
				resourceID = fmt.Sprintf("%s/%s/%s", realm, region, uuid)
			} else {
				resourceID = i.cluster.ResourceID
			}
		} else {
			resourceID = i.cluster.ResourceID
		}
	case "Google GKE":
		// For GKE, compact to: region/name
		if strings.Contains(i.cluster.ResourceID, "/projects/") {
			parts := strings.Split(i.cluster.ResourceID, "/")
			if len(parts) >= 6 {
				region := parts[4]
				name := parts[6]
				resourceID = fmt.Sprintf("%s/%s", region, name)
			} else {
				resourceID = i.cluster.ResourceID
			}
		} else {
			resourceID = i.cluster.ResourceID
		}
	case "Azure AKS":
		// For Azure AKS, compact to: rg/name
		if strings.Contains(i.cluster.ResourceID, "/subscriptions/") {
			parts := strings.Split(i.cluster.ResourceID, "/")
			if len(parts) >= 9 {
				rg := parts[4]
				name := parts[8]
				resourceID = fmt.Sprintf("%s/%s", rg, name)
			} else {
				resourceID = i.cluster.ResourceID
			}
		} else {
			resourceID = i.cluster.ResourceID
		}
	default:
		resourceID = i.cluster.ResourceID
	}

	// Add compact kubeconfig status information
	kubeconfigInfo := ""
	if i.cluster.IsCurrentContext {
		kubeconfigInfo = " | 🎯 Current Context"
	} else if strings.Contains(i.cluster.ContextName, "(current)") {
		kubeconfigInfo = " | 🎯 Current Context"
	} else if i.cluster.ExistsInKubeconfig {
		if i.isUnlocked {
			kubeconfigInfo = fmt.Sprintf(" | ✓ %s (Unlocked)", i.cluster.ExistingContext)
		} else {
			kubeconfigInfo = fmt.Sprintf(" | ✓ %s (Locked)", i.cluster.ExistingContext)
		}
	} else {
		kubeconfigInfo = " | ⚪ New"
	}

	// Add subscription/project information to the description without ANSI colors
	var subscriptionInfo string
	switch i.cluster.Provider {
	case "AWS EKS":
		// For AWS, show account ID
		if strings.HasPrefix(i.cluster.ResourceID, "arn:aws:eks:") {
			parts := strings.Split(strings.TrimPrefix(i.cluster.ResourceID, "arn:aws:eks:"), ":")
			if len(parts) >= 2 {
				accountID := parts[1]
				subscriptionInfo = fmt.Sprintf(" | Account: %s", accountID)
			}
		}
	case "Google GKE":
		// For GCP, show project ID
		if i.cluster.Project != "" {
			subscriptionInfo = fmt.Sprintf(" | Project: %s", i.cluster.Project)
		}
	case "Azure AKS":
		// For Azure, show subscription ID
		if strings.HasPrefix(i.cluster.ResourceID, "/subscriptions/") {
			parts := strings.Split(strings.TrimPrefix(i.cluster.ResourceID, "/subscriptions/"), "/")
			if len(parts) >= 1 {
				subscriptionID := parts[0]
				subscriptionInfo = fmt.Sprintf(" | Sub: %s", subscriptionID)
			}
		}
	}

	// Create a two-line description to prevent truncation
	line1 := fmt.Sprintf("Region: %s | Version: %s | Status: %s | ID: %s",
		i.cluster.Region, i.cluster.Version, i.cluster.Status, resourceID)
	line2 := fmt.Sprintf("%s%s", subscriptionInfo, kubeconfigInfo)

	// Remove leading " | " from line2 if it exists
	line2 = strings.TrimPrefix(line2, " | ")

	// If line2 is empty, just return line1
	if line2 == "" {
		return line1
	}

	return fmt.Sprintf("%s\n%s", line1, line2)
}

func (i clusterItem) FilterValue() string {
	// Return cluster name for filtering (though filtering is disabled)
	return i.cluster.Name
}

func (i contextSelectionItem) Title() string {
	// Use plain cluster name without color styling
	return fmt.Sprintf("🎯 %s (%s)", i.cluster.Name, i.cluster.Provider)
}

func (i contextSelectionItem) Description() string {
	return fmt.Sprintf("Context: %s | Region: %s", i.cluster.ContextName, i.cluster.Region)
}

func (i contextSelectionItem) FilterValue() string {
	return i.cluster.Name
}
