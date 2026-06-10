package main

import (
	"fmt"
	"github.com/PuerkitoBio/goquery"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	AGENT          = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:150.0) Gecko/20100101 Firefox/150.0"
	ANIMESAMA_BASE = "https://anime-sama.to"
	VOIRANIME_BASE = "https://voir-anime.to"
)

type Api struct {
	source string
	client *http.Client
}

func (a *Api) fetch(url string) io.ReadCloser {

	req, err := http.NewRequest(
		"GET",
		url,
		nil,
	)

	if err != nil {
		panic(err)
	}

	var referer string

	switch a.source {
	case "animesama":
		referer = ANIMESAMA_BASE + "/"
	case "voiranime":
		referer = VOIRANIME_BASE + "/"
	}

	req.Header.Set("Referer", referer)
	req.Header.Set("User-Agent", AGENT)
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	var header string
	req.Header.Set("Accept", header)

	resp, err := a.client.Do(req)
	if err != nil {
		panic(err)
	}

	return resp.Body
}

func (a *Api) searchAnimesama(query string) map[string]string {
	values := url.Values{}
	values.Set("query", query)

	req, err := http.NewRequest(
		"POST",
		ANIMESAMA_BASE+"/template-php/defaut/fetch.php",
		strings.NewReader(values.Encode()),
	)
	if err != nil {
		panic(err)
	}

	req.Header.Set("User-Agent", AGENT)
	req.Header.Set("Referer", ANIMESAMA_BASE+"/")
	req.Header.Set("X-Requested-With", "XMLHttpRequest")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := a.client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		panic(err)
	}

	animeList := make(map[string]string)

	doc.Find("a").Each(func(i int, a *goquery.Selection) {
		href, exists := a.Attr("href")
		if exists {
			a.Children().Find("h3").Each(func(i int, h *goquery.Selection) {
				text := h.Text()
				animeName := strings.Trim(text, " ")
				animeList[animeName] = href
			})
		}
	})

	return animeList
}

func (a *Api) getAnimesamaSeasons(selectedTitle string, link string) {
	res := a.fetch(link)
	defer res.Close()

	body, _ := io.ReadAll(res)

	fmt.Println(string(body))
}

func (a *Api) searchVoiranime() {

}

func NewApi(source string) Api {

	return Api{
		source: source,
		client: &http.Client{},
	}
}
