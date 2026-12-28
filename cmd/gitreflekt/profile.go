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
	"os"
	"strings"
	"text/tabwriter"

	"github.com/spf13/cobra"

	"github.com/JoseDev155/gitreflekt/internal/config"
	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

func newProfileCmd(a *app) *cobra.Command {
	cmd := &cobra.Command{
		Use:     "profile",
		Aliases: []string{"profiles"},
		Short:   i18n.T("cli.profile"),
	}
	cmd.AddCommand(newProfileAddCmd(a), newProfileListCmd(a), newProfileDeleteCmd(a), newProfileRestoreCmd(a))
	return cmd
}

func newProfileAddCmd(a *app) *cobra.Command {
	var in config.Profile
	cmd := &cobra.Command{
		Use:   "add <label>",
		Short: i18n.T("cli.profile.add"),
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			in.Label = args[0]
			if err := a.paths.Ensure(); err != nil {
				return err
			}
			r, err := a.registry()
			if err != nil {
				return err
			}
			prof, err := config.CreateProfile(a.paths, a.settings, r, in)
			if err != nil {
				return err
			}
			if err := a.save(r); err != nil {
				return err
			}
			fmt.Println(i18n.T("profile.created", prof.Label, prof.ProjectsDir))
			return nil
		},
	}
	f := cmd.Flags()
	f.StringVar(&in.Name, "name", "", i18n.T("flag.name"))
	f.StringVar(&in.Email, "email", "", i18n.T("flag.email"))
	f.StringVar(&in.Provider, "provider", "", i18n.T("flag.provider"))
	f.StringVar(&in.SigningKey, "signing-key", "", i18n.T("flag.signingKey"))
	f.StringVar(&in.ProjectsDir, "dir", "", i18n.T("flag.dir"))
	f.StringVar(&in.GitConfig, "gitconfig", "", i18n.T("flag.gitconfig"))
	f.BoolVar(&in.Default, "default", false, i18n.T("flag.default"))
	return cmd
}

func newProfileListCmd(a *app) *cobra.Command {
	var deleted bool
	cmd := &cobra.Command{
		Use:   "list",
		Short: i18n.T("cli.profile.list"),
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := a.registry()
			if err != nil {
				return err
			}
			profiles, empty := r.ActiveProfiles(), "profiles.empty"
			if deleted {
				profiles, empty = r.DeletedProfiles(), "trash.empty"
			}
			if len(profiles) == 0 {
				fmt.Println(i18n.T(empty))
				return nil
			}
			w := tabwriter.NewWriter(os.Stdout, 0, 4, 2, ' ', 0)
			for _, p := range profiles {
				fmt.Fprintf(w, "%s\t%s\t%s <%s>\t%s\t%s\n", p.Label, kind(r, p), p.Name, p.Email, maskKey(p.SigningKey), p.ProjectsDir)
			}
			return w.Flush()
		},
	}
	cmd.Flags().BoolVar(&deleted, "deleted", false, i18n.T("flag.deleted"))
	return cmd
}

func newProfileRestoreCmd(a *app) *cobra.Command {
	return &cobra.Command{
		Use:   "restore <label>",
		Short: i18n.T("cli.profile.restore"),
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := a.registry()
			if err != nil {
				return err
			}
			prof, err := config.RestoreProfile(r, args[0])
			if err != nil {
				return err
			}
			if err := a.save(r); err != nil {
				return err
			}
			fmt.Println(i18n.T("profile.restored", prof.Label, prof.ProjectsDir))
			if ids := r.DeletedMirrorsOf(prof.Label); len(ids) > 0 {
				fmt.Println(i18n.T("profile.restoreMirrors", strings.Join(ids, ", ")))
			}
			return nil
		},
	}
}

func newProfileDeleteCmd(a *app) *cobra.Command {
	var yes bool
	cmd := &cobra.Command{
		Use:   "delete <label>",
		Short: i18n.T("cli.profile.delete"),
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			r, err := a.registry()
			if err != nil {
				return err
			}
			if n := len(r.MirrorsOf(args[0])); n > 0 && !yes {
				fmt.Println(i18n.T("profile.warnMirror", args[0], n))
				if !confirm(os.Stdin, os.Stdout, i18n.T("confirm")) {
					fmt.Println(i18n.T("aborted"))
					return nil
				}
			}
			renamed, err := config.DeleteProfile(r, args[0])
			if saveErr := a.save(r); err == nil {
				err = saveErr
			}
			if err != nil {
				return err
			}
			if len(renamed) == 0 {
				fmt.Println(i18n.T("profile.unregistered", args[0]))
				return nil
			}
			fmt.Println(i18n.T("profile.deleted", args[0], strings.Join(renamed, ", ")))
			return nil
		},
	}
	cmd.Flags().BoolVarP(&yes, "yes", "y", false, i18n.T("flag.yes"))
	return cmd
}

func kind(r *config.Registry, p config.Profile) string {
	k := i18n.T("profiles.single")
	if r.IsMirror(p.Label) {
		k = i18n.T("profiles.mirror")
	}
	if p.Default {
		k += ", " + i18n.T("profiles.default")
	}
	return k
}

// maskKey hides the GPG key ID in listings.
func maskKey(key string) string {
	if key == "" {
		return "-"
	}
	return "***"
}
