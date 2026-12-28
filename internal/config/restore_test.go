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

func TestDeleteAndRestore(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	global := filepath.Join(home, ".gitconfig")
	t.Setenv("GIT_CONFIG_GLOBAL", global)
	p := PathsAt(filepath.Join(home, ".gitreflekt"))
	s := Settings{ProjectsRoot: filepath.Join(home, "Projects")}
	r := &Registry{}
	for _, label := range []string{"a", "b"} {
		if _, err := CreateProfile(p, s, r, Profile{Label: label, Name: "Jose", Email: label + "@x.com"}); err != nil {
			t.Fatal(err)
		}
	}
	src, dst := filepath.Join(home, "Projects", "a", "app"), filepath.Join(home, "Projects", "b", "app")
	for _, d := range []string{src, dst} {
		if _, err := git.Run("", nil, "init", "-q", d); err != nil {
			t.Fatal(err)
		}
	}
	if _, _, err := CreateMirror(r, Mirror{ID: "m", Source: Endpoint{Profile: "a", Repo: src}, Target: Endpoint{Profile: "b", Repo: dst}}); err != nil {
		t.Fatal(err)
	}
	r.Mirrors[0].LastSynced = "abc"
	prof, _ := r.Profile("a")
	cfg := prof.GitConfig
	before, _ := os.ReadFile(cfg)

	if _, err := DeleteProfile(r, "a"); err != nil {
		t.Fatal(err)
	}
	if got := r.DeletedProfiles(); len(got) != 1 || got[0].Label != "a" {
		t.Fatalf("deleted profiles = %+v", got)
	}
	if _, err := RestoreMirror(r, "m"); err == nil {
		t.Error("a mirror must not be restored before its profiles")
	}

	// Never overwrite a file that took the old name.
	os.WriteFile(cfg, []byte("mine"), 0o644)
	if _, err := RestoreProfile(r, "a"); err == nil {
		t.Error("restore should refuse to overwrite an existing gitconfig")
	}
	if b, _ := os.ReadFile(cfg); string(b) != "mine" {
		t.Error("existing gitconfig was changed")
	}
	os.Remove(cfg)

	// Entries deleted by older versions do not record the renamed file.
	r.Profiles[0].DeletedConfig = ""
	if _, err := RestoreProfile(r, "a"); err != nil {
		t.Fatal(err)
	}
	if after, _ := os.ReadFile(cfg); string(after) != string(before) {
		t.Errorf("gitconfig not restored: %q", after)
	}
	if _, ok := IncludePath(filepath.Join(home, "Projects", "a")); !ok {
		t.Error("includeIf not restored")
	}
	if ids := r.DeletedMirrorsOf("a"); len(ids) != 1 {
		t.Errorf("mirrors to restore = %v", ids)
	}
	m, err := RestoreMirror(r, "m")
	if err != nil {
		t.Fatal(err)
	}
	if m.LastSynced != "abc" {
		t.Error("LastSynced must survive a restore")
	}
	hook, _ := (git.Repo{Dir: src}).HookPath("post-commit")
	if b, _ := os.ReadFile(hook); !strings.Contains(string(b), "--repo 'm'") {
		t.Errorf("hook not reinstalled: %s", b)
	}
	if len(r.DeletedProfiles())+len(r.DeletedMirrors()) != 0 {
		t.Error("nothing should be left to restore")
	}
}

func TestPruneKeepsRemovedEntryWithSameID(t *testing.T) {
	gone := filepath.Join(t.TempDir(), "gone")
	r := &Registry{Mirrors: []Mirror{
		{ID: "m", Deleted: true},
		{ID: "m", Source: Endpoint{Repo: gone}, Target: Endpoint{Repo: gone}},
	}}
	if err := PruneMirror(r, "m"); err != nil {
		t.Fatal(err)
	}
	if len(r.Mirrors) != 1 || !r.Mirrors[0].Deleted {
		t.Errorf("wrong entry pruned: %+v", r.Mirrors)
	}
}
