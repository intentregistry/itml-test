package types

import (
	"time"
)

// TestCase represents a single test case from an ITML file
type TestCase struct {
	Name   string                 `json:"name"`
	Given  map[string]interface{} `json:"given"`
	Expect map[string]interface{} `json:"expect"`
	File   string                 `json:"file"`
	Line   int                    `json:"line"`
}

// TestResult represents the result of executing a test case
type TestResult struct {
	TestCase TestCase              `json:"test_case"`
	Status   string                `json:"status"` // "passed", "failed", "skipped"
	Duration time.Duration          `json:"duration"`
	Error    string                `json:"error,omitempty"`
	Outputs  map[string]interface{} `json:"outputs,omitempty"`
	HTML     string                `json:"html,omitempty"`
	JSON     string                `json:"json,omitempty"`
	Events   []Event               `json:"events"`
	Engine   string                `json:"engine"`
	Policy   string                `json:"policy"`
}

// Event represents an execution event during test case run
type Event struct {
	Timestamp time.Time              `json:"timestamp"`
	Operation string                 `json:"operation"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// AST represents the parsed ITML file structure
type AST struct {
	File     string                 `json:"file"`
	Type     string                 `json:"type"` // "intent", "layout", "component", "app"
	Tests    []TestCase             `json:"tests"`
	Policy   map[string]interface{} `json:"policy,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// TestFile represents a parsed ITML file with test cases
type TestFile struct {
	Path     string                `json:"path"`
	AST      *AST                 `json:"ast"`
	Tests    []TestCase           `json:"tests"`
	ParseErr error                `json:"parse_err,omitempty"`
}

// ExecutionResult represents the result of executing a test case
type ExecutionResult struct {
	Outputs map[string]interface{} `json:"outputs"`
	HTML    string                 `json:"html,omitempty"`
	JSON    string                 `json:"json,omitempty"`
	Error   string                 `json:"error,omitempty"`
	Events  []Event                `json:"events"`
}

// Summary represents the results of a test run
type Summary struct {
	Passed             int           `json:"passed"`
	Failed             int           `json:"failed"`
	Skipped            int           `json:"skipped"`
	Duration           time.Duration `json:"duration"`
	UpdatedSnapshots   int           `json:"updated_snapshots"`
	ValidatedSnapshots int           `json:"validated_snapshots"`
	ReportsGenerated   int           `json:"reports_generated"`
	Files              []FileSummary `json:"files"`
}

// FileSummary represents results for a single file
type FileSummary struct {
	Path    string `json:"path"`
	Passed  int    `json:"passed"`
	Failed  int    `json:"failed"`
	Skipped int    `json:"skipped"`
}

// Options represents configuration for running ITML tests
type Options struct {
	Engine          string        // "native" or "wasm"
	ReportFormat    string        // "junit" or ""
	OutputDir       string        // Directory for reports
	Trace           bool          // Generate trace.itml.json files
	Snapshots       bool          // Enable snapshot assertions
	UpdateSnapshots bool          // Update snapshots to current output
	Match           string        // Regex to match case names
	Skip            string        // Regex to skip case names
	FailFast        bool          // Stop on first failure
	MaxTimeout      time.Duration // Maximum timeout per test case
	PolicyMode      string        // "strict" or "permissive"
	Verbose         bool          // Enable verbose logging
	Quiet           bool          // Suppress verbose output
	CI              bool          // CI mode
	MaxWorkers      int           // Maximum concurrent workers
	Path            string        // Custom path pattern for discovery
}
