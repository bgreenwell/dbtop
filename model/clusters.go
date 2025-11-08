package model

import (
	"fmt"
	"time"

	"github.com/bgreenwell/dbtop/components"
	"github.com/bgreenwell/dbtop/dbx"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/databricks/databricks-sdk-go/service/compute"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// Price map for AWS instances (example, can be expanded)
var instancePrices = map[string]float64{
	"i3.xlarge":    0.58,
	"i3.2xlarge":   1.16,
	"m5d.large":    0.113,
	"m5d.xlarge":   0.226,
	"m5d.2xlarge":  0.452,
	"c5d.2xlarge":  0.432,
	// Add other instance types as needed
}

type clustersModel struct {
	table  table.Model
	err    error
	status string
	width  int
	height int
}

func newClustersModel() clustersModel {
	t := table.New(
		table.WithColumns(getClusterColumns()),
		table.WithFocused(true),
	)

	s := table.DefaultStyles()
	s.Header = components.TableHeaderStyle
	s.Selected = components.TableSelectedStyle
	t.SetStyles(s)

	return clustersModel{table: t, status: "Loading clusters..."}
}

func (m clustersModel) Init() tea.Cmd {
	return getClustersCmd
}

func getClustersCmd() tea.Msg {
	clusters, err := dbx.GetClusters()
	if err != nil {
		return ErrorMsg{Err: err}
	}
	return ClustersLoadedMsg{Clusters: clusters}
}

func (m clustersModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case ClustersLoadedMsg:
		m.table.SetRows(generateClusterRows(msg.Clusters))
		m.status = fmt.Sprintf("Refreshed. %d clusters.", len(msg.Clusters))
	case ErrorMsg:
		m.err = msg.Err
		m.status = components.ErrorStyle.Render("Error: " + msg.Err.Error())
	case refreshMsg:
		m.status = "Refreshing..."
		cmds = append(cmds, getClustersCmd, tea.Tick(10*time.Second, func(t time.Time) tea.Msg {
			return refreshMsg{}
		}))
	case tea.KeyMsg:
		// "q" is handled by the main model
		// "r" is handled globally in main model for now, but could be here
	}
	m.table, cmd = m.table.Update(msg)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m clustersModel) View() string {
	// Calculate available space for the table
	tableHeight := m.height - lipgloss.Height(m.statusBarView()) - 2
	tableWidth := m.width - 2

	m.table.SetHeight(tableHeight)
	m.table.SetWidth(tableWidth)

	return components.AppStyle.
		Width(m.width).
		Height(m.height).
		Render(
			lipgloss.JoinVertical(lipgloss.Left, m.table.View(), m.statusBarView()),
		)
}

func (m clustersModel) statusBarView() string {
	return components.StatusMessageStyle.
		Width(m.width - 2).
		Render(m.status)
}

func getClusterColumns() []table.Column {
	return []table.Column{
		{Title: "Name", Width: 30},
		{Title: "State", Width: 10},
		{Title: "Uptime", Width: 10},
		{Title: "Owner", Width: 20},
		{Title: "Est. Cost/Hr", Width: 15},
	}
}

func generateClusterRows(clusters []compute.ClusterDetails) []table.Row {
	rows := make([]table.Row, len(clusters))
	caser := cases.Title(language.English)
	for i, c := range clusters {
		uptime := "n/a"
		if c.StartTime != 0 {
			uptime = time.Since(time.Unix(c.StartTime/1000, 0)).Round(time.Second).String()
		}

		cost := 0.0
		driverCost, ok := instancePrices[c.DriverNodeTypeId]
		if ok {
			cost += driverCost
		}
		workerCost, ok := instancePrices[c.NodeTypeId]
		if ok {
			cost += float64(c.NumWorkers) * workerCost
		}
		costStr := fmt.Sprintf("$%.2f", cost)
		if cost == 0.0 {
			costStr = "n/a"
		}

		rows[i] = table.Row{
			c.ClusterName,
			caser.String(string(c.State)),
			uptime,
			c.CreatorUserName,
			costStr,
		}
	}
	return rows
}
