package codegen

import (
	"bytes"
	"fmt"
	"strings"

	"segoqu.com/sql2go/internal/sql"
)

// Generate takes a SQL AST and generates Go code.
func Generate(prog *sql.Program, packageName string) ([]byte, error) {
	var buf bytes.Buffer

	buf.WriteString(fmt.Sprintf("package %s\n\n", packageName))

	for _, stmt := range prog.Statements {
		err := genStatement(&buf, stmt)
		if err != nil {
			return nil, err
		}
	}

	return buf.Bytes(), nil
}

func genStatement(buf *bytes.Buffer, stmt sql.Stmt) error {
	switch s := stmt.(type) {
	case *sql.CreateTableStmt:
		return genCreateTableStmt(buf, s)
	default:
		// Ignore other statement types for now
		return nil
	}
}

func genCreateTableStmt(buf *bytes.Buffer, stmt *sql.CreateTableStmt) error {
	structName := toPascalCase(stmt.Name.Name)
	if name, ok := parseCommentDirective(stmt.Comment, "name"); ok {
		structName = name
	}

	buf.WriteString(fmt.Sprintf("// %s represents the %s table.\n", structName, stmt.Name.Name))
	buf.WriteString(fmt.Sprintf("type %s struct {\n", structName))

	for _, col := range stmt.Columns {
		fieldName := toPascalCase(col.Name.Name)
		if name, ok := parseCommentDirective(col.Comment, "name"); ok {
			fieldName = name
		}

		goType := mapSQLTypeToGolang(col.Type.Name)

		// Conditionally add json tag
		jsonTag := ""
		if tagName, ok := parseCommentDirective(col.Comment, "json"); ok {
			jsonTag = fmt.Sprintf(`json:"%s"`, tagName)
		}

		buf.WriteString(fmt.Sprintf("\t%s %s `%s`\n", fieldName, goType, jsonTag))
	}

	buf.WriteString("}\n\n")
	return nil
}

// parseCommentDirective looks for a key in a comment string like `key: "value"`
func parseCommentDirective(comment, key string) (string, bool) {
	prefix := key + ":"
	trimmedComment := strings.TrimSpace(comment)
	if !strings.HasPrefix(trimmedComment, prefix) {
		return "", false
	}

	value := strings.TrimPrefix(trimmedComment, prefix)
	value = strings.TrimSpace(value)
	value = strings.Trim(value, "\"") // Trim quotes

	if value == "" {
		return "", false
	}

	return value, true
}

func mapSQLTypeToGolang(sqlType string) string {
	switch strings.ToUpper(sqlType) {
	case "INT", "INTEGER", "TINYINT", "SMALLINT", "MEDIUMINT", "BIGINT":
		return "int64"
	case "TEXT", "VARCHAR", "CHAR", "NVARCHAR", "TINYTEXT", "MEDIUMTEXT", "LONGTEXT":
		return "string"
	case "REAL", "DOUBLE", "FLOAT", "DECIMAL", "NUMERIC":
		return "float64"
	case "BOOLEAN":
		return "bool"
	case "BLOB":
		return "[]byte"
	case "DATE", "DATETIME", "TIMESTAMP":
		return "time.Time"
	default:
		return "any" // Fallback for unknown types
	}
}

func toPascalCase(s string) string {
	// Simple plural to singular
	s = strings.TrimSuffix(s, "s")

	parts := strings.Split(s, "_")
	for i, part := range parts {
		if len(part) > 0 {
			parts[i] = strings.ToUpper(string(part[0])) + part[1:]
		}
	}

	return strings.Join(parts, "")
}
