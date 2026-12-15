package loader

import (
	"sync"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

type model struct {
	spinner spinner.Model
	done    chan struct{}
}

func (m model) Init() tea.Cmd {
	return m.spinner.Tick
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case doneMsg:
		return m, tea.Quit
	default:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}
}

func (m model) View() tea.View {
	select {
	case <-m.done:
		return tea.NewView("")
	default:
		return tea.NewView(m.spinner.View() + " Loading...")
	}
}

type doneMsg struct{}

var (
	mu      sync.Mutex
	program *tea.Program
	done    chan struct{}
)

func Spinner() {
	mu.Lock()
	defer mu.Unlock()

	// Avoid starting multiple spinners.
	if program != nil {
		return
	}

	done = make(chan struct{})

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	m := model{
		spinner: s,
		done:    done,
	}

	program = tea.NewProgram(m)

	go func(p *tea.Program) {
		_, _ = p.Run()

		mu.Lock()
		program = nil
		done = nil
		mu.Unlock()
	}(program)
}

func Done() {
	mu.Lock()
	p := program
	d := done

	if p == nil {
		mu.Unlock()
		return
	}

	program = nil
	done = nil
	mu.Unlock()

	close(d)
	p.Quit()
}
