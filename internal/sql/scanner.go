package sql

import (
	"io"
	"strings"
)

type Scanner struct {
	src    []byte
	offset int
}

func NewScanner(r io.Reader) (*Scanner, error) {
	src, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return &Scanner{src: src}, nil
}

func (s *Scanner) Scan() (tok Token, lit string) {
	s.skipWhitespace()

	if s.offset >= len(s.src) {
		return EOF, ""
	}

	ch := s.src[s.offset]

	if ch == '-' && s.offset+1 < len(s.src) && s.src[s.offset+1] == '-' {
		return s.scanComment()
	}

	if isLetter(ch) {
		return s.scanIdentifier()
	} else if isDigit(ch) {
		return s.scanNumber()
	}

	s.offset++
	switch ch {
	case '\'': // single quote
		return s.scanString()
	case '*':
		return ASTERISK, "*"
	case ',':
		return COMMA, ","
	case '(':
		return LPAREN, "("
	case ')':
		return RPAREN, ")"
	case ';':
		return SEMICOLON, ";"
	case '=':
		return EQUALS, "="
	}

	return ILLEGAL, string(ch)
}

func (s *Scanner) scanIdentifier() (Token, string) {
	start := s.offset
	for s.offset < len(s.src) && isLetter(s.src[s.offset]) {
		s.offset++
	}
	lit := string(s.src[start:s.offset])
	if tok, ok := keywords[strings.ToUpper(lit)]; ok {
		return tok, lit
	}
	return IDENT, lit
}

func (s *Scanner) scanNumber() (Token, string) {
	start := s.offset
	for s.offset < len(s.src) && isDigit(s.src[s.offset]) {
		s.offset++
	}
	return INT, string(s.src[start:s.offset])
}

func (s *Scanner) scanString() (Token, string) {
	start := s.offset
	for s.offset < len(s.src) {
		if s.src[s.offset] == '\'' {
			s.offset++
			break
		}
		s.offset++
	}
	return STRING, string(s.src[start : s.offset-1])
}

func (s *Scanner) skipWhitespace() {
	for s.offset < len(s.src) {
		if ch := s.src[s.offset]; ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			s.offset++
		} else {
			break
		}
	}
}

func (s *Scanner) scanComment() (Token, string) {
	start := s.offset
	s.offset += 2 // Skip --

	for s.offset < len(s.src) && s.src[s.offset] != '\n' {
		s.offset++
	}

	lit := string(s.src[start+2 : s.offset])
	return COMMENT, strings.TrimSpace(lit)
}

func isLetter(ch byte) bool {
	return ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z') || ch == '_'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}
