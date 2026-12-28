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
	"os/exec"
	"path/filepath"

	"github.com/spf13/cobra"
)

type target struct{ goos, goarch string }

var cliTargets = map[string][]target{
	"linux":   {{"linux", "amd64"}, {"linux", "arm64"}},
	"windows": {{"windows", "amd64"}, {"windows", "arm64"}},
	"macos":   {{"darwin", "amd64"}, {"darwin", "arm64"}},
}

func newBuildCmd() *cobra.Command {
	var option, out string
	cmd := &cobra.Command{
		Use:   "build",
		Short: "Build GitReflekt binaries (run from the source tree)",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return buildCLI(option, out)
		},
	}
	cmd.Flags().StringVar(&option, "option", "all", "all, windows, macos or linux")
	cmd.Flags().StringVar(&out, "out", "dist", "output folder for the binaries")
	return cmd
}

func buildCLI(option, out string) error {
	var targets []target
	if option == "all" {
		for _, name := range []string{"linux", "windows", "macos"} {
			targets = append(targets, cliTargets[name]...)
		}
	} else if t, ok := cliTargets[option]; ok {
		targets = t
	} else {
		return fmt.Errorf("unknown --option %q", option)
	}
	for _, t := range targets {
		name := fmt.Sprintf("gitreflekt-%s-%s", t.goos, t.goarch)
		if t.goos == "windows" {
			name += ".exe"
		}
		dest := filepath.Join(out, name)
		fmt.Println("building", dest)
		cmd := exec.Command("go", "build", "-trimpath", "-ldflags=-s -w", "-o", dest, "./cmd/gitreflekt")
		cmd.Env = append(os.Environ(), "GOOS="+t.goos, "GOARCH="+t.goarch, "CGO_ENABLED=0")
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return fmt.Errorf("%s: %w", name, err)
		}
	}
	return nil
}
