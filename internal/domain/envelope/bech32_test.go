package envelope_test

import (
	"testing"

	"github.com/elpasaporte/herencia/internal/domain/envelope"
)

// TestBech32Vectors checks the encoder against BIP 173's valid strings.
func TestBech32Vectors(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		hrp  string
		data []byte
		want string
	}{
		{hrp: "a", data: nil, want: "a12uel5l"},
		{hrp: "abcdef", data: []byte{
			0x00, 0x44, 0x32, 0x14, 0xc7, 0x42, 0x54, 0xb6, 0x35, 0xcf,
			0x84, 0x65, 0x3a, 0x56, 0xd7, 0xc6, 0x75, 0xbe, 0x77, 0xdf,
		}, want: "abcdef1qpzry9x8gf2tvdw0s3jn54khce6mua7lmqqqxw"},
	} {
		if got := envelope.Bech32Encode(tc.hrp, tc.data); got != tc.want {
			t.Errorf("bech32Encode(%q) = %s, want %s", tc.hrp, got, tc.want)
		}
	}
}
