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
