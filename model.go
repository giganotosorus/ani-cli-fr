package main

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"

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
	menu          *list.Model
	menuDelegate  MenuDelegate
	api           Api
	quality       string
	vostfr        bool
	vf            bool
	download      bool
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
		m.menu.SetSize(msg.Height, msg.Height-3)
	case mpvStartedMsg:
		return m, nil
	case mpvClosedMsg:
		m.state = "menu"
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

func (m Model) handleListValidate() (tea.Model, tea.Cmd) {

	var listCmd tea.Cmd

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
		m.list.Title = m.anime.name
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
		m.list.Title = m.season.name
	case EpisodeItem:
		m.state = "loading"
		m.episode = item
		return m, m.playEpisode()
	}

	return m, listCmd
}

func (m Model) handleMenuValidate() (tea.Model, tea.Cmd) {
	choice, ok := m.menu.SelectedItem().(MenuItem)
	if !ok {
		return m, nil
	}

	switch choice.name {
	case "Next":
		if m.list.GlobalIndex() < len(m.list.Items())-1 {
			m.list.CursorDown()
			m.episode = m.list.SelectedItem().(EpisodeItem)
			m.state = "loading"
			return m, m.playEpisode()
		}
	case "Replay":
		m.state = "loading"
		return m, m.playEpisode()
	case "previous":
		if m.list.GlobalIndex() > 0 {
			m.list.CursorUp()
			m.episode = m.list.SelectedItem().(EpisodeItem)
			m.state = "loading"
			return m, m.playEpisode()
		}
	case "Select":
		m.state = "list"
	case "Quit":
		return m, tea.Quit
	}

	return m, nil
}

func (m Model) handleKeys(key tea.KeyMsg) (tea.Model, tea.Cmd) {

	var listCmd tea.Cmd
	var listModel list.Model
	var menuCmd tea.Cmd
	var menuModel list.Model

	switch key.Type {
	case tea.KeyCtrlC, tea.KeyEsc:
		return m, tea.Quit
	case tea.KeyEnter:
		switch m.state {
		case "search":
			if m.input.Focused() {
				m.state = "list"
				listCmd = m.updateSearch()
			}
		case "list":
			return m.handleListValidate()
		case "menu":
			return m.handleMenuValidate()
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
	case "menu":
		menuModel, menuCmd = m.menu.Update(key)
		m.menu = &menuModel
	}

	return m, tea.Batch(inputCmd, listCmd, menuCmd)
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
		m.menu.Title = fmt.Sprintf("%s - Épisode %s", m.season.name, m.episode.name)
		return m.menu.View()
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

func (m Model) playEpisode() tea.Cmd {
	vidmolyUrl := m.api.animesamaEpisodes(m.anime.url, m.season.url, m.episode.index)
	master := m.api.getMasterFromVidmoly(vidmolyUrl)
	episodeUrl := m.api.SelectQuality(master, "best")

	if m.download {
		Download(episodeUrl, fmt.Sprintf("%s - Épisode %s", m.season.name, m.episode.name), "./", "https://vidmoly.biz/")
		return nil
	}

	args := []string{
		"mpv",
		"--tls-verify=no",
		"--referrer=https://vidmoly.biz/",
		"--user-agent=" + AGENT,
		"--force-media-title=" + fmt.Sprintf("%s - Épisode %s", m.season.name, m.episode.name),
		episodeUrl,
	}

	return runMpvCmd(args)
}

func runMpvCmd(args []string) tea.Cmd {
	return func() tea.Msg {

		cmd := exec.Command("mpv", args...)

		err := cmd.Start()
		if err != nil {
			return mpvClosedMsg{err}
		}

		err = cmd.Wait()

		return mpvClosedMsg{err}
	}
}

func commandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

func Download(url string, filename string, downloadDir string, referer string) error {

	output := filepath.Join(downloadDir, filename+".mp4")

	if strings.Contains(url, ".m3u8") {

		if commandExists("yt-dlp") {

			cmd := exec.Command(
				"yt-dlp",
				"--referer", referer,
				"--no-skip-unavailable-fragments",
				"--fragment-retries", "infinite",
				"-N", "16",
				"-o", output,
				url,
			)

			cmd.Stdout = nil
			cmd.Stderr = nil

			return cmd.Run()
		}

		cmd := exec.Command(
			"ffmpeg",
			"-extension_picky", "0",
			"-referer", referer,
			"-loglevel", "error",
			"-stats",
			"-i", url,
			"-c", "copy",
			output,
		)

		return cmd.Run()
	}

	// équivalent aria2c
	cmd := exec.Command(
		"aria2c",
		"--referer="+referer,
		"--enable-rpc=false",
		"--check-certificate=false",
		"--continue=true",
		"--summary-interval=0",
		"-x", "16",
		"-s", "16",
		url,
		"--dir="+downloadDir,
		"-o", filename+".mp4",
		"--download-result=hide",
	)

	return cmd.Run()
}

func NewModel(query, source string, dl bool) Model {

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

	menuDelegate := newMenuDelagate()

	menu := list.New([]list.Item{
		MenuItem{name: "Next"},
		MenuItem{name: "Replay"},
		MenuItem{name: "Previous"},
		MenuItem{name: "Select"},
		MenuItem{name: "Change Quality"},
		MenuItem{name: "Quit"},
	}, menuDelegate, 0, 0)
	menu.SetShowStatusBar(false)
	menu.InfiniteScrolling = true

	return Model{
		input:        ti,
		api:          api,
		list:         &li,
		state:        state,
		spinner:      sp,
		menuDelegate: *menuDelegate,
		menu:         &menu,
		download:     dl,
	}
}
