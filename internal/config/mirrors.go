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
	"fmt"

	"github.com/JoseDev155/gitreflekt/internal/git"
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
		return fmt.Errorf("mirror %q not found", id)
	}
	if err := (git.Repo{Dir: m.Source.Repo}).RemoveHook(m.ID); err != nil && exists(m.Source.Repo) {
		return err
	}
	m.Deleted = true
	return nil
}
