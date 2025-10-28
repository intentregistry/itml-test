package parser

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/intent-ecosystem/itml-test/internal/types"
)

// Parser handles ITML file parsing using itml-parser.wasm
type Parser struct {
	wasmPath string
	mu       sync.Mutex
}

// New creates a new ITML parser
func New() *Parser {
	return &Parser{
		wasmPath: "itml-parser.wasm", // Default path, can be overridden
	}
}

// Parse parses an ITML file and returns its AST
func (p *Parser) Parse(filePath string) (*types.AST, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	// Read file content
	content, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file %s: %w", filePath, err)
	}

	// For MVP, we'll implement a simple JSON-based parser
	// In production, this would load and use itml-parser.wasm
	return p.parseITMLContent(filePath, string(content))
}

// parseITMLContent parses ITML content and extracts test cases
// This is a simplified implementation for MVP
func (p *Parser) parseITMLContent(filePath, content string) (*types.AST, error) {
	// Extract file type from filename
	fileName := filepath.Base(filePath)
	fileType := p.extractFileType(fileName)

	// Parse tests section from content
	tests, err := p.extractTests(content)
	if err != nil {
		return nil, fmt.Errorf("failed to extract tests from %s: %w", filePath, err)
	}

	// Extract policy if present
	policy := p.extractPolicy(content)

	ast := &types.AST{
		File:     filePath,
		Type:     fileType,
		Tests:    tests,
		Policy:   policy,
		Metadata: make(map[string]interface{}),
	}

	return ast, nil
}

// extractFileType determines the artifact type from filename
func (p *Parser) extractFileType(fileName string) string {
	// Remove extension
	name := fileName
	if ext := filepath.Ext(fileName); ext != "" {
		name = fileName[:len(fileName)-len(ext)]
	}

	// Check for type indicators
	if strings.Contains(name, "intent") {
		return "intent"
	}
	if strings.Contains(name, "layout") {
		return "layout"
	}
	if strings.Contains(name, "component") {
		return "component"
	}
	if strings.Contains(name, "app") {
		return "app"
	}

	// Default to intent
	return "intent"
}

// extractTests extracts test cases from ITML content
func (p *Parser) extractTests(content string) ([]types.TestCase, error) {
	var tests []types.TestCase
	
	lines := strings.Split(content, "\n")
	inTestsSection := false
	currentTest := ""
	currentGiven := ""
	currentExpect := ""
	currentLine := 0
	currentSection := "" // Track which section we're in: "given" or "expect"
	
	for i, line := range lines {
		originalLine := line
		line = strings.TrimSpace(line)
		
		// Debug: Print each line being processed (commented out for production)
		// fmt.Printf("DEBUG PARSER LINE %d: '%s' (original: '%s')\n", i+1, line, originalLine)
		
		// Skip comments and empty lines
		if strings.HasPrefix(line, "#") || line == "" {
			continue
		}
		
		// Check for tests: section
		if strings.HasPrefix(line, "tests:") {
			inTestsSection = true
			currentLine = i + 1
			continue
		}
		
		// If we're not in tests section, skip
		if !inTestsSection {
			continue
		}
		
		// Check for case definition
		if strings.HasPrefix(line, "case \"") && strings.HasSuffix(line, "\":") {
			// Save previous test if exists
			if currentTest != "" {
				testCase, err := p.buildTestCase(currentTest, currentGiven, currentExpect, currentLine)
				if err == nil {
					tests = append(tests, testCase)
				}
			}
			
			// Start new test
			currentTest = strings.Trim(line[6:len(line)-2], "\"")
			currentGiven = ""
			currentExpect = ""
			currentSection = ""
			currentLine = i + 1
			continue
		}
		
		// Check for given/expect sections
		if strings.HasPrefix(line, "given:") {
			currentSection = "given"
			currentGiven = ""
			continue
		}
		
		if strings.HasPrefix(line, "expect:") {
			currentSection = "expect"
			currentExpect = ""
			continue
		}
		
		// Handle special expect patterns like "expect error contains"
		if strings.HasPrefix(line, "expect error contains") {
			currentSection = "expect"
			currentExpect = "error contains: " + strings.TrimSpace(line[23:]) // Remove "expect error contains "
			continue
		}
		
		// Accumulate content for given/expect
		if currentTest != "" && currentSection != "" {
			// Check if this line is indented (part of given or expect section)
			if strings.HasPrefix(originalLine, "      ") {
				// This line is indented with 6 spaces (part of given/expect content)
				indentedContent := strings.TrimSpace(originalLine)
				if indentedContent != "" {
					if currentSection == "given" {
						if currentGiven != "" {
							currentGiven += "\n" + indentedContent
						} else {
							currentGiven = indentedContent
						}
					} else if currentSection == "expect" {
						if currentExpect != "" {
							currentExpect += "\n" + indentedContent
						} else {
							currentExpect = indentedContent
						}
					}
				}
			}
		}
	}
	
	// Save last test
	if currentTest != "" {
		testCase, err := p.buildTestCase(currentTest, currentGiven, currentExpect, currentLine)
		if err == nil {
			tests = append(tests, testCase)
		}
	}
	
	return tests, nil
}

// buildTestCase constructs a TestCase from parsed content
func (p *Parser) buildTestCase(name, givenStr, expectStr string, line int) (types.TestCase, error) {
	testCase := types.TestCase{
		Name: name,
		Line: line,
		Given: make(map[string]interface{}),
		Expect: make(map[string]interface{}),
	}
	
	// Debug: Print what we're parsing (commented out for production)
	// fmt.Printf("DEBUG PARSER: Building test case '%s'\n", name)
	// fmt.Printf("DEBUG PARSER: Given string: '%s'\n", givenStr)
	// fmt.Printf("DEBUG PARSER: Expect string: '%s'\n", expectStr)
	
	// Parse given section
	if givenStr != "" {
		given, err := p.parseYAMLMap(givenStr)
		if err != nil {
			return testCase, fmt.Errorf("failed to parse given section: %w", err)
		}
		testCase.Given = given
	}
	
	// Parse expect section
	if expectStr != "" {
		expect, err := p.parseYAMLMap(expectStr)
		if err != nil {
			return testCase, fmt.Errorf("failed to parse expect section: %w", err)
		}
		testCase.Expect = expect
	}
	
	// fmt.Printf("DEBUG PARSER: Parsed Given: %+v\n", testCase.Given)
	// fmt.Printf("DEBUG PARSER: Parsed Expect: %+v\n", testCase.Expect)
	
	return testCase, nil
}

// parseYAMLMap parses a simple YAML-like map into Go map
func (p *Parser) parseYAMLMap(content string) (map[string]interface{}, error) {
	result := make(map[string]interface{})
	
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		
		// Simple key: value parsing
		if strings.Contains(line, ":") {
			parts := strings.SplitN(line, ":", 2)
			if len(parts) == 2 {
				key := strings.TrimSpace(parts[0])
				value := strings.TrimSpace(parts[1])
				
				// Remove quotes if present
				if strings.HasPrefix(value, "\"") && strings.HasSuffix(value, "\"") {
					value = value[1 : len(value)-1]
				}
				
				// Try to parse as JSON first
				var jsonValue interface{}
				if err := json.Unmarshal([]byte(value), &jsonValue); err == nil {
					result[key] = jsonValue
				} else {
					// Try to parse as number
					if num, err := strconv.ParseFloat(value, 64); err == nil {
						result[key] = num
					} else if num, err := strconv.ParseBool(value); err == nil {
						result[key] = num
					} else {
						// Treat as string
						result[key] = value
					}
				}
			}
		}
	}
	
	return result, nil
}

// extractPolicy extracts policy configuration from content
func (p *Parser) extractPolicy(content string) map[string]interface{} {
	// Simplified policy extraction for MVP
	policy := make(map[string]interface{})
	
	lines := strings.Split(content, "\n")
	inPolicySection := false
	
	for _, line := range lines {
		line = strings.TrimSpace(line)
		
		if strings.HasPrefix(line, "policy:") {
			inPolicySection = true
			continue
		}
		
		if inPolicySection {
			if strings.HasPrefix(line, "  ") || strings.HasPrefix(line, "\t") {
				// Policy content
				if strings.Contains(line, ":") {
					parts := strings.SplitN(line, ":", 2)
					if len(parts) == 2 {
						key := strings.TrimSpace(parts[0])
						value := strings.TrimSpace(parts[1])
						policy[key] = value
					}
				}
			} else if line != "" && !strings.HasPrefix(line, "#") {
				// End of policy section
				break
			}
		}
	}
	
	return policy
}

// SetWasmPath sets the path to the itml-parser.wasm file
func (p *Parser) SetWasmPath(path string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.wasmPath = path
}
