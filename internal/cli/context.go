package cli

import (
	"context"
	"io"
	"os"
	"strings"

	"github.com/Broco98/trello-cli/internal/auth"
	"github.com/Broco98/trello-cli/internal/config"
	"github.com/Broco98/trello-cli/internal/output"
	"github.com/Broco98/trello-cli/internal/resolve"
	"github.com/Broco98/trello-cli/internal/trello"
	"github.com/spf13/cobra"
)

type OutputOpts struct {
	JSON    bool
	Fields  []string
	Jq      string
	NoColor bool
	Pretty  bool
}

type CmdContext struct {
	Client *trello.Client
	Config config.Config
	Creds  auth.Creds
	Out    OutputOpts
}

func newContext() (*CmdContext, error) {
	creds, err := auth.Resolve("", "")
	if err != nil {
		return nil, err
	}
	cfg, err := config.Load()
	if err != nil {
		return nil, err
	}
	client := trello.New(creds.Key, creds.Token)
	if base := os.Getenv("TRELLO_API_BASE_URL"); base != "" {
		client = client.WithBaseURL(base)
	}
	return &CmdContext{
		Client: client,
		Config: cfg,
		Creds:  creds,
		Out: OutputOpts{
			JSON:    flagJSON,
			Fields:  parseFields(flagFields),
			Jq:      flagJq,
			NoColor: flagNoColor,
			Pretty:  output.IsTTY(os.Stdout),
		},
	}, nil
}

// emitJSON is the single JSON output path (projection + pretty).
// Task 19 extends this with --jq.
func (o OutputOpts) emitJSON(w io.Writer, v any) error {
	if o.Jq != "" {
		return output.RunJQ(w, output.Project(v, o.Fields), o.Jq, o.Pretty)
	}
	return output.PrintJSON(w, v, o.Fields, o.Pretty)
}

func parseFields(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if t := strings.TrimSpace(p); t != "" {
			out = append(out, t)
		}
	}
	return out
}

func (cc *CmdContext) boardID(ctx context.Context, ref string) (string, error) {
	if ref == "" {
		ref = cc.Config.DefaultBoard
	}
	if ref == "" {
		return "", output.NewError(output.ExitUsage, "no board specified: pass --board or run `trello board set-default <board>`")
	}
	if resolve.LooksLikeID(ref) {
		return ref, nil
	}
	boards, err := cc.Client.GetBoards(ctx)
	if err != nil {
		return "", err
	}
	b, err := resolve.MatchBoard(boards, ref)
	if err != nil {
		return "", err
	}
	return b.ID, nil
}

// exactArgs wraps cobra.ExactArgs so arg-count errors exit with code 2.
func exactArgs(n int) cobra.PositionalArgs {
	return func(c *cobra.Command, args []string) error {
		if err := cobra.ExactArgs(n)(c, args); err != nil {
			return &output.CLIError{Code: output.ExitUsage, Message: err.Error()}
		}
		return nil
	}
}
