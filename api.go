package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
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

	req, err := http.NewRequest("GET", url, nil)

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

func (a *Api) getAnimesamaSeasons(selectedTitle string, link string) map[string]string {
	res := a.fetch(link)
	defer res.Close()

	body, _ := io.ReadAll(res)

	html := string(body)

	commentRe := regexp.MustCompile(`(?s)/\*.*?\*/`)
	html = commentRe.ReplaceAllString(html, "")

	re := regexp.MustCompile(`panneauAnime\s*\(\s*"([^"]*)"\s*,\s*"([^"]*)"\s*\)`)
	seasons := make(map[string]string)

	matches := re.FindAllStringSubmatch(html, -1)

	for _, match := range matches {
		name := match[1]
		path := match[2]

		seasons[name] = path
	}

	return seasons
}

func (a *Api) animesamaEpisodes(catalogue string, season string, epIndex int) string {

	url := catalogue + "/" + season + "/episodes.js"

	res := a.fetch(url)
	defer res.Close()

	body, err := io.ReadAll(res)
	if err != nil {
		panic(err)
	}

	js := string(body)

	varBlockRe := regexp.MustCompile(`var\s+(eps2|eps1)\s*=\s*\[(?s)(.*?)\];`)
	urlRe := regexp.MustCompile(`https://vidmoly\.[^'" \t\r\n]+`)

	priorities := []string{"eps2", "eps1"}

	for _, p := range priorities {

		matches := varBlockRe.FindAllStringSubmatch(js, -1)

		for _, match := range matches {

			name := match[1]
			block := match[2]

			if name != p {
				continue
			}

			urls := urlRe.FindAllString(block, -1)

			if epIndex < len(urls) {
				url := normalizeVidmoly(urls[epIndex])
				fmt.Println(url)
				return url
			}
		}
	}

	return ""
}

func (a *Api) countEpisodesAnimesama(catalogueURL string, season string) int {

	url := catalogueURL + "/" + season + "/" + "episodes.js"

	res := a.fetch(url)
	defer res.Close()

	body, err := io.ReadAll(res)
	if err != nil || len(body) == 0 {
		return 0
	}

	js := string(body)

	// regex bloc eps1 / eps2
	blockRe := regexp.MustCompile(`var\s+(eps2|eps1)\s*=\s*\[(?s)(.*?)\];`)

	// regex vidmoly
	urlRe := regexp.MustCompile(`https://vidmoly\.`)

	priorities := []string{"eps2", "eps1"}

	for _, p := range priorities {

		matches := blockRe.FindAllStringSubmatch(js, -1)

		for _, m := range matches {

			name := m[1]
			block := m[2]

			if name != p {
				continue
			}

			count := len(urlRe.FindAllString(block, -1))

			if count > 0 {
				return count
			}
		}
	}

	return 0
}

func (a *Api) getMasterFromVidmoly(vidmolyURL string) string {
	res := a.fetch(vidmolyURL)
	defer res.Close()

	body, err := io.ReadAll(res)
	if err != nil || len(body) == 0 {
		return ""
	}

	html := string(body)

	re := regexp.MustCompile(`https://(prx-|box-)[^'" \t\r\n]*master\.m3u8[^'" \t\r\n]*`)

	match := re.FindString(html)

	return match
}

func normalizeVidmoly(u string) string {
	u = strings.ReplaceAll(u, "vidmoly.to", "vidmoly.biz")
	u = strings.ReplaceAll(u, "vidmoly.net", "vidmoly.biz")
	return u
}

func (a *Api) searchVoiranime() {

}

func NewApi(source string) Api {

	return Api{
		source: source,
		client: &http.Client{},
	}
}
