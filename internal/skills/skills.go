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
