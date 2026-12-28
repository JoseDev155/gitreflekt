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
	"errors"
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/JoseDev155/gitreflekt/internal/config"
	"github.com/JoseDev155/gitreflekt/internal/i18n"
	"github.com/JoseDev155/gitreflekt/internal/sync"
)

func newSyncCmd(a *app) *cobra.Command {
	var id string
	var all, fromHook, noPush, allowDelete bool
	cmd := &cobra.Command{
		Use:   "sync",
		Short: i18n.T("cli.sync"),
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := a.registry()
			if err != nil {
				return err
			}
			var targets []*config.Mirror
			switch {
			case all:
				for i := range r.Mirrors {
					if !r.Mirrors[i].Deleted {
						targets = append(targets, &r.Mirrors[i])
					}
				}
			case id != "":
				m, ok := r.Mirror(id)
				if !ok {
					return i18n.Errorf("err.mirrorNotFound", id)
				}
				targets = append(targets, m)
			default:
				return i18n.Errorf("err.syncTarget")
			}

			var errs []error
			for _, m := range targets {
				if fromHook {
					allowed, err := a.hookAllows(m)
					if err != nil {
						errs = append(errs, fmt.Errorf("%s: %w", m.ID, err))
					}
					if !allowed {
						continue
					}
				}
				opts := sync.Options{Push: m.Push && !noPush, AllowDelete: allowDelete}
				out, err := sync.Run(m, opts)
				// Hooks never ask: they only report what to run.
				var del *sync.DeletionError
				if errors.As(err, &del) && !fromHook {
					fmt.Println(i18n.T("sync.askDelete", m.ID, len(del.Files), del.Preview()))
					if confirm(os.Stdin, os.Stdout, i18n.T("confirm")) {
						opts.AllowDelete = true
						out, err = sync.Run(m, opts)
					}
				}
				if err != nil {
					errs = append(errs, fmt.Errorf("%s: %w", m.ID, err))
					continue
				}
				fmt.Println(out.Summary(m.ID))
			}
			if err := a.save(r); err != nil {
				errs = append(errs, err)
			}
			return errors.Join(errs...)
		},
	}
	cmd.Flags().StringVar(&id, "repo", "", i18n.T("flag.repo"))
	cmd.Flags().BoolVar(&all, "all", false, i18n.T("flag.all"))
	cmd.Flags().BoolVar(&fromHook, "hook", false, i18n.T("flag.hook"))
	cmd.Flags().BoolVar(&allowDelete, "allow-delete", false, i18n.T("flag.allowDelete"))
	cmd.Flags().BoolVar(&noPush, "no-push", false, i18n.T("flag.noPush"))
	return cmd
}

// hookAllows applies the mirror's sync mode (or the global default). It never
// asks when nothing is pending.
func (a *app) hookAllows(m *config.Mirror) (bool, error) {
	mode := m.SyncMode
	if mode == "" {
		mode = a.settings.SyncMode
	}
	if mode == config.SyncManual {
		return false, nil
	}
	pending, err := sync.HasWork(m, m.Push)
	if err != nil || !pending {
		return false, err
	}
	return mode == config.SyncAuto || confirmTTY(i18n.T("sync.ask", m.ID)), nil
}
