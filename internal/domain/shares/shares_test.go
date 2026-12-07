package shares_test

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/elpasaporte/herencia/internal/domain/shares"
)

func newSecret() []byte {
	secret := make([]byte, 32)
	_, _ = rand.Read(secret)

	return secret
}

func pick(list []shares.Share, subset []int) []shares.Share {
	out := make([]shares.Share, 0, len(subset))
	for _, i := range subset {
		out = append(out, list[i])
	}

	return out
}

// TestRoundTrip combines every subset of threshold shares, and every larger
// one, of several splits, after reading each share back from its text.
func TestRoundTrip(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ threshold, total int }{{2, 2}, {2, 3}, {3, 5}, {4, 7}, {5, 5}} {
		t.Run(fmt.Sprintf("%d-of-%d", tc.threshold, tc.total), func(t *testing.T) {
			t.Parallel()

			secret := newSecret()

			list, err := shares.Split(secret, tc.threshold, tc.total)
			if err != nil {
				t.Fatalf("Split: %v", err)
			}

			parsed := make([]shares.Share, 0, len(list))

			for _, s := range list {
				p, err := shares.Parse(s.String())
				if err != nil {
					t.Fatalf("Parse(%s): %v", s, err)
				}

				parsed = append(parsed, p)
			}

			combineAll(t, parsed, secret)
		})
	}
}

// combineAll combines every subset of at least the threshold, in reverse order.
func combineAll(t *testing.T, list []shares.Share, secret []byte) {
	t.Helper()

	for k := list[0].Threshold; k <= len(list); k++ {
		for subset := range shares.Subsets(len(list), k) {
			chosen := pick(list, subset)
			slices.Reverse(chosen)

			got, err := shares.Combine(chosen)
			if err != nil {
				t.Fatalf("Combine %v: %v", subset, err)
			}

			if !bytes.Equal(got.Secret, secret) || len(got.Agree) != k || len(got.Disagree) != 0 {
				t.Fatalf("Combine %v = %+v", subset, got)
			}
		}
	}
}

func TestFewerThanThreshold(t *testing.T) {
	t.Parallel()

	list, err := shares.Split(newSecret(), 3, 5)
	if err != nil {
		t.Fatal(err)
	}

	for _, chosen := range [][]shares.Share{nil, list[:1], list[1:3], {list[4], list[4], list[0]}} {
		if _, err := shares.Combine(chosen); !errors.Is(err, shares.ErrTooFew) {
			t.Fatalf("Combine of %d shares: %v, want ErrTooFew", len(chosen), err)
		}
	}
}

func TestMixedSets(t *testing.T) {
	t.Parallel()

	secret := newSecret()

	one, err := shares.Split(secret, 2, 3)
	if err != nil {
		t.Fatal(err)
	}

	// The same secret split again is another set: its shares do not mix.
	other, err := shares.Split(secret, 2, 3)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := shares.Combine([]shares.Share{one[0], other[1]}); !errors.Is(err, shares.ErrMixedSets) {
		t.Fatalf("Combine of two sets: %v, want ErrMixedSets", err)
	}
}

// tamper changes one octet of a share and writes a correct CRC for it, the
// way a forger would, so only the key check can find it.
func tamper(t *testing.T, s shares.Share) shares.Share {
	t.Helper()

	s.Data = bytes.Clone(s.Data)
	s.Data[0] ^= 0x5A

	parsed, err := shares.Parse(s.String())
	if err != nil {
		t.Fatalf("Parse of the tampered share: %v", err)
	}

	return parsed
}

func TestTamperedShare(t *testing.T) {
	t.Parallel()

	secret := newSecret()

	list, err := shares.Split(secret, 3, 5)
	if err != nil {
		t.Fatal(err)
	}

	bad := tamper(t, list[1])

	if _, err := shares.Combine([]shares.Share{list[0], bad, list[2]}); !errors.Is(err, shares.ErrMismatch) {
		t.Fatalf("Combine with a tampered share: %v, want ErrMismatch", err)
	}

	// With one share more than needed, the good ones still open the secret
	// and the tampered one is named.
	got, err := shares.Combine([]shares.Share{list[0], bad, list[2], list[3]})
	if err != nil {
		t.Fatalf("Combine with a spare share: %v", err)
	}

	if !bytes.Equal(got.Secret, secret) || !slices.Equal(got.Disagree, []int{2}) ||
		!slices.Equal(got.Agree, []int{1, 3, 4}) {
		t.Fatalf("Combine = %+v, want share 2 to disagree", got)
	}
}

func TestTypingMistake(t *testing.T) {
	t.Parallel()

	list, err := shares.Split(newSecret(), 2, 2)
	if err != nil {
		t.Fatal(err)
	}

	text := []byte(list[0].String())
	i := bytes.LastIndexByte(text, ':') - 3 // inside the share data
	text[i] = map[bool]byte{true: 'A', false: 'B'}[text[i] != 'A']

	if _, err := shares.Parse(string(text)); !errors.Is(err, shares.ErrChecksum) {
		t.Fatalf("Parse of a mistyped share: %v, want ErrChecksum", err)
	}
}

func TestParseTyped(t *testing.T) {
	t.Parallel()

	list, err := shares.Split(newSecret(), 2, 3)
	if err != nil {
		t.Fatal(err)
	}

	text := list[2].String()

	var typed strings.Builder

	for i, r := range strings.ToLower(text) {
		if i > 0 && i%4 == 0 {
			typed.WriteString(map[bool]string{true: "\n", false: " "}[i%32 == 0])
		}

		typed.WriteRune(r)
	}

	got, err := shares.Parse(typed.String())
	if err != nil {
		t.Fatalf("Parse of the typed share: %v", err)
	}

	if got.String() != text {
		t.Fatalf("Parse read %s, want %s", got, text)
	}
}

func TestConflict(t *testing.T) {
	t.Parallel()

	list, err := shares.Split(newSecret(), 2, 3)
	if err != nil {
		t.Fatal(err)
	}

	_, err = shares.Combine([]shares.Share{list[0], tamper(t, list[0]), list[1]})
	if !errors.Is(err, shares.ErrConflict) {
		t.Fatalf("Combine of two share 1s: %v, want ErrConflict", err)
	}
}

func TestSplitInvalid(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct{ threshold, total int }{{1, 3}, {4, 3}, {2, 256}, {0, 0}} {
		if _, err := shares.Split(newSecret(), tc.threshold, tc.total); !errors.Is(err, shares.ErrInvalid) {
			t.Fatalf("Split %d of %d: %v, want ErrInvalid", tc.threshold, tc.total, err)
		}
	}
}

func TestParseMalformed(t *testing.T) {
	t.Parallel()

	for _, text := range []string{
		"hello",
		shares.Prefix + "00",
		"HERENCIA:2:S:0011223344556677:K2:1/2:0011223344556677:0102:000000",
	} {
		if _, err := shares.Parse(text); !errors.Is(err, shares.ErrMalformed) {
			t.Fatalf("Parse(%q): %v, want ErrMalformed", text, err)
		}
	}
}
