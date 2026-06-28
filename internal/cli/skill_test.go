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
