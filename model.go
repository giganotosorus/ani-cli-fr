package main

import (
	tea "github.com/charmbracelet/bubbletea"
	"fmt"
)

type Model struct {
	query         string
	quality       string
	vostfr        bool
	vf            bool
	vlc           bool
	cont          bool // Continue
	episode       int
	rang          []int // range
	noDetach      bool
	exitAfterPlay bool
}

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {

	switch msg := msg.(type) {
	case tea.KeyMsg:
		return m.handleKeys(msg)
	}

	return m, nil
}

func (m Model) handleKeys(key tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch key.Type {
	case tea.KeyCtrlC, tea.KeyEsc:
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) View() string {
	return fmt.Sprintf("Recherche %s", m.query)
}

func NewModel(query string) Model {
	return Model{
		query: query,
	}
}

func play() {
	
}