package codegen

import (
	"bytes"
	"fmt"
	"go/format"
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

	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("error formatting generated code: %w", err)
	}

	return formatted, nil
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
	tableDirectives := parseAllCommentDirectives(stmt.Comment)
	structName := toPascalCase(stmt.Name.Name)
	if name, ok := tableDirectives["name"]; ok {
		structName = name
	}

	buf.WriteString(fmt.Sprintf("// %s represents the %s table.\n", structName, stmt.Name.Name))
	buf.WriteString(fmt.Sprintf("type %s struct {\n", structName))

	for _, col := range stmt.Columns {
		colDirectives := parseAllCommentDirectives(col.Comment)

		fieldName := toPascalCase(col.Name.Name)
		if name, ok := colDirectives["name"]; ok {
			fieldName = name
		}

		goType := mapSQLTypeToGolang(col.Type.Name)

		jsonTag := ""
		if tagName, ok := colDirectives["json"]; ok {
			jsonTag = fmt.Sprintf(`json:"%s"`, tagName)
		}

		buf.WriteString(fmt.Sprintf("\t%s %s `%s`\n", fieldName, goType, jsonTag))
	}

	buf.WriteString("}\n\n")
	return nil
}

// parseAllCommentDirectives parses a comment string for multiple directives
// like `key1: "value1", key2: "value2"`.
// It returns a map of directive keys to their values.
func parseAllCommentDirectives(comment string) map[string]string {
	directives := make(map[string]string)
	parts := strings.Split(comment, ",") // Split by comma

	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		kv := strings.SplitN(part, ":", 2) // Split into key and value
		if len(kv) != 2 {
			continue // Not a valid key:value pair
		}

		key := strings.TrimSpace(kv[0])
		value := strings.TrimSpace(kv[1])
		value = strings.Trim(value, "\"") // Trim quotes from value

		if key != "" && value != "" {
			directives[key] = value
		}
	}
	return directives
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
