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
	"fmt"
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
	titleStyle    = lipgloss.NewStyle().Bold(true).MarginBottom(1)
	frameStyle    = lipgloss.NewStyle().Padding(1, 2)
)

type screen int

const (
	screenHome screen = iota
	screenProfiles
	screenPrefs
)

type model struct {
	paths    config.Paths
	settings config.Settings
	registry *config.Registry
	screen   screen
	cursor   int
	notice   string
	err      error
}

// Run starts the TUI and blocks until the user quits.
func Run(paths config.Paths, settings config.Settings) error {
	reg, err := config.LoadRegistry(paths)
	if err != nil {
		return err
	}
	m := model{paths: paths, settings: settings, registry: reg}
	_, err = tea.NewProgram(m, tea.WithAltScreen()).Run()
	return err
}

func (m model) Init() tea.Cmd { return nil }

func (m model) items() []string {
	switch m.screen {
	case screenHome:
		return []string{i18n.T("menu.profiles"), i18n.T("menu.preferences"), i18n.T("menu.exit")}
	case screenPrefs:
		return []string{
			i18n.T("prefs.language", m.settings.Language),
			i18n.T("prefs.syncmode", m.settings.SyncMode),
			i18n.T("prefs.gpgagent"),
		}
	}
	return nil
}

func (m model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	switch key.String() {
	case "ctrl+c", "q":
		return m, tea.Quit
	case "esc":
		if m.screen == screenHome {
			return m, tea.Quit
		}
		m.screen, m.cursor, m.notice, m.err = screenHome, 0, "", nil
	case "up", "k":
		if m.cursor > 0 {
			m.cursor--
		}
	case "down", "j":
		if m.cursor < len(m.items())-1 {
			m.cursor++
		}
	case "enter":
		return m.selectItem()
	}
	return m, nil
}

func (m model) selectItem() (tea.Model, tea.Cmd) {
	m.notice, m.err = "", nil
	switch m.screen {
	case screenHome:
		switch m.cursor {
		case 0:
			m.screen, m.cursor = screenProfiles, 0
		case 1:
			m.screen, m.cursor = screenPrefs, 0
		default:
			return m, tea.Quit
		}
	case screenPrefs:
		switch m.cursor {
		case 0:
			if m.settings.Language == string(i18n.ES) {
				m.settings.Language = string(i18n.EN)
			} else {
				m.settings.Language = string(i18n.ES)
			}
			i18n.Set(m.settings.Language)
			m.saveSettings()
		case 1:
			m.settings.SyncMode = nextMode(m.settings.SyncMode)
			m.saveSettings()
		case 2:
			path, err := config.GPGAgentConf()
			if err == nil {
				var changed bool
				if changed, err = config.EnsureGPGAgentCache(path); err == nil {
					m.notice = i18n.T("gpg.unchanged", path)
					if changed {
						m.notice = i18n.T("gpg.updated", path)
					}
				}
			}
			m.err = err
		}
	}
	return m, nil
}

func (m *model) saveSettings() {
	if err := m.paths.Ensure(); err != nil {
		m.err = err
		return
	}
	if m.err = config.SaveSettings(m.paths, m.settings); m.err == nil {
		m.notice = i18n.T("prefs.saved")
	}
}

func nextMode(mode config.SyncMode) config.SyncMode {
	switch mode {
	case config.SyncAuto:
		return config.SyncAsk
	case config.SyncAsk:
		return config.SyncManual
	default:
		return config.SyncAuto
	}
}

func (m model) View() string {
	var b strings.Builder
	switch m.screen {
	case screenHome:
		b.WriteString(logo() + "\n\n")
		b.WriteString(dimStyle.Render(i18n.T("status.summary", len(m.registry.ActiveProfiles()), len(m.registry.ActiveMirrors()))) + "\n\n")
		b.WriteString(m.menu())
	case screenProfiles:
		b.WriteString(titleStyle.Render(i18n.T("profiles.title")) + "\n")
		b.WriteString(m.profiles())
	case screenPrefs:
		b.WriteString(titleStyle.Render(i18n.T("prefs.title")) + "\n")
		b.WriteString(m.menu())
	}
	if m.notice != "" {
		b.WriteString("\n" + accentStyle.Render(m.notice) + "\n")
	}
	if m.err != nil {
		b.WriteString("\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("#E06C75")).Render(m.err.Error()) + "\n")
	}
	b.WriteString("\n" + dimStyle.Render(i18n.T("help.nav")))
	return frameStyle.Render(b.String())
}

func (m model) menu() string {
	var b strings.Builder
	for i, item := range m.items() {
		if i == m.cursor {
			b.WriteString(selectedStyle.Render("› "+item) + "\n")
		} else {
			b.WriteString("  " + item + "\n")
		}
	}
	return b.String()
}

func (m model) profiles() string {
	profiles := m.registry.ActiveProfiles()
	if len(profiles) == 0 {
		return dimStyle.Render(i18n.T("profiles.empty")) + "\n"
	}
	var b strings.Builder
	for _, p := range profiles {
		kind := i18n.T("profiles.single")
		if m.registry.IsMirror(p.Label) {
			kind = i18n.T("profiles.mirror")
		}
		fmt.Fprintf(&b, "%s  %s  %s <%s>\n", accentStyle.Render(p.Label), dimStyle.Render("["+kind+"]"), p.Name, p.Email)
	}
	return b.String()
}
