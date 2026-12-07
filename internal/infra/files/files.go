// Package files reads herencia's inputs and writes its outputs, only ever to
// new files that only their owner can read.
package files

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	// Stdio names standard input or output in place of a file.
	Stdio = "-"
	// private lets only the owner read a file.
	private = 0o600
)

// Read reads the file at path, or standard input for Stdio.
func Read(path string, stdin io.Reader) ([]byte, error) {
	if path == Stdio {
		data, err := io.ReadAll(stdin)
		if err != nil {
			return nil, fmt.Errorf("reading standard input: %w", err)
		}

		return data, nil
	}

	data, err := os.ReadFile(path) //nolint:gosec // the user names the file to read
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", path, err)
	}

	return data, nil
}

// ReadText reads every path, standard input for Stdio, as one text.
func ReadText(paths []string, stdin io.Reader) (string, error) {
	var text strings.Builder

	for _, path := range paths {
		data, err := Read(path, stdin)
		if err != nil {
			return "", err
		}

		text.Write(data)
		text.WriteByte('\n')
	}

	return text.String(), nil
}

// Write writes data to a new file at path, or to standard output for Stdio.
// It refuses a file that exists.
func Write(path string, stdout io.Writer, data []byte) error {
	if path == Stdio {
		if _, err := stdout.Write(data); err != nil {
			return fmt.Errorf("writing standard output: %w", err)
		}

		return nil
	}

	return Create(path, func(w io.Writer) error {
		_, err := w.Write(data)

		return err //nolint:wrapcheck // Create names the file in the error
	})
}

// Create makes a new file at path, which must not exist, writes it with fill,
// and removes it again when fill or closing fails.
func Create(path string, fill func(io.Writer) error) (err error) {
	//nolint:gosec // the user names the file to write
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, private)
	if err != nil {
		return fmt.Errorf("creating %s: %w", path, err)
	}

	defer func() {
		err = errors.Join(err, file.Close())
		if err != nil {
			_ = os.Remove(path)
		}
	}()

	if err := fill(file); err != nil {
		return fmt.Errorf("writing %s: %w", path, err)
	}

	return nil
}
