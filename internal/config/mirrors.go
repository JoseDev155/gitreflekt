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

	"github.com/JoseDev155/gitreflekt/internal/git"
	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

// CreateMirror registers m and installs the post-commit hook in its source
// repo. sameIdentity reports that both profiles share name and email, in
// which case Git multi-remote push is a simpler alternative.
func CreateMirror(r *Registry, m Mirror) (added *Mirror, sameIdentity bool, err error) {
	if err := r.AddMirror(m); err != nil {
		return nil, false, err
	}
	added, _ = r.Mirror(m.ID)
	if err := (git.Repo{Dir: added.Source.Repo}).InstallHook(added.ID); err != nil {
		r.RemoveMirror(m.ID)
		return nil, false, err
	}
	src, _ := r.Profile(added.Source.Profile)
	dst, _ := r.Profile(added.Target.Profile)
	return added, src.Name == dst.Name && src.Email == dst.Email, nil
}

// DisableMirror removes the mirror's hook line and marks it deleted; the
// entry stays in mirrors.json so it can be restored.
func DisableMirror(r *Registry, id string) error {
	m, ok := r.Mirror(id)
	if !ok {
		return i18n.Errorf("err.mirrorNotFound", id)
	}
	if err := (git.Repo{Dir: m.Source.Repo}).RemoveHook(m.ID); err != nil && exists(m.Source.Repo) {
		return err
	}
	m.Deleted = true
	return nil
}

// PruneMirror drops a stale mirror from the registry for good. When its
// source repo still exists, its hook lines are removed too.
func PruneMirror(r *Registry, id string) error {
	m, ok := r.Mirror(id)
	if !ok {
		return i18n.Errorf("err.mirrorNotFound", id)
	}
	if exists(m.Source.Repo) {
		if err := (git.Repo{Dir: m.Source.Repo}).RemoveHook(id); err != nil {
			return err
		}
	}
	r.RemoveMirror(id)
	return nil
}

// RepairMirrors reinstalls the hooks of every active mirror and returns the
// repaired ids; a failing mirror does not stop the others.
func RepairMirrors(r *Registry) (repaired []string, err error) {
	var errs []error
	for _, m := range r.ActiveMirrors() {
		if err := (git.Repo{Dir: m.Source.Repo}).InstallHook(m.ID); err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", m.ID, err))
			continue
		}
		repaired = append(repaired, m.ID)
	}
	return repaired, errors.Join(errs...)
}
