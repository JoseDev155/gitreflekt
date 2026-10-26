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
	"github.com/spf13/cobra"

	"github.com/JoseDev155/gitreflekt/internal/config"
	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

// app holds state shared by every command after PersistentPreRunE.
type app struct {
	paths    config.Paths
	settings config.Settings
	lang     string
}

func newRootCmd() *cobra.Command {
	a := &app{}
	root := &cobra.Command{
		Use:           "gitreflekt",
		Short:         "Manage multiple Git profiles and mirror repositories between accounts",
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			return a.load()
		},
	}
	root.PersistentFlags().StringVar(&a.lang, "lang", "", "UI language: en or es (overrides config.toml)")
	root.AddCommand(
		newRunCmd(a),
		newBuildCmd(),
		newSyncCmd(a),
		newProfileCmd(a),
		newMirrorsCmd(a),
		newGPGAgentCmd(),
	)
	return root
}

func (a *app) load() error {
	var err error
	if a.paths, err = config.DefaultPaths(); err != nil {
		return err
	}
	if a.settings, err = config.LoadSettings(a.paths); err != nil {
		return err
	}
	lang := a.settings.Language
	if a.lang != "" {
		lang = a.lang
	}
	i18n.Set(lang)
	return nil
}

// registry loads mirrors.json.
func (a *app) registry() (*config.Registry, error) {
	return config.LoadRegistry(a.paths)
}

// save ensures the base dir exists and writes mirrors.json.
func (a *app) save(r *config.Registry) error {
	if err := a.paths.Ensure(); err != nil {
		return err
	}
	return r.Save(a.paths)
}
