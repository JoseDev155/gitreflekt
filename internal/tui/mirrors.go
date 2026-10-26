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

func (m *model) selectedMirror() (*config.Mirror, bool) {
	mirrors := m.registry.ActiveMirrors()
	if m.cursor >= len(mirrors) {
		return nil, false
	}
	return m.registry.Mirror(mirrors[m.cursor].ID)
}

func (m *model) mirrorsKey(key string) tea.Cmd {
	mir, ok := m.selectedMirror()
	switch key {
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
		choice("push", i18n.T("field.push"), yesNo(), i18n.T("yes"))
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
type syncDoneMsg struct {
	id  string
	out sync.Outcome
	err error
}

// syncExec runs a sync with the terminal released, so GPG can ask for the
// passphrase (pinentry) while the TUI is suspended.
// Se libera la terminal para que GPG pueda pedir la passphrase.
type syncExec struct {
	mirror *config.Mirror
	out    sync.Outcome
	stdout io.Writer
}

func (e *syncExec) Run() error {
	fmt.Fprintln(e.stdout, i18n.T("sync.running", e.mirror.ID))
	var err error
	e.out, err = sync.Run(e.mirror, e.mirror.Push)
	return err
}

func (e *syncExec) SetStdin(io.Reader)    {}
func (e *syncExec) SetStdout(w io.Writer) { e.stdout = w }
func (e *syncExec) SetStderr(io.Writer)   {}

func (m *model) startSync(mir *config.Mirror) tea.Cmd {
	m.busy = true
	e := &syncExec{mirror: mir, stdout: io.Discard}
	return tea.Exec(e, func(err error) tea.Msg {
		return syncDoneMsg{id: mir.ID, out: e.out, err: err}
	})
}

func (m *model) finishSync(done syncDoneMsg) tea.Cmd {
	m.busy = false
	// LastSynced may have advanced even on error, so always save.
	if err := m.save(); err != nil && done.err == nil {
		done.err = err
	}
	if done.err != nil {
		m.err = fmt.Errorf("%s: %w", done.id, done.err)
		return nil
	}
	m.notice = done.out.Summary(done.id)
	return nil
}

func (m *model) mirrorsView() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(i18n.T("mirrors.title")) + "\n")
	mirrors := m.registry.ActiveMirrors()
	if len(mirrors) == 0 {
		return b.String() + dimStyle.Render(i18n.T("mirrors.empty")) + "\n"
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
		fmt.Fprintf(w, "%s\t%s → %s\t%s\t%s\t%s\n", mir.ID, mir.Source.Profile, target, mir.CommitMode, mode, last)
	}
	w.Flush()
	lines := strings.Split(strings.TrimRight(rows.String(), "\n"), "\n")
	b.WriteString(menu(lines, m.cursor))
	return b.String()
}

func syncModes() []string {
	return []string{i18n.T("form.globalDefault"), string(config.SyncAuto), string(config.SyncAsk), string(config.SyncManual)}
}
