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
