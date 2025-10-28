package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/fatih/color"
	"github.com/intent-ecosystem/itml-test/internal/discover"
	"github.com/intent-ecosystem/itml-test/internal/types"
	"github.com/intent-ecosystem/itml-test/pkg/itmltest"
	"github.com/spf13/cobra"
)

var (
	version = "dev"
	commit  = "unknown"
)

type runOptions struct {
	engine           string
	report           string
	out              string
	trace            bool
	snapshots        bool
	updateSnapshots  bool
	match            string
	skip             string
	ci               bool
	quiet            bool
	failFast         bool
	path             string
	maxTimeout       int
	policyMode       string
	verbose          bool
}

type snapshotOptions struct {
	update bool
	path   string
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "itml-test",
	Short: "Declarative Test Runner for ITML",
	Long: `Executes tests: sections embedded in .itml files (per ITML v0.1) and outputs 
pass/fail, JUnit XML, execution traces, and render snapshots.

Works standalone and as the engine behind intent-cli test and intent-exec /_exec/test.`,
	Version: fmt.Sprintf("%s (commit: %s)", version, commit),
}

var runCmd = &cobra.Command{
	Use:   "run [path-or-dir]",
	Short: "Run ITML tests",
	Long: `Discover and execute ITML tests from .itml files.

By default, searches for **/*.itml files including tests/*.itml, intents/**/*.itml.
A case is executable if its container artifact compiles (intent, layout, component, or app).`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		opts := &runOptions{}
		
		// Parse flags
		opts.engine, _ = cmd.Flags().GetString("engine")
		opts.report, _ = cmd.Flags().GetString("report")
		opts.out, _ = cmd.Flags().GetString("out")
		opts.trace, _ = cmd.Flags().GetBool("trace")
		opts.snapshots, _ = cmd.Flags().GetBool("snapshots")
		opts.updateSnapshots, _ = cmd.Flags().GetBool("update-snapshots")
		opts.match, _ = cmd.Flags().GetString("match")
		opts.skip, _ = cmd.Flags().GetString("skip")
		opts.ci, _ = cmd.Flags().GetBool("ci")
		opts.quiet, _ = cmd.Flags().GetBool("quiet")
		opts.failFast, _ = cmd.Flags().GetBool("fail-fast")
		opts.path, _ = cmd.Flags().GetString("path")
		opts.maxTimeout, _ = cmd.Flags().GetInt("max-timeout")
		opts.policyMode, _ = cmd.Flags().GetString("policy")
		opts.verbose, _ = cmd.Flags().GetBool("verbose")

		// Set target path
		targetPath := "."
		if len(args) > 0 {
			targetPath = args[0]
		}
		if opts.path != "" {
			targetPath = opts.path
		}

		// Apply CI defaults
		if opts.ci {
			opts.quiet = true
			if !opts.snapshots {
				opts.snapshots = true // Fail on missing snapshots in CI
			}
		}

		return runTests(targetPath, opts)
	},
}

var snapshotCmd = &cobra.Command{
	Use:   "snapshot",
	Short: "Manage test snapshots",
	Long: `Update or validate test snapshots for render output.

Snapshots capture HTML and JSON output from render() steps for regression testing.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		opts := &snapshotOptions{}
		opts.update, _ = cmd.Flags().GetBool("update")
		opts.path, _ = cmd.Flags().GetString("path")

		targetPath := "."
		if opts.path != "" {
			targetPath = opts.path
		}

		return manageSnapshots(targetPath, opts)
	},
}

func init() {
	// Run command flags
	runCmd.Flags().String("engine", "native", "Engine to use: native or wasm")
	runCmd.Flags().String("report", "", "Report format: junit")
	runCmd.Flags().String("out", "./reports", "Output directory for reports")
	runCmd.Flags().Bool("trace", false, "Generate trace.itml.json files")
	runCmd.Flags().Bool("snapshots", false, "Enable snapshot assertions")
	runCmd.Flags().Bool("update-snapshots", false, "Update snapshots to current output")
	runCmd.Flags().String("match", "", "Regex to match case names")
	runCmd.Flags().String("skip", "", "Regex to skip case names")
	runCmd.Flags().Bool("ci", false, "CI mode: quiet, no network, fail on missing snapshots")
	runCmd.Flags().Bool("quiet", false, "Suppress verbose output")
	runCmd.Flags().Bool("fail-fast", false, "Stop on first failure")
	runCmd.Flags().String("path", "", "Glob pattern for files to include")
	runCmd.Flags().Int("max-timeout", 10000, "Maximum timeout per test case (ms)")
	runCmd.Flags().String("policy", "strict", "Policy mode: strict or permissive")
	runCmd.Flags().Bool("verbose", false, "Enable verbose logging")

	// Snapshot command flags
	snapshotCmd.Flags().Bool("update", false, "Update snapshots to current output")
	snapshotCmd.Flags().String("path", "", "Glob pattern for files to process")

	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(snapshotCmd)
}

func runTests(targetPath string, opts *runOptions) error {
	ctx := context.Background()
	
	// Create runner options
	runnerOpts := &types.Options{
		Engine:          opts.engine,
		ReportFormat:    opts.report,
		OutputDir:       opts.out,
		Trace:           opts.trace,
		Snapshots:       opts.snapshots,
		UpdateSnapshots: opts.updateSnapshots,
		Match:           opts.match,
		Skip:            opts.skip,
		FailFast:        opts.failFast,
		MaxTimeout:      time.Duration(opts.maxTimeout) * time.Millisecond,
		PolicyMode:      opts.policyMode,
		Verbose:         opts.verbose,
		Quiet:           opts.quiet,
		CI:              opts.ci,
		MaxWorkers:      runtime.GOMAXPROCS(0),
	}

	// Discover test files
	discoverer := discover.New(runnerOpts)
	files, err := discoverer.Discover(ctx, targetPath)
	if err != nil {
		return fmt.Errorf("test discovery failed: %w", err)
	}

	// Run tests with discovered files
	runner := itmltest.NewRunner(runnerOpts)
	summary, err := runner.RunWithFiles(ctx, files)
	if err != nil {
		return fmt.Errorf("test execution failed: %w", err)
	}

	// Print summary
	if !opts.quiet {
		printSummary(summary)
	}

	// Exit with appropriate code
	if summary.Failed > 0 {
		os.Exit(1)
	}
	return nil
}

func manageSnapshots(targetPath string, opts *snapshotOptions) error {
	ctx := context.Background()
	
	runnerOpts := &types.Options{
		UpdateSnapshots: opts.update,
		Snapshots:       true,
		Quiet:           false,
		Verbose:         true,
	}

	// Discover test files
	discoverer := discover.New(runnerOpts)
	files, err := discoverer.Discover(ctx, targetPath)
	if err != nil {
		return fmt.Errorf("test discovery failed: %w", err)
	}

	// Run tests with discovered files
	runner := itmltest.NewRunner(runnerOpts)
	summary, err := runner.RunWithFiles(ctx, files)
	if err != nil {
		return fmt.Errorf("test execution failed: %w", err)
	}

	if opts.update {
		fmt.Printf("Updated %d snapshots\n", summary.UpdatedSnapshots)
	} else {
		fmt.Printf("Validated %d snapshots\n", summary.ValidatedSnapshots)
	}

	return nil
}

func printSummary(summary *types.Summary) {
	fmt.Println()
	
	// Overall stats
	total := summary.Passed + summary.Failed + summary.Skipped
	fmt.Printf("Test Results: %d total, %d passed, %d failed, %d skipped\n", 
		total, summary.Passed, summary.Failed, summary.Skipped)
	
	if summary.Duration > 0 {
		fmt.Printf("Duration: %v\n", summary.Duration)
	}

	// Per-file breakdown
	if len(summary.Files) > 0 {
		fmt.Println("\nPer-file results:")
		for _, file := range summary.Files {
			status := color.GreenString("PASS")
			if file.Failed > 0 {
				status = color.RedString("FAIL")
			} else if file.Skipped > 0 && file.Passed == 0 {
				status = color.YellowString("SKIP")
			}
			
			fmt.Printf("  %s %s (%d passed, %d failed, %d skipped)\n", 
				status, file.Path, file.Passed, file.Failed, file.Skipped)
		}
	}

	// Snapshots
	if summary.UpdatedSnapshots > 0 || summary.ValidatedSnapshots > 0 {
		fmt.Printf("\nSnapshots: %d updated, %d validated\n", 
			summary.UpdatedSnapshots, summary.ValidatedSnapshots)
	}

	// Reports
	if summary.ReportsGenerated > 0 {
		fmt.Printf("\nReports generated: %d\n", summary.ReportsGenerated)
	}
}
