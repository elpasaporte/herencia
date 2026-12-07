package codes_test

import (
	"bytes"
	"crypto/rand"
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/elpasaporte/herencia/internal/domain/codes"
	"github.com/elpasaporte/herencia/internal/domain/shares"
)

func data(n int) []byte {
	out := make([]byte, n)
	_, _ = rand.Read(out)

	return out
}

func TestSplitJoin(t *testing.T) {
	t.Parallel()

	set := shares.SetID{1, 2, 3, 4, 5, 6, 7, 8}
	want := data(700)

	payloads := codes.Split(set, want)
	if len(payloads) != 3 {
		t.Fatalf("Split made %d codes, want 3", len(payloads))
	}

	// Scanned in any order, one twice, one in lower case.
	slices.Reverse(payloads)
	payloads = append(payloads, payloads[1])
	payloads[0] = strings.ToLower(payloads[0])

	gotSet, got, err := codes.Join(payloads)
	if err != nil {
		t.Fatalf("Join: %v", err)
	}

	if gotSet != set.String() || !bytes.Equal(got, want) {
		t.Fatal("Join returned other data than was split")
	}
}

func TestJoinIncomplete(t *testing.T) {
	t.Parallel()

	one := codes.Split(shares.SetID{1}, data(600))
	other := codes.Split(shares.SetID{2}, data(600))

	for _, payloads := range [][]string{nil, one[1:], {one[0], other[1], one[2]}} {
		if _, _, err := codes.Join(payloads); !errors.Is(err, codes.ErrIncomplete) {
			t.Fatalf("Join: %v, want ErrIncomplete", err)
		}
	}
}

func TestJoinMalformed(t *testing.T) {
	t.Parallel()

	for _, p := range []string{
		"hello",
		codes.Prefix + "01:1/1:000000",
		codes.Prefix + "01:2/1:000000:00",
		codes.Prefix + "01:1/1:00:00",
		codes.Prefix + "01:1/1:000000:ZZ",
	} {
		if _, _, err := codes.Join([]string{p}); !errors.Is(err, codes.ErrMalformed) {
			t.Fatalf("Join(%q): %v, want ErrMalformed", p, err)
		}
	}
}
