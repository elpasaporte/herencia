// Package verify is the command that checks shares without opening the secret.
package verify

import (
	"context"
	"errors"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/elpasaporte/herencia/internal/cmd/combine"
	"github.com/elpasaporte/herencia/internal/domain/bundle"
	"github.com/elpasaporte/herencia/internal/domain/shares"
	"github.com/elpasaporte/herencia/internal/infra/files"
)

// ErrChanged reports shares that do not fit the others.
var ErrChanged = errors.New("some shares were changed")

// Command returns the verify command.
func Command() *cli.Command {
	return &cli.Command{
		Name:  "verify",
		Usage: "check shares, and that they open the secret, without writing it anywhere",
		Description: "Reads the scanned or typed codes like combine and reports each share. With fewer shares\n" +
			"than the threshold it checks that each reads correctly; with enough, it also checks that they\n" +
			"combine to the key they were made from and, given the encrypted secret, that it opens.\n" +
			"It prints nothing secret.",
		Flags: []cli.Flag{
			&cli.StringSliceFlag{
				Name:      "in",
				Aliases:   []string{"i"},
				Usage:     "a file of scanned or typed codes; give it once per file (- for standard input)",
				Value:     []string{files.Stdio},
				TakesFile: true,
			},
			&cli.StringFlag{
				Name:      "encrypted",
				Aliases:   []string{"e"},
				Usage:     "the .age file split wrote (default: the C codes in the scanned text, if any)",
				TakesFile: true,
			},
		},
		Action: run,
	}
}

func run(_ context.Context, cmd *cli.Command) error {
	scanned, ciphertext, err := combine.Read(cmd)
	if err != nil {
		return err
	}

	if len(scanned.Shares) == 0 {
		return fmt.Errorf("%w: the text holds no share", shares.ErrTooFew)
	}

	out := cmd.Root().Writer

	for _, s := range scanned.Shares {
		_, _ = fmt.Fprintf(out, "%s, set %s, any %d open: reads correctly\n", s.Label(), s.Set, s.Threshold)
	}

	result, err := bundle.Recover(scanned, ciphertext)

	switch {
	case errors.Is(err, shares.ErrTooFew):
		_, _ = fmt.Fprintf(out, "%v; with %d shares, verify also checks that they open the secret\n",
			err, scanned.Shares[0].Threshold)

		return nil
	case err != nil:
		return err
	}

	_, _ = fmt.Fprintf(out, "shares %v combine to the key they were made from\n", result.Recovery.Agree)

	if result.Plaintext != nil {
		_, _ = fmt.Fprintf(out, "the encrypted secret opens: %d octets\n", len(result.Plaintext))
	} else {
		_, _ = fmt.Fprintln(out, "no encrypted secret given: only the key was checked")
	}

	if len(result.Recovery.Disagree) > 0 {
		return fmt.Errorf("%w: shares %v do not fit the others", ErrChanged, result.Recovery.Disagree)
	}

	return nil
}
