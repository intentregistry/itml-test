package report

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/intent-ecosystem/itml-test/internal/snapshot"
	"github.com/intent-ecosystem/itml-test/internal/types"
)

// ReporterOptions represents configuration for the reporter
type ReporterOptions struct {
	ReportFormat    string
	OutputDir       string
	Trace           bool
	Snapshots       bool
	UpdateSnapshots bool
	Verbose         bool
	Engine          string
	PolicyMode      string
}

// Reporter handles generation of test reports
type Reporter struct {
	opts *ReporterOptions
}

// TraceReport represents the trace.itml.json format
type TraceReport struct {
	File      string                 `json:"file"`
	Cases     []TraceCase            `json:"cases"`
	Generated time.Time              `json:"generated"`
	Engine    string                 `json:"engine"`
	Policy    string                 `json:"policy"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}

// TraceCase represents a single test case in the trace
type TraceCase struct {
	Name     string                 `json:"name"`
	Status   string                 `json:"status"`
	Duration int64                 `json:"duration_ms"`
	Engine   string                 `json:"engine"`
	Policy   string                 `json:"policy"`
	Events   []TraceEvent           `json:"events"`
	Error    string                 `json:"error,omitempty"`
	Metadata map[string]interface{} `json:"metadata,omitempty"`
}

// TraceEvent represents an execution event
type TraceEvent struct {
	Timestamp int64                  `json:"t"`
	Operation string                 `json:"op"`
	Data      map[string]interface{} `json:"data,omitempty"`
}

// JUnitReport represents JUnit XML structure
type JUnitReport struct {
	TestSuite JUnitTestSuite `xml:"testsuite"`
}

// JUnitTestSuite represents a test suite
type JUnitTestSuite struct {
	Name       string         `xml:"name,attr"`
	Tests      int            `xml:"tests,attr"`
	Failures   int            `xml:"failures,attr"`
	Skipped    int            `xml:"skipped,attr"`
	Time       float64        `xml:"time,attr"`
	Timestamp  string         `xml:"timestamp,attr"`
	Properties []JUnitProperty `xml:"properties>property"`
	TestCases  []JUnitTestCase `xml:"testcase"`
	SystemOut string          `xml:"system-out"`
}

// JUnitTestCase represents a test case
type JUnitTestCase struct {
	ClassName string        `xml:"classname,attr"`
	Name      string        `xml:"name,attr"`
	Time      float64       `xml:"time,attr"`
	Failure   *JUnitFailure `xml:"failure,omitempty"`
	SystemOut string        `xml:"system-out,omitempty"`
}

// JUnitFailure represents a test failure
type JUnitFailure struct {
	Message string `xml:"message,attr"`
	Type    string `xml:"type,attr"`
	Content string `xml:",chardata"`
}

// JUnitProperty represents a property
type JUnitProperty struct {
	Name  string `xml:"name,attr"`
	Value string `xml:"value,attr"`
}

// New creates a new reporter
func New(opts *ReporterOptions) *Reporter {
	return &Reporter{
		opts: opts,
	}
}

// GenerateReports generates all requested reports
func (r *Reporter) GenerateReports(results []types.TestResult) (int, error) {
	reportsGenerated := 0

	// Generate JUnit XML report
	if r.opts.ReportFormat == "junit" {
		err := r.generateJUnitReport(results)
		if err != nil {
			return reportsGenerated, fmt.Errorf("failed to generate JUnit report: %w", err)
		}
		reportsGenerated++
	}

	// Generate trace reports
	if r.opts.Trace {
		err := r.generateTraceReports(results)
		if err != nil {
			return reportsGenerated, fmt.Errorf("failed to generate trace reports: %w", err)
		}
		reportsGenerated++
	}

	// Handle snapshots
	if r.opts.Snapshots {
		snapshotManager := snapshot.New(r.opts.OutputDir, r.opts.UpdateSnapshots)
		_, _, err := snapshotManager.ValidateSnapshots(results)
		if err != nil {
			return reportsGenerated, fmt.Errorf("snapshot validation failed: %w", err)
		}
	}

	return reportsGenerated, nil
}

// generateJUnitReport creates a JUnit XML report
func (r *Reporter) generateJUnitReport(results []types.TestResult) error {
	// Ensure output directory exists
	if err := os.MkdirAll(r.opts.OutputDir, 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Group results by file
	fileResults := make(map[string][]types.TestResult)
	for _, result := range results {
		fileResults[result.TestCase.File] = append(fileResults[result.TestCase.File], result)
	}

	// Create test suite
	testSuite := JUnitTestSuite{
		Name:      "itml",
		Tests:     len(results),
		Failures:  0,
		Skipped:   0,
		Time:      0,
		Timestamp: time.Now().Format(time.RFC3339),
		Properties: []JUnitProperty{
			{Name: "engine", Value: r.opts.Engine},
			{Name: "policy_mode", Value: r.opts.PolicyMode},
		},
		TestCases: []JUnitTestCase{},
	}

	// Add test cases
	for file, fileResultList := range fileResults {
		for _, result := range fileResultList {
			testCase := JUnitTestCase{
				ClassName: file,
				Name:      result.TestCase.Name,
				Time:      result.Duration.Seconds(),
			}

			// Add failure if test failed
			if result.Status == "failed" {
				testSuite.Failures++
				testCase.Failure = &JUnitFailure{
					Message: "Test failed",
					Type:    "AssertionError",
					Content: result.Error,
				}
			} else if result.Status == "skipped" {
				testSuite.Skipped++
			}

			// Add system output
			if r.opts.Verbose {
				testCase.SystemOut = fmt.Sprintf("Engine: %s, Policy: %s, Events: %d", 
					result.Engine, result.Policy, len(result.Events))
			}

			testSuite.TestCases = append(testSuite.TestCases, testCase)
			testSuite.Time += result.Duration.Seconds()
		}
	}

	// Write JUnit XML
	junitPath := filepath.Join(r.opts.OutputDir, "itml-junit.xml")
	err := r.writeJUnitXML(junitPath, testSuite)
	if err != nil {
		return fmt.Errorf("failed to write JUnit XML: %w", err)
	}

	return nil
}

// writeJUnitXML writes JUnit XML to file
func (r *Reporter) writeJUnitXML(path string, testSuite JUnitTestSuite) error {
	// Simple XML generation for MVP
	xml := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<testsuite name="%s" tests="%d" failures="%d" skipped="%d" time="%.3f" timestamp="%s">
  <properties>
`, testSuite.Name, testSuite.Tests, testSuite.Failures, testSuite.Skipped, testSuite.Time, testSuite.Timestamp)

	for _, prop := range testSuite.Properties {
		xml += fmt.Sprintf("    <property name=\"%s\" value=\"%s\"/>\n", prop.Name, prop.Value)
	}

	xml += "  </properties>\n"

	for _, testCase := range testSuite.TestCases {
		xml += fmt.Sprintf("  <testcase classname=\"%s\" name=\"%s\" time=\"%.3f\">\n", 
			testCase.ClassName, testCase.Name, testCase.Time)

		if testCase.Failure != nil {
			xml += fmt.Sprintf("    <failure message=\"%s\" type=\"%s\"><![CDATA[%s]]></failure>\n", 
				testCase.Failure.Message, testCase.Failure.Type, testCase.Failure.Content)
		}

		if testCase.SystemOut != "" {
			xml += fmt.Sprintf("    <system-out><![CDATA[%s]]></system-out>\n", testCase.SystemOut)
		}

		xml += "  </testcase>\n"
	}

	xml += "</testsuite>\n"

	return os.WriteFile(path, []byte(xml), 0644)
}

// generateTraceReports creates trace.itml.json files
func (r *Reporter) generateTraceReports(results []types.TestResult) error {
	// Group results by file
	fileResults := make(map[string][]types.TestResult)
	for _, result := range results {
		fileResults[result.TestCase.File] = append(fileResults[result.TestCase.File], result)
	}

	// Generate trace report for each file
	for file, fileResultList := range fileResults {
		traceReport := TraceReport{
			File:      file,
			Cases:     []TraceCase{},
			Generated: time.Now(),
			Engine:    r.opts.Engine,
			Policy:    r.opts.PolicyMode,
			Metadata: map[string]interface{}{
				"version": "1.0",
				"format":  "itml-trace",
			},
		}

		// Convert test results to trace cases
		for _, result := range fileResultList {
			traceCase := TraceCase{
				Name:     result.TestCase.Name,
				Status:   result.Status,
				Duration: int64(result.Duration.Milliseconds()),
				Engine:   result.Engine,
				Policy:   result.Policy,
				Events:   []TraceEvent{},
				Error:    result.Error,
				Metadata: map[string]interface{}{
					"file": result.TestCase.File,
					"line": result.TestCase.Line,
				},
			}

			// Convert events
			for _, event := range result.Events {
				traceEvent := TraceEvent{
					Timestamp: event.Timestamp.UnixMilli(),
					Operation: event.Operation,
					Data:      event.Data,
				}
				traceCase.Events = append(traceCase.Events, traceEvent)
			}

			traceReport.Cases = append(traceReport.Cases, traceCase)
		}

		// Write trace file
		err := r.writeTraceReport(file, traceReport)
		if err != nil {
			return fmt.Errorf("failed to write trace report for %s: %w", file, err)
		}
	}

	return nil
}

// writeTraceReport writes a trace report to file
func (r *Reporter) writeTraceReport(file string, traceReport TraceReport) error {
	// Determine output path
	var outputPath string
	if r.opts.OutputDir != "" {
		// Write to output directory
		baseName := filepath.Base(file)
		ext := filepath.Ext(baseName)
		if ext != "" {
			baseName = baseName[:len(baseName)-len(ext)]
		}
		outputPath = filepath.Join(r.opts.OutputDir, baseName+".trace.itml.json")
	} else {
		// Write next to source file
		ext := filepath.Ext(file)
		outputPath = file[:len(file)-len(ext)] + ".trace.itml.json"
	}

	// Ensure output directory exists
	if err := os.MkdirAll(filepath.Dir(outputPath), 0755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Marshal to JSON
	jsonData, err := json.MarshalIndent(traceReport, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal trace report: %w", err)
	}

	// Write file
	if err := os.WriteFile(outputPath, jsonData, 0644); err != nil {
		return fmt.Errorf("failed to write trace file: %w", err)
	}

	return nil
}

// GenerateSummary generates a human-readable summary
func (r *Reporter) GenerateSummary(summary *types.Summary) string {
	var output string

	// Overall stats
	total := summary.Passed + summary.Failed + summary.Skipped
	output += fmt.Sprintf("Test Results: %d total, %d passed, %d failed, %d skipped\n", 
		total, summary.Passed, summary.Failed, summary.Skipped)

	if summary.Duration > 0 {
		output += fmt.Sprintf("Duration: %v\n", summary.Duration)
	}

	// Per-file breakdown
	if len(summary.Files) > 0 {
		output += "\nPer-file results:\n"
		for _, file := range summary.Files {
			status := "PASS"
			if file.Failed > 0 {
				status = "FAIL"
			} else if file.Skipped > 0 && file.Passed == 0 {
				status = "SKIP"
			}

			output += fmt.Sprintf("  %s %s (%d passed, %d failed, %d skipped)\n", 
				status, file.Path, file.Passed, file.Failed, file.Skipped)
		}
	}

	// Snapshots
	if summary.UpdatedSnapshots > 0 || summary.ValidatedSnapshots > 0 {
		output += fmt.Sprintf("\nSnapshots: %d updated, %d validated\n", 
			summary.UpdatedSnapshots, summary.ValidatedSnapshots)
	}

	// Reports
	if summary.ReportsGenerated > 0 {
		output += fmt.Sprintf("\nReports generated: %d\n", summary.ReportsGenerated)
	}

	return output
}
