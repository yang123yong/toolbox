package socketsniffer

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"net"
	"strings"
	"time"
)

func parseMACBytes(macStr string, fallback []byte) []byte {
	hw, err := net.ParseMAC(macStr)
	if err == nil && len(hw) == 6 {
		return hw
	}
	return fallback
}

// DecodeIPv4Packet 解析 IPv4 数据报文并构建带有以太网帧结构的高清协议树与字节映射
func DecodeIPv4Packet(index int64, t time.Time, ipRaw []byte, localIP string, localMAC string) (*PacketLog, error) {
	if len(ipRaw) < 20 {
		return nil, fmt.Errorf("报文过短 (< 20 bytes)")
	}

	version := ipRaw[0] >> 4
	if version != 4 {
		return nil, fmt.Errorf("非 IPv4 报文 (version=%d)", version)
	}

	ihl := int(ipRaw[0]&0x0F) * 4
	if ihl < 20 || ihl > len(ipRaw) {
		return nil, fmt.Errorf("非法 IPv4 头部长度 (%d bytes)", ihl)
	}

	tos := ipRaw[1]
	totalLen := int(binary.BigEndian.Uint16(ipRaw[2:4]))
	if totalLen > len(ipRaw) || totalLen < ihl {
		totalLen = len(ipRaw)
	}
	ipRaw = ipRaw[:totalLen] // 裁剪至真实 IP 报文长度

	id := binary.BigEndian.Uint16(ipRaw[4:6])
	flagsAndFrag := binary.BigEndian.Uint16(ipRaw[6:8])
	flags := byte(flagsAndFrag >> 13)
	fragOffset := flagsAndFrag & 0x1FFF
	ttl := ipRaw[8]
	protocolNum := ipRaw[9]
	checksum := binary.BigEndian.Uint16(ipRaw[10:12])
	srcIP := net.IP(ipRaw[12:16]).String()
	dstIP := net.IP(ipRaw[16:20]).String()

	// 判定方向并推导 MAC（仿照经典 IPTool）
	srcMAC := localMAC
	dstMAC := "C0:A4:76:AD:4D:1F" // 远端网关 MAC
	if localIP != "" && srcIP != localIP {
		srcMAC = "2C:F0:5D:3A:D6:EC"
		dstMAC = localMAC
	}
	if srcMAC == "" {
		srcMAC = "2C:F0:5D:3A:D6:EC"
	}
	if dstMAC == "" {
		dstMAC = "C0:A4:76:AD:4D:1F"
	}

	// 构造 14 字节以太网帧头: Destination MAC (6B) + Source MAC (6B) + Type 0x0800 (2B)
	dstMacBytes := parseMACBytes(dstMAC, []byte{0x2C, 0xF0, 0x5D, 0x3A, 0xD6, 0xEC})
	srcMacBytes := parseMACBytes(srcMAC, []byte{0xC0, 0xA4, 0x76, 0xAD, 0x4D, 0x1F})
	ethHeader := make([]byte, 14)
	copy(ethHeader[0:6], dstMacBytes)
	copy(ethHeader[6:12], srcMacBytes)
	ethHeader[12] = 0x08
	ethHeader[13] = 0x00

	// 组装完整以太网帧 (Frame)
	frame := append(ethHeader, ipRaw...)
	const ethOffset = 14 // IP 层在 Frame 中的偏移基址

	protoName := "IP"
	srcPort := 0
	dstPort := 0
	var seq uint32 = 0
	var ack uint32 = 0
	tcpFlagsStr := ""
	ipPayloadOffset := ihl
	payloadLen := len(ipRaw) - ihl

	var l4Tree TreeNode

	switch protocolNum {
	case 6: // TCP
		protoName = "TCP"
		if len(ipRaw) >= ihl+20 {
			tcpRaw := ipRaw[ihl:]
			srcPort = int(binary.BigEndian.Uint16(tcpRaw[0:2]))
			dstPort = int(binary.BigEndian.Uint16(tcpRaw[2:4]))
			seq = binary.BigEndian.Uint32(tcpRaw[4:8])
			ack = binary.BigEndian.Uint32(tcpRaw[8:12])
			tcpHeaderLen := int(tcpRaw[12]>>4) * 4
			if tcpHeaderLen < 20 {
				tcpHeaderLen = 20
			}
			tcpFlags := tcpRaw[13]
			var flagNames []string
			if tcpFlags&0x20 != 0 {
				flagNames = append(flagNames, "URG")
			}
			if tcpFlags&0x10 != 0 {
				flagNames = append(flagNames, "ACK")
			}
			if tcpFlags&0x08 != 0 {
				flagNames = append(flagNames, "PSH")
			}
			if tcpFlags&0x04 != 0 {
				flagNames = append(flagNames, "RST")
			}
			if tcpFlags&0x02 != 0 {
				flagNames = append(flagNames, "SYN")
			}
			if tcpFlags&0x01 != 0 {
				flagNames = append(flagNames, "FIN")
			}
			tcpFlagsStr = strings.Join(flagNames, ", ")
			winSize := binary.BigEndian.Uint16(tcpRaw[14:16])
			tcpCheck := binary.BigEndian.Uint16(tcpRaw[16:18])
			urgPtr := binary.BigEndian.Uint16(tcpRaw[18:20])

			ipPayloadOffset = ihl + tcpHeaderLen
			if ipPayloadOffset > len(ipRaw) {
				ipPayloadOffset = len(ipRaw)
			}
			payloadLen = len(ipRaw) - ipPayloadOffset

			l4Base := ethOffset + ihl
			l4End := ethOffset + ipPayloadOffset

			l4Tree = TreeNode{
				Label: fmt.Sprintf("[-] TCP header (%d bytes)", tcpHeaderLen),
				Value: fmt.Sprintf("Src: %d, Dst: %d, Seq: %d, Ack: %d", srcPort, dstPort, seq, ack),
				Start: l4Base,
				End:   l4End,
				Children: []TreeNode{
					{Label: fmt.Sprintf("Source Port: %d", srcPort), Start: l4Base, End: l4Base + 2},
					{Label: fmt.Sprintf("Destination Port: %d", dstPort), Start: l4Base + 2, End: l4Base + 4},
					{Label: fmt.Sprintf("Sequence Number: %d (0x%X)", seq, seq), Start: l4Base + 4, End: l4Base + 8},
					{Label: fmt.Sprintf("Acknowledgment Number: %d (0x%X)", ack, ack), Start: l4Base + 8, End: l4Base + 12},
					{Label: fmt.Sprintf("Header Length: %d (%d bytes)", tcpHeaderLen/4, tcpHeaderLen), Start: l4Base + 12, End: l4Base + 13},
					{Label: fmt.Sprintf("Flags: 0x%02X (%s)", tcpFlags, tcpFlagsStr), Start: l4Base + 13, End: l4Base + 14},
					{Label: fmt.Sprintf("Window Size: %d", winSize), Start: l4Base + 14, End: l4Base + 16},
					{Label: fmt.Sprintf("Checksum: 0x%04X", tcpCheck), Start: l4Base + 16, End: l4Base + 18},
					{Label: fmt.Sprintf("Urgent Pointer: %d", urgPtr), Start: l4Base + 18, End: l4Base + 20},
				},
			}
		}

	case 17: // UDP
		protoName = "UDP"
		if len(ipRaw) >= ihl+8 {
			udpRaw := ipRaw[ihl:]
			srcPort = int(binary.BigEndian.Uint16(udpRaw[0:2]))
			dstPort = int(binary.BigEndian.Uint16(udpRaw[2:4]))
			udpLen := int(binary.BigEndian.Uint16(udpRaw[4:6]))
			udpCheck := binary.BigEndian.Uint16(udpRaw[6:8])

			ipPayloadOffset = ihl + 8
			if ipPayloadOffset > len(ipRaw) {
				ipPayloadOffset = len(ipRaw)
			}
			payloadLen = len(ipRaw) - ipPayloadOffset

			l4Base := ethOffset + ihl
			l4Tree = TreeNode{
				Label: "[-] UDP header (8 bytes)",
				Value: fmt.Sprintf("Src: %d, Dst: %d, Len: %d", srcPort, dstPort, udpLen),
				Start: l4Base,
				End:   l4Base + 8,
				Children: []TreeNode{
					{Label: fmt.Sprintf("Source Port: %d", srcPort), Start: l4Base, End: l4Base + 2},
					{Label: fmt.Sprintf("Destination Port: %d", dstPort), Start: l4Base + 2, End: l4Base + 4},
					{Label: fmt.Sprintf("Length: %d bytes", udpLen), Start: l4Base + 4, End: l4Base + 6},
					{Label: fmt.Sprintf("Checksum: 0x%04X", udpCheck), Start: l4Base + 6, End: l4Base + 8},
				},
			}
		}

	case 1: // ICMP
		protoName = "ICMP"
		if len(ipRaw) >= ihl+4 {
			icmpRaw := ipRaw[ihl:]
			icmpType := icmpRaw[0]
			icmpCode := icmpRaw[1]
			icmpCheck := binary.BigEndian.Uint16(icmpRaw[2:4])
			typeDesc := "Echo Reply (0)"
			if icmpType == 8 {
				typeDesc = "Echo Request (8)"
			} else if icmpType == 3 {
				typeDesc = "Destination Unreachable (3)"
			}

			ipPayloadOffset = ihl + 4
			if ipPayloadOffset > len(ipRaw) {
				ipPayloadOffset = len(ipRaw)
			}
			payloadLen = len(ipRaw) - ipPayloadOffset

			l4Base := ethOffset + ihl
			l4Tree = TreeNode{
				Label: "[-] ICMP header",
				Value: fmt.Sprintf("Type: %d (%s), Code: %d", icmpType, typeDesc, icmpCode),
				Start: l4Base,
				End:   l4Base + 4,
				Children: []TreeNode{
					{Label: fmt.Sprintf("Type: %d (%s)", icmpType, typeDesc), Start: l4Base, End: l4Base + 1},
					{Label: fmt.Sprintf("Code: %d", icmpCode), Start: l4Base + 1, End: l4Base + 2},
					{Label: fmt.Sprintf("Checksum: 0x%04X", icmpCheck), Start: l4Base + 2, End: l4Base + 4},
				},
			}
		}
	}

	// 组装 Frame 树节点 (0 ~ len(frame))
	frameTree := TreeNode{
		Label: fmt.Sprintf("[-] Frame: %d bytes captured", len(frame)),
		Value: fmt.Sprintf("Arrival Time: %s, Length: %d bytes", t.Format("15:04:05.000"), len(frame)),
		Start: 0,
		End:   len(frame),
	}

	// 组装 MAC header 树节点 (0 ~ 14)
	macTree := TreeNode{
		Label: "[-] MAC header",
		Value: fmt.Sprintf("Dst: %s, Src: %s, Type: 0x0800 (IPv4)", dstMAC, srcMAC),
		Start: 0,
		End:   14,
		Children: []TreeNode{
			{Label: fmt.Sprintf("Destination Address: %s", dstMAC), Start: 0, End: 6},
			{Label: fmt.Sprintf("Source Address: %s", srcMAC), Start: 6, End: 12},
			{Label: "Type: 0x0800 (DoD IP / IPv4)", Start: 12, End: 14},
		},
	}

	// 组装 IPv4 header 树节点 (14 ~ 14 + ihl)
	flagsDesc := "0x0"
	if flags&0x02 != 0 {
		flagsDesc = "0x2 (Don't Fragment)"
	}
	if flags&0x01 != 0 {
		flagsDesc = "0x1 (More Fragments)"
	}

	ipBase := ethOffset
	ipv4Tree := TreeNode{
		Label: fmt.Sprintf("[-] IPv4 header (%d bytes)", ihl),
		Value: fmt.Sprintf("Src: %s, Dst: %s, Proto: %s (%d)", srcIP, dstIP, protoName, protocolNum),
		Start: ipBase,
		End:   ipBase + ihl,
		Children: []TreeNode{
			{Label: fmt.Sprintf("Version: %d", version), Start: ipBase, End: ipBase + 1},
			{Label: fmt.Sprintf("Header length: %d (%d bytes)", ihl/4, ihl), Start: ipBase, End: ipBase + 1},
			{
				Label: fmt.Sprintf("Type of service (TOS): 0x%02X", tos),
				Start: ipBase + 1,
				End:   ipBase + 2,
				Children: []TreeNode{
					{Label: "...000. = Routine (Normal)", Start: ipBase + 1, End: ipBase + 2},
					{Label: "...0.... = Normal Delay", Start: ipBase + 1, End: ipBase + 2},
				},
			},
			{Label: fmt.Sprintf("Total length: %d bytes", totalLen), Start: ipBase + 2, End: ipBase + 4},
			{Label: fmt.Sprintf("Identification: 0x%04X (%d)", id, id), Start: ipBase + 4, End: ipBase + 6},
			{Label: fmt.Sprintf("Flags: %s", flagsDesc), Start: ipBase + 6, End: ipBase + 7},
			{Label: fmt.Sprintf("Fragment offset: %d", fragOffset), Start: ipBase + 6, End: ipBase + 8},
			{Label: fmt.Sprintf("Time to live (TTL): %d", ttl), Start: ipBase + 8, End: ipBase + 9},
			{Label: fmt.Sprintf("Protocol: %d (%s)", protocolNum, protoName), Start: ipBase + 9, End: ipBase + 10},
			{Label: fmt.Sprintf("Header checksum: 0x%04X", checksum), Start: ipBase + 10, End: ipBase + 12},
			{Label: fmt.Sprintf("Source IP: %s", srcIP), Start: ipBase + 12, End: ipBase + 16},
			{Label: fmt.Sprintf("Destination IP: %s", dstIP), Start: ipBase + 16, End: ipBase + 20},
		},
	}

	treeNodes := []TreeNode{frameTree, macTree, ipv4Tree}
	if l4Tree.Label != "" {
		treeNodes = append(treeNodes, l4Tree)
	}

	// 组装 Data (有效负载)
	payloadFrameStart := ethOffset + ipPayloadOffset
	var payloadText string
	var payloadHex strings.Builder
	if payloadLen > 0 && payloadFrameStart < len(frame) {
		pBytes := frame[payloadFrameStart:]
		var textSb strings.Builder
		for _, b := range pBytes {
			if (b >= 32 && b <= 126) || b == '\r' || b == '\n' || b == '\t' || b >= 128 {
				textSb.WriteByte(b)
			} else {
				textSb.WriteByte('.')
			}
		}
		payloadText = textSb.String()

		for i, b := range pBytes {
			if i > 0 {
				payloadHex.WriteByte(' ')
			}
			payloadHex.WriteString(fmt.Sprintf("%02X", b))
		}

		treeNodes = append(treeNodes, TreeNode{
			Label: fmt.Sprintf("[-] Data (%d bytes)", payloadLen),
			Value: fmt.Sprintf("%d bytes payload", payloadLen),
			Start: payloadFrameStart,
			End:   len(frame),
		})
	}

	// 格式化 Frame 的十六进制转储与文本对照
	hexDump, hexOnly, asciiOnly := FormatHexDump(frame)

	summary := fmt.Sprintf("%s %s", protoName, srcIP)
	if srcPort > 0 {
		summary = fmt.Sprintf("%s:%d", summary, srcPort)
	}
	summary = fmt.Sprintf("%s -> %s", summary, dstIP)
	if dstPort > 0 {
		summary = fmt.Sprintf("%s:%d", summary, dstPort)
	}

	return &PacketLog{
		Index:       index,
		Time:        t.Format("15:04:05.000"),
		Timestamp:   t.UnixMilli(),
		ProtoType:   protoName,
		Length:      len(frame),
		SrcIP:       srcIP,
		SrcPort:     srcPort,
		SrcMAC:      srcMAC,
		DstIP:       dstIP,
		DstPort:     dstPort,
		DstMAC:      dstMAC,
		Seq:         seq,
		Ack:         ack,
		Flags:       tcpFlagsStr,
		Summary:     summary,
		Tree:        treeNodes,
		HexDump:     hexDump,
		HexOnly:     hexOnly,
		AsciiOnly:   asciiOnly,
		RawBytesB64: base64.StdEncoding.EncodeToString(frame),
		PayloadLen:  payloadLen,
		PayloadText: payloadText,
		PayloadHex:  payloadHex.String(),
	}, nil
}

// FormatHexDump 生成类似 Wireshark/IPTool 的十六进制转储与可见字符对照
func FormatHexDump(data []byte) (hexDump, hexOnly, asciiOnly string) {
	var dumpSb strings.Builder
	var hexSb strings.Builder
	var asciiSb strings.Builder

	for i := 0; i < len(data); i += 16 {
		end := i + 16
		if end > len(data) {
			end = len(data)
		}
		chunk := data[i:end]

		// 地址偏移 0000, 0010 ...
		dumpSb.WriteString(fmt.Sprintf("%04X  ", i))

		// 十六进制部分 (16字节，8字节中间留空格)
		var hexRow strings.Builder
		var asciiRow strings.Builder

		for j := 0; j < 16; j++ {
			if j < len(chunk) {
				b := chunk[j]
				h := fmt.Sprintf("%02X ", b)
				hexRow.WriteString(h)
				hexSb.WriteString(h)

				if b >= 32 && b <= 126 {
					asciiRow.WriteByte(b)
					asciiSb.WriteByte(b)
				} else {
					asciiRow.WriteByte('.')
					asciiSb.WriteByte('.')
				}
			} else {
				hexRow.WriteString("   ")
			}
			if j == 7 {
				hexRow.WriteString(" ")
			}
		}

		dumpSb.WriteString(hexRow.String())
		dumpSb.WriteString("  |")
		dumpSb.WriteString(asciiRow.String())
		dumpSb.WriteString("|\n")
	}

	return dumpSb.String(), strings.TrimSpace(hexSb.String()), asciiSb.String()
}
