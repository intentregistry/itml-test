package itmltest

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/intent-ecosystem/itml-test/internal/assert"
	"github.com/intent-ecosystem/itml-test/internal/engine"
	"github.com/intent-ecosystem/itml-test/internal/report"
	"github.com/intent-ecosystem/itml-test/internal/types"
)

// Runner orchestrates the test execution process
type Runner struct {
	opts *types.Options
}

// NewRunner creates a new test runner with the given options
func NewRunner(opts *types.Options) *Runner {
	return &Runner{
		opts: opts,
	}
}

// Run discovers and executes ITML tests
func (r *Runner) Run(ctx context.Context, targetPath string) (*types.Summary, error) {
	start := time.Now()
	
	// Note: Discovery is handled by the caller to avoid circular imports
	// This method should be called with pre-discovered files
	
	return &types.Summary{
		Passed:  0,
		Failed:  0,
		Skipped: 0,
		Duration: time.Since(start),
	}, nil
}

// RunWithFiles executes ITML tests with pre-discovered files
func (r *Runner) RunWithFiles(ctx context.Context, files []types.TestFile) (*types.Summary, error) {
	start := time.Now()
	
	if len(files) == 0 {
		return &types.Summary{
			Passed:  0,
			Failed:  0,
			Skipped: 0,
			Duration: time.Since(start),
		}, nil
	}

	// Initialize engine
	engineOpts := &engine.EngineOptions{
		Engine:     r.opts.Engine,
		PolicyMode: r.opts.PolicyMode,
		Verbose:    r.opts.Verbose,
	}
	engineRunner, err := engine.New(r.opts.Engine, engineOpts)
	if err != nil {
		return nil, fmt.Errorf("engine initialization failed: %w", err)
	}
	defer engineRunner.Close()

	// Execute tests
	results := r.executeTests(ctx, files, engineRunner)
	
	// Generate reports
	reporterOpts := &report.ReporterOptions{
		ReportFormat:    r.opts.ReportFormat,
		OutputDir:       r.opts.OutputDir,
		Trace:           r.opts.Trace,
		Snapshots:       r.opts.Snapshots,
		UpdateSnapshots: r.opts.UpdateSnapshots,
		Verbose:         r.opts.Verbose,
	}
	reporter := report.New(reporterOpts)
	reportsGenerated, err := reporter.GenerateReports(results)
	if err != nil {
		return nil, fmt.Errorf("report generation failed: %w", err)
	}

	// Create summary
	summary := r.createSummary(results, time.Since(start), reportsGenerated)
	
	return summary, nil
}

// executeTests runs all test cases with concurrency control
func (r *Runner) executeTests(ctx context.Context, files []types.TestFile, engineRunner engine.Runner) []types.TestResult {
	var results []types.TestResult
	var mu sync.Mutex
	
	// Create worker pool
	workers := r.opts.MaxWorkers
	if workers <= 0 {
		workers = 1
	}
	
	semaphore := make(chan struct{}, workers)
	var wg sync.WaitGroup
	
	for _, file := range files {
		for _, testCase := range file.Tests {
			wg.Add(1)
			go func(tc types.TestCase) {
				defer wg.Done()
				
				// Acquire semaphore
				select {
				case semaphore <- struct{}{}:
				case <-ctx.Done():
					return
				}
				defer func() { <-semaphore }()
				
				// Execute test case
				result := r.executeTestCase(ctx, tc, engineRunner)
				
				// Store result
				mu.Lock()
				results = append(results, result)
				mu.Unlock()
				
				// Check fail-fast
				if r.opts.FailFast && result.Status == "failed" {
					// Cancel context to stop other workers
					// Note: This is a simplified approach; in practice you'd want more sophisticated cancellation
				}
			}(testCase)
		}
	}
	
	wg.Wait()
	return results
}

// executeTestCase runs a single test case
func (r *Runner) executeTestCase(ctx context.Context, testCase types.TestCase, engineRunner engine.Runner) types.TestResult {
	start := time.Now()
	
	// Create timeout context
	timeout := r.opts.MaxTimeout
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	
	timeoutCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	
	result := types.TestResult{
		TestCase: testCase,
		Status:   "failed", // Default to failed, change on success
		Duration: 0,
		Engine:   r.opts.Engine,
		Policy:   r.opts.PolicyMode,
		Events:   []types.Event{},
	}
	
	// Execute the test case
	execResult, err := engineRunner.RunCase(timeoutCtx, testCase)
	if err != nil {
		result.Error = err.Error()
		result.Duration = time.Since(start)
		return result
	}
	
	// Copy execution results
	result.Outputs = execResult.Outputs
	result.HTML = execResult.HTML
	result.JSON = execResult.JSON
	result.Events = execResult.Events
	
	// Perform assertions
	assertion := assert.New()
	err = assertion.Assert(testCase, execResult)
	if err != nil {
		result.Status = "failed"
		result.Error = err.Error()
	} else {
		result.Status = "passed"
	}
	result.Duration = time.Since(start)
	
	return result
}

// createSummary aggregates test results into a summary
func (r *Runner) createSummary(results []types.TestResult, duration time.Duration, reportsGenerated int) *types.Summary {
	summary := &types.Summary{
		Duration:         duration,
		ReportsGenerated: reportsGenerated,
		Files:            []types.FileSummary{},
	}
	
	// Group results by file
	fileResults := make(map[string][]types.TestResult)
	for _, result := range results {
		fileResults[result.TestCase.File] = append(fileResults[result.TestCase.File], result)
	}
	
	// Create file summaries
	for file, fileResultList := range fileResults {
		fileSummary := types.FileSummary{
			Path: file,
		}
		
		for _, result := range fileResultList {
			switch result.Status {
			case "passed":
				summary.Passed++
				fileSummary.Passed++
			case "failed":
				summary.Failed++
				fileSummary.Failed++
			case "skipped":
				summary.Skipped++
				fileSummary.Skipped++
			}
		}
		
		summary.Files = append(summary.Files, fileSummary)
	}
	
	return summary
}