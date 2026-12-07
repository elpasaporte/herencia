// Package combine is the command that opens a secret from enough shares.
package combine

import (
	"context"
	"fmt"

	"github.com/urfave/cli/v3"

	"github.com/elpasaporte/herencia/internal/domain/bundle"
	"github.com/elpasaporte/herencia/internal/infra/files"
)

// Command returns the combine command.
func Command() *cli.Command {
	return &cli.Command{
		Name:  "combine",
		Usage: "open the secret from enough shares",
		Description: "Reads the scanned or typed shares, one code per line in any order, puts the key back\n" +
			"together, checks it, and decrypts the secret: from --encrypted, or from the C codes scanned\n" +
			"into the same text. With --identity it writes the age key instead, for the age tool.",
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
				Usage:     "the .age file split wrote (default: the C codes in the scanned text)",
				TakesFile: true,
			},
			&cli.StringFlag{
				Name:      "out",
				Aliases:   []string{"o"},
				Usage:     "where to write the secret; it must not exist (- for standard output)",
				Value:     files.Stdio,
				TakesFile: true,
			},
			&cli.BoolFlag{
				Name:  "identity",
				Usage: "write the age identity (AGE-SECRET-KEY-PQ-1...) instead of the secret",
			},
		},
		Action: run,
	}
}

func run(_ context.Context, cmd *cli.Command) error {
	scanned, ciphertext, err := Read(cmd)
	if err != nil {
		return err
	}

	if cmd.Bool("identity") {
		ciphertext, scanned.Codes = nil, nil
	}

	result, err := bundle.Recover(scanned, ciphertext)
	if err != nil {
		return fmt.Errorf("opening the secret: %w", err)
	}

	out := result.Plaintext

	switch {
	case cmd.Bool("identity"):
		out = []byte(result.Key.Identity() + "\n")
	case out == nil:
		return bundle.ErrNoCiphertext
	}

	report := cmd.Root().ErrWriter
	first := scanned.Shares[0]
	_, _ = fmt.Fprintf(report, "set %s: shares %v agree\n", first.Set, result.Recovery.Agree)

	if len(result.Recovery.Disagree) > 0 {
		_, _ = fmt.Fprintf(report, "warning: shares %v do not fit the others: they were changed, "+
			"so ask their holders for a new copy\n", result.Recovery.Disagree)
	}

	return files.Write(cmd.String("out"), cmd.Root().Writer, out)
}

// Read reads the scanned text of every --in and, when it is given, the
// --encrypted file.
func Read(cmd *cli.Command) (bundle.Scanned, []byte, error) {
	stdin := cmd.Root().Reader

	text, err := files.ReadText(cmd.StringSlice("in"), stdin)
	if err != nil {
		return bundle.Scanned{}, nil, err
	}

	scanned, err := bundle.Scan(text)
	if err != nil {
		return bundle.Scanned{}, nil, fmt.Errorf("reading the codes: %w", err)
	}

	var ciphertext []byte

	if path := cmd.String("encrypted"); path != "" {
		ciphertext, err = files.Read(path, stdin)
		if err != nil {
			return bundle.Scanned{}, nil, err
		}
	}

	return scanned, ciphertext, nil
}
