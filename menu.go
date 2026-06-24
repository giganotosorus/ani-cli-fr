package main

import (
	"fmt"
	"io"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
)

var (
	delegateStyle = list.NewDefaultItemStyles()
)

type MenuItem struct {
	name string
}

func (m MenuItem) FilterValue() string {
	return m.name
}

func (m MenuItem) Title() string {
	return m.name
}

func (m MenuItem) Description() string {
	return m.name
}

type MenuDelegate struct{}

func (md *MenuDelegate) Render(w io.Writer, m list.Model, index int, item list.Item) {
	i, ok := item.(MenuItem)
	if !ok {
		return
	}

	content := i.name

	if index == m.Cursor() {
		content = delegateStyle.SelectedTitle.Render(content)
	} else {
		content = delegateStyle.NormalTitle.Render(content)
	}

	fmt.Fprint(w, content)
}

func (md *MenuDelegate) Height() int {
	return 1
}

func (md *MenuDelegate) Spacing() int {
	return 0
}

func (md *MenuDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd {
	return nil
}

func newMenuDelagate() *MenuDelegate {
	return &MenuDelegate{}
}
