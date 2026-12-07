package cmd_test

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"filippo.io/age"

	"github.com/elpasaporte/herencia/internal/cmd"
	"github.com/elpasaporte/herencia/internal/domain/bundle"
	"github.com/elpasaporte/herencia/internal/domain/shares"
)

const (
	combine = "combine"
	verify  = "verify"
)

// run runs herencia with args and returns what it wrote to standard output.
func run(t *testing.T, args ...string) (string, error) {
	t.Helper()

	root := cmd.Command()

	var out bytes.Buffer

	root.Writer = &out
	root.ErrWriter = &bytes.Buffer{}
	root.Reader = strings.NewReader("")

	err := root.Run(t.Context(), append([]string{"herencia"}, args...))

	return out.String(), err
}

func mustRun(t *testing.T, args ...string) string {
	t.Helper()

	out, err := run(t, args...)
	if err != nil {
		t.Fatalf("herencia %v: %v", args, err)
	}

	return out
}

// split writes secret to a file in dir, splits it k of n with text shares,
// and returns the share text files.
func split(t *testing.T, dir, name string, secret []byte, k, n int) []string {
	t.Helper()

	in := filepath.Join(dir, name)
	if err := os.WriteFile(in, secret, 0o600); err != nil {
		t.Fatal(err)
	}

	mustRun(t, "split", "--in", in, "-k", strconv.Itoa(k), "-n", strconv.Itoa(n), "--out-dir", dir, "--text")

	stem := strings.TrimSuffix(name, filepath.Ext(name))
	paths := make([]string, 0, n)

	for i := 1; i <= n; i++ {
		base := filepath.Join(dir, fmt.Sprintf("%s-share-%d-of-%d", stem, i, n))
		for _, ext := range []string{".pdf", ".txt"} {
			if _, err := os.Stat(base + ext); err != nil {
				t.Fatalf("split did not write %s: %v", base+ext, err)
			}
		}

		paths = append(paths, base+".txt")
	}

	return paths
}

func inputs(paths ...string) []string {
	args := make([]string, 0, 2*len(paths))
	for _, p := range paths {
		args = append(args, "--in", p)
	}

	return args
}

func TestSplitCombineSmall(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	secret := []byte("the passphrase of the store's key\n")
	texts := split(t, dir, "passphrase.txt", secret, 3, 5)

	// A small secret is on every paper, and in every text share: three
	// shares are enough, without the .age file.
	out := mustRun(t, append([]string{combine}, inputs(texts[4], texts[0], texts[2])...)...)
	if out != string(secret) {
		t.Fatalf("combine wrote %q, want %q", out, secret)
	}

	verified := mustRun(t, append([]string{verify}, inputs(texts...)...)...)
	if !strings.Contains(verified, "shares [1 2 3 4 5] combine") {
		t.Fatalf("verify said %q", verified)
	}

	if strings.Contains(verified, strings.TrimSpace(string(secret))) {
		t.Fatal("verify printed the secret")
	}
}

func TestCombineIdentityOpensWithAge(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	secret := make([]byte, 10*bundle.EmbedLimit)
	_, _ = rand.Read(secret)
	texts := split(t, dir, "kit.pdf", secret, 2, 3)

	// Too large for the papers: without the .age file there is nothing to open.
	_, err := run(t, append([]string{combine}, inputs(texts[0], texts[1])...)...)
	if !errors.Is(err, bundle.ErrNoCiphertext) {
		t.Fatalf("combine without the file: %v, want ErrNoCiphertext", err)
	}

	identityPath := filepath.Join(dir, "key.txt")
	mustRun(t, append([]string{combine, "--identity", "--out", identityPath}, inputs(texts[1], texts[2])...)...)

	identities, err := readIdentities(identityPath)
	if err != nil {
		t.Fatal(err)
	}

	ciphertext, err := os.ReadFile(filepath.Join(dir, "kit.pdf.age")) //nolint:gosec // the test's own file
	if err != nil {
		t.Fatal(err)
	}

	r, err := age.Decrypt(bytes.NewReader(ciphertext), identities...)
	if err != nil {
		t.Fatalf("age cannot open the file with the recovered identity: %v", err)
	}

	var got bytes.Buffer
	if _, err := got.ReadFrom(r); err != nil || !bytes.Equal(got.Bytes(), secret) {
		t.Fatalf("age opened other data: %v", err)
	}
}

func readIdentities(path string) ([]age.Identity, error) {
	file, err := os.Open(path) //nolint:gosec // the test's own file
	if err != nil {
		return nil, fmt.Errorf("opening the identity: %w", err)
	}

	defer func() { _ = file.Close() }()

	identities, err := age.ParseIdentities(file)
	if err != nil {
		return nil, fmt.Errorf("reading the identity: %w", err)
	}

	return identities, nil
}

func TestCombineRefuses(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	one := split(t, dir, "one.txt", []byte("one"), 3, 4)
	other := split(t, dir, "other.txt", []byte("other"), 3, 4)

	if _, err := run(t, append([]string{combine}, inputs(one[0], one[1])...)...); !errors.Is(err, shares.ErrTooFew) {
		t.Fatalf("combine of two shares: %v, want ErrTooFew", err)
	}

	_, err := run(t, append([]string{combine}, inputs(one[0], one[1], other[2])...)...)
	if !errors.Is(err, shares.ErrMixedSets) {
		t.Fatalf("combine of two sets: %v, want ErrMixedSets", err)
	}

	if _, err := run(t, append([]string{verify}, inputs(one[0], other[1])...)...); !errors.Is(err, shares.ErrMixedSets) {
		t.Fatalf("verify of two sets: %v, want ErrMixedSets", err)
	}

	// A share with one changed character no longer reads.
	text, err := os.ReadFile(one[3])
	if err != nil {
		t.Fatal(err)
	}

	line, _, _ := bytes.Cut(text, []byte("\n"))
	i := bytes.LastIndexByte(line, ':') - 2 // inside the share data
	text[i] = map[bool]byte{true: '0', false: '1'}[text[i] != '0']

	bad := filepath.Join(dir, "bad.txt")
	//nolint:gosec // a path in the test's temporary folder
	if err := os.WriteFile(bad, text, 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := run(t, append([]string{verify}, inputs(one[0], bad)...)...); !errors.Is(err, shares.ErrChecksum) {
		t.Fatalf("verify of a changed share: %v, want ErrChecksum", err)
	}

	// split never writes over a file.
	_, err = run(t, "split", "--in", filepath.Join(dir, "one.txt"), "-k", "2", "-n", "2", "--out-dir", dir)
	if err == nil {
		t.Fatal("split wrote over an existing .age file")
	}
}

func TestVerifyFewShares(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	texts := split(t, dir, "s.txt", []byte("s"), 3, 3)

	out := mustRun(t, append([]string{verify}, inputs(texts[0])...)...)
	if !strings.Contains(out, "share 1 of 3") || !strings.Contains(out, "1 of the 3 needed") {
		t.Fatalf("verify said %q", out)
	}
}
