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
	"os"
	"path/filepath"
)

// EnvHome overrides the base directory (useful for tests).
const EnvHome = "GITREFLEKT_HOME"

// Paths holds every location GitReflekt reads or writes under its base dir.
type Paths struct {
	Base     string
	Settings string
	Registry string
	Profiles string
}

// DefaultPaths resolves ~/.gitreflekt/ or $GITREFLEKT_HOME.
func DefaultPaths() (Paths, error) {
	base := os.Getenv(EnvHome)
	if base == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return Paths{}, err
		}
		base = filepath.Join(home, ".gitreflekt")
	}
	return PathsAt(base), nil
}

// PathsAt builds Paths rooted at base.
func PathsAt(base string) Paths {
	return Paths{
		Base:     base,
		Settings: filepath.Join(base, "config.toml"),
		Registry: filepath.Join(base, "mirrors.json"),
		Profiles: filepath.Join(base, "profiles"),
	}
}

// Ensure creates the base and profiles directories.
func (p Paths) Ensure() error {
	return os.MkdirAll(p.Profiles, 0o755)
}

// writeFileAtomic writes data to a temp file and renames it over path.
func writeFileAtomic(path string, data []byte, perm os.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), perm); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
