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

	"github.com/JoseDev155/gitreflekt/internal/git"
	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

// DeletedProfiles returns the profiles that can be restored: the most
// recently deleted one per label, unless the label is in use again.
func (r *Registry) DeletedProfiles() []Profile {
	var out []Profile
	for i := range r.Profiles {
		label := r.Profiles[i].Label
		if _, active := r.Profile(label); active {
			continue
		}
		if last, ok := r.deletedProfile(label); ok && last == &r.Profiles[i] {
			out = append(out, *last)
		}
	}
	return out
}

// DeletedMirrors returns the mirrors that can be restored, with the same
// rules as DeletedProfiles.
func (r *Registry) DeletedMirrors() []Mirror {
	var out []Mirror
	for i := range r.Mirrors {
		id := r.Mirrors[i].ID
		if _, active := r.Mirror(id); active {
			continue
		}
		if last, ok := r.deletedMirror(id); ok && last == &r.Mirrors[i] {
			out = append(out, *last)
		}
	}
	return out
}

func (r *Registry) deletedProfile(label string) (*Profile, bool) {
	for i := len(r.Profiles) - 1; i >= 0; i-- {
		if p := &r.Profiles[i]; p.Deleted && p.Label == label {
			return p, true
		}
	}
	return nil, false
}

func (r *Registry) deletedMirror(id string) (*Mirror, bool) {
	for i := len(r.Mirrors) - 1; i >= 0; i-- {
		if m := &r.Mirrors[i]; m.Deleted && m.ID == id {
			return m, true
		}
	}
	return nil, false
}

// RestoreProfile undoes DeleteProfile: the gitconfig gets its name back and
// the includeIf is added again. Existing files and includeIf blocks are never
// replaced. Its mirrors stay disabled; see RestoreMirror.
// No sobrescribe archivos; los espejos se restauran aparte.
func RestoreProfile(r *Registry, label string) (*Profile, error) {
	if _, ok := r.Profile(label); ok {
		return nil, i18n.Errorf("err.profileExists", label)
	}
	prof, ok := r.deletedProfile(label)
	if !ok {
		return nil, i18n.Errorf("err.profileNotDeleted", label)
	}
	if prof.Default {
		for _, p := range r.ActiveProfiles() {
			if p.Default {
				return nil, i18n.Errorf("err.defaultExists", p.Label)
			}
		}
		prof.Deleted = false
		return prof, nil
	}
	if path, ok := IncludePath(prof.ProjectsDir); ok && !sameDir(path, prof.GitConfig) {
		return nil, i18n.Errorf("err.folderInUse", prof.ProjectsDir, path)
	}
	if err := os.MkdirAll(prof.ProjectsDir, 0o755); err != nil {
		return nil, err
	}

	renamed := prof.DeletedConfig
	if renamed == "" { // deleted by a version that did not record it
		renamed = git.LatestDeleted(prof.GitConfig)
	}
	undo := func() {}
	switch {
	case renamed != "" && exists(renamed):
		if exists(prof.GitConfig) {
			return nil, i18n.Errorf("err.configExists", prof.GitConfig)
		}
		if err := os.Rename(renamed, prof.GitConfig); err != nil {
			return nil, err
		}
		undo = func() { _ = os.Rename(prof.GitConfig, renamed) }
	case !exists(prof.GitConfig):
		if err := writeProfileConfig(*prof); err != nil {
			return nil, err
		}
	}
	if err := AddInclude(prof.Label, prof.ProjectsDir, prof.GitConfig); err != nil {
		undo()
		return nil, err
	}
	prof.Deleted, prof.DeletedConfig = false, ""
	return prof, nil
}

// RestoreMirror undoes DisableMirror. LastSynced is kept, so the next sync
// replays the commits made while the mirror was disabled.
func RestoreMirror(r *Registry, id string) (*Mirror, error) {
	if _, ok := r.Mirror(id); ok {
		return nil, i18n.Errorf("err.mirrorExists", id)
	}
	m, ok := r.deletedMirror(id)
	if !ok {
		return nil, i18n.Errorf("err.mirrorNotDeleted", id)
	}
	for _, label := range []string{m.Source.Profile, m.Target.Profile} {
		if _, ok := r.Profile(label); !ok {
			return nil, i18n.Errorf("err.mirrorNeedsProfile", label)
		}
	}
	if err := (git.Repo{Dir: m.Source.Repo}).InstallHook(id); err != nil {
		return nil, err
	}
	m.Deleted = false
	return m, nil
}

// DeletedMirrorsOf returns the ids of restorable mirrors that use label.
func (r *Registry) DeletedMirrorsOf(label string) []string {
	var ids []string
	for _, m := range r.DeletedMirrors() {
		if m.Source.Profile == label || m.Target.Profile == label {
			ids = append(ids, m.ID)
		}
	}
	return ids
}
