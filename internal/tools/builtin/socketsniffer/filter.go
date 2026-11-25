package socketsniffer

import (
	"bytes"
	"encoding/hex"
	"strings"
)

func decodeHexPattern(pattern string) []byte {
	tokens := strings.FieldsFunc(pattern, func(r rune) bool {
		return r == ' ' || r == ',' || r == ':' || r == ';' || r == '\r' || r == '\n' || r == '\t'
	})
	if len(tokens) == 0 {
		return nil
	}
	var sb strings.Builder
	for _, tok := range tokens {
		tok = strings.TrimPrefix(strings.TrimPrefix(tok, "0x"), "0X")
		if tok != "" {
			sb.WriteString(tok)
		}
	}
	clean := sb.String()
	if clean == "" || len(clean)%2 != 0 {
		return nil
	}
	b, err := hex.DecodeString(clean)
	if err != nil || len(b) == 0 {
		return nil
	}
	return b
}

// MatchFilter 校验数据包是否满足设定的端口过滤和数据块匹配规则
func MatchFilter(cfg *FilterConfig, pkt *PacketLog, raw []byte) bool {
	if cfg == nil {
		return true
	}

	// 1. 端口过滤检验
	if !matchPortFilter(&cfg.PortFilter, pkt) {
		return false
	}

	// 2. 数据块匹配检验
	if !matchDataBlockFilter(&cfg.DataBlockFilter, pkt, raw) {
		return false
	}

	return true
}

func matchPortFilter(cfg *PortFilterConfig, pkt *PacketLog) bool {
	if cfg == nil || !cfg.Enabled || len(cfg.Rules) == 0 {
		return true
	}

	hit := false
	for _, rule := range cfg.Rules {
		if rule.IsRange {
			if (pkt.SrcPort >= rule.Start && pkt.SrcPort <= rule.End) ||
				(pkt.DstPort >= rule.Start && pkt.DstPort <= rule.End) {
				hit = true
				break
			}
		} else {
			if pkt.SrcPort == rule.Start || pkt.DstPort == rule.Start {
				hit = true
				break
			}
		}
	}

	if cfg.Mode == FilterModeExclude {
		return !hit // 除外模式：命中则丢弃
	}
	return hit // 仅包含模式：命中才保留
}

func matchDataBlockFilter(cfg *DataBlockFilterConfig, pkt *PacketLog, raw []byte) bool {
	if cfg == nil || !cfg.Enabled {
		return true
	}

	// 1. 若配置了 IPTool 经典三槽位模式
	if len(cfg.Items) > 0 {
		return matchDataBlockSlots(cfg, pkt, raw)
	}

	// 2. 兼容旧版 Rules 列表模式
	if len(cfg.Rules) == 0 {
		return true
	}

	hit := false
	for _, rule := range cfg.Rules {
		if matchSingleDataBlockRule(&rule, pkt, raw) {
			hit = true
			break
		}
	}

	if cfg.Mode == FilterModeExclude {
		return !hit
	}
	return hit
}

// matchDataBlockSlots 评估 IPTool 经典 3-槽位 匹配引擎
// 规则：
// 1. 偏移量从 IP 包数据区起点 (raw[ihl:]) 计算相对位置。
// 2. 运算符 “并且”高于“或者”的优先级。
func matchDataBlockSlots(cfg *DataBlockFilterConfig, pkt *PacketLog, raw []byte) bool {
	if len(raw) < 20 {
		return false
	}
	ihl := int(raw[0]&0x0F) * 4
	if ihl < 20 || ihl > len(raw) {
		return false
	}
	ipData := raw[ihl:] // IP 包数据区

	var appData []byte
	if pkt != nil && pkt.PayloadLen > 0 && len(raw) >= pkt.PayloadLen {
		appData = raw[len(raw)-pkt.PayloadLen:]
	}

	isAnywhere := cfg.MatchMode == "anywhere"

	// matchItem 判定单个槽位是否命中
	matchItem := func(item *DataBlockItem) (matched bool, active bool) {
		if item == nil {
			return false, false
		}

		var patternBytes []byte
		if item.HexData != "" {
			if b := decodeHexPattern(item.HexData); len(b) > 0 {
				patternBytes = b
			}
		}
		if len(patternBytes) == 0 && item.TextData != "" {
			cleanText := strings.ReplaceAll(item.TextData, "\r", "")
			cleanText = strings.ReplaceAll(cleanText, "\n", "")
			patternBytes = []byte(cleanText)
		}
		if len(patternBytes) == 0 {
			return false, false // 槽位无内容，未激活
		}

		// 任意位置的数据块匹配
		if isAnywhere {
			return bytes.Contains(ipData, patternBytes), true
		}

		// 特定位置的数据块匹配 (以 IP 包数据区起点为基准，同时兼容应用层 Data 负载起点)
		offset := item.Offset
		pLen := len(patternBytes)

		// 1. 相对于 IP 包数据区 (ipData)
		if offset >= 0 && offset+pLen <= len(ipData) {
			if bytes.Equal(ipData[offset:offset+pLen], patternBytes) {
				return true, true
			}
		}

		// 2. 兼容相对于应用层有效负载区 (appData)
		if appData != nil && offset >= 0 && offset+pLen <= len(appData) {
			if bytes.Equal(appData[offset:offset+pLen], patternBytes) {
				return true, true
			}
		}

		return false, true
	}

	var results []bool
	var activeIndices []int

	for i := 0; i < len(cfg.Items) && i < 3; i++ {
		m, active := matchItem(&cfg.Items[i])
		if active {
			results = append(results, m)
			activeIndices = append(activeIndices, i)
		}
	}

	// 若 3 个槽位均未填写任何有效内容，放行
	if len(results) == 0 {
		return true
	}

	// 仅激活 1 个槽位
	if len(results) == 1 {
		return results[0]
	}

	op1IsAnd := strings.EqualFold(cfg.Op1, "and")
	op2IsAnd := strings.EqualFold(cfg.Op2, "and")

	// 激活 2 个槽位
	if len(results) == 2 {
		opIsAnd := op1IsAnd
		if len(activeIndices) == 2 && activeIndices[0] == 1 && activeIndices[1] == 2 {
			opIsAnd = op2IsAnd
		}
		if opIsAnd {
			return results[0] && results[1]
		}
		return results[0] || results[1]
	}

	// 3 个槽位全部激活：严格执行“并且高于或者的优先级”
	r0, r1, r2 := results[0], results[1], results[2]

	if op1IsAnd && op2IsAnd {
		return r0 && r1 && r2
	}
	if !op1IsAnd && !op2IsAnd {
		return r0 || r1 || r2
	}
	if op1IsAnd && !op2IsAnd {
		// (r0 AND r1) OR r2
		return (r0 && r1) || r2
	}
	// !op1IsAnd && op2IsAnd:
	// r0 OR (r1 AND r2)
	return r0 || (r1 && r2)
}

func matchSingleDataBlockRule(rule *DataBlockRule, pkt *PacketLog, raw []byte) bool {
	if rule.Pattern == "" {
		return false
	}

	// 取应用层有效负载，若无则取整包数据
	targetData := raw
	if pkt.PayloadLen > 0 && len(raw) >= pkt.PayloadLen {
		offset := len(raw) - pkt.PayloadLen
		if offset >= 0 && offset < len(raw) {
			targetData = raw[offset:]
		}
	}

	if rule.Format == DataBlockHex {
		patternBytes := decodeHexPattern(rule.Pattern)
		if len(patternBytes) == 0 {
			return false
		}

		if rule.Position == PositionOffset {
			if rule.Offset < 0 || rule.Offset+len(patternBytes) > len(targetData) {
				return false
			}
			return bytes.Equal(targetData[rule.Offset:rule.Offset+len(patternBytes)], patternBytes)
		}

		return bytes.Contains(targetData, patternBytes)
	}

	// ASCII 文本模式
	patternStr := rule.Pattern
	targetStr := string(targetData)
	if !rule.CaseSensitive {
		patternStr = strings.ToLower(patternStr)
		targetStr = strings.ToLower(targetStr)
	}

	if rule.Position == PositionOffset {
		if rule.Offset < 0 || rule.Offset >= len(targetStr) {
			return false
		}
		return strings.HasPrefix(targetStr[rule.Offset:], patternStr)
	}

	return strings.Contains(targetStr, patternStr)
}
