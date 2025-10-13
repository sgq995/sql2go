package parser

import (
	"io"
	"strconv"
)

// Stmt represents a statement node in the AST.
type Stmt interface {
	stmtNode()
}

// Expr represents an expression node in the AST.
type Expr interface {
	exprNode()
}

// Program represents a whole SQL script, which is a list of statements.
type Program struct {
	Statements []Stmt
}

// --- Statements ---

// CreateTableStmt represents a 'CREATE TABLE' statement.
// e.g., CREATE TABLE users (...)
type CreateTableStmt struct {
	Name    *Ident // Table name
	Columns []*ColumnDefinition
	Comment string // Associated comment for code generation
}

func (*CreateTableStmt) stmtNode() {}

// --- Expressions ---

// Ident represents an identifier.
// e.g., table name, column name
type Ident struct {
	Name string
}

func (*Ident) exprNode() {}

// --- Other Nodes ---

// ColumnDefinition represents a single column in a table definition.
// e.g., name VARCHAR(25) NOT NULL
type ColumnDefinition struct {
	Name        *Ident
	Type        *DataType
	Constraints []*Constraint
	Comment     string
}

// DataType represents a column's type.
// e.g., INT, VARCHAR(25)
type DataType struct {
	Name string
	Size int // For VARCHAR(25), Size would be 25
}

// Constraint represents a column or table constraint.
// e.g., PRIMARY KEY, NOT NULL
type Constraint struct {
	Type Token
	// Name for named constraints could be added later
}

// --- Parser ---

// Parser holds the state of our parser.
type Parser struct {
	s      *Scanner
	errors []string

	curToken  TokenInfo
	peekToken TokenInfo
}

// TokenInfo holds detailed information about a token.
type TokenInfo struct {
	Type    Token
	Literal string
}

// NewParser creates a new Parser.
func NewParser(r io.Reader) (*Parser, error) {
	s, err := NewScanner(r)
	if err != nil {
		return nil, err
	}

	p := &Parser{
		s:      s,
		errors: []string{},
	}

	// Read two tokens, so curToken and peekToken are both set.
	p.nextToken()
	p.nextToken()

	return p, nil
}

// nextToken advances the parser's tokens.
func (p *Parser) nextToken() {
	p.curToken = p.peekToken
	tok, lit := p.s.Scan()
	p.peekToken = TokenInfo{Type: tok, Literal: lit}
}

// Parse is the main entry point for the parser.
// It parses the entire input and returns the root AST node.
func (p *Parser) Parse() *Program {
	program := &Program{}
	program.Statements = []Stmt{}

	for p.curToken.Type != EOF {
		stmt := p.parseStatement()
		if stmt != nil {
			program.Statements = append(program.Statements, stmt)
		}
		p.nextToken()
	}
	return program
}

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

	if !p.expectPeek(LPAREN) {
		return nil
	}

	stmt.Columns = p.parseColumnDefinitionList()

	if p.curToken.Type != RPAREN {
		return nil // Expected ')'
	}

	return stmt
}

// expectPeek checks the type of the next token and advances if it matches.
func (p *Parser) expectPeek(t Token) bool {
	if p.peekToken.Type == t {
		p.nextToken()
		return true
	}
	return false
}

// parseColumnDefinitionList parses the list of columns until a ')' is found.
func (p *Parser) parseColumnDefinitionList() []*ColumnDefinition {
	columns := []*ColumnDefinition{}

	if p.peekToken.Type == RPAREN {
		p.nextToken()
		return columns
	}

	p.nextToken()

	col := p.parseColumnDefinition()
	columns = append(columns, col)

	for p.peekToken.Type == COMMA {
		p.nextToken() // consume ','
		p.nextToken() // move to the next column name
		col := p.parseColumnDefinition()
		columns = append(columns, col)
	}

	if !p.expectPeek(RPAREN) {
		return nil
	}

	return columns
}

// parseColumnDefinition parses a single column definition.
// Assumes the current token is the column name.
func (p *Parser) parseColumnDefinition() *ColumnDefinition {
	col := &ColumnDefinition{Name: &Ident{Name: p.curToken.Literal}}

	if p.curToken.Type != IDENT {
		return nil // Invalid syntax, expected column name
	}

	// Parse 'name type'
	if !p.expectPeek(IDENT) { // Expecting the type
		return nil
	}
	dataType := &DataType{Name: p.curToken.Literal}
	col.Type = dataType

	// Check for type size, e.g., VARCHAR(25)
	if p.peekToken.Type == LPAREN {
		p.nextToken() // consume '('
		if !p.expectPeek(INT) {
			return nil // Expected an integer size
		}

		size, err := strconv.Atoi(p.curToken.Literal)
		if err != nil {
			return nil // Invalid integer literal
		}
		dataType.Size = size

		if !p.expectPeek(RPAREN) {
			return nil // Expected ')'
		}
	}

	// Loop to parse constraints
	for {
		switch p.peekToken.Type {
		case NOT:
			p.nextToken() // consume 'NOT'
			if !p.expectPeek(NULL) {
				return nil // error: NOT must be followed by NULL
			}
			col.Constraints = append(col.Constraints, &Constraint{Type: NOTNULL})
		case PRIMARY:
			p.nextToken() // consume 'PRIMARY'
			if !p.expectPeek(KEY) {
				return nil // error: PRIMARY must be followed by KEY
			}
			col.Constraints = append(col.Constraints, &Constraint{Type: PRIMARY})
		case AUTOINCREMENT:
			p.nextToken() // consume 'AUTOINCREMENT'
			col.Constraints = append(col.Constraints, &Constraint{Type: AUTOINCREMENT})
		default:
			// No more constraints for this column
			return col
		}
	}
}