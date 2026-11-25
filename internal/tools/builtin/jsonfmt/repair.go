package jsonfmt

import (
	"strings"
	"unicode"
)

// repairLooseJSON 对常见非标准 JSON（BOM、注释、单引号、未加引号的键名、尾逗号、Python 字面量）做词法级修复。
func repairLooseJSON(raw string) string {
	src := strings.TrimPrefix(raw, "\uFEFF")
	n := len(src)
	var out strings.Builder
	out.Grow(n + 16)

	i := 0
	for i < n {
		ch := src[i]

		// 跳过行注释 // ...
		if ch == '/' && i+1 < n && src[i+1] == '/' {
			i += 2
			for i < n && src[i] != '\n' {
				i++
			}
			continue
		}

		// 跳过块注释 /* ... */
		if ch == '/' && i+1 < n && src[i+1] == '*' {
			i += 2
			for i+1 < n && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			if i+1 < n {
				i += 2
			} else {
				i = n
			}
			continue
		}

		// 处理双引号与单引号字符串
		if ch == '"' || ch == '\'' {
			quote := ch
			out.WriteByte('"')
			i++
			for i < n {
				c := src[i]
				if c == '\\' && i+1 < n {
					next := src[i+1]
					if quote == '\'' && next == '\'' {
						out.WriteByte('\'')
					} else {
						out.WriteByte('\\')
						out.WriteByte(next)
					}
					i += 2
					continue
				}
				if c == quote {
					i++
					break
				}
				switch c {
				case '"':
					out.WriteString(`\"`)
				case '\n':
					out.WriteString(`\n`)
				case '\r':
					out.WriteString(`\r`)
				case '\t':
					out.WriteString(`\t`)
				default:
					out.WriteByte(c)
				}
				i++
			}
			out.WriteByte('"')
			continue
		}

		// 去除容器闭合前的多余尾逗号
		if ch == ',' {
			j := skipWSAndComments(src, i+1)
			if j < n && (src[j] == ']' || src[j] == '}') {
				i++
				continue
			}
			out.WriteByte(',')
			i++
			continue
		}

		// 处理标识符：未加引号对象键名、Python True/False/None、JS undefined
		if isIdentStart(ch) {
			start := i
			i++
			for i < n && isIdentPart(src[i]) {
				i++
			}
			word := src[start:i]
			afterWS := skipWSAndComments(src, i)
			if afterWS < n && src[afterWS] == ':' {
				out.WriteByte('"')
				out.WriteString(word)
				out.WriteByte('"')
				continue
			}
			switch word {
			case "True":
				out.WriteString("true")
			case "False":
				out.WriteString("false")
			case "None", "undefined", "NaN", "Infinity":
				out.WriteString("null")
			default:
				out.WriteString(word)
			}
			continue
		}

		out.WriteByte(ch)
		i++
	}

	return out.String()
}

func skipWSAndComments(src string, idx int) int {
	n := len(src)
	for idx < n {
		ch := src[idx]
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			idx++
			continue
		}
		if ch == '/' && idx+1 < n && src[idx+1] == '/' {
			idx += 2
			for idx < n && src[idx] != '\n' {
				idx++
			}
			continue
		}
		if ch == '/' && idx+1 < n && src[idx+1] == '*' {
			idx += 2
			for idx+1 < n && !(src[idx] == '*' && src[idx+1] == '/') {
				idx++
			}
			if idx+1 < n {
				idx += 2
			} else {
				idx = n
			}
			continue
		}
		break
	}
	return idx
}

func isIdentStart(ch byte) bool {
	return ch == '_' || ch == '$' || unicode.IsLetter(rune(ch))
}

func isIdentPart(ch byte) bool {
	return ch == '_' || ch == '$' || ch == '-' || unicode.IsLetter(rune(ch)) || unicode.IsDigit(rune(ch))
}
