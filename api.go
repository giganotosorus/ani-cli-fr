package main

import (
	"fmt"
	"io"
	"net/http"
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

func (a *Api) fetch(url string, method string) string {
	req, err := http.NewRequest(
		method,
		url,
		nil,
	)

	if err != nil {
		panic(err)
	}

	req.Header.Set(
		"User-Agent",
		AGENT,
	)

	req.Header.Set(
		"Accept",
		"text/html,application/xhtml+xml",
	)

	resp, err := a.client.Do(req)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)


	fmt.Println(resp.StatusCode)
	fmt.Println(string(body))
	return string(body)
}

func NewApi(source string) Api {

	return Api{
		source: source,
		client: &http.Client{},
	}
}


