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
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/JoseDev155/gitreflekt/internal/config"
	"github.com/JoseDev155/gitreflekt/internal/git"
	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

func newMirrorsCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "mirrors",
		Aliases: []string{"mirror"},
		Short:   "Add, list, remove or prune mirrors",
	}
	cmd.AddCommand(newMirrorAddCmd(a), newMirrorListCmd(a), newMirrorRemoveCmd(a), newMirrorPruneCmd(a), newMirrorRepairCmd(a))
	return cmd
}

func newMirrorAddCmd(a *app) *cobra.Command {
	var m config.Mirror
	var commitMode, syncMode string
	cmd := &cobra.Command{
		Use:   "add <id>",
		Short: "Link a source repo to a target repo and install the post-commit hook",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			m.ID = args[0]
			m.CommitMode = config.CommitMode(commitMode)
			m.SyncMode = config.SyncMode(syncMode)
			r, err := a.registry()
			if err != nil {
				return err
			}
			added, same, err := config.CreateMirror(r, m)
			if err != nil {
				return err
			}
			if same {
				fmt.Println(i18n.T("mirror.sameIdentity"))
			}
			if err := a.save(r); err != nil {
				return err
			}
			fmt.Println(i18n.T("mirror.added", added.ID, added.Source.Repo))
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&m.Source.Profile, "source-profile", "", "source profile label (required)")
	f.StringVar(&m.Source.Repo, "source", "", "source repo folder (required)")
	f.StringVar(&m.Target.Profile, "target-profile", "", "target profile label (required)")
	f.StringVar(&m.Target.Repo, "target", "", "target repo folder (required)")
	f.StringVar(&m.Target.Subdir, "subdir", "", "folder inside the target repo")
	f.StringVar(&commitMode, "commit-mode", string(config.CommitPerCommit), "per-commit or grouped")
	f.StringVar(&syncMode, "sync-mode", "", "auto, ask or manual (default: global preference)")
	f.StringSliceVar(&m.Exclude, "exclude", nil, "extra exclusion patterns")
	f.BoolVar(&m.Push, "push", true, "push the target after each sync")
	for _, name := range []string{"source-profile", "source", "target-profile", "target"} {
		_ = cmd.MarkFlagRequired(name)
	}
	return cmd
}

func newMirrorListCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List mirrors",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := a.registry()
			if err != nil {
				return err
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
			for _, m := range r.ActiveMirrors() {
				fmt.Fprintf(w, "%s\t%s:%s\t->\t%s:%s/%s\t%s\n", m.ID, m.Source.Profile, m.Source.Repo, m.Target.Profile, m.Target.Repo, m.Target.Subdir, m.CommitMode)
			}
			return w.Flush()
		},
	}
}

func newMirrorRemoveCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "remove <id>",
		Short: "Stop mirroring: disable the hook line and mark the entry deleted",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := a.registry()
			if err != nil {
				return err
			}
			if err := config.DisableMirror(r, args[0]); err != nil {
				return err
			}
			if err := a.save(r); err != nil {
				return err
			}
			fmt.Println(i18n.T("mirror.removed", args[0]))
			return nil
		},
	}
}

func newMirrorPruneCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "prune",
		Short: "Find mirrors pointing to missing folders and ask before removing them",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := a.registry()
			if err != nil {
				return err
			}
			stale := r.Stale()
			if len(stale) == 0 {
				fmt.Println(i18n.T("prune.none"))
				return nil
			}
			for _, m := range stale {
				fmt.Println(i18n.T("prune.stale", m.ID, m.Source.Repo, m.Target.Repo))
				if confirm(os.Stdin, os.Stdout, i18n.T("prune.remove")) {
					r.RemoveMirror(m.ID)
				}
			}
			return a.save(r)
		},
	}
}

func newMirrorRepairCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "repair",
		Short: "Reinstall the post-commit and pre-push hooks of every mirror",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := a.registry()
			if err != nil {
				return err
			}
			var errs []error
			for _, m := range r.ActiveMirrors() {
				if err := (git.Repo{Dir: m.Source.Repo}).InstallHook(m.ID); err != nil {
					errs = append(errs, fmt.Errorf("%s: %w", m.ID, err))
					continue
				}
				fmt.Println(i18n.T("mirror.repaired", m.ID))
			}
			return errors.Join(errs...)
		},
	}
}
