// Package pdf renders one share as an A4 PDF for the person who keeps it: a
// cover page that says what the paper is and how to use it, the share as a
// QR code and as text to type, and, when it is small enough, the encrypted
// secret as more QR codes.
//
// The look, the fonts and the QR drawing follow respaldo's kit
// (github.com/elpasaporte/respaldo, internal/infra/pdf), so the papers of
// elpasaporte read alike.
package pdf

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"io"
	"slices"
	"strings"
	"time"

	"codeberg.org/go-pdf/fpdf"
	"github.com/boombuler/barcode/qr"

	"github.com/elpasaporte/herencia/internal/domain/shares"
)

const (
	margin      = 15.0
	pageWidth   = 210.0
	textWidth   = pageWidth - 2*margin
	shareQRSize = 110.0
	qrSize      = 80.0
	qrColumns   = 2
	qrRows      = 2
	qrPixels    = 900
	quietZone   = 4
	half        = 0x7FFF // the middle of a 16-bit colour channel
	lineHeight  = 5.0
	groupSize   = 4
	groupsLine  = 8
	pngType     = "PNG"
)

// Sheet is everything printed for one person.
type Sheet struct {
	// Share is the share this paper carries.
	Share shares.Share
	// Holder names the person who keeps it, or is empty.
	Holder string
	// Secret names what was split, as the name of the file.
	Secret string
	// Encrypted names the .age file that holds the encrypted secret.
	Encrypted string
	// Note is free text for the holder, such as where the .age file is kept.
	Note string
	// Codes are the encrypted secret as QR payloads, or nil when it is only in the file.
	Codes []string
	// Created is when the split was made.
	Created time.Time
}

// Render writes the sheet as a PDF to w.
func Render(w io.Writer, s Sheet) error {
	doc := fpdf.New("P", "mm", "A4", "")
	tr := doc.UnicodeTranslatorFromDescriptor("")
	share := s.Share

	doc.SetMargins(margin, margin, margin)
	doc.SetAutoPageBreak(true, margin+5)
	doc.SetTitle(fmt.Sprintf("herencia %s, set %s", share.Label(), share.Set), true)
	doc.SetCreator("herencia", true)
	doc.SetCreationDate(s.Created)
	doc.SetModificationDate(s.Created)
	doc.AliasNbPages("")
	doc.SetFooterFunc(func() {
		doc.SetY(-margin)
		doc.SetFont("Helvetica", "I", 8)
		doc.SetTextColor(90, 90, 90)
		doc.CellFormat(0, 5, fmt.Sprintf("herencia %s - set %s - keep offline, never photograph - page %d of {nb}",
			share.Label(), share.Set, doc.PageNo()), "", 0, "C", false, 0, "")
	})

	cover(doc, tr, s)

	if err := sharePage(doc, share); err != nil {
		return err
	}

	if err := codePages(doc, s.Codes); err != nil {
		return err
	}

	if err := doc.Output(w); err != nil {
		return fmt.Errorf("writing the PDF: %w", err)
	}

	return nil
}

func heading(doc *fpdf.Fpdf, text string) {
	doc.Ln(3)
	doc.SetFont("Helvetica", "B", 13)
	doc.SetTextColor(0, 0, 0)
	doc.CellFormat(0, 8, text, "", 1, "L", false, 0, "")
	doc.SetFont("Helvetica", "", 10)
}

func field(doc *fpdf.Fpdf, tr func(string) string, label, value string) {
	doc.SetFont("Helvetica", "B", 10)
	doc.CellFormat(36, lineHeight, label, "", 0, "L", false, 0, "")
	doc.SetFont("Helvetica", "", 10)
	doc.MultiCell(textWidth-36, lineHeight, tr(value), "", "L", false)
}

func list(doc *fpdf.Fpdf, tr func(string) string, marker func(int) string, items []string) {
	for i, item := range items {
		doc.CellFormat(8, lineHeight, marker(i), "", 0, "R", false, 0, "")
		doc.MultiCell(textWidth-8, lineHeight, tr(item), "", "L", false)
		doc.Ln(1)
	}
}

func cover(doc *fpdf.Fpdf, tr func(string) string, s Sheet) {
	share := s.Share

	doc.AddPage()
	doc.SetFont("Helvetica", "B", 22)
	doc.CellFormat(0, 12, fmt.Sprintf("Share %d of %d", share.Index, share.Total), "", 1, "L", false, 0, "")
	doc.SetFont("Helvetica", "", 11)
	doc.CellFormat(0, 6, "Emergency access to a gopass password store, kept by people the owner trusts.",
		"", 1, "L", false, 0, "")
	doc.Ln(4)

	doc.SetFillColor(253, 232, 232)
	doc.SetTextColor(150, 0, 0)
	doc.SetFont("Helvetica", "B", 10)
	doc.MultiCell(textWidth, lineHeight, fmt.Sprintf("This paper is one share of a secret. Alone it reveals "+
		"nothing; %d shares of this set together open it. Keep it offline, somewhere safe, like a passport. "+
		"Never photograph it, and never scan it into a phone gallery, a cloud drive, a mailbox or a chat.",
		share.Threshold), "1", "L", true)
	doc.SetTextColor(0, 0, 0)

	heading(doc, "This share")

	if s.Holder != "" {
		field(doc, tr, "Kept by", s.Holder)
	}

	field(doc, tr, "Secret", s.Secret)
	field(doc, tr, "Set", share.Set.String())
	field(doc, tr, "Opens with", fmt.Sprintf("any %d of the %d shares of this set", share.Threshold, share.Total))
	field(doc, tr, "Made", s.Created.Format("2006-01-02 15:04 MST"))

	where := s.Encrypted + ", kept apart from the shares"
	if s.Codes != nil {
		where = s.Encrypted + ", and on the last pages of this paper"
	}

	field(doc, tr, "Encrypted secret", where)

	if s.Note != "" {
		field(doc, tr, "Note", s.Note)
	}

	heading(doc, "What you can do with it")
	list(doc, tr, func(int) string { return "-" }, []string{
		fmt.Sprintf("Alone, or with fewer than %d shares, nothing: the shares give away not one bit of the secret.",
			share.Threshold),
		fmt.Sprintf("With %d shares of this set and the encrypted secret, anyone can open it. Give your share "+
			"only in the situation the owner agreed with you, and only to the people the owner named.",
			share.Threshold),
		"Check that the paper still reads, without opening anything: scan the code and run herencia verify.",
	})

	heading(doc, "How to open the secret")
	list(doc, tr, func(i int) string { return fmt.Sprintf("%d.", i+1) }, steps(s))
}

// steps is the procedure to open the secret, for the person holding this share.
func steps(s Sheet) []string {
	share := s.Share
	out := []string{
		fmt.Sprintf("Bring together %d shares with the set %s. Shares of another set do not mix.",
			share.Threshold, share.Set),
		"Scan the code on the page \"The share\" of each share with a QR reader that keeps the text on the device, " +
			"into one text file, one code per line. If a code does not scan, type the text under it: " +
			"spaces, line breaks and upper or lower case do not matter, and a typing mistake is found.",
	}

	command := "herencia combine --in scanned.txt --out " + s.Secret

	if s.Codes != nil {
		out = append(out, "Scan the C codes on the last pages of any one share into the same file.")
	} else {
		out = append(out, "Get the encrypted file "+s.Encrypted+" from where the owner keeps it.")
		command = "herencia combine --in scanned.txt --encrypted " + s.Encrypted + " --out " + s.Secret
	}

	return append(out,
		"Install herencia: go install github.com/elpasaporte/herencia/cmd/herencia@latest",
		"Run: "+command,
		"Delete scanned.txt. Put the shares back where they were kept.",
	)
}

func sharePage(doc *fpdf.Fpdf, share shares.Share) error {
	doc.AddPage()
	heading(doc, "The share")
	doc.MultiCell(textWidth, lineHeight, "Scan this code. If it does not scan, type the text below it.",
		"", "L", false)

	text := share.String()
	name := "share"

	if err := register(doc, name, text); err != nil {
		return err
	}

	x := margin + (textWidth-shareQRSize)/2
	y := doc.GetY() + 4

	doc.ImageOptions(name, x, y, shareQRSize, shareQRSize, false, fpdf.ImageOptions{ImageType: pngType}, 0, "")
	doc.SetXY(margin, y+shareQRSize+2)
	doc.SetFont("Helvetica", "B", 10)
	doc.CellFormat(textWidth, lineHeight, fmt.Sprintf("S %d/%d - set %s", share.Index, share.Total, share.Set),
		"", 1, "C", false, 0, "")
	doc.Ln(4)

	doc.SetFont("Courier", "B", 12)

	for _, line := range Groups(text) {
		doc.CellFormat(textWidth, 6.5, line, "", 1, "C", false, 0, "")
	}

	return nil
}

// Groups cuts a share's text into the lines printed to type back: the
// header whole, then the share data in groups of four, the checksum last.
// combine ignores the spaces and line breaks.
func Groups(text string) []string {
	crcAt := strings.LastIndexByte(text, ':')
	dataAt := strings.LastIndexByte(text[:max(crcAt, 0)], ':')

	if dataAt < 0 {
		return []string{text}
	}

	lines := []string{text[:dataAt+1]}
	groups := slices.Collect(slices.Chunk([]byte(text[dataAt+1:crcAt]), groupSize))
	groups = append(groups, []byte(text[crcAt:]))

	for line := range slices.Chunk(groups, groupsLine) {
		lines = append(lines, string(bytes.Join(line, []byte(" "))))
	}

	return lines
}

func codePages(doc *fpdf.Fpdf, payloads []string) error {
	perPage := qrColumns * qrRows
	top := 0.0

	for i, payload := range payloads {
		slot := i % perPage
		if slot == 0 {
			doc.AddPage()
			heading(doc, "Encrypted secret (C codes)")
			doc.MultiCell(textWidth, lineHeight, "These codes hold the encrypted secret, the same on every "+
				"share. Scan them from any one share, in any order.", "", "L", false)
			top = doc.GetY() + 4
		}

		column := textWidth / qrColumns
		x := margin + float64(slot%qrColumns)*column + (column-qrSize)/2
		y := top + float64(slot/qrColumns)*(qrSize+12)
		name := fmt.Sprintf("code-%d", i)

		if err := register(doc, name, payload); err != nil {
			return err
		}

		doc.ImageOptions(name, x, y, qrSize, qrSize, false, fpdf.ImageOptions{ImageType: pngType}, 0, "")
		doc.SetXY(x, y+qrSize+1)
		doc.SetFont("Helvetica", "B", 10)
		doc.CellFormat(qrSize, lineHeight, fmt.Sprintf("C %d/%d", i+1, len(payloads)), "", 0, "C", false, 0, "")
	}

	return nil
}

// register draws payload as a QR code and adds it to the document as name.
func register(doc *fpdf.Fpdf, name, payload string) error {
	code, err := QRCode(payload)
	if err != nil {
		return err
	}

	var img bytes.Buffer
	if err := png.Encode(&img, code); err != nil {
		return fmt.Errorf("encoding the QR code %s: %w", name, err)
	}

	doc.RegisterImageOptionsReader(name, fpdf.ImageOptions{ImageType: pngType}, &img)

	if doc.Err() {
		return fmt.Errorf("adding the QR code %s: %w", name, doc.Error())
	}

	return nil
}

// QRCode draws payload as a QR code image, in alphanumeric mode with error
// correction level M, inside the four-module white border scanners need.
func QRCode(payload string) (image.Image, error) {
	code, err := qr.Encode(payload, qr.M, qr.AlphaNumeric)
	if err != nil {
		return nil, fmt.Errorf("making a QR code: %w", err)
	}

	modules := code.Bounds().Dx()
	scale := max(1, qrPixels/(modules+2*quietZone))
	side := (modules + 2*quietZone) * scale

	img := image.NewGray(image.Rect(0, 0, side, side))
	draw.Draw(img, img.Bounds(), image.White, image.Point{X: 0, Y: 0}, draw.Src)

	for y := range modules {
		for x := range modules {
			if luminance, _, _, _ := code.At(x, y).RGBA(); luminance > half {
				continue
			}

			cell := image.Rect(x+quietZone, y+quietZone, x+quietZone+1, y+quietZone+1)
			dark := image.Rectangle{Min: cell.Min.Mul(scale), Max: cell.Max.Mul(scale)}
			draw.Draw(img, dark, image.Black, image.Point{X: 0, Y: 0}, draw.Src)
		}
	}

	return img, nil
}
