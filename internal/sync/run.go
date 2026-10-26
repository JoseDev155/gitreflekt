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
	"path/filepath"
	"strings"

	"github.com/JoseDev155/gitreflekt/internal/config"
	"github.com/JoseDev155/gitreflekt/internal/git"
)

// MirrorBranch is the only branch replicated to the target.
const MirrorBranch = "main"

// Outcome describes what Run did.
type Outcome struct {
	Skipped    string // reason when nothing was done
	Copy       Result
	Committed  bool
	Pushed     bool
	SourceHead string
}

// Run syncs mirror m: copies the source tree into the target, commits with
// the source message (signed by the target identity) and optionally pushes.
// It updates m.LastSynced; the caller saves the registry.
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
	headMsg, err := src.Message(out.SourceHead)
	if err != nil {
		return out, fmt.Errorf("source: %w", err)
	}
	// Anti-loop: never mirror a commit GitReflekt created.
	// Anti-bucle: no replicar commits creados por GitReflekt.
	if git.IsSyncCommit(headMsg) {
		out.Skipped = "source HEAD is a GitReflekt commit"
		return out, nil
	}
	if out.SourceHead == m.LastSynced {
		out.Skipped = "already up to date"
		return out, nil
	}
	if dstBranch, err := dst.CurrentBranch(); err != nil {
		return out, fmt.Errorf("target: %w", err)
	} else if dstBranch != MirrorBranch {
		return out, fmt.Errorf("target is on %q, switch it to %q first", dstBranch, MirrorBranch)
	}

	files, err := src.Files()
	if err != nil {
		return out, fmt.Errorf("source: %w", err)
	}
	targetDir, err := subdir(m.Target.Repo, m.Target.Subdir)
	if err != nil {
		return out, err
	}
	if out.Copy, err = Copy(m.Source.Repo, targetDir, files, m.Exclude); err != nil {
		return out, err
	}

	pathspec := filepath.ToSlash(m.Target.Subdir)
	if pathspec == "" {
		pathspec = "."
	}
	changed, err := dst.HasChanges(pathspec)
	if err != nil {
		return out, fmt.Errorf("target: %w", err)
	}
	if changed {
		msg, err := message(src, m, out.SourceHead, headMsg)
		if err != nil {
			return out, err
		}
		if err := dst.CommitAll(pathspec, git.WithTrailer(msg, out.SourceHead)); err != nil {
			return out, fmt.Errorf("target: %w", err)
		}
		out.Committed = true
	}
	if push && (changed || m.LastSynced == "") {
		if err := dst.Push("origin", MirrorBranch); err != nil {
			return out, fmt.Errorf("target: %w", err)
		}
		out.Pushed = true
	}
	m.LastSynced = out.SourceHead
	return out, nil
}

// message builds the target commit message from the source history.
func message(src git.Repo, m *config.Mirror, head, headMsg string) (string, error) {
	if m.CommitMode != config.CommitGrouped || m.LastSynced == "" {
		return headMsg, nil
	}
	msgs, err := src.Messages(m.LastSynced, head)
	if err != nil || len(msgs) == 0 {
		// History was rewritten; fall back to the last message.
		return headMsg, nil
	}
	return strings.Join(msgs, "\n\n"), nil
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
