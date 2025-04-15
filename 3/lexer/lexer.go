package lexer

import (
	"minisoft-compiler/token"
	"strings"
)

type Lexer struct {
	input        string
	position     int  // current position in input (points to current char)
	readPosition int  // current reading position in input (after current char)
	ch           byte // current char under examination
}

func New(input string) *Lexer {
	l := &Lexer{input: input}
	l.readChar()
	return l
}

func (l *Lexer) NextToken() token.Token {
	var tok token.Token

	for {
		l.skipWhitespace()
		rest := l.input[min(l.position, len(l.input)):]
		end := ""
		if strings.HasPrefix(rest, "<!-") {
			end = "-!>"
		} else if strings.HasPrefix(rest, "{--") {
			end = "--}"
		} else {
			break
		}
		n := strings.Index(rest[3:], end)
		if n < 0 {
			for l.ch != 0 {
				l.readChar()
			}
			return token.Token{Type: token.ILLEGAL, Literal: rest}
		}
		for range 3 + n + len(end) {
			l.readChar()
		}
	}

	switch l.ch {
	case '"':
		start := l.position
		l.readChar()
		for l.ch != 0 && l.ch != '"' && l.ch != '\n' {
			if l.ch == '\\' && l.peekChar() != 0 {
				l.readChar()
			}
			l.readChar()
		}
		if l.ch != '"' {
			return token.Token{Type: token.ILLEGAL, Literal: l.input[start:l.position]}
		}
		l.readChar()
		return token.Token{Type: token.STRING, Literal: l.input[start:l.position]}
	case '=':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			literal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.EQ, Literal: literal}
		} else {

			tok = newToken(token.ASSIGN, l.ch)
		}
	case ':':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			literal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.ASSIGN, Literal: literal}
		} else {
			tok = newToken(token.DEFINE, l.ch)
		}

	case '+':
		tok = newToken(token.PLUS, l.ch)
	case '-':
		tok = newToken(token.MINUS, l.ch)
	case '!':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			literal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.NOT_EQ, Literal: literal}
		} else {
			tok = newToken(token.BANG, l.ch)
		}
	case '/':
		tok = newToken(token.SLASH, l.ch)
	case '*':
		tok = newToken(token.ASTERISK, l.ch)
	case '<':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			literal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.LTE, Literal: literal}
		} else {
			tok = newToken(token.LT, l.ch)
		}
	case '>':
		if l.peekChar() == '=' {
			ch := l.ch
			l.readChar()
			literal := string(ch) + string(l.ch)
			tok = token.Token{Type: token.GTE, Literal: literal}
		} else {
			tok = newToken(token.GT, l.ch)
		}
	case ';':
		tok = newToken(token.SEMICOLON, l.ch)
	case ',':
		tok = newToken(token.COMMA, l.ch)
	case '{':
		tok = newToken(token.LBRACE, l.ch)
	case '}':
		tok = newToken(token.RBRACE, l.ch)
	case '(':
		if l.peekChar() == '+' {
			ch := l.ch
			l.readChar()

			literal := string(ch) + string(l.ch)
			if isDigit(l.peekChar()) {
				l.readChar()
				tok.Type = token.PSIGNEDINT
				var isDecimal bool

				tok.Literal, isDecimal = l.readNumber()
				tok.Literal = literal + tok.Literal
				if isDecimal {
					tok.Type = token.PSIGNEDFLOAT
				}

				if l.ch == ')' {
					tok.Literal = tok.Literal + string(l.ch)
					l.readChar()
					return tok
				} else {

					tok.Type = token.ILLEGAL
					return tok
				}
			}
		} else if l.peekChar() == '-' {
			ch := l.ch
			l.readChar()

			literal := string(ch) + string(l.ch)
			if isDigit(l.peekChar()) {
				l.readChar()
				tok.Type = token.NSIGNEDINT
				var isDecimal bool

				tok.Literal, isDecimal = l.readNumber()
				tok.Literal = literal + tok.Literal
				if isDecimal {
					tok.Type = token.NSIGNEDFLOAT
				}

				if l.ch == ')' {
					tok.Literal = tok.Literal + string(l.ch)
					l.readChar()
					return tok
				} else {
					tok.Type = token.ILLEGAL
					return tok
				}
			}

		} else {
			tok = newToken(token.LPAREN, l.ch)
		}
	case ')':
		tok = newToken(token.RPAREN, l.ch)
	case '[':
		tok = newToken(token.LBRACKET, l.ch)
	case ']':
		tok = newToken(token.RBRACKET, l.ch)

	case 0:
		tok.Literal = ""
		tok.Type = token.EOF
	default:
		if isFirstLetter(l.ch) {
			tok.Literal = l.readIdentifier()
			tok.Type = token.LookupIdent(tok.Literal)
			return tok
		} else if isDigit(l.ch) {
			tok.Type = token.INT
			var isDecimal bool
			tok.Literal, isDecimal = l.readNumber()
			if isDecimal {
				tok.Type = token.FLOAT
			}
			return tok
		} else if l.ch == '@' {
			l.readChar()
			tok.Literal = "@" + l.readIdentifier()
			if tok.Literal == "@define" {
				tok.Type = token.DEFINE_W
				return tok
			} else {
				tok.Type = token.ILLEGAL
				return tok
			}
		} else {
			tok = newToken(token.ILLEGAL, l.ch)
		}
	}

	l.readChar()
	return tok
}

func (l *Lexer) skipWhitespace() {
	for l.ch == ' ' || l.ch == '\t' || l.ch == '\n' || l.ch == '\r' {
		l.readChar()
	}
}

func (l *Lexer) readChar() {
	if l.readPosition >= len(l.input) {
		l.ch = 0
	} else {
		l.ch = l.input[l.readPosition]
	}
	l.position = l.readPosition
	l.readPosition += 1
}

func (l *Lexer) peekChar() byte {
	if l.readPosition >= len(l.input) {
		return 0
	} else {
		return l.input[l.readPosition]
	}
}

func (l *Lexer) readIdentifier() string {
	position := l.position
	for isAlphanumerical(l.ch) {
		l.readChar()
	}
	return l.input[position:l.position]
}

func (l *Lexer) readNumber() (string, bool) {
	position := l.position
	for isDigit(l.ch) {
		l.readChar()
	}
	if l.ch == '.' {
		l.readChar()
		for isDigit(l.ch) {
			l.readChar()
		}
		return l.input[position:l.position], true
	}
	return l.input[position:l.position], false
}

func isFirstLetter(ch byte) bool {
	return 'a' <= ch && ch <= 'z' || 'A' <= ch && ch <= 'Z'
}
func isCharacter(ch byte) bool {
	return 'a' <= ch && ch <= 'z' || ch == '_' || '0' <= ch && ch <= '9'
}
func isAlphanumerical(ch byte) bool {
	return 'a' <= ch && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch == '_' || '0' <= ch && ch <= '9'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}

func newToken(tokenType token.TokenType, ch byte) token.Token {
	return token.Token{Type: tokenType, Literal: string(ch)}
}
