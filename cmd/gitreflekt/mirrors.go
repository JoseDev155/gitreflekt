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
	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

func newMirrorsCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "mirrors",
		Aliases: []string{"mirror"},
		Short:   i18n.T("cli.mirrors"),
	}
	cmd.AddCommand(newMirrorAddCmd(a), newMirrorListCmd(a), newMirrorRemoveCmd(a), newMirrorPruneCmd(a), newMirrorRepairCmd(a), newMirrorRestoreCmd(a), newMirrorTagsCmd(a))
	return cmd
}

func newMirrorAddCmd(a *app) *cobra.Command {
	var m config.Mirror
	var commitMode, syncMode string
	cmd := &cobra.Command{
		Use:   "add <id>",
		Short: i18n.T("cli.mirrors.add"),
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if err := requireFlags(cmd, "source-profile", "source", "target-profile", "target"); err != nil {
				return err
			}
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
	f.StringVar(&m.Source.Profile, "source-profile", "", i18n.T("flag.sourceProfile"))
	f.StringVar(&m.Source.Repo, "source", "", i18n.T("flag.source"))
	f.StringVar(&m.Target.Profile, "target-profile", "", i18n.T("flag.targetProfile"))
	f.StringVar(&m.Target.Repo, "target", "", i18n.T("flag.target"))
	f.StringVar(&m.Target.Subdir, "subdir", "", i18n.T("flag.subdir"))
	f.StringVar(&commitMode, "commit-mode", string(config.CommitPerCommit), i18n.T("flag.commitMode"))
	f.StringVar(&syncMode, "sync-mode", "", i18n.T("flag.syncMode"))
	f.StringSliceVar(&m.Exclude, "exclude", nil, i18n.T("flag.exclude"))
	f.BoolVar(&m.Push, "push", true, i18n.T("flag.push"))
	f.BoolVar(&m.Tags, "tags", false, i18n.T("flag.tags"))
	return cmd
}

func newMirrorListCmd(a *app) *cobra.Command {
	var deleted bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: i18n.T("cli.mirrors.list"),
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := a.registry()
			if err != nil {
				return err
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
			mirrors := r.ActiveMirrors()
			if deleted {
				mirrors = r.DeletedMirrors()
			}
			for _, m := range mirrors {
				fmt.Fprintf(w, "%s\t%s:%s\t->\t%s:%s/%s\t%s\n", m.ID, m.Source.Profile, m.Source.Repo, m.Target.Profile, m.Target.Repo, m.Target.Subdir, m.CommitMode)
			}
			return w.Flush()
		},
	}
	cmd.Flags().BoolVar(&deleted, "deleted", false, i18n.T("flag.deleted"))
	return cmd
}

func newMirrorRemoveCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "remove <id>",
		Short: i18n.T("cli.mirrors.remove"),
		Args:  exactArgs(1),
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
		Short: i18n.T("cli.mirrors.prune"),
		Args:  noArgs,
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
			var errs []error
			for _, m := range stale {
				fmt.Println(i18n.T("prune.stale", m.ID, m.Source.Repo, m.Target.Repo))
				if confirm(os.Stdin, os.Stdout, i18n.T("prune.remove")) {
					if err := config.PruneMirror(r, m.ID); err != nil {
						errs = append(errs, fmt.Errorf("%s: %w", m.ID, err))
					}
				}
			}
			return errors.Join(append(errs, a.save(r))...)
		},
	}
}

func newMirrorRepairCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "repair",
		Short: i18n.T("cli.mirrors.repair"),
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := a.registry()
			if err != nil {
				return err
			}
			repaired, err := config.RepairMirrors(r)
			for _, id := range repaired {
				fmt.Println(i18n.T("mirror.repaired", id))
			}
			return err
		},
	}
}

func newMirrorRestoreCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "restore <id>",
		Short: i18n.T("cli.mirrors.restore"),
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := a.registry()
			if err != nil {
				return err
			}
			m, err := config.RestoreMirror(r, args[0])
			if err != nil {
				return err
			}
			if err := a.save(r); err != nil {
				return err
			}
			fmt.Println(i18n.T("mirror.restored", m.ID))
			return nil
		},
	}
}

func newMirrorTagsCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:       "tags <id> <on|off>",
		Short:     i18n.T("cli.mirrors.tags"),
		Args:      exactArgs(2),
		ValidArgs: []string{"on", "off"},
		RunE: func(cmd *cobra.Command, args []string) error {
			id, value := args[0], args[1]
			if value != "on" && value != "off" {
				return i18n.Errorf("err.onOff", value)
			}
			r, err := a.registry()
			if err != nil {
				return err
			}
			m, ok := r.Mirror(id)
			if !ok {
				return i18n.Errorf("err.mirrorNotFound", id)
			}
			m.Tags = value == "on"
			if err := a.save(r); err != nil {
				return err
			}
			if m.Tags {
				fmt.Println(i18n.T("mirror.tagsOn", id))
			} else {
				fmt.Println(i18n.T("mirror.tagsOff", id))
			}
			return nil
		},
	}
}
