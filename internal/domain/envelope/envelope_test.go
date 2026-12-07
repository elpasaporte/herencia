package envelope_test

import (
	"bytes"
	"errors"
	"testing"

	"filippo.io/age"

	"github.com/elpasaporte/herencia/internal/domain/envelope"
)

func TestIdentityIsAgeIdentity(t *testing.T) {
	t.Parallel()

	for range 50 {
		key := envelope.NewKey()

		identity, err := age.ParseHybridIdentity(key.Identity())
		if err != nil {
			t.Fatalf("age does not read %s: %v", key.Identity(), err)
		}

		if identity.String() != key.Identity() {
			t.Fatalf("age prints %s, herencia %s", identity.String(), key.Identity())
		}
	}
}

func TestSealOpen(t *testing.T) {
	t.Parallel()

	secret := []byte("the passphrase of the store's key")
	key := envelope.NewKey()

	ciphertext, err := envelope.Seal(secret, key)
	if err != nil {
		t.Fatalf("Seal: %v", err)
	}

	got, err := envelope.Open(ciphertext, key)
	if err != nil || !bytes.Equal(got, secret) {
		t.Fatalf("Open = %q, %v", got, err)
	}

	// The file is standard age: the age library opens it with the printed identity.
	identity, err := age.ParseHybridIdentity(key.Identity())
	if err != nil {
		t.Fatal(err)
	}

	if _, err := age.Decrypt(bytes.NewReader(ciphertext), identity); err != nil {
		t.Fatalf("age.Decrypt: %v", err)
	}
}

func TestOpenRefuses(t *testing.T) {
	t.Parallel()

	key := envelope.NewKey()

	ciphertext, err := envelope.Seal([]byte("secret"), key)
	if err != nil {
		t.Fatal(err)
	}

	if _, err := envelope.Open(ciphertext, envelope.NewKey()); !errors.Is(err, envelope.ErrOpen) {
		t.Fatalf("Open with another key: %v, want ErrOpen", err)
	}

	changed := bytes.Clone(ciphertext)
	changed[len(changed)-1] ^= 1

	if _, err := envelope.Open(changed, key); !errors.Is(err, envelope.ErrOpen) {
		t.Fatalf("Open of a changed file: %v, want ErrOpen", err)
	}
}
