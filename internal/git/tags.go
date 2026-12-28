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

package git

import (
	"strings"
)

// Tag is a tag that points to a commit.
type Tag struct {
	Name      string
	Commit    string
	Annotated bool
}

// Tags lists the tags that point to commits, directly or not.
func (r Repo) Tags() ([]Tag, error) {
	out, err := r.run("for-each-ref", "--format=%(objecttype) %(refname:strip=2)", "refs/tags")
	if err != nil {
		return nil, err
	}
	var tags []Tag
	for _, line := range strings.Split(out, "\n") {
		kind, name, ok := strings.Cut(line, " ")
		if !ok {
			continue
		}
		if commit, ok := r.TagCommit(name); ok {
			tags = append(tags, Tag{Name: name, Commit: commit, Annotated: kind == "tag"})
		}
	}
	return tags, nil
}

// TagCommit returns the commit name points to, if the tag exists.
func (r Repo) TagCommit(name string) (string, bool) {
	commit, err := r.run("rev-parse", "-q", "--verify", "refs/tags/"+name+"^{commit}")
	return commit, err == nil
}

// CopyTag creates name on commit, with the message and date of tag t of src.
// Annotated tags are signed when the identity of r signs its commits.
// Las etiquetas anotadas se firman si la identidad del destino firma.
func (r Repo) CopyTag(src Repo, t Tag, name, commit string) error {
	if !t.Annotated {
		_, err := r.run("tag", "--no-sign", name, commit)
		return err
	}
	message, err := src.run("for-each-ref", "--format=%(contents:subject)%0a%0a%(contents:body)", "refs/tags/"+t.Name)
	if err != nil {
		return err
	}
	date, err := src.run("for-each-ref", "--format=%(taggerdate:iso-strict)", "refs/tags/"+t.Name)
	if err != nil {
		return err
	}
	var env []string
	if date != "" {
		env = append(env, "GIT_COMMITTER_DATE="+date)
	}
	sign := "--no-sign"
	if r.configBool("tag.gpgsign") || r.configBool("commit.gpgsign") {
		sign = "--sign"
	}
	// Without the final line break the signature would not be recognized.
	message = strings.TrimSpace(message) + "\n"
	_, err = Run(r.Dir, env, "tag", "--annotate", sign, "--cleanup=verbatim", "-m", message, name, commit)
	return err
}

func (r Repo) configBool(key string) bool {
	out, err := r.run("config", "--type=bool", "--get", key)
	return err == nil && out == "true"
}

// PushTags pushes the named tags to remote.
func (r Repo) PushTags(remote string, names []string) error {
	args := []string{"push", remote}
	for _, name := range names {
		args = append(args, "refs/tags/"+name)
	}
	_, err := Run(r.Dir, []string{EnvSync + "=1"}, args...)
	return err
}

// Mirrored maps source commits to the commits of branch that replicate them.
func (r Repo) Mirrored(branch string) (map[string]string, error) {
	out, err := r.run("log", "--no-show-signature", "--grep=^"+SyncTrailer+":", "--format=%H%n%B%x00", "refs/heads/"+branch)
	if err != nil {
		return nil, err
	}
	mirrored := map[string]string{}
	for _, entry := range strings.Split(out, "\x00") {
		lines := strings.Split(strings.TrimSpace(entry), "\n")
		source, ok := strings.CutPrefix(lines[len(lines)-1], SyncTrailer+": ")
		if _, seen := mirrored[source]; ok && !seen { // newest first
			mirrored[source] = lines[0]
		}
	}
	return mirrored, nil
}

// FirstParents lists rev and its first-parent ancestors, newest first.
func (r Repo) FirstParents(rev string) ([]string, error) {
	out, err := r.run("rev-list", "--first-parent", rev)
	return strings.Fields(out), err
}

// ChangedFiles lists the files that differ between two commits.
func (r Repo) ChangedFiles(from, to string) ([]string, error) {
	return r.list("diff", "--name-only", "--no-renames", "-z", from, to)
}
