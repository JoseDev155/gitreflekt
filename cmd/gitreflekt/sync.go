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

	"github.com/spf13/cobra"

	"github.com/JoseDev155/gitreflekt/internal/config"
	"github.com/JoseDev155/gitreflekt/internal/i18n"
	"github.com/JoseDev155/gitreflekt/internal/sync"
)

func newSyncCmd(a *app) *cobra.Command {
	var id string
	var all, fromHook, noPush bool
	cmd := &cobra.Command{
		Use:   "sync",
		Short: "Sync a mirror (called by the post-commit hook)",
		Args:  cobra.NoArgs,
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
					return fmt.Errorf("mirror %q not found", id)
				}
				targets = append(targets, m)
			default:
				return errors.New("use --repo <id> or --all")
			}

			var errs []error
			for _, m := range targets {
				if fromHook && !a.hookAllows(m) {
					continue
				}
				out, err := sync.Run(m, m.Push && !noPush)
				if err != nil {
					errs = append(errs, fmt.Errorf("%s: %w", m.ID, err))
					continue
				}
				report(m.ID, out)
			}
			if err := a.save(r); err != nil {
				errs = append(errs, err)
			}
			return errors.Join(errs...)
		},
	}
	cmd.Flags().StringVar(&id, "repo", "", "mirror id from mirrors.json")
	cmd.Flags().BoolVar(&all, "all", false, "sync every mirror")
	cmd.Flags().BoolVar(&fromHook, "hook", false, "invoked from the post-commit hook (honors the sync mode)")
	cmd.Flags().BoolVar(&noPush, "no-push", false, "commit in the target but do not push")
	return cmd
}

// hookAllows applies the mirror's sync mode (or the global default).
func (a *app) hookAllows(m *config.Mirror) bool {
	mode := m.SyncMode
	if mode == "" {
		mode = a.settings.SyncMode
	}
	switch mode {
	case config.SyncAuto:
		return true
	case config.SyncAsk:
		return confirmTTY(i18n.T("sync.ask", m.ID))
	default:
		return false
	}
}

func report(id string, out sync.Outcome) {
	if out.Skipped != "" {
		fmt.Println(i18n.T("sync.skipped", id, out.Skipped))
		return
	}
	extra := ""
	if out.Commits > 0 {
		extra += i18n.T("sync.committed", out.Commits)
	}
	if out.Pushed {
		extra += i18n.T("sync.pushed")
	}
	fmt.Println(i18n.T("sync.done", id, len(out.Copy.Copied), len(out.Copy.Deleted), out.Copy.Unchanged, extra))
}
