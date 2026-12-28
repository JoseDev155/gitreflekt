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

package tui

import (
	"errors"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/JoseDev155/gitreflekt/internal/config"
	"github.com/JoseDev155/gitreflekt/internal/i18n"
	"github.com/JoseDev155/gitreflekt/internal/sync"
)

// listedMirrors returns the mirrors on screen: active or removed ones.
func (m *model) listedMirrors() []config.Mirror {
	if m.trash {
		return m.registry.DeletedMirrors()
	}
	return m.registry.ActiveMirrors()
}

func (m *model) selectedMirror() (*config.Mirror, bool) {
	mirrors := m.registry.ActiveMirrors()
	if m.cursor >= len(mirrors) {
		return nil, false
	}
	return m.registry.Mirror(mirrors[m.cursor].ID)
}

func (m *model) mirrorsKey(key string) tea.Cmd {
	if m.trash {
		if removed := m.listedMirrors(); key == "enter" && m.cursor < len(removed) {
			m.restoreMirror(removed[m.cursor].ID)
		}
		return nil
	}
	mir, ok := m.selectedMirror()
	switch key {
	case "S":
		return m.syncAll()
	case "t":
		if ok {
			m.toggleTags(mir)
		}
	case "h":
		m.repairMirrors()
	case "p":
		m.askPrune(m.registry.Stale(), 0)
	case "u":
		m.trash, m.cursor = true, 0
	case "a":
		m.openMirrorForm("")
	case "s", "enter":
		if ok {
			return m.startSync(mir)
		}
	case "r", "d":
		if ok {
			m.askRemoveMirror(mir.ID)
		}
	}
	return nil
}

// openMirrorForm starts the "merge into Mirror Mode" form; source may
// preselect the source profile.
func (m *model) openMirrorForm(source string) {
	labels := make([]string, 0)
	for _, p := range m.registry.ActiveProfiles() {
		labels = append(labels, p.Label)
	}
	if len(labels) < 2 {
		m.err = errors.New(i18n.T("mirror.needProfiles"))
		return
	}
	target := labels[0]
	if target == source {
		target = labels[1]
	}
	if source == "" {
		source = labels[0]
		target = labels[1]
	}
	m.kind = formAddMirror
	m.form = newForm(i18n.T("form.addMirror")).
		text("id", i18n.T("field.id"), "", "my-app").
		choice("source", i18n.T("field.sourceProfile"), labels, source).
		text("sourceRepo", i18n.T("field.sourceRepo"), "", "~/Documents/Projects/<profile>/<repo>").
		choice("target", i18n.T("field.targetProfile"), labels, target).
		text("targetRepo", i18n.T("field.targetRepo"), "", "~/Documents/Projects/<profile>/<repo>").
		text("subdir", i18n.T("field.subdir"), "", "apps/my-app").
		choice("commit", i18n.T("field.commitMode"), []string{string(config.CommitPerCommit), string(config.CommitGrouped)}, string(config.CommitPerCommit)).
		choice("sync", i18n.T("field.syncMode"), syncModes(), i18n.T("form.globalDefault")).
		text("exclude", i18n.T("field.exclude"), "", "dist/, *.log").
		choice("push", i18n.T("field.push"), yesNo(), i18n.T("yes")).
		choice("tags", i18n.T("field.tags"), yesNo(), i18n.T("no"))
}

func (m *model) addMirror(v map[string]string) (string, error) {
	if v["sourceRepo"] == "" || v["targetRepo"] == "" {
		return "", errors.New(i18n.T("mirror.reposRequired"))
	}
	if v["source"] == v["target"] {
		return "", errors.New(i18n.T("mirror.sameProfile"))
	}
	mode := v["sync"]
	if mode == i18n.T("form.globalDefault") {
		mode = ""
	}
	var exclude []string
	for _, e := range strings.Split(v["exclude"], ",") {
		if e = strings.TrimSpace(e); e != "" {
			exclude = append(exclude, e)
		}
	}
	added, same, err := config.CreateMirror(m.registry, config.Mirror{
		ID:         v["id"],
		Source:     config.Endpoint{Profile: v["source"], Repo: expandHome(v["sourceRepo"])},
		Target:     config.Endpoint{Profile: v["target"], Repo: expandHome(v["targetRepo"]), Subdir: v["subdir"]},
		CommitMode: config.CommitMode(v["commit"]),
		SyncMode:   config.SyncMode(mode),
		Exclude:    exclude,
		Push:       v["push"] == i18n.T("yes"),
		Tags:       v["tags"] == i18n.T("yes"),
	})
	if err != nil {
		return "", err
	}
	if err := m.save(); err != nil {
		return "", err
	}
	notice := i18n.T("mirror.added", added.ID, added.Source.Repo)
	if same {
		notice += "\n" + i18n.T("mirror.sameIdentity")
	}
	return notice, nil
}

func (m *model) askRemoveMirror(id string) {
	m.confirm = &confirmation{text: i18n.T("mirror.askRemove", id), warn: true, action: func(m *model) (string, error) {
		if err := config.DisableMirror(m.registry, id); err != nil {
			return "", err
		}
		if err := m.save(); err != nil {
			return "", err
		}
		return i18n.T("mirror.removed", id), nil
	}}
}

// syncDoneMsg carries the result of a sync back to the UI.
func (m *model) restoreMirror(id string) {
	_, err := config.RestoreMirror(m.registry, id)
	if err == nil {
		err = m.save()
	}
	if err != nil {
		m.err = err
		return
	}
	m.goTo(screenMirrors)
	m.notice = i18n.T("mirror.restored", id)
}

func (m *model) toggleTags(mir *config.Mirror) {
	mir.Tags = !mir.Tags
	if m.err = m.save(); m.err != nil {
		mir.Tags = !mir.Tags
		return
	}
	m.notice = i18n.T("mirror.tagsOff", mir.ID)
	if mir.Tags {
		m.notice = i18n.T("mirror.tagsOn", mir.ID)
	}
}

func (m *model) repairMirrors() {
	if len(m.registry.ActiveMirrors()) == 0 {
		m.notice = i18n.T("mirrors.empty")
		return
	}
	repaired, err := config.RepairMirrors(m.registry)
	lines := make([]string, len(repaired))
	for i, id := range repaired {
		lines[i] = i18n.T("mirror.repaired", id)
	}
	m.notice, m.err = strings.Join(lines, "\n"), err
}

// askPrune asks about each stale mirror in turn: a folder may be missing
// only because its drive is not connected.
// Pregunta uno por uno: la carpeta puede faltar solo por un disco desconectado.
func (m *model) askPrune(stale []config.Mirror, removed int) {
	if len(stale) == 0 {
		m.notice = i18n.T("prune.none")
		return
	}
	mir, rest := stale[0], stale[1:]
	next := func(m *model, removed int) {
		if len(rest) == 0 {
			m.notice = i18n.T("prune.done", removed)
			return
		}
		m.askPrune(rest, removed)
	}
	m.confirm = &confirmation{
		text: i18n.T("prune.askTUI", mir.ID, mir.Source.Repo, mir.Target.Repo),
		warn: true,
		action: func(m *model) (string, error) {
			if err := config.PruneMirror(m.registry, mir.ID); err != nil {
				return "", err
			}
			if err := m.save(); err != nil {
				return "", err
			}
			next(m, removed+1)
			return m.notice, nil
		},
		decline: func(m *model) { next(m, removed) },
	}
}

type syncDoneMsg struct {
	pending   []*sync.DeletionError // first syncs waiting for approval
	summaries []string
	earlier   []string // results shown before an approval
	err       error
}

// syncExec runs one or more syncs while the terminal is released.
type syncExec struct {
	allowDelete bool
	earlier     []string
	pending     []*sync.DeletionError
	mirrors     []*config.Mirror
	summaries   []string
	stdout      io.Writer
}

// Run syncs every mirror; a failing one does not stop the others.
func (e *syncExec) Run() error {
	var errs []error
	for _, mir := range e.mirrors {
		fmt.Fprintln(e.stdout, i18n.T("sync.running", mir.ID))
		out, err := sync.Run(mir, sync.Options{Push: mir.Push, AllowDelete: e.allowDelete})
		var del *sync.DeletionError
		if errors.As(err, &del) {
			e.pending = append(e.pending, del)
			continue
		}
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", mir.ID, err))
			continue
		}
		e.summaries = append(e.summaries, out.Summary(mir.ID))
	}
	return errors.Join(errs...)
}

func (e *syncExec) SetStdin(io.Reader)    {}
func (e *syncExec) SetStdout(w io.Writer) { e.stdout = w }
func (e *syncExec) SetStderr(io.Writer)   {}

// startSync releases the terminal so GPG pinentry can prompt.
func (m *model) startSync(mirrors ...*config.Mirror) tea.Cmd {
	return m.runSync(&syncExec{mirrors: mirrors, stdout: io.Discard})
}

func (m *model) runSync(e *syncExec) tea.Cmd {
	m.busy = true
	return tea.Exec(e, func(err error) tea.Msg {
		return syncDoneMsg{summaries: e.summaries, pending: e.pending, earlier: e.earlier, err: err}
	})
}

func (m *model) syncAll() tea.Cmd {
	var mirrors []*config.Mirror
	for _, mir := range m.registry.ActiveMirrors() {
		if p, ok := m.registry.Mirror(mir.ID); ok {
			mirrors = append(mirrors, p)
		}
	}
	if len(mirrors) == 0 {
		m.notice = i18n.T("mirrors.empty")
		return nil
	}
	return m.startSync(mirrors...)
}

func (m *model) finishSync(done syncDoneMsg) tea.Cmd {
	m.busy = false
	m.notice = strings.Join(append(done.earlier, done.summaries...), "\n")
	// LastSynced may have advanced even on error, so always save.
	m.err = errors.Join(done.err, m.save())
	m.askDeletions(done.pending, nil)
	return nil
}

// askDeletions asks about each first sync that deletes target files, then
// runs the approved ones together.
func (m *model) askDeletions(pending []*sync.DeletionError, approved []*config.Mirror) {
	if len(pending) == 0 {
		if len(approved) > 0 {
			var earlier []string
			if m.notice != "" {
				earlier = []string{m.notice}
			}
			m.next = m.runSync(&syncExec{mirrors: approved, allowDelete: true, earlier: earlier, stdout: io.Discard})
		}
		return
	}
	del, rest := pending[0], pending[1:]
	notice, syncErr := m.notice, m.err // keep the results of the other mirrors
	m.confirm = &confirmation{
		text: i18n.T("sync.askDelete", del.ID, len(del.Files), del.Preview()),
		warn: true,
		action: func(m *model) (string, error) {
			if mir, ok := m.registry.Mirror(del.ID); ok {
				approved = append(approved, mir)
			}
			m.notice, m.err = notice, syncErr
			m.askDeletions(rest, approved)
			return notice, syncErr
		},
		decline: func(m *model) {
			m.notice, m.err = notice, syncErr
			m.askDeletions(rest, approved)
		},
	}
}

func (m *model) mirrorsView() string {
	var b strings.Builder
	title, empty := "mirrors.title", "mirrors.empty"
	if m.trash {
		title, empty = "mirrors.trashTitle", "trash.empty"
	}
	b.WriteString(titleStyle.Render(i18n.T(title)) + "\n")
	mirrors := m.listedMirrors()
	if len(mirrors) == 0 {
		return b.String() + dimStyle.Render(i18n.T(empty)) + "\n"
	}
	var rows strings.Builder
	w := tabwriter.NewWriter(&rows, 0, 4, 2, ' ', 0)
	for _, mir := range mirrors {
		target := mir.Target.Profile
		if mir.Target.Subdir != "" {
			target += ":" + mir.Target.Subdir
		}
		mode := string(mir.SyncMode)
		if mode == "" {
			mode = string(m.settings.SyncMode) + "*"
		}
		last := "-"
		if len(mir.LastSynced) >= 7 {
			last = mir.LastSynced[:7]
		}
		tags := ""
		if mir.Tags {
			tags = "tags"
		}
		fmt.Fprintf(w, "%s\t%s → %s\t%s\t%s\t%s\t%s\n", mir.ID, mir.Source.Profile, target, mir.CommitMode, mode, last, tags)
	}
	w.Flush()
	lines := strings.Split(strings.TrimRight(rows.String(), "\n"), "\n")
	b.WriteString(menu(lines, m.cursor))
	return b.String()
}

func syncModes() []string {
	return []string{i18n.T("form.globalDefault"), string(config.SyncAuto), string(config.SyncAsk), string(config.SyncManual)}
}
