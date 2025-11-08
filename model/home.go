package model

import (
	"fmt"
	"time"

	"github.com/bgreenwell/dbtop/components"
	"github.com/bgreenwell/dbtop/dbx"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/databricks/databricks-sdk-go/service/compute"
	"github.com/databricks/databricks-sdk-go/service/jobs"
	"github.com/databricks/databricks-sdk-go/service/sql"
)

type homeModel struct {
	clusters []compute.ClusterDetails
	jobs     []jobs.BaseRun
	queries  []sql.QueryInfo
	// loading states
	loadingClusters bool
	loadingJobs     bool
	loadingQueries  bool
	err             error
	width           int
	height          int
}

func newHomeModel() homeModel {
	return homeModel{
		loadingClusters: true,
		loadingJobs:     true,
		loadingQueries:  true,
	}
}

func (m homeModel) Init() tea.Cmd {
	return tea.Batch(
		getHomeClustersCmd(),
		getHomeJobsCmd(),
		getHomeQueriesCmd(),
	)
}

// -- COMMANDS FOR HOME VIEW --
func getHomeClustersCmd() tea.Cmd {
	return func() tea.Msg {
		// For now, just get all clusters. We can filter later.
		clusters, err := dbx.GetClusters()
		if err != nil {
			return ErrorMsg{Err: err}
		}
		return HomeClustersLoaded{Clusters: clusters}
	}
}

func getHomeJobsCmd() tea.Cmd {
	return func() tea.Msg {
		jobs, err := dbx.GetActiveJobRuns()
		if err != nil {
			return ErrorMsg{Err: err}
		}
		return HomeJobsLoaded{Jobs: jobs}
	}
}

func getHomeQueriesCmd() tea.Cmd {
	return func() tea.Msg {
		queries, err := dbx.GetRunningQueries()
		if err != nil {
			return ErrorMsg{Err: err}
		}
		return HomeQueriesLoaded{Queries: queries}
	}
}

func (m homeModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case HomeClustersLoaded:
		m.clusters = msg.Clusters
		m.loadingClusters = false
	case HomeJobsLoaded:
		m.jobs = msg.Jobs
		m.loadingJobs = false
	case HomeQueriesLoaded:
		m.queries = msg.Queries
		m.loadingQueries = false
	case ErrorMsg:
		m.err = msg.Err
	}
	return m, nil
}

func (m homeModel) View() string {
	if m.err != nil {
		return components.ErrorStyle.Render("Error: " + m.err.Error())
	}

	// Calculate available space for content
	contentHeight := m.height - 2 // Subtract 2 for padding
	contentWidth := m.width - 2   // Subtract 2 for padding

	// Divide height for three sections
	sectionHeight := contentHeight / 3

	clusters := m.renderSection("Running Clusters", m.loadingClusters, len(m.clusters), func(i int) string {
		c := m.clusters[i]
		return fmt.Sprintf("%s (%s)", c.ClusterName, c.State)
	}, contentWidth, sectionHeight)

	jobs := m.renderSection("Active Job Runs", m.loadingJobs, len(m.jobs), func(i int) string {
		j := m.jobs[i]
		return fmt.Sprintf("%s (Run ID: %d)", j.RunName, j.RunId)
	}, contentWidth, sectionHeight)

	queries := m.renderSection("Running SQL Queries", m.loadingQueries, len(m.queries), func(i int) string {
		q := m.queries[i]
		return fmt.Sprintf("Query by %s (%.2fs)", q.UserName, time.Duration(q.Duration).Seconds())
	}, contentWidth, sectionHeight)

	return components.AppStyle.
		Width(m.width).
		Height(m.height).
		Render(
			lipgloss.JoinVertical(lipgloss.Left, clusters, jobs, queries),
		)
}

func (m homeModel) renderSection(title string, loading bool, count int, getItem func(i int) string, width, height int) string {
	body := ""
	if loading {
		body = "Loading..."
	} else if count == 0 {
		body = "None."
	} else {
		// Limit items to fit in the section height
		maxItems := height - 2 // Subtract 2 for header and potential border/padding
		if maxItems < 0 {
			maxItems = 0
		}
		for i := 0; i < count && i < maxItems; i++ {
			body += getItem(i) + "\n"
		}
	}
	return lipgloss.JoinVertical(lipgloss.Left,
		components.SectionHeaderStyle.Width(width).Render(title),
		lipgloss.NewStyle().Width(width).Height(height-lipgloss.Height(components.SectionHeaderStyle.Render(title))).Render(body),
	)
}
