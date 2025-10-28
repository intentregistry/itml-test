package policy

import (
	"context"
	"fmt"
	"time"

	"github.com/intent-ecosystem/itml-test/internal/types"
)

// Evaluator handles policy evaluation and capability management
type Evaluator struct {
	mode string // "strict" or "permissive"
}

// PolicyContext represents the execution context with policy constraints
type PolicyContext struct {
	context.Context
	capabilities map[string]bool
	timeout      time.Duration
	memoryLimit  int64
	networkAllowed bool
}

// New creates a new policy evaluator
func New(mode string) *Evaluator {
	if mode == "" {
		mode = "strict"
	}
	return &Evaluator{
		mode: mode,
	}
}

// CreateContext creates a policy-constrained execution context
func (e *Evaluator) CreateContext(ctx context.Context, testCase types.TestCase) (*PolicyContext, error) {
	// Parse policy from test case or use defaults
	capabilities := e.parseCapabilities(testCase)
	
	// Set timeouts and limits
	timeout := 10 * time.Second
	memoryLimit := int64(128 * 1024 * 1024) // 128MB default
	
	// Apply policy-specific constraints
	if e.mode == "strict" {
		// Deny network by default unless explicitly allowed
		if !capabilities["network"] {
			capabilities["network"] = false
		}
		
		// Reduce limits in strict mode
		timeout = 5 * time.Second
		memoryLimit = int64(64 * 1024 * 1024) // 64MB
	}
	
	return &PolicyContext{
		Context:         ctx,
		capabilities:    capabilities,
		timeout:         timeout,
		memoryLimit:     memoryLimit,
		networkAllowed:  capabilities["network"],
	}, nil
}

// parseCapabilities extracts capabilities from test case policy
func (e *Evaluator) parseCapabilities(testCase types.TestCase) map[string]bool {
	capabilities := map[string]bool{
		"fs.read":     false,
		"fs.write":    false,
		"network":     false,
		"http.outbound": false,
		"exec":        false,
		"env":         false,
	}
	
	// Check for policy in test case metadata
	// This would typically come from the AST policy section
	// For MVP, we'll use some heuristics
	
	// Allow basic operations by default
	capabilities["fs.read"] = true
	
	// Check if test case needs network access
	if e.needsNetworkAccess(testCase) {
		capabilities["network"] = true
		capabilities["http.outbound"] = true
	}
	
	// Check if test case needs file writing
	if e.needsFileWrite(testCase) {
		capabilities["fs.write"] = true
	}
	
	return capabilities
}

// needsNetworkAccess determines if test case requires network access
func (e *Evaluator) needsNetworkAccess(testCase types.TestCase) bool {
	// Check given section for network-related fields
	for key, value := range testCase.Given {
		if key == "url" || key == "endpoint" || key == "api" {
			return true
		}
		
		// Check if value contains URLs
		if str, ok := value.(string); ok {
			if contains(str, "http://") || contains(str, "https://") {
				return true
			}
		}
	}
	
	// Check expect section for network-related expectations
	for key := range testCase.Expect {
		if key == "response" || key == "status" || key == "headers" {
			return true
		}
	}
	
	return false
}

// needsFileWrite determines if test case requires file writing
func (e *Evaluator) needsFileWrite(testCase types.TestCase) bool {
	// Check for file output expectations
	for key := range testCase.Expect {
		if key == "file" || key == "output" || key == "snapshot" {
			return true
		}
	}
	
	return false
}

// CheckCapability verifies if a capability is allowed
func (pc *PolicyContext) CheckCapability(capability string) bool {
	allowed, exists := pc.capabilities[capability]
	return exists && allowed
}

// GetTimeout returns the policy-enforced timeout
func (pc *PolicyContext) GetTimeout() time.Duration {
	return pc.timeout
}

// GetMemoryLimit returns the policy-enforced memory limit
func (pc *PolicyContext) GetMemoryLimit() int64 {
	return pc.memoryLimit
}

// IsNetworkAllowed returns whether network access is permitted
func (pc *PolicyContext) IsNetworkAllowed() bool {
	return pc.networkAllowed
}

// EvaluatePolicy evaluates a policy block and returns constraints
func (e *Evaluator) EvaluatePolicy(policy map[string]interface{}) (map[string]bool, error) {
	capabilities := map[string]bool{
		"fs.read":     false,
		"fs.write":    false,
		"network":     false,
		"http.outbound": false,
		"exec":        false,
		"env":         false,
	}
	
	// Parse policy rules
	for key, value := range policy {
		switch key {
		case "security":
			if security, ok := value.(map[string]interface{}); ok {
				if allow, exists := security["allow"]; exists {
					if allowList, ok := allow.([]interface{}); ok {
						for _, cap := range allowList {
							if capStr, ok := cap.(string); ok {
								capabilities[capStr] = true
							}
						}
					}
				}
			}
		case "privacy":
			// Handle privacy constraints
			if privacy, ok := value.(map[string]interface{}); ok {
				if restrict, exists := privacy["restrict"]; exists {
					if restrictList, ok := restrict.([]interface{}); ok {
						for _, cap := range restrictList {
							if capStr, ok := cap.(string); ok {
								capabilities[capStr] = false
							}
						}
					}
				}
			}
		case "energy":
			// Handle energy constraints
			if energy, ok := value.(map[string]interface{}); ok {
				if limit, exists := energy["limit"]; exists {
					if limitStr, ok := limit.(string); ok {
						// Parse energy limits and adjust capabilities accordingly
						if limitStr == "low" {
							capabilities["exec"] = false
							capabilities["network"] = false
						}
					}
				}
			}
		}
	}
	
	return capabilities, nil
}

// ValidatePolicy validates a policy configuration
func (e *Evaluator) ValidatePolicy(policy map[string]interface{}) error {
	// Check for required policy sections
	if len(policy) == 0 {
		return fmt.Errorf("empty policy configuration")
	}
	
	// Validate security section
	if security, exists := policy["security"]; exists {
		if _, ok := security.(map[string]interface{}); !ok {
			return fmt.Errorf("invalid security policy format")
		}
	}
	
	// Validate privacy section
	if privacy, exists := policy["privacy"]; exists {
		if _, ok := privacy.(map[string]interface{}); !ok {
			return fmt.Errorf("invalid privacy policy format")
		}
	}
	
	// Validate energy section
	if energy, exists := policy["energy"]; exists {
		if _, ok := energy.(map[string]interface{}); !ok {
			return fmt.Errorf("invalid energy policy format")
		}
	}
	
	return nil
}

// contains checks if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && s[:len(substr)] == substr || 
		   len(s) > len(substr) && contains(s[1:], substr)
}
