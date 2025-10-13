package sql

import (
	"io"
	"strings"
)

type Scanner struct {
	src    []byte
	offset int

	// Current position
	line int
	col  int
}

func NewScanner(r io.Reader) (*Scanner, error) {
	src, err := io.ReadAll(r)
	if err != nil {
		return nil, err
	}
	return &Scanner{src: src, line: 1, col: 1}, nil
}

// Scan reads the next token and returns its type, literal, and position.
func (s *Scanner) Scan() (tok Token, lit string, line int, col int) {
	s.skipWhitespace()

	// Store start position of the token
	startLine, startCol := s.line, s.col

	if s.offset >= len(s.src) {
		return EOF, "", s.line, s.col
	}

	ch := s.src[s.offset]

	if ch == '-' && s.offset+1 < len(s.src) && s.src[s.offset+1] == '-' {
		lit = s.scanComment()
		return COMMENT, lit, startLine, startCol
	}

	if isLetter(ch) {
		lit = s.scanIdentifier()
		if keyword, ok := keywords[strings.ToUpper(lit)]; ok {
			return keyword, lit, startLine, startCol
		}
		return IDENT, lit, startLine, startCol
	} else if isDigit(ch) {
		lit = s.scanNumber()
		return INT, lit, startLine, startCol
	} else if ch == '\'' {
		lit = s.scanString()
		return STRING, lit, startLine, startCol
	} else if ch == '"' {
		lit = s.scanQuotedIdentifier()
		return IDENT, lit, startLine, startCol
	}

	// Handle single-character tokens
	s.advance()
	switch ch {
	case '*':
		return ASTERISK, "*", startLine, startCol
	case ',':
		return COMMA, ",", startLine, startCol
	case '(': 
		return LPAREN, "(", startLine, startCol
	case ')':
		return RPAREN, ")", startLine, startCol
	case ';':
		return SEMICOLON, ";", startLine, startCol
	case '=':
		return EQUALS, "=", startLine, startCol
	}

	return ILLEGAL, string(ch), startLine, startCol
}

func (s *Scanner) advance() {
	if s.offset >= len(s.src) {
		return
	}
	if s.src[s.offset] == '\n' {
		s.line++
		s.col = 1
	} else {
		s.col++
	}
	s.offset++
}

func (s *Scanner) skipWhitespace() {
	for s.offset < len(s.src) {
		ch := s.src[s.offset]
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' {
			s.advance()
		} else {
			break
		}
	}
}

func (s *Scanner) scanIdentifier() string {
	start := s.offset
	for s.offset < len(s.src) && isLetter(s.src[s.offset]) {
		s.advance()
	}
	return string(s.src[start:s.offset])
}

func (s *Scanner) scanNumber() string {
	start := s.offset
	for s.offset < len(s.src) && isDigit(s.src[s.offset]) {
		s.advance()
	}
	return string(s.src[start:s.offset])
}

func (s *Scanner) scanString() string {
	s.advance() // consume opening '\''
	start := s.offset
	for s.offset < len(s.src) {
		if s.src[s.offset] == '\'' {
			break
		}
		s.advance()
	}
	lit := string(s.src[start:s.offset])
	s.advance() // consume closing '\''
	return lit
}

func (s *Scanner) scanComment() string {
	s.advance() // consume '-'
	s.advance() // consume '-'
	start := s.offset
	for s.offset < len(s.src) && s.src[s.offset] != '\n' {
		s.advance()
	}
	return strings.TrimSpace(string(s.src[start:s.offset]))
}

func (s *Scanner) scanQuotedIdentifier() string {
	s.advance() // consume opening '"'
	start := s.offset
	for s.offset < len(s.src) {
		if s.src[s.offset] == '"' {
			break
		}
		s.advance()
	}
	lit := string(s.src[start:s.offset])
	s.advance() // consume closing '"'
	return lit
}

func isLetter(ch byte) bool {
	return ('a' <= ch && ch <= 'z') || ('A' <= ch && ch <= 'Z') || ch == '_'
}

func isDigit(ch byte) bool {
	return '0' <= ch && ch <= '9'
}