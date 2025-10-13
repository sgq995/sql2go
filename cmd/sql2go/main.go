package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"segoqu.com/sql2go/internal/codegen"
	"segoqu.com/sql2go/internal/sql"
)

func main() {
	// 1. Check arguments
	if len(os.Args) != 2 {
		log.Fatal("Usage: sql2go <path/to/schema.sql>")
	}
	inputPath := os.Args[1]

	// 2. Open and parse the input file
	file, err := os.Open(inputPath)
	if err != nil {
		log.Fatalf("Error opening input file: %v", err)
	}
	defer file.Close()

	p, err := sql.NewParser(file)
	if err != nil {
		log.Fatalf("Error creating parser: %v", err)
	}
	ast := p.Parse()

	if len(p.Errors) > 0 {
		log.Println("Found parsing errors:")
		for _, msg := range p.Errors {
			log.Println("\t- " + msg)
		}
		os.Exit(1)
	}

	// 3. Determine output path and package name
	dir := filepath.Dir(inputPath)
	packageName := filepath.Base(dir)
	outputFilename := fmt.Sprintf("%s_gen.go", strings.TrimSuffix(filepath.Base(inputPath), filepath.Ext(inputPath)))
	outputPath := filepath.Join(dir, outputFilename)

	// 4. Generate code
	generatedCode, err := codegen.Generate(ast, packageName)
	if err != nil {
		log.Fatalf("Error generating code: %v", err)
	}

	// 5. Write output file
	if err := os.WriteFile(outputPath, generatedCode, 0644); err != nil {
		log.Fatalf("Error writing output file: %v", err)
	}

	fmt.Printf("Successfully generated %s\n", outputPath)
}
