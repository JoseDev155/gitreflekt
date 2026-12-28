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
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

// SyncMode decides what the post-commit hook does.
type SyncMode string

const (
	SyncAuto   SyncMode = "auto"
	SyncAsk    SyncMode = "ask"
	SyncManual SyncMode = "manual"
)

// Valid reports whether m is a known mode.
func (m SyncMode) Valid() bool {
	return m == SyncAuto || m == SyncAsk || m == SyncManual
}

// Settings are the user preferences stored in config.toml.
type Settings struct {
	Language     string
	SyncMode     SyncMode
	ProjectsRoot string
}

// DefaultSettings returns English, ask mode and ~/Documents/Projects.
func DefaultSettings() Settings {
	root := ""
	if home, err := os.UserHomeDir(); err == nil {
		root = filepath.Join(home, "Documents", "Projects")
	}
	return Settings{Language: "en", SyncMode: SyncAsk, ProjectsRoot: root}
}

// LoadSettings reads config.toml; a missing file yields defaults.
// Only flat `key = "value"` lines are supported, which is all we write.
// Solo se admite un subconjunto plano de TOML para no depender de librerias.
func LoadSettings(p Paths) (Settings, error) {
	s := DefaultSettings()
	data, err := os.ReadFile(p.Settings)
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, err
	}
	sc := bufio.NewScanner(bytes.NewReader(data))
	for n := 1; sc.Scan(); n++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		key, raw, ok := strings.Cut(line, "=")
		if !ok {
			return s, i18n.Errorf("err.settingsLine", p.Settings, n)
		}
		val, err := strconv.Unquote(strings.TrimSpace(raw))
		if err != nil {
			return s, i18n.Errorf("err.settingsQuoted", p.Settings, n)
		}
		switch strings.TrimSpace(key) {
		case "language":
			s.Language = val
		case "sync_mode":
			s.SyncMode = SyncMode(val)
		case "projects_root":
			s.ProjectsRoot = val
		}
	}
	if err := sc.Err(); err != nil {
		return s, err
	}
	if !s.SyncMode.Valid() {
		return s, i18n.Errorf("err.settingsSyncMode", p.Settings, s.SyncMode)
	}
	return s, nil
}

// SaveSettings writes config.toml.
func SaveSettings(p Paths, s Settings) error {
	var b strings.Builder
	b.WriteString("# GitReflekt preferences\n")
	fmt.Fprintf(&b, "language = %q\n", s.Language)
	fmt.Fprintf(&b, "sync_mode = %q\n", s.SyncMode)
	fmt.Fprintf(&b, "projects_root = %q\n", s.ProjectsRoot)
	return writeFileAtomic(p.Settings, []byte(b.String()), 0o644)
}
