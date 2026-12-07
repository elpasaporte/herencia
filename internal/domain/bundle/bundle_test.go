package bundle_test

import (
	"bytes"
	"crypto/rand"
	"errors"
	"strings"
	"testing"

	"github.com/elpasaporte/herencia/internal/domain/bundle"
	"github.com/elpasaporte/herencia/internal/domain/envelope"
	"github.com/elpasaporte/herencia/internal/domain/shares"
)

// text writes shares and codes as a QR reader would, one per line.
func text(list []shares.Share, codes []string) string {
	lines := make([]string, 0, len(list)+len(codes))
	for _, s := range list {
		lines = append(lines, s.String())
	}

	return strings.Join(append(lines, codes...), "\n")
}

func TestSmallSecretOnPaper(t *testing.T) {
	t.Parallel()

	secret := []byte("correct horse battery staple\n")

	b, err := bundle.Make(secret, 2, 3)
	if err != nil {
		t.Fatalf("Make: %v", err)
	}

	if b.Codes == nil {
		t.Fatal("a small secret is not printed on the shares")
	}

	scanned, err := bundle.Scan(text([]shares.Share{b.Shares[2], b.Shares[0]}, b.Codes))
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}

	got, err := bundle.Recover(scanned, nil)
	if err != nil {
		t.Fatalf("Recover: %v", err)
	}

	if !bytes.Equal(got.Plaintext, secret) {
		t.Fatalf("Recover = %q, want %q", got.Plaintext, secret)
	}
}

func TestLargeSecretInFile(t *testing.T) {
	t.Parallel()

	secret := make([]byte, 64*1024)
	_, _ = rand.Read(secret)

	b, err := bundle.Make(secret, 3, 4)
	if err != nil {
		t.Fatalf("Make: %v", err)
	}

	if b.Codes != nil {
		t.Fatal("a large secret is printed on the shares")
	}

	scanned, err := bundle.Scan(text(b.Shares[1:], nil))
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}

	// Without the file, the shares give the key alone.
	keyOnly, err := bundle.Recover(scanned, nil)
	if err != nil || keyOnly.Plaintext != nil {
		t.Fatalf("Recover without the file = %v, %v", keyOnly.Plaintext != nil, err)
	}

	got, err := bundle.Recover(scanned, b.Ciphertext)
	if err != nil || !bytes.Equal(got.Plaintext, secret) {
		t.Fatalf("Recover with the file: %v", err)
	}

	if got.Key != keyOnly.Key {
		t.Fatal("the key differs with and without the file")
	}

	changed := bytes.Clone(b.Ciphertext)
	changed[len(changed)/2] ^= 1

	if _, err := bundle.Recover(scanned, changed); !errors.Is(err, envelope.ErrOpen) {
		t.Fatalf("Recover of a changed file: %v, want ErrOpen", err)
	}
}

func TestCodesOfAnotherSet(t *testing.T) {
	t.Parallel()

	one, err := bundle.Make([]byte("one"), 2, 2)
	if err != nil {
		t.Fatal(err)
	}

	other, err := bundle.Make([]byte("two"), 2, 2)
	if err != nil {
		t.Fatal(err)
	}

	scanned, err := bundle.Scan(text(one.Shares, other.Codes))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := bundle.Recover(scanned, nil); !errors.Is(err, bundle.ErrOtherSet) {
		t.Fatalf("Recover: %v, want ErrOtherSet", err)
	}
}

func TestScan(t *testing.T) {
	t.Parallel()

	b, err := bundle.Make([]byte("secret"), 2, 2)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		text string
		want error
	}{
		{text: "", want: bundle.ErrNoCodes},
		{text: "notes\n" + b.Shares[0].String(), want: bundle.ErrUnknownCode},
		{text: b.Shares[0].String() + "\nHERENCIA:9:S:00", want: bundle.ErrUnknownCode},
		{text: b.Shares[0].String() + "\nHERENCIA:1:S:00", want: shares.ErrMalformed},
	} {
		if _, err := bundle.Scan(tc.text); !errors.Is(err, tc.want) {
			t.Fatalf("Scan(%q): %v, want %v", tc.text, err, tc.want)
		}
	}
}
