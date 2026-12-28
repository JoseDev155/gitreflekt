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
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

// field is a text input, or a choice when options is set.
type field struct {
	key     string
	label   string
	input   textinput.Model
	options []string
	choice  int
	secret  bool
}

func (f field) value() string {
	if f.options != nil {
		return f.options[f.choice]
	}
	return strings.TrimSpace(f.input.Value())
}

// form is a vertical list of fields edited one at a time.
// Formulario simple: tab/flechas para moverse, izquierda/derecha para opciones.
type form struct {
	title  string
	fields []field
	focus  int
	err    string
}

// formResult tells the parent what happened after an update.
type formResult int

const (
	formEditing formResult = iota
	formSubmitted
	formCancelled
)

func newForm(title string) *form {
	return &form{title: title}
}

// text adds a text field; placeholder hints the default value.
func (f *form) text(key, label, value, placeholder string) *form {
	in := textinput.New()
	in.Prompt = ""
	in.Placeholder = placeholder
	in.CharLimit = 512
	in.Width = 50
	in.SetValue(value)
	f.fields = append(f.fields, field{key: key, label: label, input: in})
	return f.refocus()
}

// secret adds a masked text field (GPG key ID); ctrl+r reveals it.
func (f *form) secret(key, label, value string) *form {
	f.text(key, label, value, "")
	last := &f.fields[len(f.fields)-1]
	last.secret = true
	last.input.EchoMode = textinput.EchoPassword
	last.input.EchoCharacter = '*'
	return f
}

// choice adds a field cycled with left/right.
func (f *form) choice(key, label string, options []string, selected string) *form {
	fl := field{key: key, label: label, options: options}
	for i, o := range options {
		if o == selected {
			fl.choice = i
		}
	}
	f.fields = append(f.fields, fl)
	return f.refocus()
}

func (f *form) refocus() *form {
	for i := range f.fields {
		if f.fields[i].options != nil {
			continue
		}
		if i == f.focus {
			f.fields[i].input.Focus()
		} else {
			f.fields[i].input.Blur()
		}
	}
	return f
}

// values returns every field value by key.
func (f *form) values() map[string]string {
	out := make(map[string]string, len(f.fields))
	for _, fl := range f.fields {
		out[fl.key] = fl.value()
	}
	return out
}

func (f *form) update(msg tea.Msg) (formResult, tea.Cmd) {
	cur := &f.fields[f.focus]
	key, ok := msg.(tea.KeyMsg)
	if !ok {
		// Non-key messages (clipboard paste, cursor blink) belong to the input.
		if cur.options != nil {
			return formEditing, nil
		}
		var cmd tea.Cmd
		cur.input, cmd = cur.input.Update(msg)
		return formEditing, cmd
	}
	// Bubble Tea >= 1.3.4 delivers AltGr characters as runes, but on Windows
	// a left Ctrl+Alt '@' still arrives as Ctrl+@, so type it ourselves.
	// En Windows, '@' con Ctrl+Alt izquierdo llega como Ctrl+@: se inserta el caracter.
	if key.Type == tea.KeyCtrlAt && cur.options == nil {
		key = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'@'}}
		msg = key
	}
	switch key.String() {
	case "esc":
		return formCancelled, nil
	case "ctrl+s":
		return formSubmitted, nil
	case "tab", "down":
		f.focus = (f.focus + 1) % len(f.fields)
		f.refocus()
		return formEditing, nil
	case "shift+tab", "up":
		f.focus = (f.focus - 1 + len(f.fields)) % len(f.fields)
		f.refocus()
		return formEditing, nil
	case "enter":
		if f.focus == len(f.fields)-1 {
			return formSubmitted, nil
		}
		f.focus++
		f.refocus()
		return formEditing, nil
	case "ctrl+r":
		if cur.secret {
			if cur.input.EchoMode == textinput.EchoPassword {
				cur.input.EchoMode = textinput.EchoNormal
			} else {
				cur.input.EchoMode = textinput.EchoPassword
			}
		}
		return formEditing, nil
	}
	if cur.options != nil {
		switch key.String() {
		case "left", "h":
			cur.choice = (cur.choice - 1 + len(cur.options)) % len(cur.options)
		case "right", "l", " ":
			cur.choice = (cur.choice + 1) % len(cur.options)
		}
		return formEditing, nil
	}
	var cmd tea.Cmd
	cur.input, cmd = cur.input.Update(msg)
	return formEditing, cmd
}

func (f *form) view() string {
	var b strings.Builder
	b.WriteString(titleStyle.Render(f.title) + "\n")
	width := 0
	for _, fl := range f.fields {
		width = max(width, len([]rune(fl.label)))
	}
	for i, fl := range f.fields {
		label := fl.label + strings.Repeat(" ", width-len([]rune(fl.label)))
		marker := "  "
		if i == f.focus {
			marker = selectedStyle.Render("› ")
			label = selectedStyle.Render(label)
		} else {
			label = dimStyle.Render(label)
		}
		var val string
		if fl.options != nil {
			val = "‹ " + fl.options[fl.choice] + " ›"
			if i == f.focus {
				val = accentStyle.Render(val)
			}
		} else {
			val = fl.input.View()
		}
		b.WriteString(marker + label + "  " + val + "\n")
	}
	if f.err != "" {
		b.WriteString("\n" + errorStyle.Render(wrap(f.err)) + "\n")
	}
	b.WriteString("\n" + dimStyle.Render(i18n.T("form.help")))
	return b.String()
}
