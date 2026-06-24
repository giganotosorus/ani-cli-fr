package main

import (
	"flag"
	"os"
	"os/exec"

	tea "github.com/charmbracelet/bubbletea"
	"strings"
)

func main() {

	// for _, arg := range os.Args {
	// 	if arg == "--help" || arg == "-h" {
	// 		fmt.Println("help")
	// 		return
	// 	}
	// }

	var source string
	source = "animesama"
	// flag.StringVar(&source, "source", "animesama", "Source : animesama (défaut) ou voiranime")

	var dl bool
	flag.BoolVar(&dl, "download", false, "Télécharge la vidéo au lieu de la jouer")
	// flag.BoolVar(&dl, "d", false, "Télécharge la vidéo au lieu de la jouer")

	flag.Parse()

	query := strings.Join(flag.Args(), " ")

	m := NewModel(query, source, dl)
	tea.NewProgram(m).Run()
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
