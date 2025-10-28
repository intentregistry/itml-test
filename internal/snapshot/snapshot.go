package snapshot

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/intent-ecosystem/itml-test/internal/types"
)

// Manager handles snapshot creation, validation, and updates
type Manager struct {
	snapshotsDir string
	updateMode   bool
}

// SnapshotInfo represents metadata about a snapshot
type SnapshotInfo struct {
	Path      string    `json:"path"`
	Hash      string    `json:"hash"`
	Created   time.Time `json:"created"`
	Updated   time.Time `json:"updated"`
	TestName  string    `json:"test_name"`
	File      string    `json:"file"`
}

// New creates a new snapshot manager
func New(snapshotsDir string, updateMode bool) *Manager {
	if snapshotsDir == "" {
		snapshotsDir = "__snapshots__"
	}
	return &Manager{
		snapshotsDir: snapshotsDir,
		updateMode:   updateMode,
	}
}

// ValidateSnapshots validates all snapshots for test results
func (m *Manager) ValidateSnapshots(results []types.TestResult) (int, int, error) {
	validated := 0
	updated := 0

	for _, result := range results {
		if result.HTML != "" {
			validatedCount, updatedCount, err := m.validateSnapshot(result, "html", result.HTML)
			if err != nil {
				return validated, updated, err
			}
			validated += validatedCount
			updated += updatedCount
		}

		if result.JSON != "" {
			validatedCount, updatedCount, err := m.validateSnapshot(result, "json", result.JSON)
			if err != nil {
				return validated, updated, err
			}
			validated += validatedCount
			updated += updatedCount
		}
	}

	return validated, updated, nil
}

// validateSnapshot validates a single snapshot
func (m *Manager) validateSnapshot(result types.TestResult, format, content string) (int, int, error) {
	snapshotPath := m.getSnapshotPath(result.TestCase.File, result.TestCase.Name, format)
	
	// Normalize content
	normalizedContent := m.normalizeContent(content, format)
	
	// Check if snapshot exists
	if _, err := os.Stat(snapshotPath); os.IsNotExist(err) {
		if m.updateMode {
			// Create new snapshot
			err := m.writeSnapshot(snapshotPath, normalizedContent, result)
			if err != nil {
				return 0, 0, fmt.Errorf("failed to create snapshot %s: %w", snapshotPath, err)
			}
			return 0, 1, nil
		} else {
			return 0, 0, fmt.Errorf("snapshot not found: %s", snapshotPath)
		}
	}

	// Read existing snapshot
	existingContent, err := os.ReadFile(snapshotPath)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to read snapshot %s: %w", snapshotPath, err)
	}

	// Compare content
	if string(existingContent) == normalizedContent {
		return 1, 0, nil
	}

	// Content differs
	if m.updateMode {
		// Update snapshot
		err := m.writeSnapshot(snapshotPath, normalizedContent, result)
		if err != nil {
			return 0, 0, fmt.Errorf("failed to update snapshot %s: %w", snapshotPath, err)
		}
		return 0, 1, nil
	} else {
		return 0, 0, fmt.Errorf("snapshot mismatch for %s:\nexpected: %s\nactual: %s", 
			snapshotPath, string(existingContent), normalizedContent)
	}
}

// getSnapshotPath generates the path for a snapshot file
func (m *Manager) getSnapshotPath(filePath, testName, format string) string {
	// Extract filename without extension
	baseName := filepath.Base(filePath)
	ext := filepath.Ext(baseName)
	if ext != "" {
		baseName = baseName[:len(baseName)-len(ext)]
	}

	// Sanitize test name for filesystem
	sanitizedName := m.sanitizeFileName(testName)

	// Create snapshot filename
	snapshotName := fmt.Sprintf("%s.%s.snap.%s", baseName, sanitizedName, format)

	return filepath.Join(m.snapshotsDir, snapshotName)
}

// sanitizeFileName sanitizes a string for use as a filename
func (m *Manager) sanitizeFileName(name string) string {
	// Replace invalid characters with underscores
	re := regexp.MustCompile(`[^a-zA-Z0-9._-]`)
	sanitized := re.ReplaceAllString(name, "_")
	
	// Remove multiple consecutive underscores
	re = regexp.MustCompile(`_+`)
	sanitized = re.ReplaceAllString(sanitized, "_")
	
	// Remove leading/trailing underscores
	sanitized = strings.Trim(sanitized, "_")
	
	return sanitized
}

// normalizeContent normalizes content for consistent comparison
func (m *Manager) normalizeContent(content, format string) string {
	switch format {
	case "html":
		return m.normalizeHTML(content)
	case "json":
		return m.normalizeJSON(content)
	default:
		return content
	}
}

// normalizeHTML normalizes HTML content
func (m *Manager) normalizeHTML(html string) string {
	// Remove extra whitespace
	html = strings.TrimSpace(html)
	
	// Remove dynamic attributes that might change between runs
	dynamicAttrs := []string{
		`id="[^"]*"`,
		`class="[^"]*"`,
		`data-[^=]*="[^"]*"`,
		`timestamp="[^"]*"`,
		`nonce="[^"]*"`,
		`data-timestamp="[^"]*"`,
		`data-nonce="[^"]*"`,
		`Generated at: [^<]*`,
		`<p>Generated at: [^<]*</p>`,
	}
	
	for _, attr := range dynamicAttrs {
		re := regexp.MustCompile(attr)
		html = re.ReplaceAllString(html, "")
	}
	
	// Remove comments
	html = regexp.MustCompile(`<!--.*?-->`).ReplaceAllString(html, "")
	
	// Normalize whitespace
	html = regexp.MustCompile(`\s+`).ReplaceAllString(html, " ")
	
	// Remove empty lines
	lines := strings.Split(html, "\n")
	var filteredLines []string
	for _, line := range lines {
		if strings.TrimSpace(line) != "" {
			filteredLines = append(filteredLines, strings.TrimSpace(line))
		}
	}
	
	return strings.Join(filteredLines, "\n")
}

// normalizeJSON normalizes JSON content
func (m *Manager) normalizeJSON(jsonStr string) string {
	// Parse and re-marshal to ensure consistent formatting
	var data interface{}
	if err := json.Unmarshal([]byte(jsonStr), &data); err != nil {
		// If parsing fails, return original string
		return jsonStr
	}
	
	// Remove dynamic fields like timestamps
	if dataMap, ok := data.(map[string]interface{}); ok {
		delete(dataMap, "timestamp")
		delete(dataMap, "generated_at")
		delete(dataMap, "created_at")
		delete(dataMap, "updated_at")
		data = dataMap
	}
	
	// Re-marshal with consistent formatting
	normalized, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return jsonStr
	}
	
	return string(normalized)
}

// writeSnapshot writes a snapshot to disk
func (m *Manager) writeSnapshot(path, content string, result types.TestResult) error {
	// Ensure directory exists
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create snapshot directory: %w", err)
	}

	// Write snapshot file
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		return fmt.Errorf("failed to write snapshot file: %w", err)
	}

	// Create metadata file
	metadataPath := path + ".meta"
	metadata := SnapshotInfo{
		Path:     path,
		Hash:     m.hashContent(content),
		Created:  time.Now(),
		Updated:  time.Now(),
		TestName: result.TestCase.Name,
		File:     result.TestCase.File,
	}

	metadataJSON, err := json.MarshalIndent(metadata, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	if err := os.WriteFile(metadataPath, metadataJSON, 0644); err != nil {
		return fmt.Errorf("failed to write metadata file: %w", err)
	}

	return nil
}

// hashContent generates a hash for content
func (m *Manager) hashContent(content string) string {
	hash := sha256.Sum256([]byte(content))
	return fmt.Sprintf("%x", hash)
}

// ListSnapshots lists all snapshots in the snapshots directory
func (m *Manager) ListSnapshots() ([]SnapshotInfo, error) {
	var snapshots []SnapshotInfo

	if _, err := os.Stat(m.snapshotsDir); os.IsNotExist(err) {
		return snapshots, nil
	}

	err := filepath.Walk(m.snapshotsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if strings.HasSuffix(path, ".meta") {
			// Read metadata file
			metadataJSON, err := os.ReadFile(path)
			if err != nil {
				return err
			}

			var metadata SnapshotInfo
			if err := json.Unmarshal(metadataJSON, &metadata); err != nil {
				return err
			}

			snapshots = append(snapshots, metadata)
		}

		return nil
	})

	return snapshots, err
}

// CleanSnapshots removes snapshots that are no longer referenced
func (m *Manager) CleanSnapshots(referencedFiles []string) error {
	snapshots, err := m.ListSnapshots()
	if err != nil {
		return fmt.Errorf("failed to list snapshots: %w", err)
	}

	for _, snapshot := range snapshots {
		// Check if snapshot is still referenced
		isReferenced := false
		for _, file := range referencedFiles {
			if snapshot.File == file {
				isReferenced = true
				break
			}
		}

		if !isReferenced {
			// Remove snapshot and metadata files
			if err := os.Remove(snapshot.Path); err != nil {
				return fmt.Errorf("failed to remove snapshot %s: %w", snapshot.Path, err)
			}
			if err := os.Remove(snapshot.Path + ".meta"); err != nil {
				return fmt.Errorf("failed to remove metadata %s: %w", snapshot.Path+".meta", err)
			}
		}
	}

	return nil
}

// ValidateSnapshotIntegrity checks if snapshots are valid
func (m *Manager) ValidateSnapshotIntegrity() error {
	snapshots, err := m.ListSnapshots()
	if err != nil {
		return fmt.Errorf("failed to list snapshots: %w", err)
	}

	for _, snapshot := range snapshots {
		// Check if snapshot file exists
		if _, err := os.Stat(snapshot.Path); os.IsNotExist(err) {
			return fmt.Errorf("snapshot file missing: %s", snapshot.Path)
		}

		// Check if metadata file exists
		metadataPath := snapshot.Path + ".meta"
		if _, err := os.Stat(metadataPath); os.IsNotExist(err) {
			return fmt.Errorf("metadata file missing: %s", metadataPath)
		}

		// Verify hash
		content, err := os.ReadFile(snapshot.Path)
		if err != nil {
			return fmt.Errorf("failed to read snapshot %s: %w", snapshot.Path, err)
		}

		expectedHash := m.hashContent(string(content))
		if snapshot.Hash != expectedHash {
			return fmt.Errorf("snapshot hash mismatch for %s: expected %s, got %s", 
				snapshot.Path, expectedHash, snapshot.Hash)
		}
	}

	return nil
}
