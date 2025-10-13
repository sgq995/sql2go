package sql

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