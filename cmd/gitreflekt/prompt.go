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
	"bufio"
	"fmt"
	"io"
	"os"
	"runtime"
	"strings"

	"github.com/JoseDev155/gitreflekt/internal/i18n"
)

// confirm prints question and reads a yes/no answer from in.
func confirm(in io.Reader, out io.Writer, question string) bool {
	fmt.Fprint(out, question)
	line, err := bufio.NewReader(in).ReadString('\n')
	if err != nil && line == "" {
		return false
	}
	return i18n.Yes(strings.TrimSpace(line))
}

// confirmTTY asks on the controlling terminal; git hooks have no stdin.
// Los hooks de git no tienen stdin, por eso se usa la terminal.
func confirmTTY(question string) bool {
	name := "/dev/tty"
	if runtime.GOOS == "windows" {
		name = "CONIN$"
	}
	tty, err := os.Open(name)
	if err != nil {
		return false
	}
	defer tty.Close()
	return confirm(tty, os.Stderr, question)
}
