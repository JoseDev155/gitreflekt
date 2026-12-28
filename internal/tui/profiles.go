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

package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/tabwriter"

	"github.com/JoseDev155/gitreflekt/internal/config"
	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

// listedProfiles returns the profiles on screen: active or deleted ones.
func (m *model) listedProfiles() []config.Profile {
	if m.trash {
		return m.registry.DeletedProfiles()
	}
	return m.registry.ActiveProfiles()
}

func (m *model) selectedProfile() (config.Profile, bool) {
	profiles := m.listedProfiles()
	if m.cursor < len(profiles) {
		return profiles[m.cursor], true
	}
	return config.Profile{}, false
}

func (m *model) profilesKey(key string) {
	prof, ok := m.selectedProfile()
	if m.trash {
		if ok && key == "enter" {
			m.restoreProfile(prof.Label)
		}
		return
	}
	switch key {
	case "u":
		m.trash, m.cursor = true, 0
	case "a":
		m.openProfileForm()
	case "v":
		m.reveal = !m.reveal
	case "e", "enter":
		if ok {
			m.openEditForm(prof)
		}
	case "m":
		if ok {
			m.openMirrorForm(prof.Label)
		}
	case "d":
		if ok {
			m.askDeleteProfile(prof)
		}
	}
}

func (m *model) openProfileForm() {
	root := m.settings.ProjectsRoot
	m.kind = formAddProfile
	m.form = newForm(i18n.T("form.addProfile")).
		text("label", i18n.T("field.label"), "", "work").
		choice("provider", i18n.T("field.provider"), providers(), "GitHub").
		text("name", i18n.T("field.name"), "", "").
		text("email", i18n.T("field.email"), "", "").
		secret("key", i18n.T("field.gpg"), "").
		text("dir", i18n.T("field.dir"), "", filepath.Join(root, "<label>")).
		text("gitconfig", i18n.T("field.gitconfig"), "", filepath.Join(m.paths.Profiles, ".gitconfig-<label>")).
		choice("default", i18n.T("field.default"), yesNo(), i18n.T("no"))
}

func (m *model) openEditForm(p config.Profile) {
	m.kind, m.editing = formEditProfile, p.Label
	m.form = newForm(i18n.T("form.editProfile", p.Label)).
		choice("provider", i18n.T("field.provider"), providers(), p.Provider).
		text("name", i18n.T("field.name"), p.Name, "").
		text("email", i18n.T("field.email"), p.Email, "").
		secret("key", i18n.T("field.gpg"), p.SigningKey)
}

func (m *model) addProfile(v map[string]string) (string, error) {
	if err := m.paths.Ensure(); err != nil {
		return "", err
	}
	prof, err := config.CreateProfile(m.paths, m.settings, m.registry, config.Profile{
		Label:       v["label"],
		Provider:    v["provider"],
		Name:        v["name"],
		Email:       v["email"],
		SigningKey:  v["key"],
		ProjectsDir: expandHome(v["dir"]),
		GitConfig:   expandHome(v["gitconfig"]),
		Default:     v["default"] == i18n.T("yes"),
	})
	if err != nil {
		return "", err
	}
	if err := m.save(); err != nil {
		return "", err
	}
	return i18n.T("profile.created", prof.Label, prof.ProjectsDir), nil
}

func (m *model) editProfile(v map[string]string) (string, error) {
	err := config.UpdateProfile(m.registry, m.editing, config.Profile{
		Provider: v["provider"], Name: v["name"], Email: v["email"], SigningKey: v["key"],
	})
	if err != nil {
		return "", err
	}
	if err := m.save(); err != nil {
		return "", err
	}
	return i18n.T("profile.updated", m.editing), nil
}

// askDeleteProfile warns about lost synchronization for mirror profiles.
// Advierte que se pierde la sincronizacion si el perfil es espejo.
func (m *model) askDeleteProfile(p config.Profile) {
	text, warn := i18n.T("profile.askDelete", p.Label), false
	if p.Default {
		text = i18n.T("profile.askDeleteDefault", p.Label)
	}
	if n := len(m.registry.MirrorsOf(p.Label)); n > 0 {
		text, warn = i18n.T("profile.warnMirror", p.Label, n), true
	}
	label := p.Label
	m.confirm = &confirmation{text: text, warn: warn, action: func(m *model) (string, error) {
		renamed, err := config.DeleteProfile(m.registry, label)
		if saveErr := m.save(); err == nil {
			err = saveErr
		}
		if err != nil {
			return "", err
		}
		if len(renamed) == 0 {
			return i18n.T("profile.unregistered", label), nil
		}
		return i18n.T("profile.deleted", label, strings.Join(renamed, ", ")), nil
	}}
}

func (m *model) restoreProfile(label string) {
	prof, err := config.RestoreProfile(m.registry, label)
	if err == nil {
		err = m.save()
	}
	if err != nil {
		m.err = err
		return
	}
	m.goTo(screenProfiles)
	m.notice = i18n.T("profile.restored", prof.Label, prof.ProjectsDir)
	if ids := m.registry.DeletedMirrorsOf(label); len(ids) > 0 {
		m.notice += "\n" + i18n.T("profile.restoreMirrors", strings.Join(ids, ", "))
	}
}

func (m *model) profilesView() string {
	var b strings.Builder
	title, empty := "profiles.title", "profiles.emptyTUI"
	if m.trash {
		title, empty = "profiles.trashTitle", "trash.empty"
	}
	b.WriteString(titleStyle.Render(i18n.T(title)) + "\n")
	profiles := m.listedProfiles()
	if len(profiles) == 0 {
		return b.String() + dimStyle.Render(i18n.T(empty)) + "\n"
	}
	var rows strings.Builder
	w := tabwriter.NewWriter(&rows, 0, 4, 2, ' ', 0)
	for _, p := range profiles {
		key := "-"
		if p.SigningKey != "" {
			key = "***"
			if m.reveal {
				key = p.SigningKey
			}
		}
		fmt.Fprintf(w, "%s\t[%s]\t%s\t%s <%s>\t%s\t%s\n", p.Label, m.kindOf(p), p.Provider, p.Name, p.Email, key, p.ProjectsDir)
	}
	w.Flush()
	lines := strings.Split(strings.TrimRight(rows.String(), "\n"), "\n")
	b.WriteString(menu(lines, m.cursor))
	return b.String()
}

func (m *model) kindOf(p config.Profile) string {
	k := i18n.T("profiles.single")
	if m.registry.IsMirror(p.Label) {
		k = i18n.T("profiles.mirror")
	}
	if p.Default {
		k += ", " + i18n.T("profiles.default")
	}
	return k
}

func providers() []string {
	return []string{"GitHub", "GitLab", "Bitbucket", "Gitea", "Codeberg", "Other"}
}

func yesNo() []string {
	return []string{i18n.T("no"), i18n.T("yes")}
}

// expandHome turns a leading ~ into the user's home folder.
func expandHome(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[1:])
		}
	}
	return p
}
