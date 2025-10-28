package assert

import (
	"encoding/json"
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/intent-ecosystem/itml-test/internal/types"
)

// Assertion handles test case assertions
type Assertion struct {
	matchers map[string]Matcher
}

// Matcher interface for different assertion types
type Matcher interface {
	Match(expected interface{}, actual interface{}) error
}

// New creates a new assertion system
func New() *Assertion {
	matchers := map[string]Matcher{
		"equals":     &EqualsMatcher{},
		"contains":   &ContainsMatcher{},
		"regex":      &RegexMatcher{},
		"subset":     &SubsetMatcher{},
		"error":      &ErrorMatcher{},
		"html":       &HTMLMatcher{},
		"json":       &JSONMatcher{},
	}

	return &Assertion{
		matchers: matchers,
	}
}

// Assert performs all assertions for a test case
func (a *Assertion) Assert(testCase types.TestCase, result *types.ExecutionResult) error {
	var errors []string

	for key, expected := range testCase.Expect {
		err := a.assertField(key, expected, result)
		if err != nil {
			errors = append(errors, fmt.Sprintf("%s: %v", key, err))
		}
	}

	if len(errors) > 0 {
		return fmt.Errorf("assertion failures:\n%s", strings.Join(errors, "\n"))
	}

	return nil
}

// assertField asserts a single field
func (a *Assertion) assertField(key string, expected interface{}, result *types.ExecutionResult) error {
	switch key {
	case "error":
		return a.assertError(expected, result.Error)
	case "error contains":
		return a.assertErrorContains(expected, result.Error)
	case "html":
		return a.assertHTML(expected, result.HTML)
	case "json":
		return a.assertJSON(expected, result.JSON)
	case "outputs":
		return a.assertOutputs(expected, result.Outputs)
	default:
		// Check if it's a matcher
		if matcher, exists := a.matchers[key]; exists {
			return matcher.Match(expected, result.Outputs[key])
		}
		// Default to equality assertion
		return a.assertEquals(expected, result.Outputs[key])
	}
}

// assertError checks error expectations
func (a *Assertion) assertError(expected interface{}, actual string) error {
	switch v := expected.(type) {
	case bool:
		if v && actual == "" {
			return fmt.Errorf("expected error but got none")
		}
		if !v && actual != "" {
			return fmt.Errorf("expected no error but got: %s", actual)
		}
	case string:
		if actual == "" {
			return fmt.Errorf("expected error '%s' but got none", v)
		}
		if !strings.Contains(actual, v) {
			return fmt.Errorf("expected error to contain '%s' but got: %s", v, actual)
		}
	}
	return nil
}

// assertErrorContains checks error contains expectations
func (a *Assertion) assertErrorContains(expected interface{}, actual string) error {
	if expected == nil {
		return fmt.Errorf("expected error contains value cannot be nil")
	}

	expectedStr, ok := expected.(string)
	if !ok {
		return fmt.Errorf("expected error contains value must be string, got %T", expected)
	}

	if actual == "" {
		return fmt.Errorf("expected error to contain '%s' but got no error", expectedStr)
	}

	if !strings.Contains(actual, expectedStr) {
		return fmt.Errorf("expected error to contain '%s' but got: %s", expectedStr, actual)
	}

	return nil
}

// assertHTML checks HTML expectations
func (a *Assertion) assertHTML(expected interface{}, actual string) error {
	if expected == nil {
		return fmt.Errorf("expected HTML value cannot be nil")
	}

	expectedStr, ok := expected.(string)
	if !ok {
		return fmt.Errorf("expected HTML value must be string, got %T", expected)
	}

	// Normalize HTML for comparison
	normalizedExpected := a.normalizeHTML(expectedStr)
	normalizedActual := a.normalizeHTML(actual)

	if normalizedExpected != normalizedActual {
		return fmt.Errorf("HTML mismatch:\nexpected: %s\nactual: %s", normalizedExpected, normalizedActual)
	}

	return nil
}

// assertJSON checks JSON expectations
func (a *Assertion) assertJSON(expected interface{}, actual string) error {
	if expected == nil {
		return fmt.Errorf("expected JSON value cannot be nil")
	}

	expectedStr, ok := expected.(string)
	if !ok {
		return fmt.Errorf("expected JSON value must be string, got %T", expected)
	}

	// Parse and compare JSON
	var expectedJSON, actualJSON interface{}
	if err := json.Unmarshal([]byte(expectedStr), &expectedJSON); err != nil {
		return fmt.Errorf("invalid expected JSON: %w", err)
	}
	if err := json.Unmarshal([]byte(actual), &actualJSON); err != nil {
		return fmt.Errorf("invalid actual JSON: %w", err)
	}

	if !a.deepEqual(expectedJSON, actualJSON) {
		return fmt.Errorf("JSON mismatch:\nexpected: %s\nactual: %s", expectedStr, actual)
	}

	return nil
}

// assertOutputs checks outputs expectations
func (a *Assertion) assertOutputs(expected interface{}, actual map[string]interface{}) error {
	expectedMap, ok := expected.(map[string]interface{})
	if !ok {
		return fmt.Errorf("expected outputs must be map, got %T", expected)
	}

	for key, expectedValue := range expectedMap {
		actualValue, exists := actual[key]
		if !exists {
			return fmt.Errorf("missing output key: %s", key)
		}

		if !a.deepEqual(expectedValue, actualValue) {
			return fmt.Errorf("output mismatch for key '%s':\nexpected: %v\nactual: %v", key, expectedValue, actualValue)
		}
	}

	return nil
}

// assertEquals performs deep equality assertion
func (a *Assertion) assertEquals(expected, actual interface{}) error {
	if !a.deepEqual(expected, actual) {
		return fmt.Errorf("values not equal:\nexpected: %v\nactual: %v", expected, actual)
	}
	return nil
}

// deepEqual performs deep equality comparison
func (a *Assertion) deepEqual(expected, actual interface{}) bool {
	// Handle nil cases
	if expected == nil && actual == nil {
		return true
	}
	if expected == nil || actual == nil {
		return false
	}

	// Handle different types
	expectedType := reflect.TypeOf(expected)
	actualType := reflect.TypeOf(actual)

	if expectedType != actualType {
		// Try to convert types
		if a.canConvert(expected, actual) {
			converted := a.convert(expected, actualType)
			return reflect.DeepEqual(converted, actual)
		}
		return false
	}

	// Use reflect.DeepEqual for same types
	return reflect.DeepEqual(expected, actual)
}

// canConvert checks if values can be converted between types
func (a *Assertion) canConvert(expected interface{}, actual interface{}) bool {
	expectedType := reflect.TypeOf(expected)
	actualType := reflect.TypeOf(actual)

	// Allow numeric conversions
	if a.isNumeric(expectedType) && a.isNumeric(actualType) {
		return true
	}

	// Allow string conversions
	if expectedType.Kind() == reflect.String || actualType.Kind() == reflect.String {
		return true
	}

	return false
}

// isNumeric checks if a type is numeric
func (a *Assertion) isNumeric(t reflect.Type) bool {
	switch t.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		 reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		 reflect.Float32, reflect.Float64:
		return true
	}
	return false
}

// convert converts a value to the target type
func (a *Assertion) convert(value interface{}, targetType reflect.Type) interface{} {
	sourceType := reflect.TypeOf(value)
	sourceValue := reflect.ValueOf(value)

	// Handle numeric conversions
	if a.isNumeric(sourceType) && a.isNumeric(targetType) {
		switch targetType.Kind() {
		case reflect.Int:
			return int(sourceValue.Int())
		case reflect.Int64:
			return sourceValue.Int()
		case reflect.Float64:
			return sourceValue.Float()
		case reflect.String:
			return fmt.Sprintf("%v", value)
		}
	}

	// Handle string conversions
	if targetType.Kind() == reflect.String {
		return fmt.Sprintf("%v", value)
	}

	return value
}

// normalizeHTML normalizes HTML for comparison
func (a *Assertion) normalizeHTML(html string) string {
	// Remove extra whitespace
	html = strings.TrimSpace(html)
	
	// Remove dynamic attributes that might change between runs
	// This is a simplified approach - in production you'd want more sophisticated normalization
	
	// Remove common dynamic attributes
	dynamicAttrs := []string{
		`id="[^"]*"`,
		`class="[^"]*"`,
		`data-[^=]*="[^"]*"`,
		`timestamp="[^"]*"`,
		`nonce="[^"]*"`,
	}
	
	for _, attr := range dynamicAttrs {
		re := regexp.MustCompile(attr)
		html = re.ReplaceAllString(html, "")
	}
	
	// Normalize whitespace
	html = regexp.MustCompile(`\s+`).ReplaceAllString(html, " ")
	
	return strings.TrimSpace(html)
}

// EqualsMatcher performs exact equality matching
type EqualsMatcher struct{}

func (m *EqualsMatcher) Match(expected, actual interface{}) error {
	if !reflect.DeepEqual(expected, actual) {
		return fmt.Errorf("values not equal:\nexpected: %v\nactual: %v", expected, actual)
	}
	return nil
}

// ContainsMatcher performs substring matching
type ContainsMatcher struct{}

func (m *ContainsMatcher) Match(expected, actual interface{}) error {
	expectedStr, ok := expected.(string)
	if !ok {
		return fmt.Errorf("expected value must be string for contains matcher")
	}

	actualStr, ok := actual.(string)
	if !ok {
		return fmt.Errorf("actual value must be string for contains matcher")
	}

	if !strings.Contains(actualStr, expectedStr) {
		return fmt.Errorf("string does not contain expected substring:\nexpected: %s\nactual: %s", expectedStr, actualStr)
	}

	return nil
}

// RegexMatcher performs regex matching
type RegexMatcher struct{}

func (m *RegexMatcher) Match(expected, actual interface{}) error {
	expectedStr, ok := expected.(string)
	if !ok {
		return fmt.Errorf("expected value must be string for regex matcher")
	}

	actualStr, ok := actual.(string)
	if !ok {
		return fmt.Errorf("actual value must be string for regex matcher")
	}

	re, err := regexp.Compile(expectedStr)
	if err != nil {
		return fmt.Errorf("invalid regex pattern: %w", err)
	}

	if !re.MatchString(actualStr) {
		return fmt.Errorf("string does not match regex:\npattern: %s\nactual: %s", expectedStr, actualStr)
	}

	return nil
}

// SubsetMatcher performs subset matching for maps
type SubsetMatcher struct{}

func (m *SubsetMatcher) Match(expected, actual interface{}) error {
	expectedMap, ok := expected.(map[string]interface{})
	if !ok {
		return fmt.Errorf("expected value must be map for subset matcher")
	}

	actualMap, ok := actual.(map[string]interface{})
	if !ok {
		return fmt.Errorf("actual value must be map for subset matcher")
	}

	for key, expectedValue := range expectedMap {
		actualValue, exists := actualMap[key]
		if !exists {
			return fmt.Errorf("missing key in subset: %s", key)
		}

		if !reflect.DeepEqual(expectedValue, actualValue) {
			return fmt.Errorf("subset mismatch for key '%s':\nexpected: %v\nactual: %v", key, expectedValue, actualValue)
		}
	}

	return nil
}

// ErrorMatcher performs error matching
type ErrorMatcher struct{}

func (m *ErrorMatcher) Match(expected, actual interface{}) error {
	// This would be handled by the main assertion logic
	return fmt.Errorf("error matcher should be handled by assertError")
}

// HTMLMatcher performs HTML matching
type HTMLMatcher struct{}

func (m *HTMLMatcher) Match(expected, actual interface{}) error {
	// This would be handled by the main assertion logic
	return fmt.Errorf("HTML matcher should be handled by assertHTML")
}

// JSONMatcher performs JSON matching
type JSONMatcher struct{}

func (m *JSONMatcher) Match(expected, actual interface{}) error {
	// This would be handled by the main assertion logic
	return fmt.Errorf("JSON matcher should be handled by assertJSON")
}
