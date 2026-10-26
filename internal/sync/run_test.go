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

package sync

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/JoseDev155/gitreflekt/internal/config"
	"github.com/JoseDev155/gitreflekt/internal/git"
)

func gitT(t *testing.T, dir string, args ...string) string {
	t.Helper()
	out, err := git.Run(dir, nil, args...)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func initRepo(t *testing.T, dir string) {
	t.Helper()
	gitT(t, dir, "init", "-q", "-b", "main")
	gitT(t, dir, "config", "user.name", "Test")
	gitT(t, dir, "config", "user.email", "test@example.com")
	gitT(t, dir, "config", "commit.gpgsign", "false")
}

func TestRunCommitsWithSourceMessage(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	t.Setenv("HOME", t.TempDir())
	src, dst := t.TempDir(), t.TempDir()
	initRepo(t, src)
	initRepo(t, dst)
	write(t, filepath.Join(src, ".gitignore"), "secret.env\n")
	write(t, filepath.Join(src, "main.go"), "package main\n")
	write(t, filepath.Join(src, "secret.env"), "TOKEN=1\n")
	gitT(t, src, "add", ".")
	gitT(t, src, "commit", "-q", "-m", "feat: first")
	write(t, filepath.Join(dst, "README.md"), "big repo\n")
	gitT(t, dst, "add", ".")
	gitT(t, dst, "commit", "-q", "-m", "init")

	m := &config.Mirror{ID: "app", Source: config.Endpoint{Repo: src}, Target: config.Endpoint{Repo: dst, Subdir: "apps/app"}, CommitMode: config.CommitPerCommit}
	out, err := Run(m, false)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Committed {
		t.Fatalf("expected a commit: %+v", out)
	}
	msg := gitT(t, dst, "log", "-1", "--format=%B")
	if !strings.HasPrefix(msg, "feat: first") || !git.IsSyncCommit(msg) {
		t.Errorf("unexpected target message %q", msg)
	}
	if _, err := os.Stat(filepath.Join(dst, "apps/app/secret.env")); !os.IsNotExist(err) {
		t.Error("ignored file was copied")
	}
	if _, err := os.Stat(filepath.Join(dst, "README.md")); err != nil {
		t.Error("files outside the subdir must be kept")
	}

	out, err = Run(m, false)
	if err != nil || out.Skipped == "" {
		t.Fatalf("second run should skip: %+v %v", out, err)
	}

	// Grouped mode joins every pending message.
	m.CommitMode = config.CommitGrouped
	for _, s := range []string{"fix: one", "fix: two"} {
		write(t, filepath.Join(src, "main.go"), "package main // "+s+"\n")
		gitT(t, src, "commit", "-q", "-am", s)
	}
	if _, err := Run(m, false); err != nil {
		t.Fatal(err)
	}
	msg = gitT(t, dst, "log", "-1", "--format=%B")
	if !strings.Contains(msg, "fix: one") || !strings.Contains(msg, "fix: two") {
		t.Errorf("grouped message missing commits: %q", msg)
	}
}
