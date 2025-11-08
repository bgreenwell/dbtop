package model

import (
	"fmt"
	"time"

	"github.com/bgreenwell/dbtop/components"
	"github.com/bgreenwell/dbtop/dbx"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/databricks/databricks-sdk-go/service/jobs"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type jobsModel struct {
	table      table.Model
	sourceRuns []jobs.BaseRun
	err        error
	status     string
	width      int
	height     int
}

func newJobsModel() jobsModel {
	t := table.New(
		table.WithColumns(getJobColumns()),
		table.WithFocused(true),
	)

	s := table.DefaultStyles()
	s.Header = components.TableHeaderStyle
	s.Selected = components.TableSelectedStyle
	t.SetStyles(s)

	return jobsModel{table: t, status: "Loading jobs..."}
}

func (m jobsModel) Init() tea.Cmd {
	return getJobsCmd
}

func getJobsCmd() tea.Msg {
	jobs, err := dbx.GetJobRuns()
	if err != nil {
		return ErrorMsg{Err: err}
	}
	return JobsLoadedMsg{Jobs: jobs}
}

func (m jobsModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case JobsLoadedMsg:
		m.sourceRuns = msg.Jobs
		m.table.SetRows(generateJobRows(m.sourceRuns))
		m.status = fmt.Sprintf("Refreshed. %d job runs.", len(m.sourceRuns))
	case JobRunStateLoadedMsg:
		m.status = fmt.Sprintf("Updated status for run %d", msg.Run.RunId)
		// find the run in the source list and update the table
		for i, run := range m.sourceRuns {
			if run.RunId == msg.Run.RunId {
				rows := m.table.Rows()
				rows[i][1] = getRunState(msg.Run.State)
				m.table.SetRows(rows)
				break
			}
		}
	case ErrorMsg:
		m.err = msg.Err
		m.status = components.ErrorStyle.Render("Error: " + msg.Err.Error())
	case refreshMsg:
		m.status = "Refreshing..."
		cmds = append(cmds, getJobsCmd, tea.Tick(10*time.Second, func(t time.Time) tea.Msg {
			return refreshMsg{}
		}))
	case tea.KeyMsg:
		switch msg.String() {
		case "d":
			if len(m.sourceRuns) > 0 {
				selectedRun := m.sourceRuns[m.table.Cursor()]
				m.status = fmt.Sprintf("Fetching details for run %d...", selectedRun.RunId)
				cmd = func() tea.Msg {
					run, err := dbx.GetSingleJobRun(selectedRun.RunId)
					if err != nil {
						return ErrorMsg{Err: err}
					}
					return JobRunStateLoadedMsg{Run: *run}
				}
				cmds = append(cmds, cmd)
			}
		}
	}
	m.table, cmd = m.table.Update(msg)
	cmds = append(cmds, cmd)
	return m, tea.Batch(cmds...)
}

func (m jobsModel) View() string {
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

func (m jobsModel) statusBarView() string {
	return components.StatusMessageStyle.
		Width(m.width - 2).
		Render(m.status)
}

func getRunState(state *jobs.RunState) string {
	if state == nil {
		return "n/a"
	}
	caser := cases.Title(language.English)
	if state.LifeCycleState == jobs.RunLifeCycleStateTerminated {
		return caser.String(string(state.ResultState))
	}
	return caser.String(string(state.LifeCycleState))
}

func getJobColumns() []table.Column {
	return []table.Column{
		{Title: "Run Name", Width: 30},
		{Title: "Status", Width: 15},
		{Title: "Start Time", Width: 20},
		{Title: "Duration", Width: 15},
	}
}

func generateJobRows(jobs []jobs.BaseRun) []table.Row {
	rows := make([]table.Row, len(jobs))
	for i, j := range jobs {
		var duration time.Duration
		if j.EndTime != 0 {
			duration = time.Duration(j.EndTime-j.StartTime) * time.Millisecond
		}
		rows[i] = table.Row{
			j.RunName,
			"n/a",
			time.Unix(j.StartTime/1000, 0).Format(time.RFC1123),
			duration.String(),
		}
	}
	return rows
}