// Package redisclient 负责 INFO 服务器诊断指标采集、内存消耗分析与客户端连接数监控
package redisclient

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

// handleSlowlogGet 获取慢查询日志列表
func (t *Tool) handleSlowlogGet(ctx context.Context, count int64) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	if count <= 0 {
		count = 50
	}

	logs, err := client.SlowLogGet(ctx, count).Result()
	if err != nil {
		return nil, fmt.Errorf("获取慢查询日志失败: %w", err)
	}

	items := make([]map[string]any, 0, len(logs))
	for _, entry := range logs {
		items = append(items, map[string]any{
			"id":         entry.ID,
			"time":       entry.Time.Format("2006-01-02 15:04:05"),
			"durationMs": float64(entry.Duration.Microseconds()) / 1000.0,
			"cmd":        strings.Join(entry.Args, " "),
			"clientAddr": entry.ClientAddr,
		})
	}

	return map[string]any{
		"logs":  items,
		"total": len(items),
	}, nil
}

// handleSlowlogReset 重置清空慢查询日志
func (t *Tool) handleSlowlogReset(ctx context.Context) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	if err := client.Do(ctx, "SLOWLOG", "RESET").Err(); err != nil {
		return nil, fmt.Errorf("重置慢日志失败: %w", err)
	}
	return map[string]any{"success": true}, nil
}

// handleClientList 获取连入 Redis 的活跃客户端列表
func (t *Tool) handleClientList(ctx context.Context) (any, error) {
	t.mu.RLock()
	client := t.client
	t.mu.RUnlock()

	if client == nil {
		return nil, errors.New("Redis 尚未连接")
	}

	out, err := client.ClientList(ctx).Result()
	if err != nil {
		return nil, fmt.Errorf("获取客户端列表失败: %w", err)
	}

	lines := strings.Split(out, "\n")
	clients := make([]map[string]string, 0, len(lines))
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		cMap := make(map[string]string)
		for _, f := range fields {
			parts := strings.SplitN(f, "=", 2)
			if len(parts) == 2 {
				cMap[parts[0]] = parts[1]
			}
		}
		if len(cMap) > 0 {
			clients = append(clients, cMap)
		}
	}

	return map[string]any{
		"clients": clients,
		"total":   len(clients),
	}, nil
}

// parseInfoString 将 INFO 命令返回的纯文本按 key:value 解析为字典
func parseInfoString(s string) map[string]string {
	result := make(map[string]string)
	lines := strings.Split(s, "\n")
	for _, l := range lines {
		l = strings.TrimSpace(l)
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		parts := strings.SplitN(l, ":", 2)
		if len(parts) == 2 {
			result[strings.TrimSpace(parts[0])] = strings.TrimSpace(parts[1])
		}
	}
	return result
}

// parseKeyspace 从 INFO 结果中提取 db0 ~ db15 的 Keys 数量与过期统计及平均 TTL
func parseKeyspace(infoMap map[string]string) []DBInfo {
	dbs := make([]DBInfo, 16)
	for i := 0; i < 16; i++ {
		dbs[i] = DBInfo{DB: i, Keys: 0, Expires: 0, AvgTTL: 0}
		dbKey := fmt.Sprintf("db%d", i)
		if val, ok := infoMap[dbKey]; ok {
			// 格式示例: keys=12,expires=1,avg_ttl=12345
			parts := strings.Split(val, ",")
			for _, p := range parts {
				kv := strings.Split(p, "=")
				if len(kv) == 2 {
					if kv[0] == "keys" {
						dbs[i].Keys, _ = strconv.ParseInt(kv[1], 10, 64)
					} else if kv[0] == "expires" {
						dbs[i].Expires, _ = strconv.ParseInt(kv[1], 10, 64)
					} else if kv[0] == "avg_ttl" {
						dbs[i].AvgTTL, _ = strconv.ParseInt(kv[1], 10, 64)
					}
				}
			}
		}
	}
	return dbs
}
