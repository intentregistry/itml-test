package discover

import (
	"context"
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/bmatcuk/doublestar/v4"
	"github.com/intent-ecosystem/itml-test/internal/parser"
	"github.com/intent-ecosystem/itml-test/internal/types"
)

// Discoverer finds and parses ITML test files
type Discoverer struct {
	opts *types.Options
}

// New creates a new test discoverer
func New(opts *types.Options) *Discoverer {
	return &Discoverer{
		opts: opts,
	}
}

// Discover finds and parses ITML files containing tests
func (d *Discoverer) Discover(ctx context.Context, targetPath string) ([]types.TestFile, error) {
	// Find ITML files
	files, err := d.findITMLFiles(targetPath)
	if err != nil {
		return nil, fmt.Errorf("failed to find ITML files: %w", err)
	}

	var testFiles []types.TestFile
	parser := parser.New()

	for _, file := range files {
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		default:
		}

		// Parse the file
		ast, err := parser.Parse(file)
		if err != nil {
		// Include files with parse errors for reporting
		testFiles = append(testFiles, types.TestFile{
			Path:     file,
			ParseErr: err,
		})
			continue
		}

		// Extract test cases
		testCases := d.extractTestCases(ast)
		if len(testCases) == 0 {
			continue // Skip files without tests
		}

		// Apply filters
		filteredCases := d.filterTestCases(testCases)
		if len(filteredCases) == 0 {
			continue // Skip if all cases filtered out
		}

		testFiles = append(testFiles, types.TestFile{
			Path:  file,
			AST:   ast,
			Tests: filteredCases,
		})
	}

	return testFiles, nil
}

// findITMLFiles discovers ITML files using glob patterns
func (d *Discoverer) findITMLFiles(targetPath string) ([]string, error) {
	var patterns []string
	
	// Check if targetPath is a specific file
	if strings.HasSuffix(targetPath, ".itml") {
		// Check if file exists
		if _, err := os.Stat(targetPath); err == nil {
			return []string{targetPath}, nil
		}
		return nil, fmt.Errorf("file not found: %s", targetPath)
	}
	
	if d.opts.Path != "" {
		// Use custom path pattern
		patterns = []string{d.opts.Path}
	} else {
		// Default patterns
		patterns = []string{
			"**/*.itml",
			"tests/*.itml",
			"intents/**/*.itml",
		}
	}

	var allFiles []string
	
	// If targetPath is a directory, search for .itml files directly in it
	if targetPath != "." && !strings.HasSuffix(targetPath, ".itml") {
		// Remove trailing slash if present
		cleanPath := strings.TrimSuffix(targetPath, "/")
		pattern := cleanPath + "/*.itml"
		files, err := doublestar.Glob(os.DirFS("."), pattern)
		if err == nil {
			allFiles = append(allFiles, files...)
		}
		return allFiles, nil
	}
	
	for _, pattern := range patterns {
		files, err := doublestar.Glob(os.DirFS("."), pattern)
		if err != nil {
			return nil, fmt.Errorf("glob pattern %s failed: %w", pattern, err)
		}

		allFiles = append(allFiles, files...)
	}

	// Remove duplicates
	seen := make(map[string]bool)
	var uniqueFiles []string
	for _, file := range allFiles {
		if !seen[file] {
			seen[file] = true
			uniqueFiles = append(uniqueFiles, file)
		}
	}

	return uniqueFiles, nil
}

// extractTestCases extracts test cases from parsed AST
func (d *Discoverer) extractTestCases(ast *types.AST) []types.TestCase {
	var cases []types.TestCase
	
	for _, test := range ast.Tests {
		cases = append(cases, types.TestCase{
			Name:   test.Name,
			Given:  test.Given,
			Expect: test.Expect,
			File:   ast.File,
			Line:   test.Line,
		})
	}
	
	return cases
}

// filterTestCases applies match and skip filters to test cases
func (d *Discoverer) filterTestCases(cases []types.TestCase) []types.TestCase {
	var filtered []types.TestCase
	
	for _, testCase := range cases {
		// Apply skip filter
		if d.opts.Skip != "" {
			skipRegex, err := regexp.Compile(d.opts.Skip)
			if err == nil && skipRegex.MatchString(testCase.Name) {
				continue
			}
		}
		
		// Apply match filter
		if d.opts.Match != "" {
			matchRegex, err := regexp.Compile(d.opts.Match)
			if err != nil || !matchRegex.MatchString(testCase.Name) {
				continue
			}
		}
		
		filtered = append(filtered, testCase)
	}
	
	return filtered
}

// isExecutableArtifact checks if the AST represents an executable artifact
func (d *Discoverer) isExecutableArtifact(ast *types.AST) bool {
	executableTypes := []string{"intent", "layout", "component", "app"}
	
	for _, t := range executableTypes {
		if strings.EqualFold(ast.Type, t) {
			return true
		}
	}
	
	return false
}
