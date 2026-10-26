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

package git

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestInstallAndRemoveHook(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	dir := t.TempDir()
	if _, err := Run(dir, nil, "init", "-q"); err != nil {
		t.Fatal(err)
	}
	r := Repo{Dir: dir}
	commit, err := r.HookPath("post-commit")
	if err != nil {
		t.Fatal(err)
	}
	push, _ := r.HookPath("pre-push")
	if err := os.WriteFile(commit, []byte("#!/bin/sh\necho mine\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"a", "b", "a"} {
		if err := r.InstallHook(id); err != nil {
			t.Fatal(err)
		}
	}
	b, _ := os.ReadFile(commit)
	if c := string(b); !strings.Contains(c, "echo mine") || strings.Count(c, "gitreflekt sync") != 2 || strings.Contains(c, "|| true") {
		t.Fatalf("unexpected post-commit hook:\n%s", c)
	}
	b, _ = os.ReadFile(push)
	if c := string(b); !strings.HasPrefix(c, "#!/bin/sh") || strings.Count(c, "gitreflekt sync") != 2 || strings.Count(c, "|| true") != 2 {
		t.Fatalf("pre-push must never block a push:\n%s", c)
	}
	if err := r.InstallHook("bad id;rm"); err == nil {
		t.Error("expected invalid id error")
	}

	_ = r.RemoveHook("a")
	_ = r.RemoveHook("b")
	b, _ = os.ReadFile(commit)
	if c := string(b); !strings.Contains(c, "echo mine") || strings.Contains(c, "gitreflekt") {
		t.Fatalf("user content must stay, our block must go:\n%s", c)
	}
	// A pre-push hook that only had our block is renamed, not deleted.
	if _, err := os.Stat(push + "-deleted"); err != nil {
		t.Errorf("expected renamed pre-push hook: %v", err)
	}
}

func TestIsSyncCommit(t *testing.T) {
	if !IsSyncCommit(WithTrailer("feat: x", "abc")) {
		t.Error("trailer not detected")
	}
	if IsSyncCommit("feat: x") {
		t.Error("false positive")
	}
}

func TestCleanEnvDropsHookVars(t *testing.T) {
	env := cleanEnv([]string{"GIT_AUTHOR_EMAIL=a@x", "GIT_INDEX_FILE=.git/index", "HOME=/h", "GIT_SSH_COMMAND=ssh"})
	if strings.Join(env, ",") != "HOME=/h,GIT_SSH_COMMAND=ssh" {
		t.Errorf("cleanEnv = %v", env)
	}
}
