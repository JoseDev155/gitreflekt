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

package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

const includeComment = "# GitReflekt profile: "

var includeHeader = regexp.MustCompile(`^\s*\[\s*includeIf\s+"gitdir(/i)?:([^"]*)"\s*\]\s*$`)

// GlobalConfigPath returns the file `git config --global` writes to.
func GlobalConfigPath() (string, error) {
	if p := os.Getenv("GIT_CONFIG_GLOBAL"); p != "" {
		return p, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	primary := filepath.Join(home, ".gitconfig")
	if _, err := os.Stat(primary); err == nil {
		return primary, nil
	}
	xdg := filepath.Join(home, ".config", "git", "config")
	if os.Getenv("XDG_CONFIG_HOME") != "" {
		xdg = filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "git", "config")
	}
	if _, err := os.Stat(xdg); err == nil {
		return xdg, nil
	}
	return primary, nil
}

// tildePath writes p with forward slashes and a leading ~/ when it is
// inside the user's home folder, so the entry survives a different home.
// Usa ~/ en vez de la ruta absoluta cuando esta dentro del home.
func tildePath(p string) string {
	p = filepath.Clean(p)
	if home, err := os.UserHomeDir(); err == nil {
		if rel, err := filepath.Rel(home, p); err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel) {
			if rel == "." {
				return "~"
			}
			return "~/" + filepath.ToSlash(rel)
		}
	}
	return filepath.ToSlash(p)
}

// sameDir compares two gitdir values after expanding ~ and cleaning.
func sameDir(a, b string) bool {
	norm := func(s string) string {
		s = strings.TrimSuffix(filepath.ToSlash(expandTilde(s)), "/")
		s = filepath.ToSlash(filepath.Clean(s))
		if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
			s = strings.ToLower(s)
		}
		return s
	}
	return norm(a) == norm(b)
}

func expandTilde(p string) string {
	if p == "~" || strings.HasPrefix(p, "~/") || strings.HasPrefix(p, `~\`) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, p[1:])
		}
	}
	return p
}

// AddInclude appends an [includeIf "gitdir:<dir>/"] block to the global git
// config, separated from the previous content by a blank line. An existing
// block for the same folder gets its path updated instead.
// Deja una linea en blanco antes del bloque y usa rutas con ~/.
func AddInclude(label, dir, path string) error {
	file, err := GlobalConfigPath()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(file)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	content := string(data)
	nl := "\n"
	if strings.Contains(content, "\r\n") {
		nl = "\r\n"
	}
	lines := splitLines(content)

	pathLine := "\tpath = " + tildePath(path)
	if start, end, ok := findInclude(lines, dir); ok {
		// Replace the body (keys after the header) with the new path.
		lines = append(lines[:start+1], append([]string{pathLine}, lines[end:]...)...)
		return writeGlobal(file, lines, nl)
	}

	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) > 0 {
		lines = append(lines, "")
	}
	lines = append(lines,
		includeComment+label,
		fmt.Sprintf(`[includeIf "gitdir:%s/"]`, tildePath(dir)),
		pathLine,
	)
	return writeGlobal(file, lines, nl)
}

// RemoveInclude deletes the includeIf block for dir (and its GitReflekt
// comment) from the global git config. A missing block is not an error.
func RemoveInclude(dir string) error {
	file, err := GlobalConfigPath()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(file)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	content := string(data)
	nl := "\n"
	if strings.Contains(content, "\r\n") {
		nl = "\r\n"
	}
	lines := splitLines(content)
	start, end, ok := findInclude(lines, dir)
	if !ok {
		return nil
	}
	if start > 0 && strings.HasPrefix(strings.TrimSpace(lines[start-1]), strings.TrimSpace(includeComment)) {
		start--
	}
	lines = append(lines[:start], lines[end:]...)
	// Do not leave a doubled blank line where the block was.
	if start > 0 && start < len(lines) && strings.TrimSpace(lines[start-1]) == "" && strings.TrimSpace(lines[start]) == "" {
		lines = append(lines[:start], lines[start+1:]...)
	}
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}
	return writeGlobal(file, lines, nl)
}

// IncludePath returns the path configured for dir's includeIf, if any.
func IncludePath(dir string) (string, bool) {
	file, err := GlobalConfigPath()
	if err != nil {
		return "", false
	}
	data, err := os.ReadFile(file)
	if err != nil {
		return "", false
	}
	lines := splitLines(string(data))
	start, end, ok := findInclude(lines, dir)
	if !ok {
		return "", false
	}
	for _, l := range lines[start+1 : end] {
		if k, v, found := strings.Cut(strings.TrimSpace(l), "="); found && strings.TrimSpace(k) == "path" {
			return strings.TrimSpace(v), true
		}
	}
	return "", false
}

// findInclude returns the header index and the index after the last body
// line of the includeIf block whose gitdir matches dir.
func findInclude(lines []string, dir string) (start, end int, ok bool) {
	for i, l := range lines {
		m := includeHeader.FindStringSubmatch(l)
		if m == nil || !sameDir(m[2], dir) {
			continue
		}
		end = i + 1
		for end < len(lines) && !strings.HasPrefix(strings.TrimSpace(lines[end]), "[") {
			end++
		}
		// Keep trailing blank lines and comments for the next block.
		for end > i+1 && (strings.TrimSpace(lines[end-1]) == "" || strings.HasPrefix(strings.TrimSpace(lines[end-1]), "#")) {
			end--
		}
		return i, end, true
	}
	return 0, 0, false
}

func splitLines(content string) []string {
	content = strings.ReplaceAll(content, "\r\n", "\n")
	content = strings.TrimSuffix(content, "\n")
	if content == "" {
		return nil
	}
	return strings.Split(content, "\n")
}

func writeGlobal(file string, lines []string, nl string) error {
	out := strings.Join(lines, nl)
	if out != "" {
		out += nl
	}
	return writeFileAtomic(file, []byte(out), 0o644)
}
