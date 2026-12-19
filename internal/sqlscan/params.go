// Package sqlscan 定位 SQL 中的命名参数，跳过注释、字符串及引用的标识符。
package sqlscan

import (
	"iter"
	"strings"
	"unicode/utf8"
)

type Dialect uint8

const (
	SQLite Dialect = iota
	MySQL
	SQLServer
)

// Parameters 返回 @name 或 @@ 的字节区间 [start, end)，由绑定器决定如何处理 @@。
func (d Dialect) Parameters(query string) iter.Seq2[int, int] {
	return func(yield func(int, int) bool) {
		for i := 0; i < len(query); {
			c := query[i]
			switch {
			case c == '@':
				start := i
				i++
				if i < len(query) && query[i] == '@' {
					i++
				} else {
					i = d.nameEnd(query, i)
				}
				if i > start+1 && !yield(start, i) {
					return
				}
			case c == '\'' || c == '"' || c == '`' && d != SQLServer:
				i = quotedEnd(query, i+1, c, d == MySQL && c != '`')
			case c == '[' && d != MySQL:
				i = quotedEnd(query, i+1, ']', false)
			case c == '/' && d == MySQL && strings.HasPrefix(query[i:], "/*!"):
				// MySQL 会执行这类注释中的 SQL，继续扫描其中的参数。
				i += 3
			case c == '/' && strings.HasPrefix(query[i:], "/*"):
				i = d.blockCommentEnd(query, i+2)
			case c == '#' && d == MySQL, c == '-' && d.lineComment(query[i:]):
				for i < len(query) && query[i] != '\n' && !(d == SQLServer && query[i] == '\r') {
					i++
				}
			default:
				i++
			}
		}
	}
}

// SQLite 的变量名还可以包含 $ 和命名空间分隔符 ::。
// 不能留下未绑定的原生占位符，否则后续位置参数可能被它提前消费。
func (d Dialect) nameEnd(query string, i int) int {
	for i < len(query) {
		switch {
		case isNameChar(query[i]) || d == SQLite && query[i] == '$':
			i++
		case d == SQLite && strings.HasPrefix(query[i:], "::"):
			i += 2
		default:
			return i
		}
	}
	return i
}

func isNameChar(c byte) bool {
	// SQLite 允许非 ASCII 字节出现在参数名中，必须把整段 UTF-8 名称一起绑定。
	return c >= utf8.RuneSelf || c == '_' || '0' <= c && c <= '9' || 'A' <= c && c <= 'Z' || 'a' <= c && c <= 'z'
}

func (d Dialect) lineComment(s string) bool {
	// MySQL 的 -- 后必须是空白或控制字符，避免将 1--2 当作注释。
	return strings.HasPrefix(s, "--") && (d != MySQL || len(s) == 2 || s[2] <= ' ')
}

func quotedEnd(s string, i int, quote byte, backslash bool) int {
	for i < len(s) {
		c := s[i]
		i++
		if backslash && c == '\\' && i < len(s) {
			i++
		} else if c == quote {
			if i == len(s) || s[i] != quote {
				break
			}
			i++ // 连续两个引号表示转义。
		}
	}
	return i
}

func (d Dialect) blockCommentEnd(s string, i int) int {
	depth := 1
	for i < len(s) && depth > 0 {
		switch {
		case strings.HasPrefix(s[i:], "*/"):
			depth--
			i += 2
		case d == SQLServer && strings.HasPrefix(s[i:], "/*"):
			depth++
			i += 2
		default:
			i++
		}
	}
	return i
}
