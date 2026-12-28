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
	Tags       int // target tags created
	TagsPushed bool
	// TagsSkipped are source tags without an equivalent target commit, or
	// whose name is already used in the target for another commit.
	TagsSkipped []string
	SourceHead  string
}

// Summary formats the outcome for humans, in the active language.
func (o Outcome) Summary(id string) string {
	if o.Skipped != "" {
		return i18n.T("sync.skipped", id, o.Skipped) + o.tagSummary()
	}
	extra := ""
	if o.Commits > 0 {
		extra += i18n.T("sync.committed", o.Commits)
	}
	if o.Pushed {
		extra += i18n.T("sync.pushed")
	}
	return i18n.T("sync.done", id, len(o.Copy.Copied), len(o.Copy.Deleted), o.Copy.Unchanged, extra) + o.tagSummary()
}

func (o Outcome) tagSummary() string {
	const limit = 5
	s := ""
	if o.Tags > 0 {
		s += i18n.T("sync.tags", o.Tags)
	}
	if o.TagsPushed {
		s += i18n.T("sync.tagsPushed")
	}
	if n := len(o.TagsSkipped); n > 0 {
		names := strings.Join(o.TagsSkipped[:min(n, limit)], ", ")
		if n > limit {
			names += ", ..."
		}
		s += i18n.T("sync.tagsSkipped", names)
	}
	return s
}

// Options changes how Run behaves.
type Options struct {
	Push bool
	// AllowDelete accepts that the first sync deletes target files.
	AllowDelete bool
}

// DeletionError stops a first sync that would delete files committed in the
// target. Nothing was changed; run again with AllowDelete to accept.
type DeletionError struct {
	ID    string
	Files []string
}

func (e *DeletionError) Error() string {
	return i18n.T("err.deletion", len(e.Files), e.ID)
}

// Preview lists the first files that would be deleted.
func (e *DeletionError) Preview() string {
	const limit = 8
	lines := e.Files
	if len(lines) > limit {
		lines = append(append([]string{}, lines[:limit]...), i18n.T("sync.more", len(e.Files)-limit))
	}
	return "  " + strings.Join(lines, "\n  ")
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
//
// The target must be clean, and a failed step is undone, so files the user
// has not committed there are never lost.
// El destino debe estar limpio y un paso fallido se deshace.
func Run(m *config.Mirror, opts Options) (Outcome, error) {
	out, err := syncBranch(m, opts)
	if err == nil && m.Tags {
		err = syncTags(m, opts.Push, &out)
	}
	return out, err
}

// HasWork reports whether Run would change anything, so hooks stay quiet
// when nothing is pending, for example on commits to other branches.
func HasWork(m *config.Mirror, push bool) (bool, error) {
	src := git.Repo{Dir: m.Source.Repo}
	if _, err := src.TopLevel(); err != nil {
		return false, i18n.Errorf("err.source", err)
	}
	head, ok := src.BranchHead(MirrorBranch)
	if !ok {
		return false, nil
	}
	if push && (m.PendingPush || len(m.PendingTags) > 0) {
		return true, nil
	}
	if head != m.LastSynced {
		steps, err := plan(src, m, head)
		if err != nil {
			return false, i18n.Errorf("err.source", err)
		}
		if len(steps) > 0 {
			return true, nil
		}
	}
	if !m.Tags {
		return false, nil
	}
	tags, _, err := planTags(m)
	return len(tags) > 0, err
}

func syncBranch(m *config.Mirror, opts Options) (Outcome, error) {
	var out Outcome
	src := git.Repo{Dir: m.Source.Repo}
	dst := git.Repo{Dir: m.Target.Repo}

	// Any branch may be checked out: commits are read from history.
	// Puede haber otra rama activa: los commits se leen del historial.
	if _, err := src.TopLevel(); err != nil {
		return out, i18n.Errorf("err.source", err)
	}
	head, ok := src.BranchHead(MirrorBranch)
	if !ok {
		out.Skipped = i18n.T("sync.noBranch", MirrorBranch)
		return out, nil
	}
	out.SourceHead = head
	if out.SourceHead == m.LastSynced {
		if opts.Push && m.PendingPush {
			err := pushTarget(dst, m, &out)
			return out, err
		}
		out.Skipped = i18n.T("sync.upToDate")
		return out, nil
	}
	steps, err := plan(src, m, out.SourceHead)
	if err != nil {
		return out, i18n.Errorf("err.source", err)
	}
	if len(steps) == 0 {
		out.Skipped = i18n.T("sync.onlyOwn")
		return out, nil
	}
	if dstBranch, err := dst.CurrentBranch(); err != nil {
		return out, i18n.Errorf("err.target", err)
	} else if dstBranch != MirrorBranch {
		return out, i18n.Errorf("err.targetBranch", dstBranch, MirrorBranch)
	}
	targetDir, err := subdir(m.Target.Repo, m.Target.Subdir)
	if err != nil {
		return out, err
	}
	pathspec := filepath.ToSlash(filepath.Clean(m.Target.Subdir)) // "" becomes "."
	if clean, err := dst.IsClean(pathspec); err != nil {
		return out, i18n.Errorf("err.target", err)
	} else if !clean {
		return out, i18n.Errorf("err.targetDirty", targetDir)
	}

	firstSync := m.LastSynced == ""
	for _, s := range steps {
		t := target{repo: dst, dir: targetDir, pathspec: pathspec}
		res, committed, err := t.replay(src, s, m, firstSync && !opts.AllowDelete)
		if err != nil {
			return out, err
		}
		out.Copy.Copied = append(out.Copy.Copied, res.Copied...)
		out.Copy.Deleted = append(out.Copy.Deleted, res.Deleted...)
		out.Copy.Unchanged = res.Unchanged
		if committed {
			out.Commits++
			m.PendingPush = m.PendingPush || opts.Push
		}
		m.LastSynced = s.rev
	}
	// Anything skipped as a GitReflekt commit is also synced now.
	m.LastSynced = out.SourceHead

	if opts.Push && (out.Commits > 0 || firstSync || m.PendingPush) {
		m.PendingPush = true
		err = pushTarget(dst, m, &out)
	}
	return out, err
}

// pushTarget pushes the mirror branch. On failure m stays marked, so the
// next sync tries again even without new commits.
// Si falla, la siguiente sincronizacion lo reintenta.
func pushTarget(dst git.Repo, m *config.Mirror, out *Outcome) error {
	if err := dst.Push("origin", MirrorBranch); err != nil {
		return i18n.Errorf("err.target", err)
	}
	m.PendingPush, out.Pushed = false, true
	return nil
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

// target is the folder of the target repo that receives the mirror.
type target struct {
	repo     git.Repo
	dir      string
	pathspec string
}

// replay copies the tree of s into the target and commits it. Any failure
// after the copy starts puts the target back as it was.
func (t target) replay(src git.Repo, s step, m *config.Mirror, checkDeletes bool) (res Result, committed bool, err error) {
	tmp, err := os.MkdirTemp("", "gitreflekt-export-*")
	if err != nil {
		return res, false, err
	}
	defer os.RemoveAll(tmp)
	files, err := src.Export(s.rev, tmp)
	if err != nil {
		return res, false, i18n.Errorf("err.source", err)
	}
	date, err := src.AuthorDate(s.rev)
	if err != nil {
		return res, false, i18n.Errorf("err.source", err)
	}
	tracked, err := t.tracked()
	if err != nil {
		return res, false, i18n.Errorf("err.target", err)
	}
	if checkDeletes {
		if gone := obsolete(files, tracked, m.Exclude); len(gone) > 0 {
			return res, false, &DeletionError{ID: m.ID, Files: gone}
		}
	}

	res, err = Copy(tmp, t.dir, files, tracked, m.Exclude)
	if err == nil {
		committed, err = t.commit(s, res, date)
	}
	if err != nil {
		if undoErr := t.undo(res, tracked); undoErr != nil {
			err = errors.Join(err, i18n.Errorf("err.undo", undoErr))
		}
		return res, false, err
	}
	return res, committed, nil
}

func (t target) commit(s step, res Result, date string) (bool, error) {
	changed, err := t.repo.HasChanges(t.pathspec)
	if err != nil {
		return false, i18n.Errorf("err.target", err)
	}
	if !changed {
		return false, nil
	}
	// A new .gitignore may expose files that were ignored, such as a .env.
	// Un .gitignore nuevo puede dejar a la vista archivos antes ignorados.
	untracked, err := t.repo.Untracked(t.pathspec)
	if err != nil {
		return false, i18n.Errorf("err.target", err)
	}
	ours := newFileSet(res.Copied)
	for _, f := range t.relative(untracked) {
		if !ours.has(f) {
			return false, i18n.Errorf("err.exposed", f)
		}
	}
	if err := t.repo.CommitAll(t.pathspec, git.WithTrailer(s.message, s.rev), date); err != nil {
		return false, i18n.Errorf("err.target", err)
	}
	return true, nil
}

// undo reverts an uncommitted copy: committed files come back from HEAD and
// the new ones are removed.
func (t target) undo(res Result, tracked []string) error {
	err := t.repo.Restore(t.pathspec)
	known := newFileSet(tracked)
	for _, rel := range res.Copied {
		if known.has(rel) {
			continue
		}
		p := filepath.Join(t.dir, filepath.FromSlash(rel))
		if rmErr := os.Remove(p); rmErr != nil && !errors.Is(rmErr, os.ErrNotExist) {
			err = errors.Join(err, rmErr)
			continue
		}
		removeEmptyParents(t.repo.Dir, p)
	}
	return err
}

// tracked returns the committed files, relative to the target folder.
func (t target) tracked() ([]string, error) {
	files, err := t.repo.Tracked(t.pathspec)
	return t.relative(files), err
}

func (t target) relative(files []string) []string {
	if t.pathspec == "." {
		return files
	}
	out := make([]string, 0, len(files))
	for _, f := range files {
		if rel, ok := strings.CutPrefix(f, t.pathspec+"/"); ok {
			out = append(out, rel)
		}
	}
	return out
}

// subdir joins repo and sub, refusing paths that escape the repo.
func subdir(repo, sub string) (string, error) {
	if sub == "" {
		return repo, nil
	}
	if filepath.IsAbs(sub) {
		return "", i18n.Errorf("err.subdirAbs")
	}
	dir := filepath.Join(repo, sub)
	rel, err := filepath.Rel(repo, dir)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", i18n.Errorf("err.subdirOutside", sub)
	}
	return dir, nil
}
