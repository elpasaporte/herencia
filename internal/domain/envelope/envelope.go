// Package envelope encrypts a secret with age to a fresh post-quantum hybrid
// key (ML-KEM-768 with X25519), whose 32-octet seed is the only thing
// herencia splits into shares.
//
// The encrypted file is standard age v1 and may be kept for years where
// anyone can copy it, so it is encrypted to age's hybrid recipient: an
// X25519-only file could be opened by a future quantum computer. Once the
// key is put back together the age tool decrypts the file too: the key is
// printed as an ordinary AGE-SECRET-KEY-PQ-1 identity.
package envelope

import (
	"bytes"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"strings"

	"filippo.io/age"
)

// KeySize is the length of a hybrid identity's seed, and so of the secret that is split.
const KeySize = 32

// Key is the seed of an age hybrid identity.
type Key [KeySize]byte

// ErrOpen reports an encrypted secret that the key does not open, or that was changed.
var ErrOpen = errors.New("the key does not open the encrypted secret")

// NewKey returns a random key. Every 32-octet string is a valid seed.
func NewKey() Key {
	var key Key

	// crypto/rand.Read never returns an error; it crashes the program instead.
	_, _ = rand.Read(key[:])

	return key
}

// Identity returns the key as age's text form, "AGE-SECRET-KEY-PQ-1...".
func (k Key) Identity() string {
	return strings.ToUpper(bech32Encode(identityHRP, k[:]))
}

func (k Key) identity() (*age.HybridIdentity, error) {
	identity, err := age.ParseHybridIdentity(k.Identity())
	if err != nil {
		return nil, fmt.Errorf("making the age identity: %w", err)
	}

	return identity, nil
}

// Seal encrypts plaintext with age to the key's recipient.
func Seal(plaintext []byte, key Key) ([]byte, error) {
	identity, err := key.identity()
	if err != nil {
		return nil, err
	}

	var out bytes.Buffer

	w, err := age.Encrypt(&out, identity.Recipient())
	if err != nil {
		return nil, fmt.Errorf("encrypting: %w", err)
	}

	if _, err := w.Write(plaintext); err != nil {
		return nil, fmt.Errorf("encrypting: %w", err)
	}

	if err := w.Close(); err != nil {
		return nil, fmt.Errorf("encrypting: %w", err)
	}

	return out.Bytes(), nil
}

// Open decrypts an age file sealed to the key. age authenticates every chunk,
// so a changed file or a wrong key fails with ErrOpen.
func Open(ciphertext []byte, key Key) ([]byte, error) {
	identity, err := key.identity()
	if err != nil {
		return nil, err
	}

	r, err := age.Decrypt(bytes.NewReader(ciphertext), identity)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrOpen, err)
	}

	plaintext, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrOpen, err)
	}

	return plaintext, nil
}
