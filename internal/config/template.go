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

package config

import (
	"fmt"
	"runtime"
	"strings"
)

// defaultTemplate is the global ~/.gitconfig created for the default
// profile when none exists yet. The two aliases are credited in the file.
// Los alias (s, lg) son de Fernando Herrera; se mantiene su autoria.
func defaultTemplate(p Profile) string {
	autocrlf := "input"
	if runtime.GOOS == "windows" {
		autocrlf = "true"
	}
	title := "Profile 1 - Default"
	if p.Provider != "" {
		title += " (" + p.Provider + ")"
	}

	var b strings.Builder
	b.WriteString("[gpg]\n\tprogram = gpg\n\n")
	if p.SigningKey != "" {
		b.WriteString("[commit]\n\tgpgsign = true\n\n")
	} else {
		b.WriteString("[commit]\n\t# gpgsign = true\n\n")
	}
	b.WriteString("# ==============================================================\n")
	b.WriteString("# " + title + "\n")
	b.WriteString("# ==============================================================\n\n")
	b.WriteString("[user]\n")
	fmt.Fprintf(&b, "\tname = %s\n\temail = %s\n", quote(p.Name), quote(p.Email))
	if p.SigningKey != "" {
		fmt.Fprintf(&b, "\tsigningkey = %s\n", quote(p.SigningKey))
	} else {
		b.WriteString("\t# signingkey = <GPG key ID>\n")
	}
	b.WriteString("[init]\n\tdefaultBranch = main\n")
	b.WriteString("[core]\n\tautocrlf = " + autocrlf + "\n")
	b.WriteString("\n# Aliases s and lg by Fernando Herrera (https://github.com/Klerith)\n")
	b.WriteString("[alias]\n")
	b.WriteString("\ts = status -sb\n")
	b.WriteString("\tlg = log --graph --abbrev-commit --decorate --format=format:'%C(bold blue)%h%C(reset) - %C(bold green)(%ar)%C(reset) %C(white)%s%C(reset) %C(dim white)- %an%C(reset)%C(bold yellow)%d%C(reset)' --all\n")
	b.WriteString("[filter \"lfs\"]\n")
	b.WriteString("\tsmudge = git-lfs smudge -- %f\n\tprocess = git-lfs filter-process\n\trequired = true\n\tclean = git-lfs clean -- %f\n")
	b.WriteString("[windows]\n\tappendAtomically = false\n")
	return b.String()
}
