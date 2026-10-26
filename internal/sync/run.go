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
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/JoseDev155/gitreflekt/internal/config"
	"github.com/JoseDev155/gitreflekt/internal/git"
	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

// MirrorBranch is the only branch replicated to the target.
const MirrorBranch = "main"

// Outcome describes what Run did.
type Outcome struct {
	Skipped    string // reason when nothing was done
	Copy       Result // accumulated over every replayed commit
	Commits    int    // target commits created
	Pushed     bool
	SourceHead string
}

// Summary formats the outcome for humans, in the active language.
func (o Outcome) Summary(id string) string {
	if o.Skipped != "" {
		return i18n.T("sync.skipped", id, o.Skipped)
	}
	extra := ""
	if o.Commits > 0 {
		extra += i18n.T("sync.committed", o.Commits)
	}
	if o.Pushed {
		extra += i18n.T("sync.pushed")
	}
	return i18n.T("sync.done", id, len(o.Copy.Copied), len(o.Copy.Deleted), o.Copy.Unchanged, extra)
}

// step is one target commit: the source tree to copy and its message.
type step struct {
	rev     string
	message string
}

// Run syncs mirror m. In per-commit mode every pending source commit on
// main is replayed as its own target commit, with its tree, message and
// author date; in grouped mode the HEAD tree is committed once with every
// pending message. Target commits are signed by the target identity.
// It advances m.LastSynced after each commit; the caller saves the registry.
// En modo per-commit cada commit de origen genera un commit en destino.
func Run(m *config.Mirror, push bool) (Outcome, error) {
	var out Outcome
	src := git.Repo{Dir: m.Source.Repo}
	dst := git.Repo{Dir: m.Target.Repo}

	branch, err := src.CurrentBranch()
	if err != nil {
		return out, fmt.Errorf("source: %w", err)
	}
	if branch != MirrorBranch {
		out.Skipped = fmt.Sprintf("source is on %q, only %q is mirrored", branch, MirrorBranch)
		return out, nil
	}
	if out.SourceHead, err = src.Head(); err != nil {
		return out, fmt.Errorf("source: %w", err)
	}
	if out.SourceHead == m.LastSynced {
		out.Skipped = "already up to date"
		return out, nil
	}
	steps, err := plan(src, m, out.SourceHead)
	if err != nil {
		return out, fmt.Errorf("source: %w", err)
	}
	if len(steps) == 0 {
		out.Skipped = "only GitReflekt commits are pending"
		return out, nil
	}
	if dstBranch, err := dst.CurrentBranch(); err != nil {
		return out, fmt.Errorf("target: %w", err)
	} else if dstBranch != MirrorBranch {
		return out, fmt.Errorf("target is on %q, switch it to %q first", dstBranch, MirrorBranch)
	}
	targetDir, err := subdir(m.Target.Repo, m.Target.Subdir)
	if err != nil {
		return out, err
	}
	pathspec := filepath.ToSlash(m.Target.Subdir)
	if pathspec == "" {
		pathspec = "."
	}

	firstSync := m.LastSynced == ""
	for _, s := range steps {
		res, err := replay(src, s.rev, targetDir, m.Exclude)
		out.Copy.Copied = append(out.Copy.Copied, res.Copied...)
		out.Copy.Deleted = append(out.Copy.Deleted, res.Deleted...)
		out.Copy.Unchanged = res.Unchanged
		if err != nil {
			return out, err
		}
		changed, err := dst.HasChanges(pathspec)
		if err != nil {
			return out, fmt.Errorf("target: %w", err)
		}
		if changed {
			date, err := src.AuthorDate(s.rev)
			if err != nil {
				return out, fmt.Errorf("source: %w", err)
			}
			if err := dst.CommitAll(pathspec, git.WithTrailer(s.message, s.rev), date); err != nil {
				return out, fmt.Errorf("target: %w", err)
			}
			out.Commits++
		}
		m.LastSynced = s.rev
	}
	// Anything skipped as a GitReflekt commit is also synced now.
	m.LastSynced = out.SourceHead

	if push && (out.Commits > 0 || firstSync) {
		if err := dst.Push("origin", MirrorBranch); err != nil {
			return out, fmt.Errorf("target: %w", err)
		}
		out.Pushed = true
	}
	return out, nil
}

// plan lists the target commits to create, skipping commits GitReflekt
// itself made (anti-loop).
// Anti-bucle: se omiten los commits creados por GitReflekt.
func plan(src git.Repo, m *config.Mirror, head string) ([]step, error) {
	revs, err := src.Pending(m.LastSynced, head)
	if err != nil {
		return nil, err
	}
	var steps []step
	for _, rev := range revs {
		msg, err := src.Message(rev)
		if err != nil {
			return nil, err
		}
		if !git.IsSyncCommit(msg) {
			steps = append(steps, step{rev: rev, message: msg})
		}
	}
	if m.CommitMode != config.CommitGrouped || len(steps) <= 1 {
		return steps, nil
	}
	msgs := make([]string, len(steps))
	for i, s := range steps {
		msgs[i] = strings.TrimSpace(s.message)
	}
	return []step{{rev: head, message: strings.Join(msgs, "\n\n")}}, nil
}

// replay exports rev to a temp folder and copies it into targetDir.
func replay(src git.Repo, rev, targetDir string, exclude []string) (Result, error) {
	tmp, err := os.MkdirTemp("", "gitreflekt-export-*")
	if err != nil {
		return Result{}, err
	}
	defer os.RemoveAll(tmp)
	files, err := src.Export(rev, tmp)
	if err != nil {
		return Result{}, fmt.Errorf("source: %w", err)
	}
	return Copy(tmp, targetDir, files, exclude)
}

// subdir joins repo and sub, refusing paths that escape the repo.
func subdir(repo, sub string) (string, error) {
	if sub == "" {
		return repo, nil
	}
	if filepath.IsAbs(sub) {
		return "", errors.New("target subdir must be relative to the target repo")
	}
	dir := filepath.Join(repo, sub)
	rel, err := filepath.Rel(repo, dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("target subdir %q is outside the target repo", sub)
	}
	return dir, nil
}
