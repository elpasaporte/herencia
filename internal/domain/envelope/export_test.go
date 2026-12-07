package envelope

// Bech32Encode exposes bech32Encode to the tests.
func Bech32Encode(hrp string, data []byte) string {
	return bech32Encode(hrp, data)
}
