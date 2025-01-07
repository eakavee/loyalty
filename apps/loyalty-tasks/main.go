package main

import (
	"context"
	"fmt"
	"os"

	commands "oolio/loyalty-tasks/commands"

	"github.com/peterbourgon/ff/v4"
	"github.com/peterbourgon/ff/v4/ffhelp"
)

var (
	rootFlags = ff.NewFlagSet("loyalty")
	// verbose   = rootFlags.Bool('v', "verbose", "increase log verbosity")
)

func main() {
	rootCmd := &ff.Command{
		Name:  "loyalty",
		Usage: "loyalty [FLAGS] <SUBCOMMAND>",
		Flags: rootFlags,
	}

	rootCmd.Subcommands = append(rootCmd.Subcommands, new(commands.MigrateCmd).MigrateCmd(rootFlags), commands.OrgScanCmd(rootFlags), commands.TaskScanCmd(rootFlags))
	if err := rootCmd.ParseAndRun(context.Background(), os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "%s\n", ffhelp.Command(rootCmd))
		fmt.Fprintf(os.Stderr, "error: %s\n", err)
		os.Exit(0)
	}
}
