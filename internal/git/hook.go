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
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

const (
	blockStart = "# >>> gitreflekt"
	blockEnd   = "# <<< gitreflekt"
)

// Hooks GitReflekt manages in the source repo. post-commit syncs every new
// commit; pre-push catches whatever was not synced (manual or declined
// syncs, tools that skip hooks) right before a push.
// pre-push sincroniza lo pendiente justo antes de un push.
var hookNames = []string{"post-commit", "pre-push"}

var validID = regexp.MustCompile(`^[A-Za-z0-9._-]+$`)

// HookPath returns the path of the named hook, honoring core.hooksPath.
func (r Repo) HookPath(name string) (string, error) {
	p, err := r.run("rev-parse", "--git-path", "hooks/"+name)
	if err != nil {
		return "", err
	}
	if !filepath.IsAbs(p) {
		p = filepath.Join(r.Dir, p)
	}
	return p, nil
}

// hookLine is the line a hook runs for mirror id. A failed sync must never
// abort a push, so pre-push always exits 0.
func hookLine(name, id string) string {
	line := fmt.Sprintf(`[ "$%s" = "1" ] || gitreflekt sync --repo '%s' --hook`, EnvSync, id)
	if name == "pre-push" {
		line += " || true"
	}
	return line
}

// InstallHook adds a sync line for mirror id to every managed hook,
// keeping any existing hook content.
func (r Repo) InstallHook(id string) error {
	if !validID.MatchString(id) {
		return i18n.Errorf("err.invalidMirrorID", id)
	}
	for _, name := range hookNames {
		if err := r.installHook(name, id); err != nil {
			return i18n.Errorf("err.hook", name, err)
		}
	}
	return nil
}

func (r Repo) installHook(name, id string) error {
	path, err := r.HookPath(name)
	if err != nil {
		return err
	}
	content, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	before, lines, after := splitBlock(string(content))
	line := hookLine(name, id)
	for _, l := range lines {
		if l == line {
			return nil
		}
	}
	lines = append(lines, line)
	if strings.TrimSpace(before) == "" {
		before = "#!/bin/sh\n"
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(joinBlock(before, lines, after)), 0o755)
}

// RemoveHook removes the lines for mirror id from every managed hook. When
// nothing else is left in a hook, the file is renamed with a "-deleted"
// suffix instead of removed.
// Si el hook queda vacio se renombra, nunca se borra.
func (r Repo) RemoveHook(id string) error {
	for _, name := range hookNames {
		if err := r.removeHook(name, id); err != nil {
			return i18n.Errorf("err.hook", name, err)
		}
	}
	return nil
}

func (r Repo) removeHook(name, id string) error {
	path, err := r.HookPath(name)
	if err != nil {
		return err
	}
	content, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	before, lines, after := splitBlock(string(content))
	line := hookLine(name, id)
	kept := lines[:0]
	for _, l := range lines {
		if l != line {
			kept = append(kept, l)
		}
	}
	if len(kept) == 0 && strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(before), "#!/bin/sh")) == "" && strings.TrimSpace(after) == "" {
		_, err := RenameDeleted(path)
		return err
	}
	return os.WriteFile(path, []byte(joinBlock(before, kept, after)), 0o755)
}

// splitBlock separates the GitReflekt block from the rest of the hook.
func splitBlock(content string) (before string, lines []string, after string) {
	start := strings.Index(content, blockStart)
	end := strings.Index(content, blockEnd)
	if start < 0 || end < start {
		return content, nil, ""
	}
	for _, l := range strings.Split(content[start+len(blockStart):end], "\n") {
		if l = strings.TrimSpace(l); l != "" {
			lines = append(lines, l)
		}
	}
	return content[:start], lines, strings.TrimPrefix(content[end+len(blockEnd):], "\n")
}

func joinBlock(before string, lines []string, after string) string {
	if len(lines) == 0 {
		return strings.TrimRight(before, "\n") + "\n" + after
	}
	var b strings.Builder
	b.WriteString(strings.TrimRight(before, "\n") + "\n")
	b.WriteString(blockStart + "\n")
	for _, l := range lines {
		b.WriteString(l + "\n")
	}
	b.WriteString(blockEnd + "\n")
	b.WriteString(after)
	return b.String()
}

// RenameDeleted renames path to path+"-deleted", adding a numeric suffix
// when that name is taken. It returns the new path.
func RenameDeleted(path string) (string, error) {
	target := path + "-deleted"
	for i := 2; ; i++ {
		if _, err := os.Lstat(target); errors.Is(err, os.ErrNotExist) {
			break
		}
		target = fmt.Sprintf("%s-deleted-%d", path, i)
	}
	if err := os.Rename(path, target); err != nil {
		return "", err
	}
	return target, nil
}

// LatestDeleted returns the last name RenameDeleted gave to path, or "".
func LatestDeleted(path string) string {
	last := ""
	next := path + "-deleted"
	for i := 2; ; i++ {
		if _, err := os.Lstat(next); err != nil {
			return last
		}
		last = next
		next = fmt.Sprintf("%s-deleted-%d", path, i)
	}
}
