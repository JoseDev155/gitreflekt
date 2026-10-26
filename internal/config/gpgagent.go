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
	"os"
	"path/filepath"
	"strings"
)

// GPG agent cache times, in seconds (8 h and 12 h).
const (
	DefaultCacheTTL = "28800"
	MaxCacheTTL     = "43200"
)

// GPGAgentConf returns the gpg-agent.conf path, honoring $GNUPGHOME.
func GPGAgentConf() (string, error) {
	if dir := os.Getenv("GNUPGHOME"); dir != "" {
		return filepath.Join(dir, "gpg-agent.conf"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".gnupg", "gpg-agent.conf"), nil
}

// EnsureGPGAgentCache sets the cache TTLs in gpg-agent.conf, keeping every
// other line. It reports whether the file changed.
func EnsureGPGAgentCache(path string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return false, err
	}
	want := map[string]string{"default-cache-ttl": DefaultCacheTTL, "max-cache-ttl": MaxCacheTTL}
	seen := map[string]bool{}
	var lines []string
	changed := false
	for _, line := range strings.Split(strings.TrimRight(string(data), "\n"), "\n") {
		fields := strings.Fields(line)
		if len(fields) > 0 {
			if val, ok := want[fields[0]]; ok {
				seen[fields[0]] = true
				next := fields[0] + " " + val
				changed = changed || line != next
				line = next
			}
		}
		lines = append(lines, line)
	}
	for _, key := range []string{"default-cache-ttl", "max-cache-ttl"} {
		if !seen[key] {
			lines = append(lines, key+" "+want[key])
			changed = true
		}
	}
	if !changed {
		return false, nil
	}
	content := strings.TrimLeft(strings.Join(lines, "\n"), "\n") + "\n"
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return false, err
	}
	return true, writeFileAtomic(path, []byte(content), 0o600)
}
