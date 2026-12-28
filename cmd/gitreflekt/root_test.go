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

package main

import (
	"bytes"
	"runtime"
	"strings"
	"testing"

	"github.com/spf13/cobra"

	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

func execute(t *testing.T, args ...string) (string, error) {
	t.Helper()
	t.Setenv("GITREFLEKT_HOME", t.TempDir())
	var out bytes.Buffer
	root := newRootCmd()
	root.SetArgs(args)
	root.SetOut(&out)
	root.SetErr(&out)
	err := root.Execute()
	return out.String(), err
}

func TestRootHelp(t *testing.T) {
	for _, args := range [][]string{{"-h"}, {"--help"}} {
		out, err := execute(t, args...)
		if err != nil || !strings.Contains(out, "Available Commands:") {
			t.Errorf("%v: err=%v output:\n%s", args, err, out)
		}
	}
}

func TestRunCommandRemoved(t *testing.T) {
	if _, err := execute(t, "run"); err == nil || !strings.Contains(err.Error(), "unknown command") {
		t.Errorf("err = %v, want unknown command", err)
	}
}

func TestSpanishHelp(t *testing.T) {
	i18n.Set("en")
	english := map[string]string{}
	walk(newRootCmd(), func(c *cobra.Command) { english[c.CommandPath()] = c.Short })
	i18n.Set("es")
	defer i18n.Set("en")
	walk(newRootCmd(), func(c *cobra.Command) {
		if c.Short == "" || c.Short == english[c.CommandPath()] {
			t.Errorf("%s: help not translated: %q", c.CommandPath(), c.Short)
		}
		usage := c.UsageString()
		for _, text := range []string{"Usage:", "Flags:", "Commands:", "help for", "version for", "(default ", "[flags]", "[command]"} {
			if strings.Contains(usage, text) {
				t.Errorf("%s: %q left in English", c.CommandPath(), text)
			}
		}
	})
}

func TestSpanishErrors(t *testing.T) {
	for want, args := range map[string][]string{
		"comando desconocido":          {"foo"},
		"¿Quisiste decir esto?":        {"mirror5"},
		"opción desconocida: --nope":   {"sync", "--nope"},
		"opción corta desconocida":     {"-z"},
		"la opción necesita un valor":  {"sync", "--repo"},
		`valor no válido "x" para`:     {"sync", "--all=x"},
		"necesita 1 argumento(s)":      {"profile", "add"},
		"argumento inesperado":         {"profile", "list", "x"},
		"faltan opciones obligatorias": {"mirrors", "add", "x"},
		"se esperaba on u off":         {"mirrors", "tags", "x", "maybe"},
		"usa --repo <id> o --all":      {"sync"},
		"no se encontró el perfil":     {"profile", "delete", "x"},
		"ningún perfil eliminado":      {"profile", "restore", "x"},
		"ningún espejo quitado":        {"mirrors", "restore", "x"},
	} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			defer i18n.Set("en")
			args = append([]string{"--lang", "es"}, args...)
			initLanguage(args)
			if _, err := execute(t, args...); err == nil || !strings.Contains(err.Error(), want) {
				t.Errorf("err = %v, want %q", err, want)
			}
		})
	}
}

func walk(cmd *cobra.Command, f func(*cobra.Command)) {
	f(cmd)
	for _, sub := range cmd.Commands() {
		walk(sub, f)
	}
}

func TestVersion(t *testing.T) {
	for _, flag := range []string{"--version", "-v"} {
		out, err := execute(t, flag)
		if err != nil || !strings.HasPrefix(out, "gitreflekt ") || !strings.Contains(out, runtime.GOOS) {
			t.Errorf("%s: %q %v", flag, out, err)
		}
	}
}
