package cli

import (
	"context"
	"fmt"
	"io"
	"os"

	"github.com/Broco98/trello-cli/internal/auth"
	"github.com/Broco98/trello-cli/internal/ioutil"
	"github.com/Broco98/trello-cli/internal/trello"
	"github.com/spf13/cobra"
)

func renderAuthStatus(w io.Writer, c auth.Creds, me trello.Member) {
	fmt.Fprintf(w, "Logged in as %s. credential source: %s\n", me.Username, c.Source)
}

func newAuthCmd() *cobra.Command {
	cmd := &cobra.Command{Use: "auth", Short: "Authenticate with Trello"}

	var apiKey, tokenFile string
	login := &cobra.Command{
		Use:   "login",
		Short: "Store Trello credentials (token read from stdin or --token-file)",
		RunE: func(c *cobra.Command, _ []string) error {
			var tokenReader io.Reader = c.InOrStdin()
			if tokenFile != "" {
				f, err := os.Open(tokenFile)
				if err != nil {
					return err
				}
				defer f.Close()
				tokenReader = f
			}
			token, err := ioutil.ReadSecret(tokenReader)
			if err != nil {
				return err
			}
			if apiKey == "" || token == "" {
				return fmt.Errorf("both --api-key and a token (stdin/--token-file) are required")
			}
			warned, err := auth.Save(apiKey, token)
			if err != nil {
				return err
			}
			if warned {
				fmt.Fprintln(c.ErrOrStderr(), "warning: OS keychain unavailable; stored credentials in a PLAINTEXT file (chmod 600). Prefer env vars or a working keychain.")
			}
			fmt.Fprintln(c.ErrOrStderr(), "Saved Trello credentials.")
			return nil
		},
	}
	login.Flags().StringVar(&apiKey, "api-key", "", "Trello API key")
	login.Flags().StringVar(&tokenFile, "token-file", "", "read token from this file instead of stdin")

	logout := &cobra.Command{
		Use:   "logout",
		Short: "Remove stored credentials",
		RunE: func(c *cobra.Command, _ []string) error {
			if err := auth.Delete(); err != nil {
				return err
			}
			fmt.Fprintln(c.ErrOrStderr(), "Removed stored credentials.")
			return nil
		},
	}

	status := &cobra.Command{
		Use:   "status",
		Short: "Show which credential source and account are active",
		RunE: func(c *cobra.Command, _ []string) error {
			cc, err := newContext()
			if err != nil {
				return err
			}
			me, err := cc.Client.GetMe(context.Background())
			if err != nil {
				return err
			}
			renderAuthStatus(c.OutOrStdout(), cc.Creds, me)
			return nil
		},
	}

	cmd.AddCommand(login, logout, status)
	return cmd
}
