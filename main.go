package main

import (
	"flag"
	"fmt"
	"os"

	"strings"
	// tea "github.com/charmbracelet/bubbletea"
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

	flag.Parse()

	query := strings.Join(flag.Args(), " ")

	// m := NewModel(query)
	// tea.NewProgram(m).Run()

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

	api.getAnimesamaSeasons(selectedTitle, animeList[selectedTitle])
}
