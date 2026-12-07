// Package cmd builds herencia's command tree.
package cmd

import (
	"context"
	"fmt"
	"os"
	"os/signal"

	"github.com/carlmjohnson/versioninfo"
	"github.com/urfave/cli/v3"

	"github.com/elpasaporte/herencia/internal/cmd/combine"
	"github.com/elpasaporte/herencia/internal/cmd/split"
	"github.com/elpasaporte/herencia/internal/cmd/verify"
)

// Command returns the root command.
func Command() *cli.Command {
	return &cli.Command{
		Name:    "herencia",
		Usage:   "split a secret into shares for trusted people, and open it again from enough of them",
		Version: versioninfo.Short(),
		Commands: []*cli.Command{
			split.Command(),
			combine.Command(),
			verify.Command(),
		},
	}
}

// Execute runs herencia with the process arguments and exits non-zero on error.
func Execute() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)

	err := Command().Run(ctx, os.Args)

	stop()

	if err != nil {
		_, _ = fmt.Fprintln(os.Stderr, "herencia:", err)

		os.Exit(1)
	}
}
