package envelope

import "strings"

// identityHRP is the human-readable part of an age hybrid identity, which
// age prints in upper case.
const identityHRP = "age-secret-key-pq-"

const (
	bech32Charset    = "qpzry9x8gf2tvdw0s3jn54khce6mua7l"
	checksumLength   = 6
	fromBits         = 8
	toBits           = 5
	toMask           = 1<<toBits - 1
	polymodTop       = 25 // the bit that leaves the register at each step
	polymodLowBits   = 0x1ffffff
	checksumConstant = 1 // bech32, not bech32m: age uses the original
)

// bech32Encode encodes data with the lower-case human-readable part hrp, as
// BIP 173 defines it. age keeps its bech32 code internal, and herencia needs
// only this direction: age.ParseHybridIdentity decodes and checks the result.
func bech32Encode(hrp string, data []byte) string {
	values := convertBits(data)
	checksum := bech32Checksum(hrp, values)

	var out strings.Builder

	out.WriteString(hrp)
	out.WriteByte('1')

	for _, v := range append(values, checksum...) {
		out.WriteByte(bech32Charset[v])
	}

	return out.String()
}

// convertBits regroups octets into 5-bit values, padding the last with zeros.
func convertBits(data []byte) []byte {
	var (
		acc  uint32
		bits uint
		out  = make([]byte, 0, (len(data)*fromBits+toBits-1)/toBits)
	)

	for _, b := range data {
		acc = acc<<fromBits | uint32(b)
		bits += fromBits

		for bits >= toBits {
			bits -= toBits
			out = append(out, byte(acc>>bits&toMask))
		}
	}

	if bits > 0 {
		out = append(out, byte(acc<<(toBits-bits)&toMask))
	}

	return out
}

func bech32Checksum(hrp string, values []byte) []byte {
	expanded := make([]byte, 0, 2*len(hrp)+1+len(values)+checksumLength)

	for i := range len(hrp) {
		expanded = append(expanded, hrp[i]>>toBits)
	}

	expanded = append(expanded, 0)

	for i := range len(hrp) {
		expanded = append(expanded, hrp[i]&toMask)
	}

	expanded = append(expanded, values...)
	expanded = append(expanded, make([]byte, checksumLength)...)

	mod := polymod(expanded) ^ checksumConstant
	checksum := make([]byte, checksumLength)

	for i := range checksumLength {
		checksum[i] = byte(mod >> (toBits * (checksumLength - 1 - i)) & toMask)
	}

	return checksum
}

func polymod(values []byte) uint32 {
	generator := [...]uint32{0x3b6a57b2, 0x26508e6d, 0x1ea119fa, 0x3d4233dd, 0x2a1462b3}
	chk := uint32(1)

	for _, v := range values {
		top := chk >> polymodTop
		chk = (chk&polymodLowBits)<<toBits ^ uint32(v)

		for i, g := range generator {
			if top>>i&1 == 1 {
				chk ^= g
			}
		}
	}

	return chk
}
