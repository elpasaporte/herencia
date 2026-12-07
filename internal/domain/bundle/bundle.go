// Package bundle is herencia's whole method: encrypt a secret with age to a
// fresh key, split only that key into shares, and later put the key back
// together from scanned or typed shares and open the secret.
package bundle

import (
	"bytes"
	"errors"
	"fmt"
	"strings"

	"github.com/elpasaporte/herencia/internal/domain/codes"
	"github.com/elpasaporte/herencia/internal/domain/envelope"
	"github.com/elpasaporte/herencia/internal/domain/shares"
)

const (
	// EmbedLimit is the largest encrypted secret that every share's paper
	// also carries as codes, so the paper alone is enough: sixteen codes,
	// four pages. age's post-quantum header takes about 1.6 KiB of it, which
	// leaves room for a passphrase and a few notes. A larger secret lives
	// only in its .age file.
	EmbedLimit = 16 * codes.ChunkSize
	// proofLimit bounds the combinations Make tries before it returns.
	proofLimit = 1000
)

var (
	// ErrNoCodes reports text with no herencia code in it.
	ErrNoCodes = errors.New("no herencia codes in the text")
	// ErrUnknownCode reports a code of another kind or a newer version.
	ErrUnknownCode = errors.New("not a code this herencia reads")
	// ErrNoCiphertext reports shares without the encrypted secret to open.
	ErrNoCiphertext = errors.New("no encrypted secret: give the .age file, or scan the C codes")
	// ErrOtherSet reports an encrypted secret from another split than the shares.
	ErrOtherSet = errors.New("the encrypted secret belongs to another set of shares")

	errProof = errors.New("a combination of the new shares gives another secret")
)

// Bundle is the result of a split: what goes to each person, and what is kept beside.
type Bundle struct {
	// Shares are the shares, one for each person.
	Shares []shares.Share
	// Ciphertext is the secret encrypted with age, safe to keep anywhere.
	Ciphertext []byte
	// Codes are the ciphertext as QR payloads, or nil when it is larger than EmbedLimit.
	Codes []string
}

// Make encrypts secret, splits its key into total shares of which threshold
// open it, and proves that the shares do before it returns.
func Make(secret []byte, threshold, total int) (Bundle, error) {
	key := envelope.NewKey()

	ciphertext, err := envelope.Seal(secret, key)
	if err != nil {
		return Bundle{}, err
	}

	list, err := shares.Split(key[:], threshold, total)
	if err != nil {
		return Bundle{}, fmt.Errorf("splitting the key: %w", err)
	}

	b := Bundle{Shares: list, Ciphertext: ciphertext, Codes: nil}
	if len(ciphertext) <= EmbedLimit {
		b.Codes = codes.Split(list[0].Set, ciphertext)
	}

	if err := prove(b, secret); err != nil {
		return Bundle{}, fmt.Errorf("the new shares do not open the secret: %w", err)
	}

	return b, nil
}

// prove reads every share and code back from its text, opens the secret
// with the first threshold shares (from the printed codes when there are
// any), and checks that the first proofLimit combinations make the same key.
func prove(b Bundle, secret []byte) error {
	var text strings.Builder

	for _, s := range b.Shares {
		text.WriteString(s.String() + "\n")
	}

	for _, c := range b.Codes {
		text.WriteString(c + "\n")
	}

	scanned, err := Scan(text.String())
	if err != nil {
		return err
	}

	threshold := b.Shares[0].Threshold

	first, err := Recover(Scanned{Shares: scanned.Shares[:threshold], Codes: scanned.Codes}, nil)
	if err == nil && b.Codes == nil {
		first.Plaintext, err = envelope.Open(b.Ciphertext, first.Key)
	}

	if err != nil {
		return err
	}

	if !bytes.Equal(first.Plaintext, secret) {
		return errProof
	}

	return sameKey(scanned.Shares, threshold, first.Key)
}

// sameKey checks that the first proofLimit combinations of threshold shares all make key.
func sameKey(list []shares.Share, threshold int, key envelope.Key) error {
	tried := 0

	for subset := range shares.Subsets(len(list), threshold) {
		if tried == proofLimit {
			break
		}

		tried++

		chosen := Scanned{Shares: make([]shares.Share, 0, threshold), Codes: nil}
		for _, i := range subset {
			chosen.Shares = append(chosen.Shares, list[i])
		}

		result, err := Recover(chosen, nil)
		if err != nil {
			return err
		}

		if result.Key != key {
			return errProof
		}
	}

	return nil
}

// Scanned is what Scan found in a text.
type Scanned struct {
	// Shares are the shares, in the order found.
	Shares []shares.Share
	// Codes are the payloads of the encrypted secret.
	Codes []string
}

// Scan reads every herencia code in text: the lines a QR reader wrote, one
// per code in any order, or shares typed back by hand. Case, white space and
// line breaks do not matter; anything else in the text is an error, so a
// mistyped code is never skipped in silence.
func Scan(text string) (Scanned, error) {
	pieces := strings.Split(shares.Normalize(text), shares.Marker)
	if pieces[0] != "" {
		return Scanned{}, fmt.Errorf("%w: %q comes before the first code", ErrUnknownCode, shorten(pieces[0]))
	}

	if len(pieces) == 1 {
		return Scanned{}, ErrNoCodes
	}

	var out Scanned

	for i, piece := range pieces[1:] {
		code := shares.Marker + piece

		switch {
		case strings.HasPrefix(code, shares.Prefix):
			s, err := shares.Parse(code)
			if err != nil {
				return Scanned{}, fmt.Errorf("code %d: %w", i+1, err)
			}

			out.Shares = append(out.Shares, s)
		case strings.HasPrefix(code, codes.Prefix):
			out.Codes = append(out.Codes, code)
		default:
			return Scanned{}, fmt.Errorf("code %d: %w: %s", i+1, ErrUnknownCode, shorten(code))
		}
	}

	return out, nil
}

func shorten(text string) string {
	const most = 24

	if len(text) <= most {
		return text
	}

	return text[:most] + "..."
}

// Result is a recovered key and, when the encrypted secret was there, the secret.
type Result struct {
	// Recovery tells which shares agree with the key.
	Recovery shares.Recovery
	// Key is the age key the shares made.
	Key envelope.Key
	// Plaintext is the secret, or nil when there was no encrypted secret to open.
	Plaintext []byte
}

// Recover puts the key back together from the scanned shares and opens the
// encrypted secret: ciphertext when it is given, else the scanned codes.
// Without either it returns the key alone, and Plaintext is nil.
func Recover(scanned Scanned, ciphertext []byte) (Result, error) {
	recovery, err := shares.Combine(scanned.Shares)
	if err != nil {
		return Result{}, err
	}

	var key envelope.Key
	if len(recovery.Secret) != len(key) {
		return Result{}, fmt.Errorf("%w: the shares hold %d octets, not a key", shares.ErrMalformed, len(recovery.Secret))
	}

	copy(key[:], recovery.Secret)

	result := Result{Recovery: recovery, Key: key, Plaintext: nil}

	if ciphertext == nil && scanned.Codes != nil {
		set, data, err := codes.Join(scanned.Codes)
		if err != nil {
			return Result{}, err
		}

		if set != scanned.Shares[0].Set.String() {
			return Result{}, fmt.Errorf("%w: codes of set %s, shares of set %s", ErrOtherSet, set, scanned.Shares[0].Set)
		}

		ciphertext = data
	}

	if ciphertext == nil {
		return result, nil
	}

	result.Plaintext, err = envelope.Open(ciphertext, key)
	if err != nil {
		return Result{}, err
	}

	return result, nil
}
