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
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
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
	// Line-ending settings of the source must not leak into target commits.
	gitT(t, src, "config", "core.autocrlf", "true")
	gitT(t, dst, "config", "core.autocrlf", "false")
	write(t, filepath.Join(src, ".gitignore"), "secret.env\n")
	write(t, filepath.Join(src, "main.go"), "package main\n")
	write(t, filepath.Join(src, "secret.env"), "TOKEN=1\n")
	gitT(t, src, "add", ".")
	gitT(t, src, "commit", "-q", "-m", "feat: first")
	write(t, filepath.Join(dst, "README.md"), "big repo\n")
	gitT(t, dst, "add", ".")
	gitT(t, dst, "commit", "-q", "-m", "init")

	m := &config.Mirror{ID: "app", Source: config.Endpoint{Repo: src}, Target: config.Endpoint{Repo: dst, Subdir: "apps/app"}, CommitMode: config.CommitPerCommit}
	out, err := Run(m, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if out.Commits != 1 {
		t.Fatalf("expected one commit: %+v", out)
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

	out, err = Run(m, Options{})
	if err != nil || out.Skipped == "" {
		t.Fatalf("second run should skip: %+v %v", out, err)
	}

	// Per-commit replays every pending commit with its own tree and message;
	// uncommitted changes are never mirrored.
	write(t, filepath.Join(src, "a.txt"), "a\n")
	gitT(t, src, "add", "a.txt")
	gitT(t, src, "commit", "-q", "-m", "feat: add a")
	gitT(t, src, "rm", "-q", "a.txt")
	gitT(t, src, "commit", "-q", "-m", "chore: drop a")
	gitT(t, src, "commit", "-q", "--allow-empty", "-m", git.WithTrailer("loop", "x"))
	write(t, filepath.Join(src, "b.txt"), "b\n")
	gitT(t, src, "add", "b.txt")
	gitT(t, src, "commit", "-q", "-m", "feat: add b")
	write(t, filepath.Join(src, "b.txt"), "dirty\n")

	out, err = Run(m, Options{})
	if err != nil {
		t.Fatal(err)
	}
	if out.Commits != 3 {
		t.Fatalf("expected 3 commits, got %+v", out)
	}
	log := gitT(t, dst, "log", "-3", "--reverse", "--format=%s")
	if log != "feat: add a\nchore: drop a\nfeat: add b" {
		t.Errorf("target history:\n%s", log)
	}
	if files := gitT(t, dst, "show", "--name-status", "--format=", "HEAD~1"); files != "D\tapps/app/a.txt" {
		t.Errorf("middle commit should delete a.txt, got %q", files)
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "apps/app/b.txt")); string(b) != "b\n" {
		t.Errorf("uncommitted change was mirrored: %q", b)
	}
	if want, got := gitT(t, src, "rev-parse", "HEAD:b.txt"), gitT(t, dst, "rev-parse", "HEAD:apps/app/b.txt"); got != want {
		t.Errorf("target blob %s differs from source blob %s", got, want)
	}
	srcDate := gitT(t, src, "log", "-1", "--format=%aI")
	if dstDate := gitT(t, dst, "log", "-1", "--format=%aI"); dstDate != srcDate {
		t.Errorf("author date %s, want %s", dstDate, srcDate)
	}
	write(t, filepath.Join(src, "b.txt"), "b\n")

	// Grouped mode joins every pending message.
	m.CommitMode = config.CommitGrouped
	for _, s := range []string{"fix: one", "fix: two"} {
		write(t, filepath.Join(src, "main.go"), "package main // "+s+"\n")
		gitT(t, src, "commit", "-q", "-am", s)
	}
	if _, err := Run(m, Options{}); err != nil {
		t.Fatal(err)
	}
	msg = gitT(t, dst, "log", "-1", "--format=%B")
	if !strings.Contains(msg, "fix: one") || !strings.Contains(msg, "fix: two") {
		t.Errorf("grouped message missing commits: %q", msg)
	}
}

func TestRunIntoEmptyTarget(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	t.Setenv("HOME", t.TempDir())
	src, dst := t.TempDir(), t.TempDir()
	initRepo(t, src)
	initRepo(t, dst) // no commits yet
	write(t, filepath.Join(src, "main.go"), "package main\n")
	gitT(t, src, "add", ".")
	gitT(t, src, "commit", "-q", "-m", "feat: first")

	m := &config.Mirror{ID: "app", Source: config.Endpoint{Repo: src}, Target: config.Endpoint{Repo: dst}, CommitMode: config.CommitPerCommit}
	out, err := Run(m, Options{})
	if err != nil || out.Commits != 1 {
		t.Fatalf("out=%+v err=%v", out, err)
	}
	if msg := gitT(t, dst, "log", "-1", "--format=%s"); msg != "feat: first" {
		t.Errorf("target message %q", msg)
	}
}

// setup returns a source with main.go and a target with the given files.
func setup(t *testing.T, targetFiles map[string]string) (m *config.Mirror, src, dst string) {
	t.Helper()
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	t.Setenv("HOME", t.TempDir())
	src, dst = t.TempDir(), t.TempDir()
	initRepo(t, src)
	initRepo(t, dst)
	write(t, filepath.Join(src, "main.go"), "package main\n")
	commit(t, src, "first")
	for name, content := range targetFiles {
		write(t, filepath.Join(dst, name), content)
	}
	commit(t, dst, "init")
	return &config.Mirror{ID: "app", Source: config.Endpoint{Repo: src}, Target: config.Endpoint{Repo: dst}}, src, dst
}

func commit(t *testing.T, dir, msg string) {
	t.Helper()
	gitT(t, dir, "add", ".")
	gitT(t, dir, "commit", "-q", "--allow-empty", "-m", msg)
}

func content(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return strings.TrimSpace(string(b))
}

func TestFirstSyncAsksBeforeDeleting(t *testing.T) {
	m, _, dst := setup(t, map[string]string{"other/app.go": "x\n", ".gitignore": ".env\n"})
	write(t, filepath.Join(dst, ".env"), "TOKEN=1\n")
	head := gitT(t, dst, "rev-parse", "HEAD")

	var del *DeletionError
	if _, err := Run(m, Options{}); !errors.As(err, &del) || len(del.Files) != 2 {
		t.Fatalf("err = %v", err)
	}
	if gitT(t, dst, "rev-parse", "HEAD") != head || gitT(t, dst, "status", "--porcelain") != "" || m.LastSynced != "" {
		t.Error("a refused sync must not change anything")
	}

	// Dropping the .gitignore would expose .env: stop and undo.
	if _, err := Run(m, Options{AllowDelete: true}); err == nil || !strings.Contains(err.Error(), ".env") {
		t.Fatalf("err = %v, want a warning about .env", err)
	}
	if gitT(t, dst, "rev-parse", "HEAD") != head || gitT(t, dst, "status", "--porcelain") != "" {
		t.Errorf("target not restored: %s", gitT(t, dst, "status", "--porcelain"))
	}
	if _, err := os.Stat(filepath.Join(dst, "main.go")); !os.IsNotExist(err) {
		t.Error("copied file left behind")
	}

	write(t, filepath.Join(dst, ".git", "info", "exclude"), ".env\n")
	if _, err := Run(m, Options{AllowDelete: true}); err != nil {
		t.Fatal(err)
	}
	if content(t, filepath.Join(dst, ".env")) != "TOKEN=1" {
		t.Error("ignored file was changed")
	}
	if files := gitT(t, dst, "ls-files"); files != "main.go" {
		t.Errorf("target files: %s", files)
	}
}

func TestDirtyTargetIsRefused(t *testing.T) {
	for name, dirty := range map[string]func(dst string){
		"modified":  func(dst string) { write(t, filepath.Join(dst, "main.go"), "mine\n") },
		"untracked": func(dst string) { write(t, filepath.Join(dst, "notes.txt"), "mine\n") },
	} {
		t.Run(name, func(t *testing.T) {
			m, _, dst := setup(t, map[string]string{"main.go": "old\n"})
			dirty(dst)
			before := gitT(t, dst, "status", "--porcelain")
			if _, err := Run(m, Options{AllowDelete: true}); err == nil {
				t.Fatal("a dirty target must be refused")
			}
			if gitT(t, dst, "status", "--porcelain") != before {
				t.Error("target was changed")
			}
		})
	}
}

func TestIgnoredTargetFileIsNotOverwritten(t *testing.T) {
	m, src, dst := setup(t, map[string]string{"README.md": "big\n", ".gitignore": "local.json\n"})
	m.Target.Subdir = "app"
	write(t, filepath.Join(dst, "app", "local.json"), "mine\n")
	write(t, filepath.Join(src, "local.json"), "theirs\n")
	commit(t, src, "add local.json")
	if _, err := Run(m, Options{}); err != nil {
		t.Fatal(err)
	}
	if got := content(t, filepath.Join(dst, "app", "local.json")); got != "mine" {
		t.Errorf("local.json = %q", got)
	}
}

// A failed commit (for example a cancelled GPG prompt) must leave the target
// clean, or every later sync would be refused.
func TestFailedCommitIsUndone(t *testing.T) {
	m, src, dst := setup(t, map[string]string{"main.go": "old\n"})
	hook := filepath.Join(dst, ".git", "hooks", "pre-commit")
	write(t, hook, "#!/bin/sh\nexit 1\n")
	if err := os.Chmod(hook, 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, filepath.Join(src, "new", "a.txt"), "a\n")
	commit(t, src, "add a")
	if _, err := Run(m, Options{}); err == nil {
		t.Fatal("expected the commit to fail")
	}
	if s := gitT(t, dst, "status", "--porcelain"); s != "" {
		t.Errorf("target left dirty: %s", s)
	}
	if content(t, filepath.Join(dst, "main.go")) != "old" {
		t.Error("main.go not restored")
	}
	if err := os.Remove(hook); err != nil {
		t.Fatal(err)
	}
	if out, err := Run(m, Options{}); err != nil || out.Commits != 1 {
		t.Errorf("retry: %+v %v", out, err)
	}
}

func TestFailedPushIsRetried(t *testing.T) {
	m, _, dst := setup(t, map[string]string{"main.go": "old\n"})
	if _, err := Run(m, Options{Push: true}); err == nil || !m.PendingPush {
		t.Fatalf("push without a remote should fail and stay pending: %v", err)
	}
	remote := t.TempDir()
	gitT(t, remote, "init", "-q", "--bare", "-b", "main")
	gitT(t, dst, "remote", "add", "origin", remote)

	out, err := Run(m, Options{Push: true})
	if err != nil || !out.Pushed || m.PendingPush {
		t.Fatalf("retry: %+v %v", out, err)
	}
	if gitT(t, remote, "rev-parse", "main") != gitT(t, dst, "rev-parse", "main") {
		t.Error("remote was not updated")
	}
	if out, err = Run(m, Options{Push: true}); err != nil || out.Skipped == "" {
		t.Errorf("nothing left to push: %+v %v", out, err)
	}
}

func TestTagsAreReplicated(t *testing.T) {
	m, src, dst := setup(t, map[string]string{"README.md": "big\n"})
	m.Target.Subdir, m.Exclude = "app", []string{"*.log"}
	gitT(t, src, "tag", "--no-sign", "light")
	if _, err := Run(m, Options{}); err != nil {
		t.Fatal(err)
	}
	if tags := gitT(t, dst, "tag"); tags != "" {
		t.Fatalf("tags are opt-in, got %q", tags)
	}

	m.Tags = true
	write(t, filepath.Join(src, "a.txt"), "a\n")
	commit(t, src, "add a")
	write(t, filepath.Join(src, "x.log"), "excluded\n")
	commit(t, src, "only excluded files") // no target commit of its own
	gitT(t, src, "tag", "--no-sign", "-a", "v1", "-m", "Release 1\n\n# notes")
	out, err := Run(m, Options{})
	if err != nil || out.Tags != 2 || len(out.TagsSkipped) != 0 {
		t.Fatalf("%+v %v", out, err)
	}
	if got, want := gitT(t, dst, "rev-parse", "app/v1^{commit}"), gitT(t, dst, "rev-parse", "main"); m.ID != "app" || got != want {
		t.Errorf("app/v1 on %s, want %s", got, want)
	}
	if got, want := gitT(t, dst, "rev-parse", "app/light"), gitT(t, dst, "rev-parse", "main~1"); got != want {
		t.Errorf("app/light on %s, want %s", got, want)
	}
	const format = "--format=%(objecttype) %(taggerdate:iso-strict) %(contents)"
	if got, want := gitT(t, dst, "for-each-ref", format, "refs/tags/app/v1"), gitT(t, src, "for-each-ref", format, "refs/tags/v1"); got != want {
		t.Errorf("tag differs:\n%s\nwant:\n%s", got, want)
	}

	// Same size apart from the longer name: the final line break, which the
	// signature needs, is kept.
	size := func(dir, name string) int {
		n, err := strconv.Atoi(gitT(t, dir, "cat-file", "-s", name))
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	if got, want := size(dst, "app/v1"), size(src, "v1")+len("app/"); got != want {
		t.Errorf("tag object size %d, want %d", got, want)
	}

	// A tag moved in the source is reported, never moved in the target. A tag
	// on work that is not in main waits.
	before := gitT(t, dst, "rev-parse", "app/v1")
	gitT(t, src, "tag", "--no-sign", "-f", "v1", "main~2")
	gitT(t, src, "switch", "-q", "-c", "develop")
	write(t, filepath.Join(src, "wip.txt"), "wip\n")
	commit(t, src, "wip")
	gitT(t, src, "tag", "--no-sign", "wip")
	out, err = Run(m, Options{})
	if err != nil || out.Tags != 0 || strings.Join(out.TagsSkipped, " ") != "v1 wip" {
		t.Fatalf("%+v %v", out, err)
	}
	if gitT(t, dst, "rev-parse", "app/v1") != before {
		t.Error("target tag was moved")
	}
}

func TestTagsInGroupedModeNeedAnExactCommit(t *testing.T) {
	m, src, _ := setup(t, map[string]string{"main.go": "old\n"})
	m.Tags, m.CommitMode = true, config.CommitGrouped
	if _, err := Run(m, Options{}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"one", "two"} {
		write(t, filepath.Join(src, name), name)
		commit(t, src, name)
		gitT(t, src, "tag", "--no-sign", name)
	}
	out, err := Run(m, Options{})
	if err != nil || out.Tags != 1 || strings.Join(out.TagsSkipped, " ") != "one" {
		t.Errorf("%+v %v", out, err)
	}
}

func TestTagPushIsRetried(t *testing.T) {
	m, src, dst := setup(t, map[string]string{"main.go": "old\n"})
	if _, err := Run(m, Options{}); err != nil {
		t.Fatal(err)
	}
	m.Tags = true
	gitT(t, src, "tag", "--no-sign", "v1")
	if _, err := Run(m, Options{Push: true}); err == nil || len(m.PendingTags) != 1 {
		t.Fatalf("push should fail and stay pending: %v %v", m.PendingTags, err)
	}
	remote := t.TempDir()
	gitT(t, remote, "init", "-q", "--bare", "-b", "main")
	gitT(t, dst, "remote", "add", "origin", remote)
	out, err := Run(m, Options{Push: true})
	if err != nil || !out.TagsPushed || len(m.PendingTags) != 0 {
		t.Fatalf("retry: %+v %v", out, err)
	}
	if gitT(t, remote, "tag") != "v1" {
		t.Error("tag not pushed")
	}
}

func TestMainIsMirroredFromAnyBranch(t *testing.T) {
	m, src, dst := setup(t, map[string]string{"main.go": "old\n"})
	work := func(want bool) {
		t.Helper()
		if got, err := HasWork(m, false); err != nil || got != want {
			t.Errorf("HasWork = %v %v, want %v", got, err, want)
		}
	}
	work(true)
	gitT(t, src, "switch", "-q", "-c", "develop")
	write(t, filepath.Join(src, "wip.txt"), "wip\n")
	commit(t, src, "wip")
	write(t, filepath.Join(src, "main.go"), "uncommitted\n")

	if out, err := Run(m, Options{}); err != nil || out.Commits != 1 {
		t.Fatalf("%+v %v", out, err)
	}
	if files := gitT(t, dst, "ls-files"); files != "main.go" {
		t.Errorf("only main must be mirrored, got %s", files)
	}
	if got := content(t, filepath.Join(dst, "main.go")); got != "package main" {
		t.Errorf("main.go = %q", got)
	}
	if gitT(t, src, "branch", "--show-current") != "develop" || content(t, filepath.Join(src, "main.go")) != "uncommitted" {
		t.Error("the source must not be touched")
	}
	work(false) // new commits on develop are not pending

	gitT(t, src, "tag", "--no-sign", "v1", "main")
	work(false)
	m.Tags = true
	work(true)
	if _, err := Run(m, Options{}); err != nil {
		t.Fatal(err)
	}
	work(false)
	gitT(t, src, "branch", "-f", "main", "develop")
	work(true)

	gitT(t, src, "branch", "-m", "main", "trunk")
	work(false)
	if out, err := Run(m, Options{}); err != nil || out.Skipped == "" {
		t.Errorf("without main: %+v %v", out, err)
	}
}
