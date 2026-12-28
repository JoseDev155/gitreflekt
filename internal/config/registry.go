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
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

// CommitMode controls how source commits map to target commits.
type CommitMode string

const (
	CommitPerCommit CommitMode = "per-commit"
	CommitGrouped   CommitMode = "grouped"
)

// Profile is a Git identity managed by GitReflekt, mirror or not.
type Profile struct {
	Label       string `json:"label"`
	Provider    string `json:"provider,omitempty"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	SigningKey  string `json:"signing_key,omitempty"` // GPG key ID only / solo el ID
	GitConfig   string `json:"gitconfig"`
	ProjectsDir string `json:"projects_dir"`
	Default     bool   `json:"default,omitempty"`
	Deleted     bool   `json:"deleted,omitempty"`
	// DeletedConfig is where GitConfig was renamed to on deletion.
	DeletedConfig string `json:"deleted_gitconfig,omitempty"`
}

// Endpoint is one side of a mirror.
type Endpoint struct {
	Profile string `json:"profile"`
	Repo    string `json:"repo"`
	Subdir  string `json:"subdir,omitempty"`
}

// Mirror links a source repo to a target repo (optionally a subfolder).
type Mirror struct {
	ID         string     `json:"id"`
	Source     Endpoint   `json:"source"`
	Target     Endpoint   `json:"target"`
	CommitMode CommitMode `json:"commit_mode"`
	SyncMode   SyncMode   `json:"sync_mode,omitempty"` // empty = global default
	Exclude    []string   `json:"exclude,omitempty"`
	Push       bool       `json:"push"`
	LastSynced string     `json:"last_synced,omitempty"`
	// PendingPush is set while target commits still have to be pushed.
	PendingPush bool `json:"pending_push,omitempty"`
	// Tags replicates source tags; PendingTags still have to be pushed.
	Tags        bool     `json:"tags,omitempty"`
	PendingTags []string `json:"pending_tags,omitempty"`
	Deleted     bool     `json:"deleted,omitempty"`
}

// Registry is the content of mirrors.json.
type Registry struct {
	Profiles []Profile `json:"profiles"`
	Mirrors  []Mirror  `json:"mirrors"`
}

// LoadRegistry reads mirrors.json; a missing file yields an empty registry.
func LoadRegistry(p Paths) (*Registry, error) {
	r := &Registry{Profiles: []Profile{}, Mirrors: []Mirror{}}
	data, err := os.ReadFile(p.Registry)
	if errors.Is(err, os.ErrNotExist) {
		return r, nil
	}
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(data, r); err != nil {
		return nil, fmt.Errorf("%s: %w", p.Registry, err)
	}
	return r, nil
}

// Save writes mirrors.json atomically.
func (r *Registry) Save(p Paths) error {
	data, err := json.MarshalIndent(r, "", "  ")
	if err != nil {
		return err
	}
	return writeFileAtomic(p.Registry, append(data, '\n'), 0o644)
}

// Profile returns the active profile with label.
func (r *Registry) Profile(label string) (*Profile, bool) {
	for i := range r.Profiles {
		if r.Profiles[i].Label == label && !r.Profiles[i].Deleted {
			return &r.Profiles[i], true
		}
	}
	return nil, false
}

// Mirror returns the active mirror with id.
func (r *Registry) Mirror(id string) (*Mirror, bool) {
	for i := range r.Mirrors {
		if r.Mirrors[i].ID == id && !r.Mirrors[i].Deleted {
			return &r.Mirrors[i], true
		}
	}
	return nil, false
}

// ActiveProfiles returns profiles that are not deleted.
func (r *Registry) ActiveProfiles() []Profile {
	var out []Profile
	for _, p := range r.Profiles {
		if !p.Deleted {
			out = append(out, p)
		}
	}
	return out
}

// ActiveMirrors returns mirrors that are not deleted.
func (r *Registry) ActiveMirrors() []Mirror {
	var out []Mirror
	for _, m := range r.Mirrors {
		if !m.Deleted {
			out = append(out, m)
		}
	}
	return out
}

// MirrorsOf returns active mirrors where label is source or target.
func (r *Registry) MirrorsOf(label string) []Mirror {
	var out []Mirror
	for _, m := range r.ActiveMirrors() {
		if m.Source.Profile == label || m.Target.Profile == label {
			out = append(out, m)
		}
	}
	return out
}

// IsMirror reports whether the profile takes part in any active mirror.
func (r *Registry) IsMirror(label string) bool {
	return len(r.MirrorsOf(label)) > 0
}

// AddMirror validates and appends m.
func (r *Registry) AddMirror(m Mirror) error {
	if !validID(m.ID) {
		return i18n.Errorf("err.invalidMirrorID", m.ID)
	}
	if _, ok := r.Mirror(m.ID); ok {
		return i18n.Errorf("err.mirrorExists", m.ID)
	}
	for _, label := range []string{m.Source.Profile, m.Target.Profile} {
		if _, ok := r.Profile(label); !ok {
			return i18n.Errorf("err.profileNotFound", label)
		}
	}
	if m.CommitMode == "" {
		m.CommitMode = CommitPerCommit
	}
	if m.CommitMode != CommitPerCommit && m.CommitMode != CommitGrouped {
		return i18n.Errorf("err.commitMode", m.CommitMode)
	}
	if m.SyncMode != "" && !m.SyncMode.Valid() {
		return i18n.Errorf("err.syncMode", m.SyncMode)
	}
	src, err := filepath.Abs(m.Source.Repo)
	if err != nil {
		return err
	}
	dst, err := filepath.Abs(m.Target.Repo)
	if err != nil {
		return err
	}
	m.Source.Repo, m.Target.Repo = src, dst
	if filepath.Clean(filepath.Join(dst, m.Target.Subdir)) == src {
		return i18n.Errorf("err.sameFolder")
	}
	r.Mirrors = append(r.Mirrors, m)
	return nil
}

// Stale returns active mirrors whose source or target repo no longer exists.
func (r *Registry) Stale() []Mirror {
	var out []Mirror
	for _, m := range r.ActiveMirrors() {
		if !exists(m.Source.Repo) || !exists(m.Target.Repo) {
			out = append(out, m)
		}
	}
	return out
}

// RemoveMirror drops the active entry with id from the registry.
func (r *Registry) RemoveMirror(id string) bool {
	for i, m := range r.Mirrors {
		if m.ID == id && !m.Deleted {
			r.Mirrors = append(r.Mirrors[:i], r.Mirrors[i+1:]...)
			return true
		}
	}
	return false
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func validID(id string) bool {
	if id == "" {
		return false
	}
	for _, c := range id {
		ok := c == '.' || c == '_' || c == '-' ||
			(c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		if !ok {
			return false
		}
	}
	return true
}
