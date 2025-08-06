package ui

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/rmjx1/orbit/internal/providers"
)

type OrbitUI struct {
	list list.Model
}

func NewOrbitUI() *OrbitUI {
	return &OrbitUI{}
}

func (ui *OrbitUI) SelectClusters(clusters []providers.Cluster) ([]providers.Cluster, error) {
	if len(clusters) == 0 {
		return nil, fmt.Errorf("no clusters to select from")
	}

	// Convert clusters to list items
	items := make([]list.Item, len(clusters))
	for i, cluster := range clusters {
		items[i] = clusterItem{cluster: cluster}
	}

	// Create the list
	l := list.New(items, list.NewDefaultDelegate(), 0, 0)
	l.Title = "Select Kubernetes Clusters"
	l.SetShowHelp(true)
	l.SetShowStatusBar(true)
	l.SetFilteringEnabled(true)
	l.SetShowTitle(true)
	l.SetSize(80, 20)

	ui.list = l

	// Run the program
	p := tea.NewProgram(ui, tea.WithAltScreen())
	m, err := p.Run()
	if err != nil {
		return nil, fmt.Errorf("failed to run UI: %w", err)
	}

	// Get selected items
	model := m.(OrbitUI)
	var selectedClusters []providers.Cluster
	
	for _, item := range model.list.Items() {
		if clusterItem, ok := item.(clusterItem); ok && clusterItem.selected {
			selectedClusters = append(selectedClusters, clusterItem.cluster)
		}
	}

	return selectedClusters, nil
}

// Bubble Tea model methods
func (ui OrbitUI) Init() tea.Cmd {
	return nil
}

func (ui OrbitUI) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch keypress := msg.String(); keypress {
		case "ctrl+c", "q":
			return ui, tea.Quit
		case "enter":
			// Toggle selection
			if len(ui.list.Items()) > 0 {
				selectedIndex := ui.list.Index()
				if selectedIndex < len(ui.list.Items()) {
					item := ui.list.Items()[selectedIndex].(clusterItem)
					item.selected = !item.selected
					ui.list.Items()[selectedIndex] = item
				}
			}
		case " ":
			// Space to select/deselect
			if len(ui.list.Items()) > 0 {
				selectedIndex := ui.list.Index()
				if selectedIndex < len(ui.list.Items()) {
					item := ui.list.Items()[selectedIndex].(clusterItem)
					item.selected = !item.selected
					ui.list.Items()[selectedIndex] = item
				}
			}
		}
	}

	var cmd tea.Cmd
	ui.list, cmd = ui.list.Update(msg)
	return ui, cmd
}

func (ui OrbitUI) View() string {
	helpStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Padding(1, 0)
	titleStyle := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("170")).Padding(0, 1)
	
	title := titleStyle.Render("🚀 Orbit - Kubernetes Cluster Manager")
	help := helpStyle.Render("↑/↓: Navigate • Space/Enter: Select • Ctrl+C: Quit • /: Filter")
	
	return lipgloss.JoinVertical(
		lipgloss.Left,
		title,
		ui.list.View(),
		help,
	)
}

// List item implementation
type clusterItem struct {
	cluster  providers.Cluster
	selected bool
}

func (i clusterItem) Title() string {
	status := "●"
	if i.cluster.Status == "RUNNING" || i.cluster.Status == "ACTIVE" {
		status = "🟢"
	} else if i.cluster.Status == "STOPPED" || i.cluster.Status == "STOPPING" {
		status = "🔴"
	} else {
		status = "🟡"
	}
	
	selected := " "
	if i.selected {
		selected = "✓"
	}
	
	return fmt.Sprintf("%s %s %s (%s)", selected, status, i.cluster.Name, i.cluster.Provider)
}

func (i clusterItem) Description() string {
	return fmt.Sprintf("Region: %s | Version: %s | Created: %s", 
		i.cluster.Region, 
		i.cluster.Version, 
		i.cluster.CreatedAt.Format("2006-01-02"))
}

func (i clusterItem) FilterValue() string {
	return i.cluster.Name
} 