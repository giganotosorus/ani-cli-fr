package main

import (
	"fmt"
	"sort"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

var (
	inputStyle = lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("#FFFFF"))
)

type mpvStartedMsg struct{}
type mpvErrorMsg struct{ err error }
type mpvClosedMsg struct{ err error }

type AnimeItem struct {
	url      string
	name     string
	subtitle string
}

func (al AnimeItem) FilterValue() string {
	return al.name + al.subtitle
}

func (al AnimeItem) Title() string {
	return al.name
}

func (al AnimeItem) Description() string {
	return al.subtitle
}

type SeasonItem struct {
	name string
	url  string
}

func (s SeasonItem) FilterValue() string {
	return s.name
}

func (s SeasonItem) Title() string {
	return s.name
}

func (s SeasonItem) Description() string {
	return s.name
}

type EpisodeItem struct {
	name  string
	index int
}

func (e EpisodeItem) FilterValue() string {
	return e.name
}

func (e EpisodeItem) Title() string {
	return e.name
}

func (e EpisodeItem) Description() string {
	return e.name
}

type Model struct {
	input   textinput.Model
	list    *list.Model
	spinner spinner.Model
	width   int
	height  int

	state         string
	api           Api
	quality       string
	vostfr        bool
	vf            bool
	vlc           bool
	anime         AnimeItem
	season        SeasonItem
	episode       EpisodeItem
	cont          bool  // Continue
	rang          []int // range
	noDetach      bool
	exitAfterPlay bool
}

func (m Model) Init() tea.Cmd {
	return m.spinner.Tick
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
	case mpvStartedMsg:
		// m.state = "playing"
		return m, nil
	case mpvClosedMsg:
		m.state = "menuk"
		return m, nil
	case mpvErrorMsg:
		m.state = "list"
		fmt.Println("Erreur mpv:", msg.err)
		return m, nil

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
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

			switch item := item.(type) {
			case AnimeItem:
				m.anime = item
				seasonList := m.api.getAnimesamaSeasons(item.name, item.url)
				var seasonItems []list.Item

				for name, link := range seasonList {
					seasonItems = append(seasonItems, SeasonItem{name: item.name + " " + name, url: link})
				}

				sort.Slice(seasonItems, func(i, j int) bool {
					return seasonItems[i].(list.DefaultItem).Title() < seasonItems[j].(list.DefaultItem).Title()
				})
				listCmd = m.list.SetItems(seasonItems)
				m.list.Select(0)
			case SeasonItem:
				m.season = item
				episodeCount := m.api.countEpisodesAnimesama(m.anime.url, item.url)

				if episodeCount <= 0 {
					fmt.Println("Aucun épisode n'est disponible pour cet animé")
					return m, tea.Quit
				}

				var episodeItems []list.Item

				for i := range episodeCount {
					episodeItems = append(episodeItems, EpisodeItem{
						name:  fmt.Sprint(i + 1),
						index: i,
					})
				}

				listCmd = m.list.SetItems(episodeItems)
				m.list.Select(0)
			case EpisodeItem:
				m.episode = item
				vidmolyUrl := m.api.animesamaEpisodes(m.anime.url, m.season.url, item.index)
				master := m.api.getMasterFromVidmoly(vidmolyUrl)
				episodeUrl := m.api.SelectQuality(master, "best")

				m.state = "loading"

				args := []string{
					"mpv",
					"--tls-verify=no",
					"--referrer=https://vidmoly.biz/",
					"--user-agent=" + AGENT,
					"--force-media-title=" + fmt.Sprintf("%s - %s Épisode %s", m.anime.name, m.season.name, item.name),
					episodeUrl,
				}

				return m, runMpvCmd(args)
			}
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
		return m.spinner.View() + "Chargement de la vidéo..."
	case "menu":
		return "🎬 Vidéo en cours de lecture (mpv actif)"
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

	sp := spinner.New()
	sp.Spinner = spinner.Dot

	return Model{
		input:   ti,
		api:     api,
		list:    &li,
		state:   state,
		spinner: sp,
	}
}
