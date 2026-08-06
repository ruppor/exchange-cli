// Package tui renders conversion results as an interactive Bubble Tea table.
package tui

import (
	"fmt"
	"strconv"
	"time"

	"github.com/N729584/exchange-cli/internal/convert"
	"github.com/charmbracelet/bubbles/table"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("170")).
			MarginBottom(1)

	borderStyle = lipgloss.NewStyle().
			BorderStyle(lipgloss.RoundedBorder()).
			BorderForeground(lipgloss.Color("240"))

	helpStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241")).
			MarginTop(1)
)

// model is the Bubble Tea model backing the conversions table.
type model struct {
	table table.Model
	title string
}

func newModel(cs []convert.Conversion, updatedAt time.Time) model {
	columns := []table.Column{
		{Title: "Amount", Width: 12},
		{Title: "From", Width: 6},
		{Title: "To", Width: 6},
		{Title: "Rate", Width: 12},
		{Title: "Result", Width: 14},
		{Title: "Date", Width: 12},
	}

	rows := make([]table.Row, 0, len(cs))
	for _, c := range cs {
		rows = append(rows, table.Row{
			strconv.FormatFloat(c.Amount, 'f', 2, 64),
			c.From,
			c.To,
			strconv.FormatFloat(c.Rate, 'f', -1, 64),
			strconv.FormatFloat(c.Result, 'f', 2, 64),
			c.Date,
		})
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(rows),
		table.WithFocused(true),
		table.WithHeight(minInt(len(rows)+1, 12)),
	)

	styles := table.DefaultStyles()
	styles.Header = styles.Header.
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		BorderBottom(true).
		Bold(true)
	styles.Selected = styles.Selected.
		Foreground(lipgloss.Color("229")).
		Background(lipgloss.Color("57")).
		Bold(true)
	t.SetStyles(styles)

	title := "Currency Conversion"
	if len(cs) > 0 {
		title = fmt.Sprintf("Currency Conversion — base %s", cs[0].From)
		updated := "unknown (run with --refresh to update)"
		if !updatedAt.IsZero() {
			updated = updatedAt.Local().Format("2006-01-02 15:04:05")
		}
		title += fmt.Sprintf("\nRates updated at: %s", updated)
	}

	return model{table: t, title: title}
}

func (m model) Init() tea.Cmd { return nil }

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "esc", "ctrl+c":
			return m, tea.Quit
		}
	}

	var cmd tea.Cmd
	m.table, cmd = m.table.Update(msg)
	return m, cmd
}

func (m model) View() string {
	return titleStyle.Render(m.title) + "\n" +
		borderStyle.Render(m.table.View()) + "\n" +
		helpStyle.Render("↑/↓: navigate • q: quit")
}

// Run displays the conversions in an interactive table and blocks until the
// user quits. updatedAt is when the underlying rates were downloaded.
func Run(cs []convert.Conversion, updatedAt time.Time) error {
	p := tea.NewProgram(newModel(cs, updatedAt))
	_, err := p.Run()
	return err
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}
