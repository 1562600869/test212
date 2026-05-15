package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	switch os.Args[1] {
	case "validate":
		handleValidate()
	case "mock":
		handleMock()
	case "diff":
		handleDiff()
	default:
		fmt.Printf("Unknown command: %s\n", os.Args[1])
		printUsage()
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("OpenAPI Tool - Validate, Mock, and Diff OpenAPI specifications")
	fmt.Println("\nUsage:")
	fmt.Println("  go run main.go <command> [options]")
	fmt.Println("\nCommands:")
	fmt.Println("  validate    Validate an OpenAPI specification file")
	fmt.Println("  mock        Start a mock server based on OpenAPI specification")
	fmt.Println("  diff        Compare two OpenAPI specification files")
	fmt.Println("\nExamples:")
	fmt.Println("  go run main.go validate --spec api.json")
	fmt.Println("  go run main.go mock --spec api.json --port 8080")
	fmt.Println("  go run main.go diff --old old.json --new new.json")
}

func handleValidate() {
	fs := flag.NewFlagSet("validate", flag.ExitOnError)
	specFile := fs.String("spec", "", "Path to OpenAPI specification file (JSON or YAML)")
	fs.Parse(os.Args[2:])

	if *specFile == "" {
		fmt.Println("Error: --spec is required")
		os.Exit(1)
	}

	validator := NewValidator()
	err := validator.ValidateFile(*specFile)
	if err != nil {
		fmt.Printf("Validation failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Println("Validation successful!")
}

func handleMock() {
	fs := flag.NewFlagSet("mock", flag.ExitOnError)
	specFile := fs.String("spec", "", "Path to OpenAPI specification file")
	port := fs.Int("port", 8080, "Port to run the mock server on")
	fs.Parse(os.Args[2:])

	if *specFile == "" {
		fmt.Println("Error: --spec is required")
		os.Exit(1)
	}

	mockServer := NewMockServer(*specFile)
	err := mockServer.Start(*port)
	if err != nil {
		fmt.Printf("Mock server error: %v\n", err)
		os.Exit(1)
	}
}

func handleDiff() {
	fs := flag.NewFlagSet("diff", flag.ExitOnError)
	oldFile := fs.String("old", "", "Path to old OpenAPI specification file")
	newFile := fs.String("new", "", "Path to new OpenAPI specification file")
	fs.Parse(os.Args[2:])

	if *oldFile == "" || *newFile == "" {
		fmt.Println("Error: --old and --new are required")
		os.Exit(1)
	}

	differ := NewDiffer()
	err := differ.Compare(*oldFile, *newFile)
	if err != nil {
		fmt.Printf("Diff error: %v\n", err)
		os.Exit(1)
	}
}
