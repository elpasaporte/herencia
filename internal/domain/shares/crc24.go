package shares

// The CRC-24 below is copied from respaldo (internal/domain/paperkey/crc24.go,
// github.com/elpasaporte/respaldo), so both tools print the same checksum.

const (
	crc24Init = 0xB704CE
	crc24Poly = 0x1864CFB
	crc24Mask = 0xFFFFFF
	crc24Top  = 0x1000000
	crcShift  = 16 // an octet enters at the top of the 24-bit register
)

// CRC24 returns the OpenPGP CRC-24 (RFC 9580, section 6.1) of data. It ends every
// share and checks every set of encrypted-secret codes.
func CRC24(data []byte) uint32 {
	crc := uint32(crc24Init)

	for _, b := range data {
		crc ^= uint32(b) << crcShift

		for range 8 {
			crc <<= 1
			if crc&crc24Top != 0 {
				crc ^= crc24Poly
			}
		}
	}

	return crc & crc24Mask
}
