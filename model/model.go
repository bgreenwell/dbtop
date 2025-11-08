package model

import (
	"github.com/charmbracelet/bubbletea"
	"github.com/databricks/databricks-sdk-go/service/compute"
	"github.com/databricks/databricks-sdk-go/service/jobs"
	"github.com/databricks/databricks-sdk-go/service/sql"
)

// -- MESSAGES --
type ErrorMsg struct{ Err error }
type refreshMsg struct{}

// For dedicated views
type ClustersLoadedMsg struct{ Clusters []compute.ClusterDetails }
type WarehousesLoadedMsg struct{ Warehouses []sql.EndpointInfo }
type JobsLoadedMsg struct{ Jobs []jobs.BaseRun }
type JobRunStateLoadedMsg struct{ Run jobs.Run }

// For Home view
type HomeClustersLoaded struct{ Clusters []compute.ClusterDetails }
type HomeJobsLoaded struct{ Jobs []jobs.BaseRun }
type HomeQueriesLoaded struct{ Queries []sql.QueryInfo }


// -- VIEWS --
type view int

const (
	HomeView view = iota // Home is the new default
	WarehousesView
	ClustersView
	JobsView
)

// -- MODEL --
type Model struct {
	activeView    view
	home          homeModel
	warehouses    warehousesModel
	jobs          jobsModel
	clusters      clustersModel
	err           error
	viewsInitialized map[view]bool
	width         int
	height        int
}

func New() Model {
	return Model{
		activeView:    HomeView,
		home:          newHomeModel(),
		warehouses:    newWarehousesModel(),
		jobs:          newJobsModel(),
		clusters:      newClustersModel(),
		viewsInitialized: make(map[view]bool),
	}
}

func (m Model) Init() tea.Cmd {
	// Initialize the first view
	m.viewsInitialized[m.activeView] = true
	return m.home.Init()
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit
		case "h":
			m.activeView = HomeView
		case "w":
			m.activeView = WarehousesView
		case "c":
			m.activeView = ClustersView
		case "j":
			m.activeView = JobsView
		case "r":
			switch m.activeView {
			case HomeView:
				cmd = m.home.Init()
			case WarehousesView:
				cmd = m.warehouses.Init()
			case ClustersView:
				cmd = m.clusters.Init()
			case JobsView:
				cmd = m.jobs.Init()
			}
			cmds = append(cmds, cmd)
		}
		// If the view has not been initialized yet, do it now
		if !m.viewsInitialized[m.activeView] {
			m.viewsInitialized[m.activeView] = true
			switch m.activeView {
			case HomeView:
				cmd = m.home.Init()
			case JobsView:
				cmd = m.jobs.Init()
			case ClustersView:
				cmd = m.clusters.Init()
			case WarehousesView:
				cmd = m.warehouses.Init()
			}
			cmds = append(cmds, cmd)
		}

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		// The WindowSizeMsg will be passed down to the active model below
	}

	// Pass ALL messages down to the active model
	switch m.activeView {
	case HomeView:
		var updatedModel tea.Model
		updatedModel, cmd = m.home.Update(msg)
		m.home = updatedModel.(homeModel)
		cmds = append(cmds, cmd)
	case WarehousesView:
		var updatedModel tea.Model
		updatedModel, cmd = m.warehouses.Update(msg)
		m.warehouses = updatedModel.(warehousesModel)
		cmds = append(cmds, cmd)
	case JobsView:
		var updatedModel tea.Model
		updatedModel, cmd = m.jobs.Update(msg)
		m.jobs = updatedModel.(jobsModel)
		cmds = append(cmds, cmd)
	case ClustersView:
		var updatedModel tea.Model
		updatedModel, cmd = m.clusters.Update(msg)
		m.clusters = updatedModel.(clustersModel)
		cmds = append(cmds, cmd)
	}

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	switch m.activeView {
	case HomeView:
		return m.home.View()
	case WarehousesView:
		return m.warehouses.View()
	case JobsView:
		return m.jobs.View()
	case ClustersView:
		return m.clusters.View()
	default:
		return "Not implemented yet"
	}
}