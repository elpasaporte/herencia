package pdf_test

import (
	"bytes"
	"fmt"
	"image/png"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"

	"github.com/elpasaporte/herencia/internal/domain/bundle"
	"github.com/elpasaporte/herencia/internal/domain/shares"
	"github.com/elpasaporte/herencia/internal/infra/pdf"
)

func newBundle(t *testing.T) bundle.Bundle {
	t.Helper()

	b, err := bundle.Make(bytes.Repeat([]byte("a secret line\n"), 80), 3, 5)
	if err != nil {
		t.Fatalf("Make: %v", err)
	}

	if b.Codes == nil {
		t.Fatal("the test secret is too large to print")
	}

	return b
}

// payloads are all the codes the papers print.
func payloads(b bundle.Bundle) []string {
	out := make([]string, 0, len(b.Shares)+len(b.Codes))
	for _, s := range b.Shares {
		out = append(out, s.String())
	}

	return append(out, b.Codes...)
}

func TestRender(t *testing.T) {
	t.Parallel()

	b := newBundle(t)

	for _, codes := range [][]string{b.Codes, nil} {
		var out bytes.Buffer

		err := pdf.Render(&out, pdf.Sheet{
			Share:     b.Shares[1],
			Holder:    "A trusted person",
			Secret:    "passphrase.txt",
			Encrypted: "passphrase.txt.age",
			Note:      "The .age file is on the USB stick in the safe.",
			Codes:     codes,
			Created:   time.Now(),
		})
		if err != nil {
			t.Fatalf("Render: %v", err)
		}

		if !bytes.HasPrefix(out.Bytes(), []byte("%PDF-")) {
			t.Fatal("Render did not write a PDF")
		}
	}
}

func TestGroupsTypeBack(t *testing.T) {
	t.Parallel()

	share := newBundle(t).Shares[0]

	got, err := shares.Parse(strings.Join(pdf.Groups(share.String()), "\n"))
	if err != nil || got.String() != share.String() {
		t.Fatalf("the printed groups read back as %s, %v", got, err)
	}
}

// TestQRCodesDecode checks that every code holds its payload. gozxing's
// finder misses some valid codes, so it reads them as pure barcodes;
// TestQRCodesScanWithZbar checks the finding with a real scanner.
func TestQRCodesDecode(t *testing.T) {
	t.Parallel()

	hints := map[gozxing.DecodeHintType]any{gozxing.DecodeHintType_PURE_BARCODE: true}

	for _, payload := range payloads(newBundle(t)) {
		img, err := pdf.QRCode(payload)
		if err != nil {
			t.Fatalf("QRCode: %v", err)
		}

		bitmap, err := gozxing.NewBinaryBitmapFromImage(img)
		if err != nil {
			t.Fatalf("reading the image: %v", err)
		}

		result, err := qrcode.NewQRCodeReader().Decode(bitmap, hints)
		if err != nil {
			t.Fatalf("scanning the code: %v", err)
		}

		if result.GetText() != payload {
			t.Fatalf("scanned %q, want %q", result.GetText(), payload)
		}
	}
}

// TestQRCodesScanWithZbar scans every code with zbarimg, when it is
// installed, the way a phone finds a code on paper.
func TestQRCodesScanWithZbar(t *testing.T) {
	t.Parallel()

	if _, err := exec.LookPath("zbarimg"); err != nil {
		t.Skip("zbarimg is not installed")
	}

	dir := t.TempDir()

	for i, payload := range payloads(newBundle(t)) {
		img, err := pdf.QRCode(payload)
		if err != nil {
			t.Fatalf("QRCode: %v", err)
		}

		var encoded bytes.Buffer
		if err := png.Encode(&encoded, img); err != nil {
			t.Fatalf("encoding the image: %v", err)
		}

		path := filepath.Join(dir, fmt.Sprintf("%d.png", i))
		if err := os.WriteFile(path, encoded.Bytes(), 0o600); err != nil {
			t.Fatal(err)
		}

		//nolint:gosec // the test's own image in its temporary folder
		out, err := exec.CommandContext(t.Context(), "zbarimg", "--quiet", "--raw", path).Output()
		if err != nil {
			t.Fatalf("zbarimg: %v", err)
		}

		if got := strings.TrimSpace(string(out)); got != payload {
			t.Fatalf("zbarimg read %q, want %q", got, payload)
		}
	}
}
