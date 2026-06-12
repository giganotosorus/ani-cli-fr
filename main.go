package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"

	"strings"
	tea "github.com/charmbracelet/bubbletea"
)

func main() {

	for _, arg := range os.Args {
		if arg == "--help" || arg == "-h" {
			fmt.Println("help")
			return
		}
	}

	var cont bool
	flag.BoolVar(&cont, "continue", false, "Continuer depuis l'historique")
	flag.BoolVar(&cont, "c", false, "Continuer depuis l'historique")

	var source string
	flag.StringVar(&source, "source", "animesama", "Source : animesama (défaut) ou voiranime")

	flag.Parse()

	query := strings.Join(flag.Args(), " ")

	if true {
		m := NewModel(query, source)
		tea.NewProgram(m).Run()
		return
	}

	api := NewApi("animesama")
	animeList := api.searchAnimesama(query)
	if len(animeList) <= 0 {
		fmt.Println("Aucun animé trouvé pour cette recherche ", query)
		return
	}


	var selectedTitle string
	for name := range(animeList) {
		selectedTitle = name
		break
	}

	fmt.Println("Selected title:", selectedTitle)

	seasons := api.getAnimesamaSeasons(selectedTitle, animeList[selectedTitle])
	

	var selectedSeason string
	for name := range(seasons) {
		selectedSeason = name
		break
	}

	epCount := api.countEpisodesAnimesama(animeList[selectedTitle], seasons[selectedSeason])
	if epCount <= 0 {
		fmt.Println("Aucun épisode n'est disponible pour cet animé")
		return
	}


	selectedEp := epCount

	vidmolyUrl := api.animesamaEpisodes(animeList[selectedTitle], seasons[selectedSeason], selectedEp - 1)
	master := api.getMasterFromVidmoly(vidmolyUrl)
	episodeUrl := api.SelectQuality(master, "best")

	playEpisode("mpv", selectedTitle, fmt.Sprint(selectedEp), episodeUrl, true)
}

func playEpisode(player string, title string, epNo string, episodeURL string, noDetach bool) error {

	args := []string{
		"--tls-verify=no",
		"--referrer=https://vidmoly.biz/",
		"--user-agent=" + AGENT,
		"--force-media-title=" + title + " Épisode " + epNo,
		episodeURL,
	}

	cmd := exec.Command(player, args...)

	if noDetach {
		// mode premier plan
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		cmd.Stdin = os.Stdin

		return cmd.Run()
	}

	// mode arrière-plan (équivalent nohup ... &)
	cmd.Stdout = nil
	cmd.Stderr = nil
	cmd.Stdin = nil

	return cmd.Start()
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