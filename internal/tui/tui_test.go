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
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JoseDev155/gitreflekt/internal/config"
	"github.com/JoseDev155/gitreflekt/internal/git"
	"github.com/JoseDev155/gitreflekt/internal/i18n"
	"github.com/JoseDev155/gitreflekt/internal/sync"
)

func press(m *model, keys ...string) {
	for _, k := range keys {
		var msg tea.KeyMsg
		switch k {
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "tab":
			msg = tea.KeyMsg{Type: tea.KeyTab}
		case "down":
			msg = tea.KeyMsg{Type: tea.KeyDown}
		case "right":
			msg = tea.KeyMsg{Type: tea.KeyRight}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		case "ctrl+s":
			msg = tea.KeyMsg{Type: tea.KeyCtrlS}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		m.Update(msg)
	}
}

func TestProfileAndMirrorFlow(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	i18n.Set("en")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
	paths := config.PathsAt(filepath.Join(home, ".gitreflekt"))
	settings := config.Settings{Language: "en", SyncMode: config.SyncAsk, ProjectsRoot: filepath.Join(home, "Projects")}
	m := &model{paths: paths, settings: settings, registry: &config.Registry{}}

	// Home → Profiles → add two profiles through the form.
	press(m, "enter")
	for _, p := range [][3]string{{"github", "Jose", "a@x.com"}, {"gitlab", "Jose", "b@x.com"}} {
		press(m, "a", p[0], "tab", "tab", p[1], "tab", p[2], "ctrl+s")
		if m.form != nil {
			t.Fatalf("form still open: %s", m.form.err)
		}
	}
	if got := len(m.registry.ActiveProfiles()); got != 2 {
		t.Fatalf("profiles = %d", got)
	}

	// Edit the first profile's email and add a GPG key.
	press(m, "e", "tab", "tab")
	m.form.fields[2].input.SetValue("new@x.com")
	press(m, "tab", "ABCD1234", "ctrl+s")
	if p, _ := m.registry.Profile("github"); p.Email != "new@x.com" || p.SigningKey != "ABCD1234" {
		t.Fatalf("edit not applied: %+v", p)
	}
	if !strings.Contains(m.View(), "***") || strings.Contains(m.View(), "ABCD1234") {
		t.Error("GPG key should be masked")
	}
	press(m, "v")
	if !strings.Contains(m.View(), "ABCD1234") {
		t.Error("v should reveal the GPG key")
	}

	// Mirror from the selected profile.
	src := filepath.Join(home, "Projects", "github", "app")
	dst := filepath.Join(home, "Projects", "gitlab", "big")
	for _, d := range []string{src, dst} {
		os.MkdirAll(d, 0o755)
		if _, err := git.Run(d, nil, "init", "-q", "-b", "main"); err != nil {
			t.Fatal(err)
		}
	}
	press(m, "m", "app", "tab", "tab", src, "tab", "tab", dst, "tab", "apps/app", "ctrl+s")
	if m.form != nil {
		t.Fatalf("mirror form error: %s", m.form.err)
	}
	if _, ok := m.registry.Mirror("app"); !ok {
		t.Fatal("mirror not created")
	}
	if !m.registry.IsMirror("gitlab") {
		t.Error("gitlab should be a mirror profile")
	}

	// Deleting a mirror profile warns, then renames instead of deleting.
	press(m, "down", "d")
	if m.confirm == nil || !m.confirm.warn {
		t.Fatal("expected a mirror warning")
	}
	press(m, "y")
	if _, ok := m.registry.Profile("gitlab"); ok {
		t.Error("profile should be deleted")
	}
	if _, err := os.Stat(filepath.Join(paths.Profiles, ".gitconfig-gitlab-deleted")); err != nil {
		t.Error("gitconfig should be renamed with -deleted")
	}
	if _, ok := m.registry.Mirror("app"); ok {
		t.Error("its mirror should be disabled")
	}
	saved, err := config.LoadRegistry(paths)
	if err != nil || len(saved.ActiveProfiles()) != 1 {
		t.Errorf("registry not saved: %v", err)
	}
}

// AltGr characters arrive as runes with Alt set, typed or pasted by the terminal.
func TestAltGrBackslashInPath(t *testing.T) {
	f := newForm("t").text("dir", "Dir", "", "")
	for _, r := range `C:\Users\me` {
		res, _ := f.update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}, Alt: r == '\\'})
		if res != formEditing {
			t.Fatalf("%q closed the form", r)
		}
	}
	if got := f.values()["dir"]; got != `C:\Users\me` {
		t.Errorf("dir = %q", got)
	}
}

func TestAltGrAtSignAndDefaultProfile(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	i18n.Set("en")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
	m := &model{paths: config.PathsAt(filepath.Join(home, ".gitreflekt")), settings: config.DefaultSettings(), registry: &config.Registry{}}

	// Windows reports AltGr+Q as Ctrl+@; the form must still insert '@'.
	press(m, "enter", "a", "main", "tab", "tab", "Jose", "tab", "a")
	m.Update(tea.KeyMsg{Type: tea.KeyCtrlAt})
	press(m, "x.com", "tab", "tab", "tab", "tab", "right", "ctrl+s")
	if m.form != nil {
		t.Fatalf("form error: %s", m.form.err)
	}
	prof, ok := m.registry.Profile("main")
	if !ok || prof.Email != "a@x.com" || !prof.Default {
		t.Fatalf("profile = %+v", prof)
	}
	global := filepath.Join(home, ".gitconfig")
	before, _ := os.ReadFile(global)

	// The default profile can be removed from the app; ~/.gitconfig stays.
	press(m, "d")
	if m.confirm == nil {
		t.Fatalf("expected a confirmation, err=%v", m.err)
	}
	press(m, "y")
	if _, ok := m.registry.Profile("main"); ok {
		t.Error("default profile should be unregistered")
	}
	after, err := os.ReadFile(global)
	if err != nil || string(after) != string(before) {
		t.Error("~/.gitconfig must not change when the default profile is removed")
	}
}

func TestMirrorMaintenanceAndRestore(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	i18n.Set("en")
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
	paths := config.PathsAt(filepath.Join(home, ".gitreflekt"))
	reg := &config.Registry{}
	for _, l := range []string{"a", "b"} {
		if _, err := config.CreateProfile(paths, config.Settings{ProjectsRoot: home}, reg, config.Profile{Label: l, Name: "J", Email: l + "@x.com"}); err != nil {
			t.Fatal(err)
		}
	}
	repo := func(parts ...string) string {
		dir := filepath.Join(append([]string{home}, parts...)...)
		if _, err := git.Run("", nil, "init", "-q", "-b", "main", dir); err != nil {
			t.Fatal(err)
		}
		return dir
	}
	dst := repo("b", "all")
	for _, id := range []string{"one", "two"} {
		src := repo("a", id)
		os.WriteFile(filepath.Join(src, "f"), []byte(id), 0o644)
		for _, args := range [][]string{{"add", "."}, {"commit", "-qm", id}} {
			if _, err := git.Run(src, nil, args...); err != nil {
				t.Fatal(err)
			}
		}
		if _, _, err := config.CreateMirror(reg, config.Mirror{ID: id, Source: config.Endpoint{Profile: "a", Repo: src}, Target: config.Endpoint{Profile: "b", Repo: dst, Subdir: id}}); err != nil {
			t.Fatal(err)
		}
	}
	m := &model{paths: paths, settings: config.DefaultSettings(), registry: reg}
	m.goTo(screenMirrors)

	// Sync all: one failing mirror does not stop the other.
	if m.syncAll() == nil || !m.busy {
		t.Fatal("sync all did not start")
	}
	bad := &config.Mirror{ID: "bad", Source: config.Endpoint{Repo: filepath.Join(home, "nope")}}
	one, _ := reg.Mirror("one")
	two, _ := reg.Mirror("two")
	e := &syncExec{mirrors: []*config.Mirror{one, bad, two}, stdout: io.Discard}
	err := e.Run()
	m.Update(syncDoneMsg{summaries: e.summaries, err: err})
	if m.busy || m.err == nil || strings.Count(m.notice, "1 commit(s)") != 2 {
		t.Fatalf("notice = %q err = %v", m.notice, m.err)
	}

	press(m, "t")
	if first, _ := reg.Mirror("one"); !first.Tags || !strings.Contains(m.View(), "tags") {
		t.Error("t should turn tag replication on")
	}
	press(m, "t")
	if first, _ := reg.Mirror("one"); first.Tags {
		t.Error("t should turn tag replication off again")
	}

	press(m, "h")
	if m.err != nil || strings.Count(m.notice, "installed") != 2 {
		t.Errorf("repair: notice = %q err = %v", m.notice, m.err)
	}

	// Deleting a profile disables its mirrors; both can be restored.
	m.goTo(screenProfiles)
	press(m, "d", "y", "u")
	if !strings.Contains(m.View(), "Deleted profiles") {
		t.Fatal("deleted profiles not listed")
	}
	press(m, "enter")
	if m.err != nil || m.trash || !strings.Contains(m.notice, "one, two") {
		t.Fatalf("restore profile: notice = %q err = %v", m.notice, m.err)
	}
	m.goTo(screenMirrors)
	press(m, "u", "enter", "u", "enter")
	if m.err != nil || len(reg.ActiveMirrors()) != 2 {
		t.Fatalf("restore mirrors: %d active, err = %v", len(reg.ActiveMirrors()), m.err)
	}
	press(m, "u", "esc")
	if m.trash || m.screen != screenMirrors {
		t.Error("esc should go back to the mirror list")
	}

	// Prune asks per mirror: keep the first, drop the second.
	if err := os.Rename(dst, dst+"-moved"); err != nil {
		t.Fatal(err)
	}
	press(m, "p", "n", "y")
	if left := reg.ActiveMirrors(); len(left) != 1 || left[0].ID != "one" {
		t.Errorf("after prune: %+v", left)
	}
	hook, _ := (git.Repo{Dir: filepath.Join(home, "a", "two")}).HookPath("post-commit")
	if _, err := os.Stat(hook); !os.IsNotExist(err) {
		t.Error("prune should remove the hook of the dropped mirror")
	}
}

func TestFirstSyncDeletionPrompt(t *testing.T) {
	i18n.Set("en")
	reg := &config.Registry{Mirrors: []config.Mirror{{ID: "one"}, {ID: "two"}}}
	m := &model{paths: config.PathsAt(t.TempDir()), registry: reg, screen: screenMirrors}
	ask := func() {
		m.Update(syncDoneMsg{summaries: []string{"other done"}, pending: []*sync.DeletionError{{ID: "one", Files: []string{"a"}}, {ID: "two", Files: []string{"b"}}}})
	}

	ask()
	if !strings.Contains(m.View(), "deletes 1 file(s)") {
		t.Fatalf("no prompt:\n%s", m.View())
	}
	press(m, "n", "n")
	if m.busy || m.confirm != nil || m.notice != "other done" {
		t.Errorf("declined: busy=%v notice=%q", m.busy, m.notice)
	}

	ask()
	press(m, "n")
	if _, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")}); cmd == nil || !m.busy {
		t.Error("an approved sync should start")
	}
}
