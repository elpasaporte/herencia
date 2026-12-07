// Package split is the command that splits a secret into shares.
package split

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/elpasaporte/herencia/internal/domain/bundle"
	"github.com/elpasaporte/herencia/internal/infra/files"
	"github.com/elpasaporte/herencia/internal/infra/pdf"
)

// ErrHolders reports a list of holders that does not name one person per share.
var ErrHolders = errors.New("give --holder once for every share, or not at all")

// Command returns the split command.
func Command() *cli.Command {
	return &cli.Command{
		Name:  "split",
		Usage: "encrypt a file and split its key into shares, one PDF for each person",
		Description: "Encrypts the file with age to a new random key, splits only that key into --shares\n" +
			"Shamir shares of which --threshold open it, and writes <name>.age and one PDF per share.\n" +
			"An encrypted secret up to 4 KiB is also printed on every share, so the papers alone are enough.",
		Flags: []cli.Flag{
			&cli.StringFlag{
				Name:      "in",
				Aliases:   []string{"i"},
				Usage:     "the file to split (- for standard input)",
				Required:  true,
				TakesFile: true,
			},
			&cli.IntFlag{
				Name:     "threshold",
				Aliases:  []string{"k"},
				Usage:    "how many shares open the secret (at least 2)",
				Required: true,
			},
			&cli.IntFlag{
				Name:     "shares",
				Aliases:  []string{"n"},
				Usage:    "how many shares to make (at most 255)",
				Required: true,
			},
			&cli.StringFlag{
				Name:      "out-dir",
				Aliases:   []string{"d"},
				Usage:     "the folder to write into",
				Value:     ".",
				TakesFile: true,
			},
			&cli.StringFlag{
				Name:  "name",
				Usage: "what the secret is called on the papers and in the file names (default: the file's name)",
			},
			&cli.StringSliceFlag{
				Name:  "holder",
				Usage: "who keeps each share, in order; give it once per share",
			},
			&cli.StringFlag{
				Name:  "note",
				Usage: "a note printed on every share, such as where the .age file is kept",
			},
			&cli.BoolFlag{
				Name: "text",
				Usage: "also write each share as a text file, with what its paper prints, " +
					"for a holder who keeps it on an encrypted device",
			},
		},
		Action: run,
	}
}

func run(_ context.Context, cmd *cli.Command) error {
	threshold, total := cmd.Int("threshold"), cmd.Int("shares")

	holders := cmd.StringSlice("holder")
	if len(holders) != 0 && len(holders) != total {
		return fmt.Errorf("%w: %d holders for %d shares", ErrHolders, len(holders), total)
	}

	in := cmd.String("in")

	secret, err := files.Read(in, cmd.Root().Reader)
	if err != nil {
		return err
	}

	name := cmd.String("name")
	if name == "" {
		name = defaultName(in)
	}

	b, err := bundle.Make(secret, threshold, total)
	if err != nil {
		return err
	}

	written, err := write(cmd, b, name, holders)
	if err != nil {
		for _, path := range written {
			_ = os.Remove(path)
		}

		return err
	}

	report := cmd.Root().ErrWriter
	_, _ = fmt.Fprintf(report, "set %s: %d shares, any %d open the secret\n", b.Shares[0].Set, total, threshold)

	for _, path := range written {
		_, _ = fmt.Fprintln(report, "wrote", path)
	}

	if b.Codes == nil {
		_, _ = fmt.Fprintf(report, "the encrypted secret is %d octets, too large to print: keep %s.age safe, "+
			"it is needed with the shares\n", len(b.Ciphertext), name)
	}

	_, _ = fmt.Fprintln(report, "print each share, give it to its holder, then delete the PDFs: "+
		"never keep them in a cloud drive")

	return nil
}

// write writes the .age file and every share, and returns what it wrote,
// also when it fails, so the caller can take it away.
func write(cmd *cli.Command, b bundle.Bundle, name string, holders []string) ([]string, error) {
	dir := cmd.String("out-dir")
	encrypted := name + ".age"
	stem := strings.TrimSuffix(name, filepath.Ext(name))
	created := time.Now()

	var written []string

	path := filepath.Join(dir, encrypted)
	if err := files.Write(path, nil, b.Ciphertext); err != nil {
		return written, err
	}

	written = append(written, path)

	for i, share := range b.Shares {
		base := filepath.Join(dir, fmt.Sprintf("%s-share-%d-of-%d", stem, share.Index, share.Total))
		sheet := pdf.Sheet{
			Share:     share,
			Holder:    "",
			Secret:    name,
			Encrypted: encrypted,
			Note:      cmd.String("note"),
			Codes:     b.Codes,
			Created:   created,
		}

		if len(holders) > 0 {
			sheet.Holder = holders[i]
		}

		err := files.Create(base+".pdf", func(w io.Writer) error { return pdf.Render(w, sheet) })
		if err != nil {
			return written, err
		}

		written = append(written, base+".pdf")

		if !cmd.Bool("text") {
			continue
		}

		text := strings.Join(append([]string{share.String()}, b.Codes...), "\n") + "\n"
		if err := files.Write(base+".txt", nil, []byte(text)); err != nil {
			return written, err
		}

		written = append(written, base+".txt")
	}

	return written, nil
}

// defaultName names the secret after its file, or "secret" for standard input.
func defaultName(in string) string {
	if in == files.Stdio {
		return "secret"
	}

	return filepath.Base(in)
}
