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

package sync

import (
	"slices"

	"github.com/JoseDev155/gitreflekt/internal/config"
	"github.com/JoseDev155/gitreflekt/internal/git"
	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

// newTag is a target tag to create on commit.
type newTag struct {
	source git.Tag
	name   string
	commit string
}

// planTags lists the target tags to create and the source tags that cannot
// be replicated.
func planTags(m *config.Mirror) (create []newTag, skipped []string, err error) {
	if m.LastSynced == "" {
		return nil, nil, nil // nothing mirrored yet
	}
	src := git.Repo{Dir: m.Source.Repo}
	dst := git.Repo{Dir: m.Target.Repo}
	tags, err := src.Tags()
	if err != nil {
		return nil, nil, i18n.Errorf("err.source", err)
	}
	if len(tags) == 0 {
		return nil, nil, nil
	}
	mirrored, err := dst.Mirrored(MirrorBranch)
	if err != nil {
		return nil, nil, i18n.Errorf("err.target", err)
	}
	for _, t := range tags {
		commit, err := equivalent(src, t.Commit, mirrored, m.Exclude)
		if err != nil {
			return nil, nil, i18n.Errorf("err.source", err)
		}
		name := targetTag(m, t.Name)
		existing, exists := dst.TagCommit(name)
		switch {
		case commit == "" || (exists && existing != commit):
			skipped = append(skipped, t.Name)
		case !exists:
			create = append(create, newTag{source: t, name: name, commit: commit})
		}
	}
	return create, skipped, nil
}

// syncTags replicates the source tags whose commit is already mirrored.
// Tags in the target are never moved or deleted.
// Nunca mueve ni borra etiquetas del destino.
func syncTags(m *config.Mirror, push bool, out *Outcome) error {
	src := git.Repo{Dir: m.Source.Repo}
	dst := git.Repo{Dir: m.Target.Repo}
	create, skipped, err := planTags(m)
	if err != nil {
		return err
	}
	out.TagsSkipped = skipped
	for _, t := range create {
		if err := dst.CopyTag(src, t.source, t.name, t.commit); err != nil {
			return i18n.Errorf("err.target", err)
		}
		out.Tags++
		if push {
			m.PendingTags = append(m.PendingTags, t.name)
		}
	}
	if !push {
		return nil
	}
	// The user may have deleted a tag that was waiting to be pushed.
	m.PendingTags = slices.DeleteFunc(m.PendingTags, func(name string) bool {
		_, ok := dst.TagCommit(name)
		return !ok
	})
	if len(m.PendingTags) == 0 {
		return nil
	}
	if err := dst.PushTags("origin", m.PendingTags); err != nil {
		return i18n.Errorf("err.target", err)
	}
	m.PendingTags = nil
	out.TagsPushed = true
	return nil
}

// targetTag names a tag in the target. A subfolder shares its repo with
// other projects, so the mirror id keeps their tags apart.
func targetTag(m *config.Mirror, name string) string {
	if m.Target.Subdir == "" {
		return name
	}
	return m.ID + "/" + name
}

// equivalent returns the target commit with the same mirrored files as the
// source commit rev, or "" when there is none. Commits that changed nothing
// to mirror have no target commit of their own, so the nearest mirrored
// ancestor is used if no mirrored file changed since.
func equivalent(src git.Repo, rev string, mirrored map[string]string, exclude []string) (string, error) {
	if commit, ok := mirrored[rev]; ok {
		return commit, nil
	}
	ancestors, err := src.FirstParents(rev)
	if err != nil {
		return "", err
	}
	patterns := append(append([]string{}, AlwaysExcluded...), exclude...)
	for _, a := range ancestors {
		commit, ok := mirrored[a]
		if !ok {
			continue
		}
		files, err := src.ChangedFiles(a, rev)
		if err != nil {
			return "", err
		}
		for _, f := range files {
			if !Excluded(f, patterns) {
				return "", nil
			}
		}
		return commit, nil
	}
	return "", nil
}
