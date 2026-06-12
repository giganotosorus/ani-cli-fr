package main

import (
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

const (
	AGENT          = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:150.0) Gecko/20100101 Firefox/150.0"
	ANIMESAMA_BASE = "https://anime-sama.to"
	VOIRANIME_BASE = "https://voir-anime.to"
)

type Stream struct {
	Height int
	URL    string
}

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

func (a *Api) SelectQuality(masterURL string, quality string) string {

	client := &http.Client{
		Timeout: 20 * time.Second,
		Transport: &http.Transport{
			ForceAttemptHTTP2: false,
		},
	}

	req, err := http.NewRequest("GET", masterURL, nil)
	if err != nil {
		return ""
	}

	req.Header.Set("User-Agent", AGENT)
	req.Header.Set("Referer", "https://vidmoly.biz/")

	resp, err := client.Do(req)
	if err != nil {
		return ""
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return ""
	}

	content := string(body)

	// base_url=$(sed 's|/master\.m3u8.*||')
	baseRe := regexp.MustCompile(`/master\.m3u8.*$`)
	baseURL := baseRe.ReplaceAllString(masterURL, "")

	lines := strings.Split(content, "\n")

	var streams []Stream
	var lastHeight int

	for _, line := range lines {

		line = strings.TrimSpace(line)

		if strings.HasPrefix(line, "#EXT-X-STREAM-INF") {

			if strings.Contains(line, "URI=") {
				lastHeight = 0
				continue
			}

			re := regexp.MustCompile(`RESOLUTION=\d+x(\d+)`)
			m := re.FindStringSubmatch(line)

			if len(m) > 1 {
				h, _ := strconv.Atoi(m[1])
				lastHeight = h
			}

			continue
		}

		if lastHeight > 0 && line != "" && !strings.HasPrefix(line, "#") {

			url := line

			if !strings.HasPrefix(url, "http") {
				url = baseURL + "/" + url
			}

			streams = append(streams, Stream{
				Height: lastHeight,
				URL:    url,
			})

			lastHeight = 0
		}
	}

	if len(streams) == 0 {
		return ""
	}

	sort.Slice(streams, func(i, j int) bool {
		return streams[i].Height > streams[j].Height
	})

	var result Stream

	switch quality {

	case "best":
		result = streams[0]

	case "worst":
		result = streams[len(streams)-1]

	case "1080p":
		for _, s := range streams {
			if s.Height >= 1080 {
				result = s
				break
			}
		}

	case "720p":
		for _, s := range streams {
			if s.Height >= 720 && s.Height < 1080 {
				result = s
				break
			}
		}

	case "480p":
		for _, s := range streams {
			if s.Height >= 480 && s.Height < 720 {
				result = s
				break
			}
		}

	default:
		result = streams[0]
	}

	// fallback best
	if result.URL == "" {
		result = streams[0]
	}

	return result.URL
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
