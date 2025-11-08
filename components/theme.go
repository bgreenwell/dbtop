package components

import "github.com/charmbracelet/lipgloss"

var (
	// Colors
	ColorPrimary   = lipgloss.Color("#00ADD8") // Databricks Blue
	ColorSecondary = lipgloss.Color("#FF8C00") // Orange
	ColorSuccess   = lipgloss.Color("#00C853") // Green
	ColorError     = lipgloss.Color("#D32F2F") // Red
	ColorWarning   = lipgloss.Color("#FFC107") // Yellow
	ColorText      = lipgloss.Color("#FAFAFA") // Light Gray
	ColorMuted     = lipgloss.Color("#9E9E9E") // Gray
	ColorBg        = lipgloss.Color("#212121") // Dark Gray
	ColorBorder    = lipgloss.Color("#424242") // Medium Gray

	// Styles
	AppStyle = lipgloss.NewStyle().Padding(1, 2).Background(ColorBg).Foreground(ColorText)

	TitleStyle = lipgloss.NewStyle().
			Background(ColorPrimary).
			Foreground(lipgloss.Color("#FFFFFF")).
			Padding(0, 1).
			Bold(true)

	StatusHeaderStyle = lipgloss.NewStyle().
				Background(ColorPrimary).
				Foreground(lipgloss.Color("#FFFFFF")).
				Padding(0, 1).
				Bold(true)

	StatusMessageStyle = lipgloss.NewStyle().
				Background(ColorBg).
				Foreground(ColorText).
				Padding(0, 1)

	ErrorStyle = lipgloss.NewStyle().
			Background(ColorError).
			Foreground(lipgloss.Color("#FFFFFF")).
			Padding(0, 1).
			Bold(true)

	SectionHeaderStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(ColorPrimary).
				Padding(0, 1)

	// Table Styles (from bubbles/table defaults, but using our theme colors)
	TableSelectedStyle = lipgloss.NewStyle().
				Foreground(ColorText).
				Background(ColorPrimary)

	TableHeaderStyle = lipgloss.NewStyle().
				BorderStyle(lipgloss.NormalBorder()).
				BorderForeground(ColorBorder).
				BorderBottom(true).
				Bold(true).
				Foreground(ColorPrimary)
)
