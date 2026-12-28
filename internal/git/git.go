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

package git

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// EnvSync is set on every command GitReflekt runs in a target repo,
// so hooks there skip it (anti-loop).
// EnvSync evita que los hooks del destino vuelvan a sincronizar.
const EnvSync = "GITREFLEKT_SYNC"

// SyncTrailer marks commits created by GitReflekt.
const SyncTrailer = "GitReflekt-Sync"

// Repo is a working tree on disk.
type Repo struct {
	Dir string
}

// Run executes git in dir with extra environment variables.
func Run(dir string, env []string, args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(cleanEnv(os.Environ()), env...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg == "" {
			return "", fmt.Errorf("git %s: %w", strings.Join(args, " "), err)
		}
		return "", fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
	}
	return strings.TrimRight(stdout.String(), "\n"), nil
}

// leakedVars are set by git for hooks and would make commands in another
// repo use the source repo's index or identity.
// Variables que git define en los hooks y apuntan al repo de origen.
var leakedVars = []string{
	"GIT_DIR", "GIT_WORK_TREE", "GIT_INDEX_FILE", "GIT_PREFIX", "GIT_COMMON_DIR",
	"GIT_OBJECT_DIRECTORY", "GIT_ALTERNATE_OBJECT_DIRECTORIES", "GIT_CONFIG_PARAMETERS",
	"GIT_REFLOG_ACTION", "GIT_AUTHOR_NAME", "GIT_AUTHOR_EMAIL", "GIT_AUTHOR_DATE",
	"GIT_COMMITTER_NAME", "GIT_COMMITTER_EMAIL", "GIT_COMMITTER_DATE",
}

func cleanEnv(environ []string) []string {
	out := environ[:0:0]
	for _, kv := range environ {
		name, _, _ := strings.Cut(kv, "=")
		if !slices.Contains(leakedVars, name) {
			out = append(out, kv)
		}
	}
	return out
}

func (r Repo) run(args ...string) (string, error) {
	return Run(r.Dir, nil, args...)
}

// TopLevel returns the root of the working tree containing r.Dir.
func (r Repo) TopLevel() (string, error) {
	return r.run("rev-parse", "--show-toplevel")
}

// CurrentBranch returns the checked out branch name.
// It also works in a repo without commits yet, where HEAD is unborn.
// Funciona tambien en un repo vacio, sin commits.
func (r Repo) CurrentBranch() (string, error) {
	if branch, err := r.run("symbolic-ref", "--short", "HEAD"); err == nil {
		return branch, nil
	}
	return r.run("rev-parse", "--abbrev-ref", "HEAD") // detached HEAD
}

// Head returns the full hash of HEAD.
func (r Repo) Head() (string, error) {
	return r.run("rev-parse", "HEAD")
}

// BranchHead returns the commit branch points to, whatever is checked out.
func (r Repo) BranchHead(branch string) (hash string, ok bool) {
	hash, err := r.run("rev-parse", "-q", "--verify", "refs/heads/"+branch+"^{commit}")
	return hash, err == nil
}

// Message returns the full commit message of rev.
func (r Repo) Message(rev string) (string, error) {
	return r.run("log", "-1", "--format=%B", rev)
}

// Pending returns the first-parent commits in (from, to], oldest first.
// With an empty from, or when from is no longer an ancestor of to (history
// was rewritten), only to is returned.
// Si el historial fue reescrito, solo se devuelve to.
func (r Repo) Pending(from, to string) ([]string, error) {
	if from == "" {
		return []string{to}, nil
	}
	if _, err := r.run("merge-base", "--is-ancestor", from, to); err != nil {
		return []string{to}, nil
	}
	out, err := r.run("rev-list", "--reverse", "--first-parent", from+".."+to)
	if err != nil {
		return nil, err
	}
	return strings.Fields(out), nil
}

// AuthorDate returns the author date of rev in strict ISO 8601.
func (r Repo) AuthorDate(rev string) (string, error) {
	return r.run("log", "-1", "--format=%aI", rev)
}

// Export writes the tree of rev into dir without touching the working tree
// or the index, and returns its files as slash-separated relative paths.
// Usa un indice temporal para no tocar el arbol de trabajo.
func (r Repo) Export(rev, dir string) ([]string, error) {
	index, err := os.CreateTemp("", "gitreflekt-index-*")
	if err != nil {
		return nil, err
	}
	indexPath := index.Name()
	index.Close()
	os.Remove(indexPath) // git refuses an empty index file
	defer os.Remove(indexPath)

	env := []string{"GIT_INDEX_FILE=" + indexPath}
	if _, err := Run(r.Dir, env, "read-tree", rev); err != nil {
		return nil, err
	}
	prefix := filepath.ToSlash(filepath.Clean(dir)) + "/"
	// Export the committed line endings, whatever core.autocrlf says here.
	// Se conservan los saltos de linea del commit.
	if _, err := Run(r.Dir, env, "-c", "core.autocrlf=false", "-c", "core.eol=lf", "checkout-index", "-a", "-f", "--prefix="+prefix); err != nil {
		return nil, err
	}
	out, err := Run(r.Dir, env, "ls-files", "-z")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, f := range strings.Split(out, "\x00") {
		if f != "" {
			files = append(files, f)
		}
	}
	return files, nil
}

// HasChanges reports whether pathspec has uncommitted changes.
func (r Repo) HasChanges(pathspec string) (bool, error) {
	out, err := r.run("status", "--porcelain", "--untracked-files=all", "--", pathspec)
	if err != nil {
		return false, err
	}
	return out != "", nil
}

// IsClean reports whether pathspec has no uncommitted or untracked files and
// nothing is staged anywhere in the repo. Ignored files do not count.
func (r Repo) IsClean(pathspec string) (bool, error) {
	changed, err := r.HasChanges(pathspec)
	if err != nil || changed {
		return false, err
	}
	staged, err := r.run("diff", "--cached", "--name-only")
	return staged == "", err
}

// Tracked returns the files under pathspec that are in the index, relative
// to the repo folder.
func (r Repo) Tracked(pathspec string) ([]string, error) {
	return r.list("ls-files", "-z", "--", pathspec)
}

// Untracked returns the files under pathspec that git would add.
func (r Repo) Untracked(pathspec string) ([]string, error) {
	return r.list("ls-files", "-z", "--others", "--exclude-standard", "--", pathspec)
}

func (r Repo) list(args ...string) ([]string, error) {
	out, err := r.run(args...)
	if err != nil {
		return nil, err
	}
	return strings.FieldsFunc(out, func(c rune) bool { return c == 0 }), nil
}

// Restore puts the files of pathspec back as they are in HEAD. Untracked
// files are left alone.
func (r Repo) Restore(pathspec string) error {
	if _, err := r.run("reset", "-q", "--", pathspec); err != nil {
		return err
	}
	tracked, err := r.Tracked(pathspec)
	if err != nil || len(tracked) == 0 {
		return err
	}
	_, err = r.run("checkout", "-q", "HEAD", "--", pathspec)
	return err
}

// CommitAll stages pathspec and commits it. Hooks in the repo see EnvSync.
// A non-empty authorDate keeps the date of the source commit.
func (r Repo) CommitAll(pathspec, message, authorDate string) error {
	env := []string{EnvSync + "=1"}
	if authorDate != "" {
		env = append(env, "GIT_AUTHOR_DATE="+authorDate)
	}
	if _, err := Run(r.Dir, env, "add", "-A", "--", pathspec); err != nil {
		return err
	}
	_, err := Run(r.Dir, env, "commit", "-m", message)
	return err
}

// Push pushes branch to remote.
func (r Repo) Push(remote, branch string) error {
	_, err := Run(r.Dir, []string{EnvSync + "=1"}, "push", remote, branch)
	return err
}

// WithTrailer appends the sync trailer pointing to the source commit.
func WithTrailer(message, sourceHash string) string {
	return strings.TrimSpace(message) + "\n\n" + SyncTrailer + ": " + sourceHash
}

// IsSyncCommit reports whether message was produced by GitReflekt.
func IsSyncCommit(message string) bool {
	for _, line := range strings.Split(message, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), SyncTrailer+":") {
			return true
		}
	}
	return false
}

// SetGlobal sets a key in the global git config.
func SetGlobal(key, value string) error {
	_, err := Run("", nil, "config", "--global", key, value)
	return err
}

// GetGlobal reads a key from the global git config; missing keys return "".
func GetGlobal(key string) string {
	out, err := Run("", nil, "config", "--global", "--get", key)
	if err != nil {
		return ""
	}
	return out
}
