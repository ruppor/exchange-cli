// Package tui also provides an interactive, step-by-step conversion wizard.
package tui

import (
	"context"
	"fmt"
	"strings"

	"github.com/N729584/exchange-cli/internal/api"
	"github.com/N729584/exchange-cli/internal/expr"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	promptStyle = lipgloss.NewStyle().Bold(true)

	errStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196")).
			Bold(true)

	selectedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("170")).
			Bold(true)
)

// RatesFunc fetches (and refreshes when stale) the rates for a base currency.
type RatesFunc func(ctx context.Context, base string) (*api.Rates, error)

// WizardResult holds everything gathered from the interactive session.
type WizardResult struct {
	From    string
	Amount  float64
	Targets []string
	Format  string
	Rates   *api.Rates
}

type wizardStep int

const (
	stepFrom wizardStep = iota
	stepFetching
	stepAmount
	stepTargets
	stepFormat
	stepDone
)

type ratesMsg struct{ rates *api.Rates }
type errMsg struct{ err error }

type wizardModel struct {
	ctx      context.Context
	fetch    RatesFunc
	step     wizardStep
	input    textinput.Model
	formats  []string
	formatIx int
	result   WizardResult
	err      error
	aborted  bool
}

func (m wizardModel) Init() tea.Cmd { return textinput.Blink }

func (m wizardModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.KeyMsg:
		switch msg.String() {
		case "ctrl+c", "esc":
			m.aborted = true
			return m, tea.Quit
		case "enter":
			return m.handleEnter()
		case "up", "k":
			if m.step == stepFormat {
				m.formatIx = wrap(m.formatIx-1, len(m.formats))
				return m, nil
			}
		case "down", "j":
			if m.step == stepFormat {
				m.formatIx = wrap(m.formatIx+1, len(m.formats))
				return m, nil
			}
		}
	case ratesMsg:
		m.result.Rates = msg.rates
		m.err = nil
		m.step = stepAmount
		m.resetInput("e.g. (300+400)-4%")
		return m, textinput.Blink
	case errMsg:
		m.err = msg.err
		m.step = stepFrom
		m.resetInput("e.g. GBP")
		return m, textinput.Blink
	}

	if m.step == stepFrom || m.step == stepAmount || m.step == stepTargets {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(msg)
		return m, cmd
	}
	return m, nil
}

func (m wizardModel) handleEnter() (tea.Model, tea.Cmd) {
	switch m.step {
	case stepFrom:
		v := strings.ToUpper(strings.TrimSpace(m.input.Value()))
		if v == "" {
			m.err = fmt.Errorf("please enter a currency code")
			return m, nil
		}
		m.result.From = v
		m.err = nil
		m.step = stepFetching
		return m, m.fetchRates(v)
	case stepAmount:
		amt, err := expr.Eval(strings.TrimSpace(m.input.Value()))
		if err != nil || amt <= 0 {
			m.err = fmt.Errorf("enter a valid positive amount or expression, e.g. (300+400)-4%%")
			return m, nil
		}
		m.result.Amount = amt
		m.err = nil
		m.step = stepTargets
		m.resetInput("e.g. USD, EUR")
		return m, nil
	case stepTargets:
		targets := parseTargets(m.input.Value())
		if len(targets) == 0 {
			m.err = fmt.Errorf("please enter at least one currency code")
			return m, nil
		}
		m.result.Targets = targets
		m.err = nil
		m.step = stepFormat
		return m, nil
	case stepFormat:
		m.result.Format = m.formats[m.formatIx]
		m.step = stepDone
		return m, tea.Quit
	}
	return m, nil
}

func (m wizardModel) fetchRates(base string) tea.Cmd {
	return func() tea.Msg {
		rates, err := m.fetch(m.ctx, base)
		if err != nil {
			return errMsg{err: err}
		}
		return ratesMsg{rates: rates}
	}
}

func (m *wizardModel) resetInput(placeholder string) {
	m.input.SetValue("")
	m.input.Placeholder = placeholder
	m.input.Focus()
}

func (m wizardModel) View() string {
	if m.step == stepDone {
		return ""
	}

	var b strings.Builder
	b.WriteString(titleStyle.Render("Currency Conversion") + "\n\n")

	if m.err != nil {
		b.WriteString(errStyle.Render("! "+m.err.Error()) + "\n\n")
	}

	switch m.step {
	case stepFrom:
		b.WriteString(promptStyle.Render("Which currency are you converting from?") + "\n")
		b.WriteString(m.input.View())
	case stepFetching:
		b.WriteString(fmt.Sprintf("Fetching rates for %s...", m.result.From))
	case stepAmount:
		b.WriteString(promptStyle.Render(fmt.Sprintf("How much %s do you want to convert?", m.result.From)) + "\n")
		b.WriteString(helpStyle.Render("a number or expression, e.g. 100 or (300+400)-4%") + "\n")
		b.WriteString(m.input.View())
	case stepTargets:
		b.WriteString(promptStyle.Render("Which currencies do you want to convert to?") + "\n")
		b.WriteString(helpStyle.Render("comma or space separated, e.g. USD EUR UAH") + "\n")
		b.WriteString(m.input.View())
	case stepFormat:
		b.WriteString(promptStyle.Render("How would you like to see the result?") + "\n\n")
		for i, f := range m.formats {
			cursor := "  "
			label := f
			if i == m.formatIx {
				cursor = "> "
				label = selectedStyle.Render(f)
			}
			b.WriteString(cursor + label + "\n")
		}
	}

	b.WriteString("\n\n" + helpStyle.Render("enter: continue • ↑/↓: choose • esc: quit"))
	return b.String()
}

// RunWizard runs the interactive conversion wizard. It returns the gathered
// result and whether the user completed the flow (false if they aborted).
func RunWizard(ctx context.Context, fetch RatesFunc) (WizardResult, bool, error) {
	ti := textinput.New()
	ti.Prompt = "> "
	ti.Placeholder = "e.g. GBP"
	ti.CharLimit = 64
	ti.Focus()

	m := wizardModel{
		ctx:     ctx,
		fetch:   fetch,
		input:   ti,
		formats: []string{"table", "markdown", "json"},
	}

	final, err := tea.NewProgram(m).Run()
	if err != nil {
		return WizardResult{}, false, err
	}

	res := final.(wizardModel)
	if res.aborted || res.step != stepDone {
		return WizardResult{}, false, nil
	}
	return res.result, true, nil
}

// parseTargets splits comma- or whitespace-separated currency codes, upper-cases
// them and removes duplicates while preserving order.
func parseTargets(s string) []string {
	fields := strings.FieldsFunc(s, func(r rune) bool {
		return r == ',' || r == ' ' || r == '\t'
	})
	seen := make(map[string]struct{}, len(fields))
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		code := strings.ToUpper(strings.TrimSpace(f))
		if code == "" {
			continue
		}
		if _, ok := seen[code]; ok {
			continue
		}
		seen[code] = struct{}{}
		out = append(out, code)
	}
	return out
}

// wrap keeps an index within [0, n) with wraparound.
func wrap(i, n int) int {
	if n == 0 {
		return 0
	}
	return (i%n + n) % n
}
