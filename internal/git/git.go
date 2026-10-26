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
func (r Repo) CurrentBranch() (string, error) {
	return r.run("rev-parse", "--abbrev-ref", "HEAD")
}

// Head returns the full hash of HEAD.
func (r Repo) Head() (string, error) {
	return r.run("rev-parse", "HEAD")
}

// Message returns the full commit message of rev.
func (r Repo) Message(rev string) (string, error) {
	return r.run("log", "-1", "--format=%B", rev)
}

// Messages returns the messages of commits in (from, to], oldest first.
// An empty from means only to.
func (r Repo) Messages(from, to string) ([]string, error) {
	if from == "" {
		msg, err := r.Message(to)
		if err != nil {
			return nil, err
		}
		return []string{msg}, nil
	}
	out, err := r.run("log", "--reverse", "--format=%B%x00", from+".."+to)
	if err != nil {
		return nil, err
	}
	var msgs []string
	for _, m := range strings.Split(out, "\x00") {
		if m = strings.TrimSpace(m); m != "" {
			msgs = append(msgs, m)
		}
	}
	return msgs, nil
}

// Files lists tracked and untracked files not ignored by .gitignore,
// as slash-separated paths relative to the repo root.
func (r Repo) Files() ([]string, error) {
	out, err := r.run("ls-files", "-z", "--cached", "--others", "--exclude-standard")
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
	out, err := r.run("status", "--porcelain", "--", pathspec)
	if err != nil {
		return false, err
	}
	return out != "", nil
}

// CommitAll stages pathspec and commits it. Hooks in the repo see EnvSync.
func (r Repo) CommitAll(pathspec, message string) error {
	env := []string{EnvSync + "=1"}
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

// UnsetGlobalSection removes a whole section from the global git config.
// A missing section is not an error.
func UnsetGlobalSection(section string) error {
	_, err := Run("", nil, "config", "--global", "--remove-section", section)
	if err != nil && strings.Contains(err.Error(), "no such section") {
		return nil
	}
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
