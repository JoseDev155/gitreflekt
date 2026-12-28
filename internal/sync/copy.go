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

// Package sync copies a source tree into a target folder natively in Go,
// replacing rsync --delete.
// Package sync reemplaza rsync con copia nativa en Go.
package sync

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
)

// AlwaysExcluded are never copied nor deleted.
var AlwaysExcluded = []string{".git/", "node_modules/"}

// Result counts what a Copy changed.
type Result struct {
	Copied    []string
	Deleted   []string
	Kept      []string // untracked target files left alone
	Unchanged int
}

// Changed reports whether anything was written or removed.
func (r Result) Changed() bool {
	return len(r.Copied) > 0 || len(r.Deleted) > 0
}

// foldCase is true where file names usually ignore case.
var foldCase = runtime.GOOS == "windows" || runtime.GOOS == "darwin"

// fileSet is a set of slash-separated paths that follows the case rules of
// the file system.
type fileSet map[string]bool

func newFileSet(files []string) fileSet {
	s := make(fileSet, len(files))
	for _, f := range files {
		s.add(f)
	}
	return s
}

func (s fileSet) add(f string)      { s[foldName(f)] = true }
func (s fileSet) has(f string) bool { return s[foldName(f)] }

func foldName(f string) string {
	if foldCase {
		return strings.ToLower(f)
	}
	return f
}

// Copy makes dst mirror the listed files of src. files are slash-separated
// paths relative to src (as listed by git). tracked are the files git has
// committed in dst: only those are ever replaced or deleted, so everything
// Copy removes can be recovered from history.
// Solo se reemplaza o borra lo que git ya tiene guardado en el destino.
func Copy(src, dst string, files, tracked, exclude []string) (Result, error) {
	var res Result
	patterns := append(append([]string{}, AlwaysExcluded...), exclude...)
	known := newFileSet(tracked)

	sort.Strings(files)
	for _, rel := range files {
		if Excluded(rel, patterns) {
			continue
		}
		from := filepath.Join(src, filepath.FromSlash(rel))
		info, err := os.Lstat(from)
		if errors.Is(err, os.ErrNotExist) {
			continue // tracked but deleted in the working tree
		}
		if err != nil {
			return res, err
		}
		if info.IsDir() {
			continue // submodule placeholder
		}
		to := filepath.Join(dst, filepath.FromSlash(rel))
		same, err := sameFile(from, to, info)
		if err != nil {
			return res, err
		}
		if same {
			res.Unchanged++
			continue
		}
		if _, err := os.Lstat(to); err == nil && !known.has(rel) {
			res.Kept = append(res.Kept, rel) // the target's own ignored file
			continue
		}
		// Listed first so a failed copy can be undone too.
		res.Copied = append(res.Copied, rel)
		if err := copyEntry(from, to, info); err != nil {
			return res, err
		}
	}

	for _, rel := range obsolete(files, tracked, exclude) {
		p := filepath.Join(dst, filepath.FromSlash(rel))
		info, err := os.Lstat(p)
		if errors.Is(err, os.ErrNotExist) || (err == nil && info.IsDir()) {
			continue // already gone, or a submodule
		}
		if err != nil {
			return res, err
		}
		if err := os.Remove(p); err != nil {
			return res, err
		}
		res.Deleted = append(res.Deleted, rel)
		removeEmptyParents(dst, p)
	}
	return res, nil
}

// obsolete returns the tracked target files that the source does not have.
func obsolete(files, tracked, exclude []string) []string {
	patterns := append(append([]string{}, AlwaysExcluded...), exclude...)
	keep := make(fileSet, len(files))
	for _, f := range files {
		if !Excluded(f, patterns) {
			keep.add(f)
		}
	}
	var out []string
	for _, f := range tracked {
		if !keep.has(f) && !Excluded(f, patterns) {
			out = append(out, f)
		}
	}
	return out
}

// removeEmptyParents removes the folders of p that became empty, below root.
func removeEmptyParents(root, p string) {
	root = filepath.Clean(root)
	for dir := filepath.Dir(p); dir != root && strings.HasPrefix(dir, root); dir = filepath.Dir(dir) {
		if os.Remove(dir) != nil { // fails when not empty
			return
		}
	}
}

// Excluded reports whether rel matches any pattern. A pattern ending in "/"
// matches a folder and everything below it; other patterns are globs
// matched against the full path and against each path element.
func Excluded(rel string, patterns []string) bool {
	parts := strings.Split(strings.TrimSuffix(rel, "/"), "/")
	for _, pat := range patterns {
		pat = strings.TrimPrefix(filepath.ToSlash(pat), "/")
		if dir, ok := strings.CutSuffix(pat, "/"); ok {
			// Match any folder element; the last element only if rel is a folder.
			n := len(parts) - 1
			if strings.HasSuffix(rel, "/") {
				n = len(parts)
			}
			for i := 0; i < n; i++ {
				if match(dir, parts[i]) || match(dir, strings.Join(parts[:i+1], "/")) {
					return true
				}
			}
			continue
		}
		if match(pat, strings.TrimSuffix(rel, "/")) {
			return true
		}
		for _, part := range parts {
			if match(pat, part) {
				return true
			}
		}
	}
	return false
}

func match(pattern, name string) bool {
	ok, err := path.Match(pattern, name)
	return err == nil && ok
}

// sameFile compares type, mode, size and content.
func sameFile(from, to string, info fs.FileInfo) (bool, error) {
	dinfo, err := os.Lstat(to)
	if errors.Is(err, os.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if info.Mode().Type() != dinfo.Mode().Type() {
		return false, nil
	}
	if info.Mode()&os.ModeSymlink != 0 {
		a, err1 := os.Readlink(from)
		b, err2 := os.Readlink(to)
		return err1 == nil && err2 == nil && a == b, nil
	}
	if info.Size() != dinfo.Size() || info.Mode().Perm() != dinfo.Mode().Perm() {
		return false, nil
	}
	return sameContent(from, to)
}

func sameContent(a, b string) (bool, error) {
	fa, err := os.Open(a)
	if err != nil {
		return false, err
	}
	defer fa.Close()
	fb, err := os.Open(b)
	if err != nil {
		return false, err
	}
	defer fb.Close()
	bufA, bufB := make([]byte, 32*1024), make([]byte, 32*1024)
	for {
		na, errA := io.ReadFull(fa, bufA)
		nb, errB := io.ReadFull(fb, bufB)
		if na != nb || !bytes.Equal(bufA[:na], bufB[:nb]) {
			return false, nil
		}
		doneA := errors.Is(errA, io.EOF) || errors.Is(errA, io.ErrUnexpectedEOF)
		doneB := errors.Is(errB, io.EOF) || errors.Is(errB, io.ErrUnexpectedEOF)
		if errA != nil && !doneA {
			return false, errA
		}
		if errB != nil && !doneB {
			return false, errB
		}
		if doneA || doneB {
			return doneA && doneB, nil
		}
	}
}

func copyEntry(from, to string, info fs.FileInfo) error {
	if err := os.MkdirAll(filepath.Dir(to), 0o755); err != nil {
		return err
	}
	// Replace whatever is there (a file, a link or an empty folder).
	if err := os.Remove(to); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if info.Mode()&os.ModeSymlink != 0 {
		target, err := os.Readlink(from)
		if err != nil {
			return err
		}
		return os.Symlink(target, to)
	}
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	if err := out.Close(); err != nil {
		return err
	}
	return os.Chmod(to, info.Mode().Perm())
}
