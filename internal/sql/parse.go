package sql

import (
	"fmt"
	"io"
	"strconv"
)

// --- Parser ---

// Parser holds the state of our parser.
type Parser struct {
	s      *Scanner
	Errors []string

	curToken  TokenInfo
	peekToken TokenInfo
}

// TokenInfo holds detailed information about a token.
type TokenInfo struct {
	Type    Token
	Literal string
	Line    int
	Col     int
}

// NewParser creates a new Parser.
func NewParser(r io.Reader) (*Parser, error) {
	s, err := NewScanner(r)
	if err != nil {
		return nil, err
	}

	p := &Parser{
		s:      s,
		Errors: []string{},
	}

	// Read two tokens, so curToken and peekToken are both set.
	p.nextToken()
	p.nextToken()

	return p, nil
}

// nextToken advances the parser's tokens.
func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	tok, lit, line, col := p.s.Scan()
	p.peekToken = TokenInfo{Type: tok, Literal: lit, Line: line, Col: col}
}

// Parse is the main entry point for the parser.
func (p *Parser) Parse() *Program {
	program := &Program{}
	program.Statements = []Stmt{}

	for p.curToken.Type != EOF {
		if p.curToken.Type == SEMICOLON {
			p.nextToken()
			continue
		}
		// Skip comments at the statement level
		if p.curToken.Type == COMMENT {
			p.nextToken()
			continue
		}

		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		p.nextToken()
	}
	return program
}

// --- Error Handling ---

func (p *Parser) error(line, col int, msg string) {
	p.Errors = append(p.Errors, fmt.Sprintf("%s (at line %d, col %d)", msg, line, col))
}

// expectPeek checks the type of the next token and advances if it matches.
// If it doesn't match, it records an error.
func (p *Parser) expectPeek(t Token) bool {
	if p.peekToken.Type == t {
		p.nextToken()
		return true
	}
	msg := fmt.Sprintf("expected next token to be %s, got %s instead", t, p.peekToken.Type)
	p.error(p.peekToken.Line, p.peekToken.Col, msg)
	return false
}

// --- Statement Parsing ---

func (p *Parser) parseStatement() Stmt {
	switch p.curToken.Type {
	case CREATE:
		return p.parseCreateStatement()
	default:
		return nil
	}
}

func (p *Parser) parseCreateStatement() *CreateTableStmt {
	stmt := &CreateTableStmt{}

	if !p.expectPeek(TABLE) {
		return nil
	}

	if !p.expectPeek(IDENT) {
		return nil
	}

	stmt.Name = &Ident{Name: p.curToken.Literal}

	// Check for a trailing comment directive for the table
	if p.peekToken.Type == COMMENT {
		p.nextToken()
		stmt.Comment = p.curToken.Literal
	}

	if !p.expectPeek(LPAREN) {
		return nil
	}

	stmt.Columns = p.parseColumnDefinitionList()

	if p.curToken.Type != RPAREN {
		// This case should be handled by the list parser, but as a safeguard:
		p.error(p.curToken.Line, p.curToken.Col, fmt.Sprintf("expected ) after column definitions, got %s", p.curToken.Type))
		return nil
	}

	return stmt
}

func (p *Parser) parseColumnDefinitionList() []*ColumnDefinition {
	columns := []*ColumnDefinition{}

	p.nextToken() // Consume '('

	// Handle empty list
	if p.curToken.Type == RPAREN {
		return columns
	}

	// Parse first column
	firstCol := p.parseColumnDefinition()
	columns = append(columns, firstCol)

	// Parse subsequent columns
	for p.curToken.Type == COMMA {
		p.nextToken() // Consume comma

		// Handle potential trailing comma
		if p.curToken.Type == RPAREN {
			break
		}

		col := p.parseColumnDefinition()
		columns = append(columns, col)
	}

	if p.curToken.Type != RPAREN {
		p.error(p.curToken.Line, p.curToken.Col, fmt.Sprintf("expected ) after column definitions, got %s", p.curToken.Type))
		return nil
	}

	return columns
}

// parseColumnDefinition parses a single column definition and advances the parser
// to the token immediately after the definition (e.g., a comma or closing parenthesis).
func (p *Parser) parseColumnDefinition() *ColumnDefinition {
	// Skip any comments before the column name
	for p.curToken.Type == COMMENT {
		p.nextToken()
	}

	if p.curToken.Type != IDENT {
		p.error(p.curToken.Line, p.curToken.Col, fmt.Sprintf("expected column name (IDENT), got %s", p.curToken.Type))
		return nil
	}
	col := &ColumnDefinition{Name: &Ident{Name: p.curToken.Literal}}

	p.nextToken() // consume column name

	// Parse data type
	if p.curToken.Type != IDENT && (p.curToken.Type <= keyword_beg || p.curToken.Type >= keyword_end) {
		p.error(p.curToken.Line, p.curToken.Col, fmt.Sprintf("expected data type, got %s", p.curToken.Type))
		return nil
	}
	dataType := &DataType{Name: p.curToken.Literal}
	col.Type = dataType

	p.nextToken() // consume data type

	// Check for type size, e.g., VARCHAR(25)
	if p.curToken.Type == LPAREN {
		p.nextToken() // consume '('
		if p.curToken.Type != INT {
			p.error(p.curToken.Line, p.curToken.Col, fmt.Sprintf("expected integer size, got %s", p.curToken.Type))
			return nil
		}

		size, err := strconv.Atoi(p.curToken.Literal)
		if err != nil {
			p.error(p.curToken.Line, p.curToken.Col, fmt.Sprintf("invalid integer literal for size: %s", p.curToken.Literal))
			return nil
		}
		dataType.Size = size

		p.nextToken() // consume size
		if p.curToken.Type != RPAREN {
			p.error(p.curToken.Line, p.curToken.Col, fmt.Sprintf("expected ) after size, got %s", p.curToken.Type))
			return nil
		}
		p.nextToken() // consume ')'
	}

	// Loop to parse constraints
	for {
		switch p.curToken.Type {
		case NOT:
			p.nextToken() // consume 'NOT'
			if p.curToken.Type != NULL {
				p.error(p.curToken.Line, p.curToken.Col, "expected NULL after NOT")
				return nil
			}
			col.Constraints = append(col.Constraints, &Constraint{Type: NOTNULL})
			p.nextToken() // consume 'NULL'
		case PRIMARY:
			p.nextToken() // consume 'PRIMARY'
			if p.curToken.Type != KEY {
				p.error(p.curToken.Line, p.curToken.Col, "expected KEY after PRIMARY")
				return nil
			}
			col.Constraints = append(col.Constraints, &Constraint{Type: PRIMARY})
			p.nextToken() // consume 'KEY'
		case AUTOINCREMENT:
			col.Constraints = append(col.Constraints, &Constraint{Type: AUTOINCREMENT})
			p.nextToken() // consume 'AUTOINCREMENT'
		case COMMENT:
			col.Comment = p.curToken.Literal
			p.nextToken()
		default:
			// No more constraints for this column
			if p.peekToken.Type == COMMENT {
				col.Comment = p.peekToken.Literal
			}
			return col
		}
	}
}
