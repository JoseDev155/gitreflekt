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
	"path/filepath"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCopyMirrorsAndDeletes(t *testing.T) {
	src, dst := t.TempDir(), t.TempDir()
	write(t, filepath.Join(src, "a.txt"), "new")
	write(t, filepath.Join(src, "dir/b.txt"), "b")
	write(t, filepath.Join(src, "node_modules/x.js"), "x")
	write(t, filepath.Join(dst, "a.txt"), "old")
	write(t, filepath.Join(dst, "stale/old.txt"), "gone")
	write(t, filepath.Join(dst, ".git/HEAD"), "keep")
	write(t, filepath.Join(dst, "keep.log"), "excluded")

	write(t, filepath.Join(dst, "private.env"), "untracked")
	tracked := []string{"a.txt", "stale/old.txt", "keep.log"}
	files := []string{"a.txt", "dir/b.txt", "node_modules/x.js", "missing.txt"}
	res, err := Copy(src, dst, files, tracked, []string{"*.log"})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Copied) != 2 || len(res.Deleted) != 1 {
		t.Fatalf("copied %v deleted %v", res.Copied, res.Deleted)
	}
	if b, _ := os.ReadFile(filepath.Join(dst, "a.txt")); string(b) != "new" {
		t.Errorf("a.txt = %q", b)
	}
	for _, p := range []string{".git/HEAD", "keep.log", "private.env"} {
		if _, err := os.Stat(filepath.Join(dst, p)); err != nil {
			t.Errorf("%s should be kept: %v", p, err)
		}
	}
	for _, p := range []string{"stale", "node_modules"} {
		if _, err := os.Stat(filepath.Join(dst, p)); !os.IsNotExist(err) {
			t.Errorf("%s should not exist", p)
		}
	}

	res, err = Copy(src, dst, files, tracked, []string{"*.log"})
	if err != nil {
		t.Fatal(err)
	}
	if res.Changed() || res.Unchanged != 2 {
		t.Errorf("second run should be a no-op: %+v", res)
	}
}

func TestExcluded(t *testing.T) {
	cases := []struct {
		path string
		pats []string
		want bool
	}{
		{"node_modules/a/b.js", AlwaysExcluded, true},
		{"web/node_modules/a.js", AlwaysExcluded, true},
		{".git/", AlwaysExcluded, true},
		{"src/.gitignore", AlwaysExcluded, false},
		{"node_modules", AlwaysExcluded, false}, // a file, not a folder
		{"build/out.bin", []string{"build/"}, true},
		{"logs/a.log", []string{"*.log"}, true},
		{"docs/readme.md", []string{"docs/*.txt"}, false},
	}
	for _, c := range cases {
		if got := Excluded(c.path, c.pats); got != c.want {
			t.Errorf("Excluded(%q, %v) = %v, want %v", c.path, c.pats, got, c.want)
		}
	}
}
