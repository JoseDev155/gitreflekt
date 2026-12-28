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
	t.Setenv("USERPROFILE", home) // os.UserHomeDir on Windows
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
	p := PathsAt(filepath.Join(home, ".gitreflekt"))
	s := Settings{Language: "en", SyncMode: SyncAsk, ProjectsRoot: filepath.Join(home, "Projects")}
	r := &Registry{}
	os.WriteFile(filepath.Join(home, ".gitconfig"), []byte("[user]\n\tname = Old\n"), 0o644)
	if _, err := git.Run(home, nil, "init", "-q", filepath.Join(home, "Projects", "work")); err != nil {
		t.Fatal(err)
	}

	prof, err := CreateProfile(p, s, r, Profile{Label: "work", Name: "Jose", Email: "j@example.com"})
	if err != nil {
		t.Fatal(err)
	}
	cfg, _ := os.ReadFile(prof.GitConfig)
	if !strings.Contains(string(cfg), "# signingkey") {
		t.Errorf("signingkey should be commented out:\n%s", cfg)
	}
	global, _ := os.ReadFile(filepath.Join(home, ".gitconfig"))
	want := "[user]\n\tname = Old\n\n# GitReflekt profile: work\n[includeIf \"gitdir:~/Projects/work/\"]\n\tpath = ~/.gitreflekt/profiles/.gitconfig-work\n"
	if string(global) != want {
		t.Errorf("global gitconfig:\n%s\nwant:\n%s", global, want)
	}
	// git itself must understand the block.
	if _, err := git.Run(filepath.Join(prof.ProjectsDir), nil, "config", "user.email"); err != nil {
		t.Errorf("includeIf not applied: %v", err)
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
	global, _ = os.ReadFile(filepath.Join(home, ".gitconfig"))
	if string(global) != "[user]\n\tname = Old\n" {
		t.Errorf("includeIf should be removed cleanly, got:\n%s", global)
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

func TestIncludeBlocks(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
	file := filepath.Join(home, ".gitconfig")
	os.WriteFile(file, []byte("[core]\r\n\teditor = vim\r\n# Profile 3\r\n[includeIf \"gitdir:~/Documents/Projects/git-profile3/\"]\r\n    path = ~/.gitconfig-profile3\r\n"), 0o644)

	if err := AddInclude("two", filepath.Join(home, "Documents", "Projects", "two"), filepath.Join(home, ".gitreflekt", "profiles", ".gitconfig-two")); err != nil {
		t.Fatal(err)
	}
	if err := AddInclude("out", "/data/projects/out", "/data/cfg/out"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(file)
	want := "[core]\r\n\teditor = vim\r\n# Profile 3\r\n[includeIf \"gitdir:~/Documents/Projects/git-profile3/\"]\r\n    path = ~/.gitconfig-profile3\r\n" +
		"\r\n# GitReflekt profile: two\r\n[includeIf \"gitdir:~/Documents/Projects/two/\"]\r\n\tpath = ~/.gitreflekt/profiles/.gitconfig-two\r\n" +
		"\r\n# GitReflekt profile: out\r\n[includeIf \"gitdir:/data/projects/out/\"]\r\n\tpath = /data/cfg/out\r\n"
	if string(b) != want {
		t.Fatalf("got:\n%q\nwant:\n%q", b, want)
	}

	// Adding the same folder again only updates the path.
	if err := AddInclude("two", filepath.Join(home, "Documents", "Projects", "two"), filepath.Join(home, "other")); err != nil {
		t.Fatal(err)
	}
	if p, ok := IncludePath(filepath.Join(home, "Documents", "Projects", "two")); !ok || p != "~/other" {
		t.Errorf("IncludePath = %q %v", p, ok)
	}
	// Existing absolute entries are matched through ~ expansion.
	if err := RemoveInclude(filepath.Join(home, "Documents", "Projects", "git-profile3")); err != nil {
		t.Fatal(err)
	}
	if err := RemoveInclude(filepath.Join(home, "Documents", "Projects", "two")); err != nil {
		t.Fatal(err)
	}
	if err := RemoveInclude("/data/projects/out"); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(file)
	if string(b) != "[core]\r\n\teditor = vim\r\n# Profile 3\r\n" {
		t.Errorf("after removal: %q", b)
	}
}

func TestDefaultProfileTemplate(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("GIT_CONFIG_GLOBAL", filepath.Join(home, ".gitconfig"))
	r := &Registry{}

	if _, err := CreateProfile(PathsAt(home), Settings{}, r, Profile{Label: "main", Provider: "GitHub", Name: "Jose Ramos", Email: "j@x.com", SigningKey: "ABCD", Default: true}); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(filepath.Join(home, ".gitconfig"))
	for _, want := range []string{"[gpg]\n\tprogram = gpg", "gpgsign = true", "# Profile 1 - Default (GitHub)", `name = "Jose Ramos"`, `signingkey = "ABCD"`, "Fernando Herrera", "lg = log --graph", `[filter "lfs"]`} {
		if !strings.Contains(string(b), want) {
			t.Errorf("template missing %q:\n%s", want, b)
		}
	}
	if out, err := git.Run(home, nil, "config", "--global", "--get", "user.email"); err != nil || out != "j@x.com" {
		t.Errorf("git cannot read the template: %q %v", out, err)
	}

	// An existing file is kept; only the identity keys change.
	os.WriteFile(filepath.Join(home, ".gitconfig"), []byte("[core]\n\teditor = vim\n"), 0o644)
	r = &Registry{}
	if _, err := CreateProfile(PathsAt(home), Settings{}, r, Profile{Label: "main", Name: "Jose", Email: "k@x.com", Default: true}); err != nil {
		t.Fatal(err)
	}
	b, _ = os.ReadFile(filepath.Join(home, ".gitconfig"))
	if !strings.Contains(string(b), "editor = vim") || strings.Contains(string(b), "Fernando") || !strings.Contains(string(b), "k@x.com") {
		t.Errorf("existing gitconfig must be preserved:\n%s", b)
	}

	// Without a GPG key signing stays off.
	os.Remove(filepath.Join(home, ".gitconfig"))
	r = &Registry{}
	if _, err := CreateProfile(PathsAt(home), Settings{}, r, Profile{Label: "main", Name: "Jose", Email: "k@x.com", Default: true}); err != nil {
		t.Fatal(err)
	}
	if out, _ := git.Run(home, nil, "config", "--global", "--get", "commit.gpgsign"); out != "" {
		t.Errorf("gpgsign must stay disabled without a key, got %q", out)
	}
}

func TestEmailValidation(t *testing.T) {
	for _, bad := range []string{"usuariogmail.com", "a@b", "@x.com", "a b@x.com", "<a@x.com>"} {
		if validateEmail(bad) == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
	for _, good := range []string{"a@x.com", "12345+user@users.noreply.github.com"} {
		if err := validateEmail(good); err != nil {
			t.Errorf("%q rejected: %v", good, err)
		}
	}
}
