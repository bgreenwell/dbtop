package model

import (
	"fmt"
	"time"

	"github.com/bgreenwell/dbtop/components"
	"github.com/bgreenwell/dbtop/dbx"
	"github.com/charmbracelet/bubbles/table"
	"github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/databricks/databricks-sdk-go/service/sql"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

type warehousesModel struct {
	table   table.Model
	err     error
	status  string
	spinner string
	width   int
	height  int
}

func newWarehousesModel() warehousesModel {
	t := table.New(
		table.WithColumns(getWarehouseColumns()),
		table.WithFocused(true),
	)

	s := table.DefaultStyles()
	s.Header = components.TableHeaderStyle
	s.Selected = components.TableSelectedStyle
	t.SetStyles(s)

	return warehousesModel{table: t, status: "Loading warehouses..."}
}

func (m warehousesModel) Init() tea.Cmd {
	return tea.Batch(getWarehousesCmd, tea.Tick(10*time.Second, func(t time.Time) tea.Msg {
		return refreshMsg{}
	}))
}

func getWarehousesCmd() tea.Msg {
	warehouses, err := dbx.GetWarehouses()
	if err != nil {
		return ErrorMsg{Err: err}
	}
	return WarehousesLoadedMsg{Warehouses: warehouses}
}

func (m warehousesModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	var cmds []tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case WarehousesLoadedMsg:
		m.table.SetRows(generateWarehouseRows(msg.Warehouses))
		m.status = fmt.Sprintf("Refreshed. %d warehouses.", len(msg.Warehouses))
	case ErrorMsg:
		m.err = msg.Err
		m.status = components.ErrorStyle.Render("Error: " + msg.Err.Error())
	case refreshMsg:
		m.status = "Refreshing..."
		cmds = append(cmds, getWarehousesCmd, tea.Tick(10*time.Second, func(t time.Time) tea.Msg {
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

func (m warehousesModel) View() string {
	// Calculate available space for the table
	// Subtract 2 for padding, 1 for status bar, 1 for border
	tableHeight := m.height - lipgloss.Height(m.statusBarView()) - 2
	tableWidth := m.width - 2 // Subtract 2 for padding

	m.table.SetHeight(tableHeight)
	m.table.SetWidth(tableWidth)

	return components.AppStyle.
		Width(m.width).
		Height(m.height).
		Render(
			lipgloss.JoinVertical(lipgloss.Left, m.table.View(), m.statusBarView()),
		)
}

func (m warehousesModel) statusBarView() string {
	return components.StatusMessageStyle.
		Width(m.width - 2). // Subtract 2 for padding
		Render(m.status)
}

func getWarehouseColumns() []table.Column {
	return []table.Column{
		{Title: "Name", Width: 30},
		{Title: "State", Width: 10},
		{Title: "Size", Width: 10},
		{Title: "Creator", Width: 20},
	}
}

func generateWarehouseRows(warehouses []sql.EndpointInfo) []table.Row {
	rows := make([]table.Row, len(warehouses))
	caser := cases.Title(language.English)
	for i, w := range warehouses {
		rows[i] = table.Row{
			w.Name,
			caser.String(string(w.State)),
			w.ClusterSize,
			w.CreatorName,
		}
	}
	return rows
}
