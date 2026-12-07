// Package shares splits a secret into Shamir shares that carry their own
// header, prints each as one line of text, and puts K of them back together.
//
// The arithmetic is OpenBao's helper/shamir, the code Vault has split its
// root key with since 2015. A share is upper-case text, so a QR code holds it
// in alphanumeric mode and a person can type it back:
//
//	HERENCIA:1:S:<set id>:K<threshold>:<index>/<total>:<key check>:<share>:<CRC-24>
//
// The set ID ties the shares of one split together, the key check is the
// first eight octets of a SHA-256 of the secret, so a wrong combination is
// found, and the CRC-24 of the text before it finds a typing mistake.
package shares

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"iter"
	"maps"
	"slices"
	"strconv"
	"strings"

	"github.com/openbao/openbao/sdk/v2/helper/shamir"
)

const (
	// Marker starts every herencia code, a share or a piece of the encrypted secret.
	Marker = "HERENCIA:"
	// Version is the format of the codes this herencia writes. Printed
	// shares live for years: a new format gets a new number, and the old
	// one is still read.
	Version = "1"
	// Prefix starts every share of this version.
	Prefix = Marker + Version + ":S:"
)

const (
	// MaxShares is the most shares one split makes: GF(2^8) has 255
	// non-zero points.
	MaxShares = 255
	// MinThreshold is the fewest shares a split can need; one would be a copy.
	MinThreshold = 2

	idSize     = 8
	crcDigits  = 6
	fieldCount = 6 // set, threshold, sequence, check, share, CRC
	// maxAttempts bounds the K-subsets Combine tries when a share disagrees.
	maxAttempts = 10000
)

var (
	// ErrMalformed reports text that is not a share.
	ErrMalformed = errors.New("malformed share")
	// ErrChecksum reports a share whose CRC-24 does not match: a typing or scanning mistake.
	ErrChecksum = errors.New("share checksum does not match")
	// ErrMixedSets reports shares from different splits.
	ErrMixedSets = errors.New("shares from different sets")
	// ErrTooFew reports fewer shares than the threshold.
	ErrTooFew = errors.New("not enough shares")
	// ErrConflict reports two different shares with the same number.
	ErrConflict = errors.New("two different shares with the same number")
	// ErrMismatch reports shares that do not combine to the secret they were
	// made from: at least one of them was changed.
	ErrMismatch = errors.New("the shares do not combine to the secret they were made from")
	// ErrInvalid reports a threshold or a number of shares that cannot be split.
	ErrInvalid = errors.New("invalid split")
)

// SetID names the shares of one split.
type SetID [idSize]byte

// String returns the set ID in upper-case base16.
func (id SetID) String() string {
	return strings.ToUpper(hex.EncodeToString(id[:]))
}

// Check is the first octets of a SHA-256 of the secret, bound to the set.
type Check [idSize]byte

// String returns the check in upper-case base16.
func (c Check) String() string {
	return strings.ToUpper(hex.EncodeToString(c[:]))
}

func checkOf(id SetID, secret []byte) Check {
	h := sha256.New()
	h.Write([]byte("herencia/1 key check\x00"))
	h.Write(id[:])
	h.Write(secret)

	return Check(h.Sum(nil))
}

// Share is one share of a split secret, with the header that places it.
type Share struct {
	// Set is the ID every share of the split carries.
	Set SetID
	// Threshold is how many shares put the secret back together.
	Threshold int
	// Total is how many shares the split made.
	Total int
	// Index is this share's number, from 1 to Total.
	Index int
	// Check is the key check of the secret.
	Check Check
	// Data is the share itself: one octet per octet of the secret and a final
	// octet that is its point on the polynomials.
	Data []byte
}

// String returns the share as one line of text, ending in its CRC-24.
func (s Share) String() string {
	body := fmt.Sprintf("%s%s:K%d:%d/%d:%s:%X", Prefix, s.Set, s.Threshold, s.Index, s.Total, s.Check, s.Data)

	return fmt.Sprintf("%s:%0*X", body, crcDigits, CRC24([]byte(body)))
}

// Label names the share for a person, as "share 2 of 5".
func (s Share) Label() string {
	return fmt.Sprintf("share %d of %d", s.Index, s.Total)
}

// Split cuts secret into total shares, any threshold of which put it back
// together, under a new random set ID.
func Split(secret []byte, threshold, total int) ([]Share, error) {
	if threshold < MinThreshold || threshold > total || total > MaxShares {
		return nil, fmt.Errorf("%w: need %d <= threshold <= shares <= %d, got %d of %d",
			ErrInvalid, MinThreshold, MaxShares, threshold, total)
	}

	parts, err := shamir.Split(secret, total, threshold)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalid, err)
	}

	var id SetID

	// crypto/rand.Read never returns an error; it crashes the program instead.
	_, _ = rand.Read(id[:])
	check := checkOf(id, secret)

	out := make([]Share, 0, total)
	for i, part := range parts {
		out = append(out, Share{Set: id, Threshold: threshold, Total: total, Index: i + 1, Check: check, Data: part})
	}

	return out, nil
}

// Parse reads one share from its text. Case and white space do not matter,
// so a share typed back in groups reads as well as a scanned one.
func Parse(text string) (Share, error) {
	text = Normalize(text)

	rest, ok := strings.CutPrefix(text, Prefix)
	if !ok {
		return Share{}, fmt.Errorf("%w: it does not start with %s", ErrMalformed, Prefix)
	}

	fields := strings.Split(rest, ":")
	if len(fields) != fieldCount {
		return Share{}, fmt.Errorf("%w: %d fields after %s, want %d", ErrMalformed, len(fields), Prefix, fieldCount)
	}

	body := text[:strings.LastIndexByte(text, ':')]
	if got := fmt.Sprintf("%0*X", crcDigits, CRC24([]byte(body))); got != fields[5] {
		return Share{}, fmt.Errorf("%w: it says %s, the text gives %s", ErrChecksum, fields[5], got)
	}

	return decode(fields)
}

// decode reads the fields of a share whose checksum matched.
func decode(fields []string) (Share, error) {
	var s Share

	if err := decodeFixed(s.Set[:], fields[0], "set ID"); err != nil {
		return Share{}, err
	}

	if err := decodeFixed(s.Check[:], fields[3], "key check"); err != nil {
		return Share{}, err
	}

	threshold, index, total, err := counts(fields[1], fields[2])
	if err != nil {
		return Share{}, err
	}

	data, err := hex.DecodeString(fields[4])
	if err != nil || len(data) < 1+shamir.ShareOverhead {
		return Share{}, fmt.Errorf("%w: bad share data", ErrMalformed)
	}

	s.Threshold, s.Index, s.Total, s.Data = threshold, index, total, data

	return s, nil
}

// counts reads "K<threshold>" and "<index>/<total>", and checks that they fit together.
func counts(thresholdField, sequenceField string) (int, int, int, error) {
	digits, ok := strings.CutPrefix(thresholdField, "K")

	threshold, err := strconv.Atoi(digits)
	if err != nil || !ok {
		return 0, 0, 0, fmt.Errorf("%w: bad threshold %q", ErrMalformed, thresholdField)
	}

	index, total, err := Sequence(sequenceField)
	if err != nil {
		return 0, 0, 0, err
	}

	if threshold < MinThreshold || threshold > total || total > MaxShares {
		return 0, 0, 0, fmt.Errorf("%w: threshold %d of %d shares", ErrMalformed, threshold, total)
	}

	return threshold, index, total, nil
}

// Normalize upper-cases text and drops all white space, which is how every
// herencia code is compared and read.
func Normalize(text string) string {
	return strings.Join(strings.Fields(strings.ToUpper(text)), "")
}

func decodeFixed(dst []byte, field, name string) error {
	data, err := hex.DecodeString(field)
	if err != nil || len(data) != len(dst) {
		return fmt.Errorf("%w: bad %s %q", ErrMalformed, name, field)
	}

	copy(dst, data)

	return nil
}

// Sequence reads "<index>/<total>", the place of a code in its set.
func Sequence(field string) (int, int, error) {
	indexText, totalText, ok := strings.Cut(field, "/")
	index, indexErr := strconv.Atoi(indexText)
	total, totalErr := strconv.Atoi(totalText)

	if !ok || indexErr != nil || totalErr != nil || index < 1 || index > total {
		return 0, 0, fmt.Errorf("%w: bad sequence %q", ErrMalformed, field)
	}

	return index, total, nil
}

// Recovery is the secret put back together and what each share contributed.
type Recovery struct {
	// Secret is the secret the shares were made from.
	Secret []byte
	// Agree lists, in order, the numbers of the shares that fit the secret.
	Agree []int
	// Disagree lists the numbers of the shares that do not: they were changed.
	Disagree []int
}

// Combine puts the secret back together from shares of one set, given in any
// order and with repeats. It needs at least the threshold, checks the result
// against the key check, and, when more shares than the threshold are given
// and one was changed, finds a combination that still matches and names the
// shares that do not fit.
func Combine(list []Share) (Recovery, error) {
	unique, err := distinct(list)
	if err != nil {
		return Recovery{}, err
	}

	first := unique[0]
	if len(unique) < first.Threshold {
		return Recovery{}, fmt.Errorf("%w: %d of the %d needed", ErrTooFew, len(unique), first.Threshold)
	}

	attempts := 0

	for subset := range Subsets(len(unique), first.Threshold) {
		attempts++
		if attempts > maxAttempts {
			break
		}

		chosen := make([]Share, 0, len(subset))
		for _, i := range subset {
			chosen = append(chosen, unique[i])
		}

		secret, ok := combine(chosen)
		if !ok {
			continue
		}

		return classify(unique, chosen, secret), nil
	}

	return Recovery{}, ErrMismatch
}

// distinct checks that shares belong to one set and drops repeats.
func distinct(list []Share) ([]Share, error) {
	if len(list) == 0 {
		return nil, fmt.Errorf("%w: no shares", ErrTooFew)
	}

	first := list[0]
	byIndex := map[int]Share{}

	for _, s := range list {
		if !sameSet(first, s) {
			return nil, fmt.Errorf("%w: set %s and set %s", ErrMixedSets, first.Set, s.Set)
		}

		if other, ok := byIndex[s.Index]; ok && !bytes.Equal(other.Data, s.Data) {
			return nil, fmt.Errorf("%w: %s", ErrConflict, s.Label())
		}

		byIndex[s.Index] = s
	}

	keys := slices.Sorted(maps.Keys(byIndex))

	out := make([]Share, 0, len(keys))
	for _, k := range keys {
		out = append(out, byIndex[k])
	}

	return out, nil
}

// sameSet reports whether two shares come from one split.
func sameSet(a, b Share) bool {
	return a.Set == b.Set && a.Threshold == b.Threshold && a.Total == b.Total &&
		a.Check == b.Check && len(a.Data) == len(b.Data)
}

// combine interpolates the shares and reports whether the result matches the key check.
func combine(chosen []Share) ([]byte, bool) {
	parts := make([][]byte, 0, len(chosen))
	for _, s := range chosen {
		parts = append(parts, s.Data)
	}

	secret, err := shamir.Combine(parts)
	if err != nil || checkOf(chosen[0].Set, secret) != chosen[0].Check {
		return nil, false
	}

	return secret, true
}

// classify tells, for every share outside the matching subset, whether it fits
// the secret: with threshold-1 shares known to be good, it must give the
// secret again.
func classify(unique, chosen []Share, secret []byte) Recovery {
	r := Recovery{Secret: secret, Agree: nil, Disagree: nil}
	base := chosen[:len(chosen)-1]

	for _, s := range unique {
		if slices.ContainsFunc(chosen, func(c Share) bool { return c.Index == s.Index }) {
			r.Agree = append(r.Agree, s.Index)

			continue
		}

		if got, ok := combine(append(slices.Clone(base), s)); ok && bytes.Equal(got, secret) {
			r.Agree = append(r.Agree, s.Index)
		} else {
			r.Disagree = append(r.Disagree, s.Index)
		}
	}

	return r
}

// Subsets yields every k-element subset of 0..n-1 in lexical order.
func Subsets(n, k int) iter.Seq[[]int] {
	return func(yield func([]int) bool) {
		subset := make([]int, k)
		for i := range subset {
			subset[i] = i
		}

		for {
			if !yield(slices.Clone(subset)) {
				return
			}

			i := k - 1
			for i >= 0 && subset[i] == n-k+i {
				i--
			}

			if i < 0 {
				return
			}

			subset[i]++
			for j := i + 1; j < k; j++ {
				subset[j] = subset[j-1] + 1
			}
		}
	}
}
