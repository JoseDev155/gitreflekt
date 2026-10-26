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

package config

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JoseDev155/gitreflekt/internal/git"
)

func TestSettingsRoundTrip(t *testing.T) {
	p := PathsAt(t.TempDir())
	want := Settings{Language: "es", SyncMode: SyncAuto, ProjectsRoot: `C:\Users\Josh\Projects`}
	if err := SaveSettings(p, want); err != nil {
		t.Fatal(err)
	}
	got, err := LoadSettings(p)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestProfileLifecycle(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
	p := PathsAt(filepath.Join(home, ".gitreflekt"))
	s := Settings{Language: "en", SyncMode: SyncAsk, ProjectsRoot: filepath.Join(home, "Projects")}
	r := &Registry{}

	prof, err := CreateProfile(p, s, r, Profile{Label: "work", Name: "Jose", Email: "j@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	cfg, _ := os.ReadFile(prof.GitConfig)
	if !strings.Contains(string(cfg), "# signingkey") {
		t.Errorf("signingkey should be commented out:\n%s", cfg)
	}
	if got := git.GetGlobal(includeKey(prof.ProjectsDir) + ".path"); got != filepath.ToSlash(prof.GitConfig) {
		t.Errorf("includeIf path = %q", got)
	}
	if _, err := CreateProfile(p, s, r, Profile{Label: "work", Name: "x", Email: "y"}); err == nil {
		t.Error("duplicate label accepted")
	}

	renamed, err := DeleteProfile(r, "work")
	if err != nil {
		t.Fatal(err)
	}
	if len(renamed) != 1 || !strings.HasSuffix(renamed[0], "-deleted") {
		t.Errorf("renamed = %v", renamed)
	}
	if git.GetGlobal(includeKey(prof.ProjectsDir)+".path") != "" {
		t.Error("includeIf should be removed")
	}
	if _, err := os.Stat(prof.ProjectsDir); err != nil {
		t.Error("projects folder must never be deleted")
	}
	if _, ok := r.Profile("work"); ok {
		t.Error("profile should be marked deleted")
	}
}

func TestEnsureGPGAgentCache(t *testing.T) {
	path := filepath.Join(t.TempDir(), "gpg-agent.conf")
	os.WriteFile(path, []byte("pinentry-program /usr/bin/pinentry\ndefault-cache-ttl 600\n"), 0o600)
	changed, err := EnsureGPGAgentCache(path)
	if err != nil || !changed {
		t.Fatalf("changed=%v err=%v", changed, err)
	}
	b, _ := os.ReadFile(path)
	want := "pinentry-program /usr/bin/pinentry\ndefault-cache-ttl 28800\nmax-cache-ttl 43200\n"
	if string(b) != want {
		t.Errorf("got:\n%s", b)
	}
	if changed, _ := EnsureGPGAgentCache(path); changed {
		t.Error("second run should not change the file")
	}
}

func TestStale(t *testing.T) {
	dir := t.TempDir()
	r := &Registry{Mirrors: []Mirror{
		{ID: "ok", Source: Endpoint{Repo: dir}, Target: Endpoint{Repo: dir}},
		{ID: "gone", Source: Endpoint{Repo: filepath.Join(dir, "nope")}, Target: Endpoint{Repo: dir}},
	}}
	stale := r.Stale()
	if len(stale) != 1 || stale[0].ID != "gone" {
		t.Errorf("stale = %+v", stale)
	}
}
