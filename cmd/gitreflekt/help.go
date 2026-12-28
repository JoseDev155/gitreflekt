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
	"fmt"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/JoseDev155/gitreflekt/internal/config"
	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

// initLanguage picks the language before the commands are built, because
// their help texts are fixed at that point and flags are not parsed yet.
// El idioma se elige antes de crear los comandos.
func initLanguage(args []string) {
	lang := ""
	if paths, err := config.DefaultPaths(); err == nil {
		// A broken config.toml is reported later by app.load.
		settings, _ := config.LoadSettings(paths)
		lang = settings.Language
	}
	for i, arg := range args {
		if arg == "--" {
			break
		}
		if v, ok := strings.CutPrefix(arg, "--lang="); ok {
			lang = v
		} else if arg == "--lang" && i+1 < len(args) {
			lang = args[i+1]
		}
	}
	i18n.Set(lang)
}

// localize translates the texts Cobra generates by itself.
func localize(root *cobra.Command) {
	cobra.AddTemplateFunc("localizeDefaults", func(s string) string {
		return strings.ReplaceAll(s, "(default ", i18n.T("cli.default"))
	})
	root.SetUsageTemplate(strings.NewReplacer(
		`Use "{{.CommandPath}} [command] --help" for more information about a command.`, i18n.T("cli.more"),
		"{{.UseLine}}", "{{.UseLine | localizeUse}}",
		"Usage:", i18n.T("cli.usage"),
		"Aliases:", i18n.T("cli.aliases"),
		"Available Commands:", i18n.T("cli.commands"),
		"Global Flags:", i18n.T("cli.globalFlags"),
		"Flags:", i18n.T("cli.flags"),
		"[command]", i18n.T("cli.command"),
		"trimTrailingWhitespaces}}", "trimTrailingWhitespaces | localizeDefaults}}",
	).Replace(root.UsageTemplate()))
	cobra.AddTemplateFunc("localizeUse", func(s string) string {
		return strings.NewReplacer("[flags]", i18n.T("cli.options"), "[command]", i18n.T("cli.command")).Replace(s)
	})
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return flagError(err) })

	root.SetVersionTemplate("{{.Name}} {{.Version}}\n")
	root.InitDefaultVersionFlag()
	if f := root.Flags().Lookup("version"); f != nil {
		f.Usage = i18n.T("flag.version")
	}
	root.InitDefaultHelpCmd()
	root.InitDefaultCompletionCmd()
	for _, cmd := range root.Commands() {
		switch cmd.Name() {
		case "help":
			cmd.Short, cmd.Long = i18n.T("cli.help"), ""
		case "completion":
			cmd.Short, cmd.Long = i18n.T("cli.completion"), ""
			for _, shell := range cmd.Commands() {
				shell.Short = i18n.T("cli.completionShell", shell.Name())
			}
		}
	}
	localizeHelpFlag(root)
}

func localizeHelpFlag(cmd *cobra.Command) {
	cmd.InitDefaultHelpFlag()
	if f := cmd.Flags().Lookup("help"); f != nil {
		f.Usage = i18n.T("flag.help", cmd.Name())
	}
	for _, sub := range cmd.Commands() {
		localizeHelpFlag(sub)
	}
}

var invalidValue = regexp.MustCompile(`^invalid argument (".*") for "(.*)" flag: `)

// flagError translates the errors of the flag parser, which are plain text.
func flagError(err error) error {
	msg := err.Error()
	for prefix, key := range map[string]string{
		"unknown flag: ":           "err.unknownFlag",
		"unknown shorthand flag: ": "err.unknownShorthand",
		"flag needs an argument: ": "err.flagNeedsArg",
	} {
		if rest, ok := strings.CutPrefix(msg, prefix); ok {
			return i18n.Errorf(key, rest)
		}
	}
	if m := invalidValue.FindStringSubmatch(msg); m != nil {
		return i18n.Errorf("err.flagValue", m[1], m[2])
	}
	return err
}

// rootArgs rejects unknown commands, suggesting similar ones.
func rootArgs(cmd *cobra.Command, args []string) error {
	if len(args) == 0 {
		return nil
	}
	err := i18n.Errorf("err.unknownCommand", args[0], cmd.CommandPath())
	cmd.SuggestionsMinimumDistance = 2
	if similar := cmd.SuggestionsFor(args[0]); len(similar) > 0 {
		return fmt.Errorf("%w%s", err, i18n.T("err.didYouMean", strings.Join(similar, "\n\t")))
	}
	return err
}

func noArgs(cmd *cobra.Command, args []string) error {
	if len(args) > 0 {
		return i18n.Errorf("err.unexpectedArg", args[0], cmd.CommandPath())
	}
	return nil
}

func exactArgs(n int) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) != n {
			return i18n.Errorf("err.argCount", cmd.CommandPath(), n, len(args))
		}
		return nil
	}
}

// requireFlags replaces Cobra's required flags, whose error is English only.
func requireFlags(cmd *cobra.Command, names ...string) error {
	var missing []string
	for _, name := range names {
		if !cmd.Flags().Changed(name) {
			missing = append(missing, "--"+name)
		}
	}
	if len(missing) > 0 {
		return i18n.Errorf("err.flagsRequired", strings.Join(missing, ", "))
	}
	return nil
}
