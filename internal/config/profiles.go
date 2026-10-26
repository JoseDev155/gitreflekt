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
	"strings"

	"github.com/JoseDev155/gitreflekt/internal/git"
)

// CreateProfile sets up a Single Mode profile: projects folder, profile
// gitconfig and includeIf in the global ~/.gitconfig. An existing profile
// gitconfig is adopted as is, never overwritten.
// Un gitconfig existente se reutiliza, nunca se sobrescribe.
func CreateProfile(p Paths, s Settings, r *Registry, in Profile) (*Profile, error) {
	if !validID(in.Label) {
		return nil, fmt.Errorf("invalid label %q: use letters, digits, '.', '_' or '-'", in.Label)
	}
	if _, ok := r.Profile(in.Label); ok {
		return nil, fmt.Errorf("profile %q already exists", in.Label)
	}
	if in.Name == "" || in.Email == "" {
		return nil, errors.New("name and email are required")
	}
	if err := validateEmail(in.Email); err != nil {
		return nil, err
	}
	if in.Default {
		for _, prof := range r.ActiveProfiles() {
			if prof.Default {
				return nil, fmt.Errorf("profile %q is already the default", prof.Label)
			}
		}
		return createDefault(r, in)
	}

	if in.ProjectsDir == "" {
		if s.ProjectsRoot == "" {
			return nil, errors.New("projects folder is required")
		}
		in.ProjectsDir = filepath.Join(s.ProjectsRoot, in.Label)
	}
	if in.GitConfig == "" {
		in.GitConfig = filepath.Join(p.Profiles, ".gitconfig-"+in.Label)
	}
	var err error
	if in.ProjectsDir, err = filepath.Abs(in.ProjectsDir); err != nil {
		return nil, err
	}
	if in.GitConfig, err = filepath.Abs(in.GitConfig); err != nil {
		return nil, err
	}

	if err := os.MkdirAll(in.ProjectsDir, 0o755); err != nil {
		return nil, err
	}
	if _, err := os.Stat(in.GitConfig); errors.Is(err, os.ErrNotExist) {
		if err := writeProfileConfig(in); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	}
	if err := AddInclude(in.Label, in.ProjectsDir, in.GitConfig); err != nil {
		return nil, err
	}
	r.Profiles = append(r.Profiles, in)
	return &r.Profiles[len(r.Profiles)-1], nil
}

// createDefault registers the identity of the global git config. When the
// file does not exist it is created from the template; an existing file is
// never overwritten, only its identity keys are set.
// Un gitconfig existente no se sobrescribe: solo se ajustan las claves de identidad.
func createDefault(r *Registry, in Profile) (*Profile, error) {
	file, err := GlobalConfigPath()
	if err != nil {
		return nil, err
	}
	in.GitConfig = file
	if _, err := os.Stat(file); errors.Is(err, os.ErrNotExist) {
		if err := writeFileAtomic(file, []byte(defaultTemplate(in)), 0o644); err != nil {
			return nil, err
		}
	} else if err != nil {
		return nil, err
	} else {
		settings := [][2]string{{"user.name", in.Name}, {"user.email", in.Email}}
		if in.SigningKey != "" {
			settings = append(settings, [2]string{"user.signingkey", in.SigningKey}, [2]string{"commit.gpgsign", "true"})
		}
		for _, kv := range settings {
			if err := git.SetGlobal(kv[0], kv[1]); err != nil {
				return nil, err
			}
		}
	}
	if in.ProjectsDir != "" {
		if in.ProjectsDir, err = filepath.Abs(in.ProjectsDir); err != nil {
			return nil, err
		}
		if err := os.MkdirAll(in.ProjectsDir, 0o755); err != nil {
			return nil, err
		}
	}
	r.Profiles = append(r.Profiles, in)
	return &r.Profiles[len(r.Profiles)-1], nil
}

// validateEmail rejects values that cannot be an email, such as a missing '@'
// (git would happily commit with it and the host would not link the author).
func validateEmail(email string) error {
	local, domain, ok := strings.Cut(email, "@")
	if !ok || local == "" || !strings.Contains(domain, ".") || strings.ContainsAny(email, " \t<>") {
		return fmt.Errorf("invalid email %q", email)
	}
	return nil
}

// UpdateProfile changes the identity of a profile in place, editing only
// the affected keys of its gitconfig (adopted files keep everything else).
// Solo se editan las claves afectadas del gitconfig.
func UpdateProfile(r *Registry, label string, changes Profile) error {
	prof, ok := r.Profile(label)
	if !ok {
		return fmt.Errorf("profile %q not found", label)
	}
	if changes.Name == "" || changes.Email == "" {
		return errors.New("name and email are required")
	}
	if err := validateEmail(changes.Email); err != nil {
		return err
	}
	scope := []string{"--file", prof.GitConfig}
	if prof.Default {
		scope = []string{"--global"}
	}
	set := func(key, value string) error {
		_, err := git.Run("", nil, append(append([]string{"config"}, scope...), key, value)...)
		return err
	}
	unset := func(key string) error {
		_, err := git.Run("", nil, append(append([]string{"config"}, scope...), "--unset", key)...)
		// Exit code 5 means the key was not set.
		if err != nil && strings.Contains(err.Error(), "exit status 5") {
			return nil
		}
		return err
	}
	if err := set("user.name", changes.Name); err != nil {
		return err
	}
	if err := set("user.email", changes.Email); err != nil {
		return err
	}
	if changes.SigningKey != "" {
		if err := set("user.signingkey", changes.SigningKey); err != nil {
			return err
		}
		if err := set("commit.gpgsign", "true"); err != nil {
			return err
		}
	} else if prof.SigningKey != "" {
		if err := unset("user.signingkey"); err != nil {
			return err
		}
		if err := unset("commit.gpgsign"); err != nil {
			return err
		}
	}
	prof.Provider, prof.Name, prof.Email, prof.SigningKey = changes.Provider, changes.Name, changes.Email, changes.SigningKey
	return nil
}

// DeleteProfile renames the profile gitconfig with a "-deleted" suffix,
// removes its includeIf and disables the hooks of its mirrors. Nothing is
// removed from disk. Callers must warn first when IsMirror is true.
// The default profile only lives in the global ~/.gitconfig, which other
// profiles depend on, so it is just unregistered and the file is untouched.
// Nunca borra archivos ni carpetas: solo renombra (el perfil por defecto solo se desregistra).
func DeleteProfile(r *Registry, label string) (renamed []string, err error) {
	prof, ok := r.Profile(label)
	if !ok {
		return nil, fmt.Errorf("profile %q not found", label)
	}
	for i := range r.Mirrors {
		m := &r.Mirrors[i]
		if m.Deleted || (m.Source.Profile != label && m.Target.Profile != label) {
			continue
		}
		if err := (git.Repo{Dir: m.Source.Repo}).RemoveHook(m.ID); err != nil && exists(m.Source.Repo) {
			return renamed, fmt.Errorf("mirror %s: %w", m.ID, err)
		}
		m.Deleted = true
	}
	if prof.Default {
		prof.Deleted = true
		return nil, nil
	}
	if exists(prof.GitConfig) {
		to, err := git.RenameDeleted(prof.GitConfig)
		if err != nil {
			return renamed, err
		}
		renamed = append(renamed, to)
	}
	if err := RemoveInclude(prof.ProjectsDir); err != nil {
		return renamed, err
	}
	prof.Deleted = true
	return renamed, nil
}

func writeProfileConfig(prof Profile) error {
	var b strings.Builder
	b.WriteString("# Managed by GitReflekt\n[user]\n")
	fmt.Fprintf(&b, "\tname = %s\n", quote(prof.Name))
	fmt.Fprintf(&b, "\temail = %s\n", quote(prof.Email))
	if prof.SigningKey != "" {
		fmt.Fprintf(&b, "\tsigningkey = %s\n[commit]\n\tgpgsign = true\n[tag]\n\tgpgsign = true\n", quote(prof.SigningKey))
	} else {
		b.WriteString("\t# signingkey = <GPG key ID>\n")
	}
	return writeFileAtomic(prof.GitConfig, []byte(b.String()), 0o644)
}

// quote escapes a value for a git config file.
func quote(v string) string {
	v = strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\t", `\t`).Replace(v)
	return `"` + v + `"`
}
