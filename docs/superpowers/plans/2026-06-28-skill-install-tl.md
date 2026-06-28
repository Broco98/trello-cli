# trello-cli: `skill` command + `tl` alias — Implementation Plan

> **For agentic workers:** Use TDD. Each task: failing test → run-fail → implement → run-pass → commit. Steps use `- [ ]`.

**Goal:** Add `trello skill list/install` (installing go:embed-bundled Claude skills) and a `tl` short alias, on top of the existing MVP.

**Architecture:** Bundle `skills/` into the binary via a root-level `embed.go`. A pure `internal/skills` package lists and installs skills from any `fs.FS`. A thin `internal/cli/skill.go` wires the `skill` command (no auth, offline). `cmd/tl` is a second entrypoint reusing `cli.NewRootCmd`.

**Tech stack:** Go 1.22+, `embed`, `io/fs` + `testing/fstest`, `gopkg.in/yaml.v3` (already a dep), Cobra.

## Global Constraints

- Module path `github.com/Broco98/trello-cli`. Run Go via `export PATH="/opt/homebrew/bin:$PATH"`.
- `skill` commands are **offline**: they must NOT call `newContext()` / resolve credentials.
- Stream contract: installed-path confirmations → stderr; `--json` data → stdout.
- Exit codes (reuse): 0 ok, 1 error (e.g. already-installed without `--force`), 2 usage (mutually exclusive flags), 4 not-found (unknown skill name).
- `skills/` at repo root stays the single source of the skill content (no duplication).

## File Structure

```
embed.go                       # NEW root pkg `trellocli`: //go:embed all:skills → Skills embed.FS
cmd/tl/main.go                 # NEW second entrypoint, identical logic to cmd/trello
internal/skills/skills.go      # NEW pure pkg: Skill, List, Install, parseFrontmatter, ErrNotFound/ErrExists
internal/cli/skill.go          # NEW: skill list/install commands + renderSkills + resolveSkillTarget + truncate
internal/cli/root.go           # MODIFY: register newSkillCmd()
README.md                      # MODIFY: document skill command + tl
```

---

### Task 1: `internal/skills` package (List / Install / frontmatter)

**Files:**
- Create: `internal/skills/skills.go`, `internal/skills/skills_test.go`

**Interfaces:**
- `type Skill struct { Name, Description string }` (JSON tags `name`,`description`)
- `func List(fsys fs.FS) ([]Skill, error)` — enumerates `skills/*/SKILL.md`; Name = directory name, Description from frontmatter.
- `func Install(fsys fs.FS, name, targetDir string, force bool) (dest string, err error)` — copies `skills/<name>/` tree into `<targetDir>/<name>/`.
- `var ErrNotFound, ErrExists error` (sentinels for the CLI to map to exit codes).

- [ ] **Step 1: Write the failing test**

`internal/skills/skills_test.go`:
```go
package skills

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/fstest"
)

func sampleFS() fstest.MapFS {
	return fstest.MapFS{
		"skills/demo/SKILL.md": &fstest.MapFile{Data: []byte(
			"---\nname: demo\ndescription: A demo skill for testing.\n---\n\n# demo\nbody\n")},
		"skills/demo/references/guide.md": &fstest.MapFile{Data: []byte("reference text")},
	}
}

func TestList(t *testing.T) {
	got, err := List(sampleFS())
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].Name != "demo" || got[0].Description != "A demo skill for testing." {
		t.Fatalf("got %+v", got)
	}
}

func TestInstallCopiesTree(t *testing.T) {
	tmp := t.TempDir()
	dest, err := Install(sampleFS(), "demo", tmp, false)
	if err != nil {
		t.Fatal(err)
	}
	if dest != filepath.Join(tmp, "demo") {
		t.Fatalf("dest = %q", dest)
	}
	for _, rel := range []string{"SKILL.md", "references/guide.md"} {
		if _, err := os.Stat(filepath.Join(tmp, "demo", rel)); err != nil {
			t.Fatalf("missing %s: %v", rel, err)
		}
	}
}

func TestInstallExistsThenForce(t *testing.T) {
	tmp := t.TempDir()
	if _, err := Install(sampleFS(), "demo", tmp, false); err != nil {
		t.Fatal(err)
	}
	_, err := Install(sampleFS(), "demo", tmp, false)
	if !errors.Is(err, ErrExists) {
		t.Fatalf("want ErrExists, got %v", err)
	}
	if _, err := Install(sampleFS(), "demo", tmp, true); err != nil {
		t.Fatalf("force should overwrite: %v", err)
	}
}

func TestInstallNotFound(t *testing.T) {
	_, err := Install(sampleFS(), "nope", t.TempDir(), false)
	if !errors.Is(err, ErrNotFound) {
		t.Fatalf("want ErrNotFound, got %v", err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `export PATH="/opt/homebrew/bin:$PATH"; go test ./internal/skills/ -v`
Expected: FAIL (undefined symbols)

- [ ] **Step 3: Write minimal implementation**

`internal/skills/skills.go`:
```go
package skills

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const root = "skills"

var (
	ErrNotFound = errors.New("skill not found")
	ErrExists   = errors.New("skill already installed")
)

type Skill struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// List enumerates skills/<name>/SKILL.md in fsys. Name is the directory name;
// Description is parsed from the SKILL.md frontmatter.
func List(fsys fs.FS) ([]Skill, error) {
	entries, err := fs.ReadDir(fsys, root)
	if err != nil {
		return nil, err
	}
	var out []Skill
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		data, err := fs.ReadFile(fsys, path.Join(root, e.Name(), "SKILL.md"))
		if err != nil {
			continue // not a skill directory
		}
		out = append(out, Skill{Name: e.Name(), Description: parseDescription(data)})
	}
	return out, nil
}

func parseDescription(data []byte) string {
	s := string(data)
	if !strings.HasPrefix(s, "---") {
		return ""
	}
	rest := s[3:]
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return ""
	}
	var fm struct {
		Description string `yaml:"description"`
	}
	_ = yaml.Unmarshal([]byte(rest[:end]), &fm)
	return fm.Description
}

// Install copies skills/<name>/ from fsys into <targetDir>/<name>/.
func Install(fsys fs.FS, name, targetDir string, force bool) (string, error) {
	src := path.Join(root, name)
	if _, err := fs.Stat(fsys, path.Join(src, "SKILL.md")); err != nil {
		return "", fmt.Errorf("%w: %s", ErrNotFound, name)
	}
	dest := filepath.Join(targetDir, name)
	if _, err := os.Stat(dest); err == nil {
		if !force {
			return "", fmt.Errorf("%w at %s (use --force to overwrite)", ErrExists, dest)
		}
		if err := os.RemoveAll(dest); err != nil {
			return "", err
		}
	}
	err := fs.WalkDir(fsys, src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(strings.TrimPrefix(p, src), "/")
		target := filepath.Join(dest, filepath.FromSlash(rel))
		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}
		data, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return err
		}
		return os.WriteFile(target, data, 0o644)
	})
	if err != nil {
		return "", err
	}
	return dest, nil
}
```

- [ ] **Step 4: Run test to verify it passes**

Run: `export PATH="/opt/homebrew/bin:$PATH"; go test ./internal/skills/ -v`
Expected: PASS

- [ ] **Step 5: Commit**

```bash
git add internal/skills/
git commit -m "feat(skills): add pure skills package (list/install from fs.FS)"
```

---

### Task 2: root `embed.go` + `skill` command (list/install)

**Files:**
- Create: `embed.go` (repo root), `internal/cli/skill.go`, `internal/cli/skill_test.go`
- Modify: `internal/cli/root.go` (register `newSkillCmd()`)

**Interfaces:**
- Root package `trellocli` exports `Skills embed.FS` (`//go:embed all:skills`).
- `internal/cli`: `newSkillCmd() *cobra.Command`; `renderSkills`, `resolveSkillTarget`, `truncate` helpers.

- [ ] **Step 1: Write the failing test**

`internal/cli/skill_test.go`:
```go
package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Broco98/trello-cli/internal/skills"
)

func TestRenderSkillsTable(t *testing.T) {
	var buf bytes.Buffer
	if err := renderSkills(&buf, []skills.Skill{{Name: "demo", Description: "a demo"}}, OutputOpts{}); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(buf.String(), "demo") {
		t.Fatalf("got %q", buf.String())
	}
}

func TestResolveSkillTarget(t *testing.T) {
	if got, _ := resolveSkillTarget(false, "/x/y"); got != "/x/y" {
		t.Fatalf("dir flag: %q", got)
	}
	if got, _ := resolveSkillTarget(true, ""); got != filepath.Join(".claude", "skills") {
		t.Fatalf("project: %q", got)
	}
}

// Uses the real embedded FS — also verifies embed.go works end-to-end.
func TestSkillInstallToDir(t *testing.T) {
	tmp := t.TempDir()
	root := NewRootCmd("test")
	root.AddCommand(newSkillCmd())
	root.SetArgs([]string{"skill", "install", "trello-cli", "--dir", tmp})
	var errb bytes.Buffer
	root.SetErr(&errb)
	if err := root.Execute(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(tmp, "trello-cli", "SKILL.md")); err != nil {
		t.Fatalf("SKILL.md not installed: %v", err)
	}
}
```

- [ ] **Step 2: Run test to verify it fails**

Run: `export PATH="/opt/homebrew/bin:$PATH"; go test ./internal/cli/ -run "TestRenderSkills|TestResolveSkillTarget|TestSkillInstall" -v`
Expected: FAIL (undefined symbols / no embed)

- [ ] **Step 3: Write minimal implementation**

`embed.go` (repo root):
```go
package trellocli

import "embed"

// Skills holds the bundled Claude skills, installed via `trello skill install`.
//
//go:embed all:skills
var Skills embed.FS
```

`internal/cli/skill.go`:
```go
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	rootpkg "github.com/Broco98/trello-cli"
	"github.com/Broco98/trello-cli/internal/output"
	"github.com/Broco98/trello-cli/internal/skills"
	"github.com/spf13/cobra"
)

func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}

func renderSkills(w io.Writer, ss []skills.Skill, o OutputOpts) error {
	if o.JSON {
		return o.emitJSON(w, ss)
	}
	rows := make([][]string, len(ss))
	for i, s := range ss {
		rows[i] = []string{s.Name, truncate(s.Description, 80)}
	}
	return output.PrintTable(w, []string{"NAME", "DESCRIPTION"}, rows)
}

func resolveSkillTarget(project bool, dir string) (string, error) {
	if dir != "" {
		return dir, nil
	}
	if project {
		return filepath.Join(".claude", "skills"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".claude", "skills"), nil
}

func skillOutputOpts() OutputOpts {
	return OutputOpts{JSON: flagJSON, Fields: parseFields(flagFields), Jq: flagJq, Pretty: output.IsTTY(os.Stdout)}
}

func newSkillCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "skill", Short: "Manage bundled Claude skills"}

	list := &cobra.Command{
		Use:   "list",
		Short: "List bundled skills",
		RunE: func(c *cobra.Command, _ []string) error {
			ss, err := skills.List(rootpkg.Skills)
			if err != nil {
				return err
			}
			return renderSkills(c.OutOrStdout(), ss, skillOutputOpts())
		},
	}

	var projectFlag, forceFlag bool
	var dirFlag string
	install := &cobra.Command{
		Use:   "install [name...]",
		Short: "Install bundled skills into your Claude skills directory",
		RunE: func(c *cobra.Command, args []string) error {
			if dirFlag != "" && projectFlag {
				return output.NewError(output.ExitUsage, "--dir and --project are mutually exclusive")
			}
			target, err := resolveSkillTarget(projectFlag, dirFlag)
			if err != nil {
				return err
			}
			names := args
			if len(names) == 0 {
				ss, err := skills.List(rootpkg.Skills)
				if err != nil {
					return err
				}
				for _, s := range ss {
					names = append(names, s.Name)
				}
			}
			var installed []string
			for _, name := range names {
				dest, err := skills.Install(rootpkg.Skills, name, target, forceFlag)
				if err != nil {
					switch {
					case errors.Is(err, skills.ErrNotFound):
						return output.NewError(output.ExitNotFound, "%v", err)
					case errors.Is(err, skills.ErrExists):
						return output.NewError(output.ExitError, "%v", err)
					default:
						return err
					}
				}
				installed = append(installed, dest)
				fmt.Fprintf(c.ErrOrStderr(), "installed %s -> %s\n", name, dest)
			}
			if flagJSON {
				return output.PrintJSON(c.OutOrStdout(), installed, nil, output.IsTTY(os.Stdout))
			}
			return nil
		},
	}
	install.Flags().BoolVar(&projectFlag, "project", false, "install into ./.claude/skills instead of ~/.claude/skills")
	install.Flags().StringVar(&dirFlag, "dir", "", "install into this directory instead of the default")
	install.Flags().BoolVar(&forceFlag, "force", false, "overwrite an existing installed skill")

	cmd.AddCommand(list, install)
	return cmd
}
```

Add to `NewRootCmd` (with the other `root.AddCommand(...)` calls): `root.AddCommand(newSkillCmd())`

- [ ] **Step 4: Run tests to verify they pass**

Run: `export PATH="/opt/homebrew/bin:$PATH"; go test ./internal/cli/ -v && go build ./...`
Expected: PASS and clean build.

- [ ] **Step 5: Commit**

```bash
git add embed.go internal/cli/skill.go internal/cli/skill_test.go internal/cli/root.go
git commit -m "feat(skills): embed skills and add trello skill list/install"
```

---

### Task 3: `tl` short-alias entrypoint

**Files:**
- Create: `cmd/tl/main.go`

**Interfaces:** none new — reuses `cli.NewRootCmd` and `output.HandleError`.

- [ ] **Step 1: Write the entrypoint**

`cmd/tl/main.go`:
```go
package main

import (
	"os"

	"github.com/Broco98/trello-cli/internal/cli"
	"github.com/Broco98/trello-cli/internal/output"
)

var version = "dev"

func main() {
	root := cli.NewRootCmd(version)
	if err := root.Execute(); err != nil {
		os.Exit(output.HandleError(os.Stderr, err, cli.JSONMode()))
	}
}
```

- [ ] **Step 2: Build both binaries to verify**

Run: `export PATH="/opt/homebrew/bin:$PATH"; go build -o /tmp/tl ./cmd/tl && /tmp/tl --help | head -3`
Expected: builds; help prints (commands include `skill`).

- [ ] **Step 3: Commit**

```bash
git add cmd/tl/
git commit -m "feat: add tl short-alias entrypoint"
```

---

### Task 4: README + final verification

**Files:**
- Modify: `README.md`

- [ ] **Step 1: Update README**

Add to `README.md`:
- In **Install**: mention `go install github.com/Broco98/trello-cli/cmd/tl@latest` to also get the short `tl` command; note `trello` and `tl` are identical.
- A new **Skills** section documenting:
  - `trello skill list` (and `--json`)
  - `trello skill install [name...]` with `--project` / `--dir` / `--force`, default target `~/.claude/skills/`, and that it teaches an agent to drive trello-cli.
- Add a `skill` row to the command reference table.

- [ ] **Step 2: Full verification**

Run:
```bash
export PATH="/opt/homebrew/bin:$PATH"
go build ./... && go test ./... && go vet ./...
go build -o /tmp/trello ./cmd/trello
/tmp/trello skill list
d=$(mktemp -d); /tmp/trello skill install --dir "$d" && ls "$d"/trello-cli/
```
Expected: build/test/vet green; `skill list` shows `trello-cli`; install writes `SKILL.md` + `references/` into the temp dir.

- [ ] **Step 3: Commit**

```bash
git add README.md
git commit -m "docs: document skill command and tl alias"
```

---

## Self-Review
- **Spec coverage:** embed (Task 2 embed.go) ✓; `skill list`/`install` with `--project`/`--dir`/`--force` + default `~/.claude/skills` (Task 2) ✓; offline/no-auth (skill cmds never call newContext) ✓; install-all when no name (Task 2) ✓; exit codes 2/4/1 (Task 2) ✓; `tl` (Task 3) ✓; single-source skills/ (Task 2 embeds root skills/) ✓; README + tl install (Task 4) ✓.
- **Placeholder scan:** none; all code complete.
- **Type consistency:** `skills.Skill/List/Install/ErrNotFound/ErrExists`, `rootpkg.Skills`, `OutputOpts.emitJSON`, `output.PrintJSON/PrintTable/NewError`, exit consts — consistent across tasks.
- **Import note:** `internal/cli/skill.go` imports the module-root package as `rootpkg "github.com/Broco98/trello-cli"`; no cycle (root pkg imports only `embed`).
