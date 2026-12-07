// Package codes cuts a small encrypted secret into QR code payloads, so each
// share's paper can carry it, and joins scanned payloads back in any order.
//
// It is adapted from respaldo's qrchunk package
// (github.com/elpasaporte/respaldo, internal/domain/qrchunk), with the set ID
// of the shares in place of respaldo's kind:
//
//	HERENCIA:1:C:<set id>:<index>/<total>:<CRC-24 of all the data>:<base16 chunk>
package codes

import (
	"encoding/hex"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/elpasaporte/herencia/internal/domain/shares"
)

const (
	// Prefix starts every code of the encrypted secret.
	Prefix = shares.Marker + shares.Version + ":C:"
	// ChunkSize is how many octets of the encrypted secret one code holds,
	// the size respaldo uses: a code a phone scans from paper at once.
	ChunkSize = 256
)

const (
	fieldCount = 4 // set, sequence, checksum, data
	crcDigits  = 6
)

var (
	// ErrMalformed reports a payload that does not follow the format.
	ErrMalformed = errors.New("malformed code of the encrypted secret")
	// ErrIncomplete reports a set with codes missing, changed, or from different sets.
	ErrIncomplete = errors.New("incomplete codes of the encrypted secret")
)

// Split cuts data into payloads of at most ChunkSize octets each.
func Split(set shares.SetID, data []byte) []string {
	parts := slices.Collect(slices.Chunk(data, ChunkSize))
	crc := shares.CRC24(data)
	out := make([]string, 0, len(parts))

	for i, part := range parts {
		out = append(out, fmt.Sprintf("%s%s:%d/%d:%0*X:%X", Prefix, set, i+1, len(parts), crcDigits, crc, part))
	}

	return out
}

type chunk struct {
	set   string
	index int
	total int
	crc   string
	data  []byte
}

// Join puts scanned payloads back together, in any order and with repeats.
// It returns the set ID they belong to and the data.
func Join(payloads []string) (string, []byte, error) {
	set := map[int]chunk{}

	var first chunk

	for i, payload := range payloads {
		c, err := parse(payload)
		if err != nil {
			return "", nil, err
		}

		if i == 0 {
			first = c
		}

		if c.set != first.set || c.total != first.total || c.crc != first.crc {
			return "", nil, fmt.Errorf("%w: codes of sets %s and %s", ErrIncomplete, first.set, c.set)
		}

		set[c.index] = c
	}

	if len(set) == 0 {
		return "", nil, fmt.Errorf("%w: no codes", ErrIncomplete)
	}

	data, err := assemble(set, first)
	if err != nil {
		return "", nil, err
	}

	return first.set, data, nil
}

// assemble puts the chunks in order and checks the whole against their CRC-24.
func assemble(set map[int]chunk, first chunk) ([]byte, error) {
	var data []byte

	for i := 1; i <= first.total; i++ {
		c, ok := set[i]
		if !ok {
			return nil, fmt.Errorf("%w: code %d of %d is missing", ErrIncomplete, i, first.total)
		}

		data = append(data, c.data...)
	}

	if got := fmt.Sprintf("%0*X", crcDigits, shares.CRC24(data)); got != first.crc {
		return nil, fmt.Errorf("%w: the data has CRC %s, the codes say %s", ErrIncomplete, got, first.crc)
	}

	return data, nil
}

func parse(payload string) (chunk, error) {
	payload = shares.Normalize(payload)

	rest, ok := strings.CutPrefix(payload, Prefix)
	if !ok {
		return chunk{}, fmt.Errorf("%w: it does not start with %s", ErrMalformed, Prefix)
	}

	fields := strings.Split(rest, ":")
	if len(fields) != fieldCount {
		return chunk{}, fmt.Errorf("%w: %d fields after %s, want %d", ErrMalformed, len(fields), Prefix, fieldCount)
	}

	index, total, err := shares.Sequence(fields[1])
	if err != nil {
		return chunk{}, fmt.Errorf("%w: %w", ErrMalformed, err)
	}

	if len(fields[2]) != crcDigits {
		return chunk{}, fmt.Errorf("%w: bad checksum %q", ErrMalformed, fields[2])
	}

	data, err := hex.DecodeString(fields[3])
	if err != nil {
		return chunk{}, fmt.Errorf("%w: %w", ErrMalformed, err)
	}

	return chunk{set: fields[0], index: index, total: total, crc: fields[2], data: data}, nil
}
