package socketsniffer

import (
	"encoding/binary"
	"net"
)

// injectSamplePackets 用于在开发测试或无管理员权限时，注入仿真的真实网络数据报文
func (t *Tool) injectSamplePackets(count int) {
	if count <= 0 {
		count = 5
	}

	samples := generateMockPackets(t.selectedIP, t.localMAC)
	for i := 0; i < count; i++ {
		idx := i % len(samples)
		t.handleRawPacket(samples[idx])
	}
}

func generateMockPackets(localIP, localMAC string) [][]byte {
	if localIP == "" {
		localIP = "192.168.11.144"
	}

	// 1. HTTP GET 请求模拟
	httpReq := []byte("GET /index.html HTTP/1.1\r\nHost: example.com\r\nUser-Agent: IPTool/2.0\r\nAccept: */*\r\n\r\n")
	p1 := buildMockIPv4Packet("192.168.11.144", "93.184.216.34", 6, 54656, 80, 1000, 2000, 0x18, httpReq)

	// 2. HTTP 200 OK 响应模拟
	httpResp := []byte("HTTP/1.1 200 OK\r\nContent-Type: text/html; charset=UTF-8\r\nContent-Length: 45\r\n\r\n<html><body><h1>Hello IPTool!</h1></body></html>")
	p2 := buildMockIPv4Packet("93.184.216.34", "192.168.11.144", 6, 80, 54656, 2000, 1000+uint32(len(httpReq)), 0x18, httpResp)

	// 3. DNS 查询 UDP 报文模拟 (8.8.8.8:53)
	dnsQuery := []byte{0x12, 0x34, 0x01, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x07, 'e', 'x', 'a', 'm', 'p', 'l', 'e', 0x03, 'c', 'o', 'm', 0x00, 0x00, 0x01, 0x00, 0x01}
	p3 := buildMockIPv4UDP("192.168.11.144", "8.8.8.8", 53210, 53, dnsQuery)

	// 4. Modbus TCP 报文模拟 (502 端口)
	modbusData := []byte{0x00, 0x01, 0x00, 0x00, 0x00, 0x06, 0x01, 0x03, 0x00, 0x00, 0x00, 0x0A}
	p4 := buildMockIPv4Packet("192.168.11.144", "192.168.1.100", 6, 49201, 502, 3001, 4001, 0x18, modbusData)

	// 5. ICMP Ping 模拟
	p5 := buildMockIPv4ICMP("192.168.11.144", "1.1.1.1", 8, 0, []byte("abcdefghijklmnopqrstuvwabcdefghi"))

	return [][]byte{p1, p2, p3, p4, p5}
}

func buildMockIPv4Packet(srcIP, dstIP string, proto byte, srcPort, dstPort int, seq, ack uint32, flags byte, payload []byte) []byte {
	totalLen := 20 + 20 + len(payload)
	b := make([]byte, totalLen)
	// IPv4 header (20 bytes)
	b[0] = 0x45 // Version 4, IHL 5
	b[1] = 0x00 // TOS
	binary.BigEndian.PutUint16(b[2:4], uint16(totalLen))
	binary.BigEndian.PutUint16(b[4:6], 0x83FE) // ID
	binary.BigEndian.PutUint16(b[6:8], 0x4000) // DF
	b[8] = 64                                  // TTL
	b[9] = proto                               // 6 = TCP
	binary.BigEndian.PutUint16(b[10:12], 0)    // Checksum
	copy(b[12:16], net.ParseIP(srcIP).To4())
	copy(b[16:20], net.ParseIP(dstIP).To4())

	// TCP header (20 bytes)
	tcp := b[20:]
	binary.BigEndian.PutUint16(tcp[0:2], uint16(srcPort))
	binary.BigEndian.PutUint16(tcp[2:4], uint16(dstPort))
	binary.BigEndian.PutUint32(tcp[4:8], seq)
	binary.BigEndian.PutUint32(tcp[8:12], ack)
	tcp[12] = 0x50 // Data offset 5 (20 bytes)
	tcp[13] = flags
	binary.BigEndian.PutUint16(tcp[14:16], 64240)  // Window
	binary.BigEndian.PutUint16(tcp[16:18], 0xBEEF) // Checksum
	binary.BigEndian.PutUint16(tcp[18:20], 0)      // Urgent

	copy(b[40:], payload)
	return b
}

func buildMockIPv4UDP(srcIP, dstIP string, srcPort, dstPort int, payload []byte) []byte {
	totalLen := 20 + 8 + len(payload)
	b := make([]byte, totalLen)
	b[0] = 0x45
	binary.BigEndian.PutUint16(b[2:4], uint16(totalLen))
	binary.BigEndian.PutUint16(b[4:6], 0x1234)
	b[8] = 64
	b[9] = 17 // UDP
	copy(b[12:16], net.ParseIP(srcIP).To4())
	copy(b[16:20], net.ParseIP(dstIP).To4())

	udp := b[20:]
	binary.BigEndian.PutUint16(udp[0:2], uint16(srcPort))
	binary.BigEndian.PutUint16(udp[2:4], uint16(dstPort))
	binary.BigEndian.PutUint16(udp[4:6], uint16(8+len(payload)))
	binary.BigEndian.PutUint16(udp[6:8], 0)

	copy(b[28:], payload)
	return b
}

func buildMockIPv4ICMP(srcIP, dstIP string, icmpType, code byte, payload []byte) []byte {
	totalLen := 20 + 4 + len(payload)
	b := make([]byte, totalLen)
	b[0] = 0x45
	binary.BigEndian.PutUint16(b[2:4], uint16(totalLen))
	b[8] = 128
	b[9] = 1 // ICMP
	copy(b[12:16], net.ParseIP(srcIP).To4())
	copy(b[16:20], net.ParseIP(dstIP).To4())

	b[20] = icmpType
	b[21] = code
	binary.BigEndian.PutUint16(b[22:24], 0x4B32)

	copy(b[24:], payload)
	return b
}
