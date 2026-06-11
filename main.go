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


	fmt.Println(epCount)

	vidmolyUrl := api.animesamaEpisodes(animeList[selectedTitle], seasons[selectedSeason], epCount-1)
	master := api.getMasterFromVidmoly(vidmolyUrl)

	fmt.Println(master)
}
