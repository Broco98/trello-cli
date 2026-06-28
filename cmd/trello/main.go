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
