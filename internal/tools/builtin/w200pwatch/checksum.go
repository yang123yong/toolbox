// checksum.go: W200P 腕表协议校验和算法
package w200pwatch

// CalculateChecksum: Ck_sum = 0xFF - (sum(Buffer) % 256)
// Buffer includes Header (0xBD), MsgID, and Payload bytes
func CalculateChecksum(buf []byte) uint8 {
	var sum uint32
	for _, b := range buf {
		sum += uint32(b)
	}
	return uint8(0xFF - (sum % 0x100))
}
