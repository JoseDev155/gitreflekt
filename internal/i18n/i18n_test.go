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

package i18n

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

func TestMessagesAreComplete(t *testing.T) {
	verb := regexp.MustCompile(`%[a-z]`)
	for key, m := range messages {
		if m[EN] == "" || m[ES] == "" {
			t.Errorf("%s: missing translation", key)
		}
		if en, es := verb.FindAllString(m[EN], -1), verb.FindAllString(m[ES], -1); !slices.Equal(en, es) {
			t.Errorf("%s: verbs differ: %v / %v", key, en, es)
		}
	}
}

// Every key used in the code must exist, or users would see the raw key.
func TestUsedKeysExist(t *testing.T) {
	use := regexp.MustCompile(`i18n\.(?:T|Errorf)\("([^"]+)"`)
	found := 0
	for _, dir := range []string{"../../cmd", "../../internal"} {
		err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") {
				return err
			}
			src, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			for _, m := range use.FindAllStringSubmatch(string(src), -1) {
				found++
				if _, ok := messages[m[1]]; !ok {
					t.Errorf("%s: unknown key %q", p, m[1])
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	if found == 0 {
		t.Error("no keys found")
	}
}
