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

func (p *Parser) peekError(t Token) {
	msg := fmt.Sprintf("expected next token to be %s, got %s instead (at line %d, col %d)",
		t, p.peekToken.Type, p.peekToken.Line, p.peekToken.Col)
	p.Errors = append(p.Errors, msg)
}

// expectPeek checks the type of the next token and advances if it matches.
func (p *Parser) expectPeek(t Token) bool {
	if p.peekToken.Type == t {
		p.nextToken()
		return true
	}
	p.peekError(t)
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
		p.peekError(RPAREN)
		return nil
	}

	return stmt
}

func (p *Parser) parseColumnDefinitionList() []*ColumnDefinition {
	columns := []*ColumnDefinition{}

	if p.peekToken.Type == RPAREN {
		p.nextToken()
		return columns
	}

	p.nextToken()

	for {
		col := p.parseColumnDefinition()
		if col == nil {
			// A parsing error occurred in parseColumnDefinition
			return nil
		}
		columns = append(columns, col)

		if p.peekToken.Type == RPAREN {
			p.nextToken()
			break
		}

		if !p.expectPeek(COMMA) {
			// Error is handled by expectPeek
			return nil
		}
		// Skip comments after a comma
		if p.peekToken.Type == COMMENT {
			p.nextToken()
		}

		p.nextToken() // Move to the start of the next column def
	}

	return columns
}

func (p *Parser) parseColumnDefinition() *ColumnDefinition {
	if p.curToken.Type != IDENT {
		p.peekError(IDENT)
		return nil
	}
	col := &ColumnDefinition{Name: &Ident{Name: p.curToken.Literal}}

	if !p.expectPeek(IDENT) { // Expecting the type
		return nil
	}
	dataType := &DataType{Name: p.curToken.Literal}
	col.Type = dataType

	if p.peekToken.Type == LPAREN {
		p.nextToken() // consume '('
		if !p.expectPeek(INT) {
			return nil
		}

		size, err := strconv.Atoi(p.curToken.Literal)
		if err != nil {
			// Could add a different kind of error here
			return nil
		}
		dataType.Size = size

		if !p.expectPeek(RPAREN) {
			return nil
		}
	}

	// Loop to parse constraints
	for {
		switch p.peekToken.Type {
		case NOT:
			p.nextToken()
			if !p.expectPeek(NULL) {
				return nil
			}
			col.Constraints = append(col.Constraints, &Constraint{Type: NOTNULL})
		case PRIMARY:
			p.nextToken()
			if !p.expectPeek(KEY) {
				return nil
			}
			col.Constraints = append(col.Constraints, &Constraint{Type: PRIMARY})
		case AUTOINCREMENT:
			p.nextToken()
			col.Constraints = append(col.Constraints, &Constraint{Type: AUTOINCREMENT})
		default:
			// Check for a trailing comment directive for the column
			if p.peekToken.Type == COMMENT {
				p.nextToken()
				col.Comment = p.curToken.Literal
			}
			return col
		}
	}
}