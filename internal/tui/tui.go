// Copyright 2026 Jose Ramos
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

// Package tui implements the interactive terminal UI with Bubble Tea.
// Package tui implementa la interfaz de terminal con Bubble Tea.
package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"

	"github.com/JoseDev155/gitreflekt/internal/config"
	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

var (
	accentStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#F5A742")).Bold(true)
	dimStyle      = lipgloss.NewStyle().Foreground(lipgloss.Color("#808080"))
	selectedStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#F5A742")).Bold(true)
	errorStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#E06C75"))
	warnStyle     = lipgloss.NewStyle().Foreground(lipgloss.Color("#E5C07B")).Bold(true)
	titleStyle    = lipgloss.NewStyle().Bold(true).MarginBottom(1)
	frameStyle    = lipgloss.NewStyle().Padding(1, 2)
	wrap          = lipgloss.NewStyle().Width(76).Render
)

type screen int

const (
	screenHome screen = iota
	screenProfiles
	screenMirrors
	screenPrefs
)

type formKind int

const (
	formAddProfile formKind = iota
	formEditProfile
	formAddMirror
)

// confirmation is a yes/no question; action runs on yes.
type confirmation struct {
	text    string
	warn    bool
	action  func(*model) (string, error)
	decline func(*model) // optional
}

type model struct {
	paths    config.Paths
	settings config.Settings
	registry *config.Registry

	screen  screen
	cursor  int
	trash   bool // listing deleted entries / lista de eliminados
	reveal  bool // show GPG key IDs / mostrar IDs de GPG
	form    *form
	kind    formKind
	editing string // label of the profile being edited
	confirm *confirmation
	busy    bool
	next    tea.Cmd // command to run after a confirmation
	notice  string
	err     error
}

// Run starts the TUI and blocks until the user quits.
func Run(paths config.Paths, settings config.Settings) error {
	reg, err := config.LoadRegistry(paths)
	if err != nil {
		return err
	}
	m := &model{paths: paths, settings: settings, registry: reg}
	_, err = tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}

func (m *model) Init() tea.Cmd { return nil }

func (m *model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if done, ok := msg.(syncDoneMsg); ok {
		return m, m.finishSync(done)
	}
	key, isKey := msg.(tea.KeyMsg)
	if isKey && key.String() == "ctrl+c" {
		return m, tea.Quit
	}
	if m.busy {
		return m, nil
	}
	if m.form != nil {
		return m, m.updateForm(msg)
	}
	if !isKey {
		return m, nil
	}
	if m.confirm != nil {
		m.answer(i18n.Yes(key.String()))
		cmd := m.next
		m.next = nil
		return m, cmd
	}

	switch key.String() {
	case "q":
		return m, tea.Quit
	case "esc":
		if m.screen == screenHome {
			return m, tea.Quit
		}
		if m.trash {
			m.goTo(m.screen)
			return m, nil
		}
		m.goTo(screenHome)
		return m, nil
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
		return m, nil
	case "down", "j":
		if m.cursor < m.rows()-1 {
			m.cursor++
		}
		return m, nil
	}

	m.notice, m.err = "", nil
	switch m.screen {
	case screenHome:
		return m, m.homeKey(key.String())
	case screenProfiles:
		m.profilesKey(key.String())
	case screenMirrors:
		return m, m.mirrorsKey(key.String())
	case screenPrefs:
		m.prefsKey(key.String())
	}
	return m, nil
}

func (m *model) goTo(s screen) {
	m.screen, m.cursor, m.trash, m.notice, m.err = s, 0, false, "", nil
}

// rows is the number of selectable lines on the current screen.
func (m *model) rows() int {
	switch m.screen {
	case screenHome:
		return len(homeItems())
	case screenProfiles:
		return len(m.listedProfiles())
	case screenMirrors:
		return len(m.listedMirrors())
	case screenPrefs:
		return len(m.prefItems())
	}
	return 0
}

func homeItems() []string {
	return []string{i18n.T("menu.profiles"), i18n.T("menu.mirrors"), i18n.T("menu.preferences"), i18n.T("menu.exit")}
}

func (m *model) homeKey(key string) tea.Cmd {
	if key != "enter" {
		return nil
	}
	switch m.cursor {
	case 0:
		m.goTo(screenProfiles)
	case 1:
		m.goTo(screenMirrors)
	case 2:
		m.goTo(screenPrefs)
	default:
		return tea.Quit
	}
	return nil
}

func (m *model) updateForm(msg tea.Msg) tea.Cmd {
	result, cmd := m.form.update(msg)
	switch result {
	case formCancelled:
		m.form = nil
	case formSubmitted:
		m.submitForm()
	}
	return cmd
}

func (m *model) submitForm() {
	vals := m.form.values()
	var notice string
	var err error
	switch m.kind {
	case formAddProfile:
		notice, err = m.addProfile(vals)
	case formEditProfile:
		notice, err = m.editProfile(vals)
	case formAddMirror:
		notice, err = m.addMirror(vals)
	}
	if err != nil {
		m.form.err = err.Error()
		return
	}
	m.form, m.notice = nil, notice
}

func (m *model) answer(yes bool) {
	c := m.confirm
	m.confirm = nil
	if !yes {
		m.notice = i18n.T("aborted")
		if c.decline != nil {
			c.decline(m)
		}
		return
	}
	m.notice, m.err = c.action(m)
	m.clampCursor()
}

func (m *model) clampCursor() {
	if n := m.rows(); m.cursor >= n {
		m.cursor = max(n-1, 0)
	}
}

// save writes mirrors.json after every change.
func (m *model) save() error {
	if err := m.paths.Ensure(); err != nil {
		return err
	}
	return m.registry.Save(m.paths)
}

func (m *model) View() string {
	var b strings.Builder
	switch {
	case m.form != nil:
		b.WriteString(m.form.view())
		return frameStyle.Render(b.String())
	case m.screen == screenHome:
		b.WriteString(logo() + "\n")
		b.WriteString(dimStyle.Render(wrap(i18n.T("app.tagline"))) + "\n\n")
		b.WriteString(dimStyle.Render(i18n.T("status.summary", len(m.registry.ActiveProfiles()), len(m.registry.ActiveMirrors()))) + "\n\n")
		b.WriteString(menu(homeItems(), m.cursor))
	case m.screen == screenProfiles:
		b.WriteString(m.profilesView())
	case m.screen == screenMirrors:
		b.WriteString(m.mirrorsView())
	case m.screen == screenPrefs:
		b.WriteString(titleStyle.Render(i18n.T("prefs.title")) + "\n")
		b.WriteString(menu(m.prefItems(), m.cursor))
	}
	if m.confirm != nil {
		style := accentStyle
		if m.confirm.warn {
			style = warnStyle
		}
		b.WriteString("\n" + style.Render(wrap(m.confirm.text)) + "\n" + i18n.T("confirm"))
		return frameStyle.Render(b.String())
	}
	if m.busy {
		b.WriteString("\n" + dimStyle.Render(i18n.T("sync.busy")) + "\n")
	}
	if m.notice != "" {
		b.WriteString("\n" + accentStyle.Render(wrap(m.notice)) + "\n")
	}
	if m.err != nil {
		b.WriteString("\n" + errorStyle.Render(wrap(m.err.Error())) + "\n")
	}
	b.WriteString("\n" + dimStyle.Render(wrap(m.help())))
	return frameStyle.Render(b.String())
}

func (m *model) help() string {
	if m.trash {
		return i18n.T("help.trash")
	}
	switch m.screen {
	case screenProfiles:
		return i18n.T("help.profiles")
	case screenMirrors:
		return i18n.T("help.mirrors")
	}
	return i18n.T("help.nav")
}

func menu(items []string, cursor int) string {
	var b strings.Builder
	for i, item := range items {
		if i == cursor {
			b.WriteString(selectedStyle.Render("› "+item) + "\n")
		} else {
			b.WriteString("  " + item + "\n")
		}
	}
	return b.String()
}
