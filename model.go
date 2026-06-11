package main

import (
	"fmt"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	inputStyle = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FFFFF"))
)

type AnimeItem struct {
	url      string
	name     string
	subtitle string
}

func (al AnimeItem) FilterValue() string {
	return al.name
}

func (al AnimeItem) Title() string {
	return al.name
}

func (al AnimeItem) Description() string {
	return al.subtitle
}

type Model struct {
	input  textinput.Model
	list   *list.Model
	width  int
	height int

	state         string
	api           Api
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
	case tea.WindowSizeMsg:
		m.input.Width = msg.Width - 2
		m.width = msg.Width
		m.height = msg.Height

		m.list.SetSize(msg.Height, msg.Height-3)
	}

	return m, nil
}

func (m Model) handleKeys(key tea.KeyMsg) (tea.Model, tea.Cmd) {

	var listCmd tea.Cmd
	var listModel list.Model

	switch key.Type {
	case tea.KeyCtrlC, tea.KeyEsc:
		return m, tea.Quit
	case tea.KeyEnter:
		if m.input.Focused() && m.state == "search" {
			m.state = "list"
			listCmd = m.updateSearch()
		} else {
			item := m.list.SelectedItem()
			selectedAnime := item.(AnimeItem)
			fmt.Println(selectedAnime.name)
			return m, tea.Quit
		}
	}

	var inputCmd tea.Cmd
	if m.input.Focused() {
		m.input, inputCmd = m.input.Update(key)
	}

	switch m.state {
	case "list":
		listModel, listCmd = m.list.Update(key)
		m.list = &listModel
	}

	return m, tea.Batch(inputCmd, listCmd)
}

func (m Model) View() string {

	switch m.state {
	case "search":
		return inputStyle.
			Width(m.width - 2).
			Height(1).
			Render(
				m.input.View(),
			)
	case "list":
		return m.list.View()
	case "loading":
		return "><"
	}

	return ""
}

func (m Model) updateSearch() tea.Cmd {
	query := m.input.Value()
	animeList := m.api.searchAnimesama(query)

	animeItems := []list.Item{}

	for name, link := range animeList {

		animeItems = append(animeItems, AnimeItem{
			url:      link,
			name:     name,
			subtitle: name,
		})
	}

	return m.list.SetItems(animeItems)
}

func NewModel(query string, source string) Model {

	api := NewApi(source)

	ti := textinput.New()
	ti.Focus()

	state := "search"

	if query != "" {
		state = "list"
	}

	ti.Placeholder = "Recherche anime..."

	li := list.New([]list.Item{}, list.NewDefaultDelegate(), 0, 0)
	li.SetShowStatusBar(false)
	li.DisableQuitKeybindings()

	return Model{
		input: ti,
		api:   api,
		list:  &li,
		state: state,
	}
}
