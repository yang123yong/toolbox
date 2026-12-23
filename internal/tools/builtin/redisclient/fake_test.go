package redisclient

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/redis/go-redis/v9"
)

// fakeRedis 是一个最小化的 RESP2 假 Redis 服务端，用于在无外部依赖的情况下测试各 action 的真实交互路径。
type fakeRedis struct {
	ln   net.Listener
	mu   sync.Mutex
	cmds [][]string
}

func startFakeRedis(t *testing.T) *fakeRedis {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("启动假 Redis 服务失败: %v", err)
	}
	f := &fakeRedis{ln: ln}
	go func() {
		for {
			conn, acceptErr := ln.Accept()
			if acceptErr != nil {
				return
			}
			go f.serve(conn)
		}
	}()
	t.Cleanup(func() { f.Close() })
	return f
}

func (f *fakeRedis) Close() {
	if f.ln != nil {
		_ = f.ln.Close()
	}
}

func (f *fakeRedis) HostPort() (string, int) {
	addr := f.ln.Addr().(*net.TCPAddr)
	return addr.IP.String(), addr.Port
}

func (f *fakeRedis) Commands() [][]string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([][]string, len(f.cmds))
	copy(out, f.cmds)
	return out
}

func (f *fakeRedis) serve(conn net.Conn) {
	defer conn.Close()
	r := bufio.NewReader(conn)
	w := bufio.NewWriter(conn)
	for {
		args, err := readRESPCommand(r)
		if err != nil {
			return
		}
		f.mu.Lock()
		f.cmds = append(f.cmds, args)
		f.mu.Unlock()
		if err := writeRESP(w, f.dispatch(args)); err != nil {
			return
		}
		if err := w.Flush(); err != nil {
			return
		}
	}
}

func readRESPCommand(r *bufio.Reader) ([]string, error) {
	line, err := r.ReadString('\n')
	if err != nil {
		return nil, err
	}
	line = strings.TrimRight(line, "\r\n")
	if !strings.HasPrefix(line, "*") {
		if line == "" {
			return nil, errors.New("empty command")
		}
		return strings.Fields(line), nil
	}
	n, err := strconv.Atoi(strings.TrimPrefix(line, "*"))
	if err != nil || n <= 0 {
		return nil, fmt.Errorf("invalid array length: %q", line)
	}
	args := make([]string, 0, n)
	for i := 0; i < n; i++ {
		header, err := r.ReadString('\n')
		if err != nil {
			return nil, err
		}
		header = strings.TrimRight(header, "\r\n")
		if !strings.HasPrefix(header, "$") {
			return nil, fmt.Errorf("invalid bulk header: %q", header)
		}
		size, err := strconv.Atoi(strings.TrimPrefix(header, "$"))
		if err != nil || size < 0 {
			return nil, fmt.Errorf("invalid bulk size: %q", header)
		}
		buf := make([]byte, size+2)
		if _, err := io.ReadFull(r, buf); err != nil {
			return nil, err
		}
		args = append(args, string(buf[:size]))
	}
	return args, nil
}

type respSimple string
type respError string
type respBulk string
type respInt int64
type respNil struct{}
type respArray []any

func writeRESP(w *bufio.Writer, v any) error {
	switch val := v.(type) {
	case respSimple:
		_, err := fmt.Fprintf(w, "+%s\r\n", val)
		return err
	case respError:
		_, err := fmt.Fprintf(w, "-%s\r\n", val)
		return err
	case respInt:
		_, err := fmt.Fprintf(w, ":%d\r\n", int64(val))
		return err
	case respNil:
		_, err := w.WriteString("$-1\r\n")
		return err
	case respBulk:
		if _, err := fmt.Fprintf(w, "$%d\r\n", len(val)); err != nil {
			return err
		}
		if _, err := w.WriteString(string(val)); err != nil {
			return err
		}
		_, err := w.WriteString("\r\n")
		return err
	case respArray:
		if val == nil {
			_, err := w.WriteString("*-1\r\n")
			return err
		}
		if _, err := fmt.Fprintf(w, "*%d\r\n", len(val)); err != nil {
			return err
		}
		for _, item := range val {
			if err := writeRESP(w, item); err != nil {
				return err
			}
		}
		return nil
	default:
		return fmt.Errorf("unsupported resp type %T", v)
	}
}

func bulkArray(items ...string) respArray {
	arr := make(respArray, len(items))
	for i, item := range items {
		arr[i] = respBulk(item)
	}
	return arr
}

func (f *fakeRedis) dispatch(args []string) any {
	if len(args) == 0 {
		return respError("ERR empty command")
	}
	cmd := strings.ToUpper(args[0])
	rest := args[1:]
	arg := func(i int) string {
		if i < len(rest) {
			return rest[i]
		}
		return ""
	}
	switch cmd {
	case "PING":
		if len(rest) > 0 {
			return respBulk(rest[0])
		}
		return respSimple("PONG")
	case "HELLO":
		// 返回错误让 go-redis 回退到 RESP2 协议
		return respError("ERR unknown command 'HELLO'")
	case "ECHO":
		return respBulk(arg(0))
	case "CLIENT":
		if strings.ToUpper(arg(0)) == "LIST" {
			return respBulk("id=1 addr=127.0.0.1:1234 name= type=normal\nid=2 addr=127.0.0.1:5678 name= type=normal\n\n")
		}
		return respSimple("OK")
	case "INFO":
		return respBulk("# Server\r\nredis_version:7.2.4\r\n# Keyspace\r\ndb0:keys=10,expires=2,avg_ttl=3600\r\ndb1:keys=5,expires=0,avg_ttl=0\r\n")
	case "TYPE":
		key := arg(0)
		switch {
		case key == "missing":
			return respSimple("none")
		case strings.HasPrefix(key, "hash"):
			return respSimple("hash")
		case strings.HasPrefix(key, "list"):
			return respSimple("list")
		case strings.HasPrefix(key, "set"):
			return respSimple("set")
		case strings.HasPrefix(key, "zset"):
			return respSimple("zset")
		case strings.HasPrefix(key, "stream"):
			return respSimple("stream")
		case strings.HasPrefix(key, "weird"):
			return respSimple("bitmap")
		default:
			return respSimple("string")
		}
	case "TTL":
		key := arg(0)
		if key == "missing" {
			return respInt(-2)
		}
		if strings.HasPrefix(key, "persist") {
			return respInt(-1)
		}
		return respInt(3600)
	case "GET":
		key := arg(0)
		if key == "missing" {
			return respNil{}
		}
		if strings.HasPrefix(key, "bin") {
			return respBulk("abc\x00def")
		}
		return respBulk("hello")
	case "SET":
		return respSimple("OK")
	case "DEL":
		if len(rest) == 0 {
			return respInt(0)
		}
		return respInt(int64(len(rest)))
	case "EXPIRE":
		if arg(0) == "missing" {
			return respInt(0)
		}
		return respInt(1)
	case "PERSIST":
		if strings.HasPrefix(arg(0), "persist") {
			return respInt(0)
		}
		return respInt(1)
	case "EXISTS":
		if arg(0) == "missing" {
			return respInt(0)
		}
		return respInt(1)
	case "RENAME":
		return respSimple("OK")
	case "FLUSHDB":
		return respSimple("OK")
	case "SCAN":
		return respArray{respBulk("0"), bulkArray("k1", "k2")}
	case "SLOWLOG":
		if strings.ToUpper(arg(0)) == "RESET" {
			return respSimple("OK")
		}
		entry := respArray{
			respInt(1),
			respInt(1700000000),
			respInt(1500),
			bulkArray("GET", "foo"),
			respBulk("127.0.0.1:1234"),
			respBulk(""),
		}
		return respArray{entry}
	case "HLEN":
		if strings.HasPrefix(arg(0), "hashbig") {
			return respInt(600)
		}
		return respInt(2)
	case "HGETALL":
		return bulkArray("f1", "v1", "f2", "v2")
	case "HSCAN":
		return respArray{respBulk("0"), bulkArray("f1", "v1", "f2", "v2")}
	case "HKEYS":
		return bulkArray("f1", "f2", "stale")
	case "HSET", "HDEL", "RPUSH", "SADD", "ZADD":
		return respInt(1)
	case "LLEN":
		if strings.HasPrefix(arg(0), "listbig") {
			return respInt(300)
		}
		return respInt(2)
	case "LRANGE":
		return bulkArray("a", "b")
	case "SCARD":
		if strings.HasPrefix(arg(0), "setbig") {
			return respInt(600)
		}
		return respInt(2)
	case "SMEMBERS":
		return bulkArray("m1", "m2")
	case "SSCAN":
		return respArray{respBulk("0"), bulkArray("m1", "m2")}
	case "ZCARD":
		if strings.HasPrefix(arg(0), "zsetbig") {
			return respInt(300)
		}
		return respInt(2)
	case "ZRANGE":
		return bulkArray("m1", "1", "m2", "2.5")
	case "XLEN":
		if strings.HasPrefix(arg(0), "streambig") {
			return respInt(150)
		}
		return respInt(1)
	case "XREVRANGE":
		return respArray{
			respArray{respBulk("1-0"), bulkArray("field", "value")},
		}
	default:
		// CLIENT SETINFO 等握手命令直接回 OK
		return respSimple("OK")
	}
}

// offlineRedisClient 返回一个永不连通的客户端，用于快速覆盖错误处理分支。
func offlineRedisClient() *redis.Client {
	return redis.NewClient(&redis.Options{
		Dialer: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return nil, errors.New("offline")
		},
		MaxRetries: 0,
	})
}

func (f *fakeRedis) ConnectTool(t *testing.T, tool *Tool) {
	t.Helper()
	host, port := f.HostPort()
	payload := fmt.Sprintf(`{"action":"connect","options":{"host":%q,"port":%d,"timeout":1000}}`, host, port)
	res, err := tool.Run(context.Background(), payload)
	if err != nil {
		t.Fatalf("连接假 Redis 失败: %v", err)
	}
	m, ok := res.(map[string]any)
	if !ok || m["connected"] != true {
		t.Fatalf("连接结果异常: %+v", res)
	}
}
