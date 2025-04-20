package codegen

import (
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// cString converts MiniSoft escapes to bytes before quoting them for C99.
// Octal escapes keep the generated source independent of the host encoding.
func cString(literal string) (string, error) {
	s := literal[1 : len(literal)-1]
	var data strings.Builder
	for len(s) > 0 {
		if s[0] != '\\' {
			data.WriteByte(s[0])
			s = s[1:]
			continue
		}
		s = s[1:]
		ch := s[0]
		if ch >= '0' && ch <= '7' {
			limit := 2
			if ch <= '3' {
				limit = 3
			}
			n := 1
			for n < len(s) && n < limit && s[n] >= '0' && s[n] <= '7' {
				n++
			}
			i, _ := strconv.ParseUint(s[:n], 8, 8)
			data.WriteByte(byte(i))
			s = s[n:]
			continue
		}
		if ch == 'u' {
			for len(s) > 0 && s[0] == 'u' {
				s = s[1:]
			}
			i, err := strconv.ParseUint(s[:4], 16, 16)
			if err != nil || !utf8.ValidRune(rune(i)) {
				return "", fmt.Errorf("invalid Unicode escape")
			}
			data.WriteRune(rune(i))
			s = s[4:]
			continue
		}
		switch ch {
		case 'b':
			ch = '\b'
		case 't':
			ch = '\t'
		case 'n':
			ch = '\n'
		case 'f':
			ch = '\f'
		case 'r':
			ch = '\r'
		}
		data.WriteByte(ch)
		s = s[1:]
	}
	var out strings.Builder
	out.WriteByte('"')
	for _, b := range []byte(data.String()) {
		if b >= 32 && b < 127 && b != '"' && b != '\\' && b != '?' {
			out.WriteByte(b)
		} else {
			fmt.Fprintf(&out, "\\%03o", b)
		}
	}
	out.WriteByte('"')
	return out.String(), nil
}
