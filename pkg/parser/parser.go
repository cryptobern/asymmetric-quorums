// Package parser allows parsing JSON-based failprone system specification as used by e.g Stellar.
package parser

import (
	"encoding/json"
)

// AsymmetricFailproneSystem is the specification of the global
// asymmetric failprone system.
type AsymmetricFailproneSystem struct {
	Name string
}

// Process is the specification of a single process in the system.
type Process struct {
	PubKey          string
	FailproneSystem FailproneSystem
}

// FailproneSystem is a single process' failprone system specification.
type FailproneSystem struct {
	ThresholdRule
}

// ThresholdRule is a k-out-of-n threshold selector.
//
// The selector's "out-of" set will be either a set of processes (`OutOfProcesses`) or nested
// threshold selectors (`OutOfThresholdRules`). The unused one will be nil to indicate so.
type ThresholdRule struct {
	Select int
	// Raw JSON value behind the `out-of` key to delay unmarshalling.
	//
	// Not useful for consumers, but has to be exported for unmarshalling to work.
	OutOf               json.RawMessage `json:"out-of"`
	OutOfProcesses      []int
	OutOfThresholdRules []ThresholdRule
}

// UnmarshalJSON deserializes a JSON string into an instance of ThresholdRule.
//
// It can handle arbitrarily deeply nested threshold selectors, although it does so recursively
// so the cost is one stack level per nesting.
func (rule *ThresholdRule) UnmarshalJSON(b []byte) error {
	// Copy of type so we can call the default unmarshal method without causing a loop.
	type ThresholdRuleCopy ThresholdRule
	ruleCopy := ThresholdRuleCopy(*rule)

	// Deserialize the basic fields, i.e. `Select` and `OutOf`
	err := json.Unmarshal(b, &ruleCopy)
	if err != nil {
		return err
	}
	*rule = ThresholdRule(ruleCopy)

	// Before returning we want to unset the OutOf field so we don't carry
	// that garbage with us forever.
	// And yes, the lambda is the best way I have found to do this.
	defer func() { rule.OutOf = nil }()

	// Attempt parsing the out-of specification first as a slice of integers.
	var processes []int
	err = json.Unmarshal(rule.OutOf, &processes)
	if err == nil {
		rule.OutOfProcesses = processes
		return nil
	}

	// If it failed, try parsing it as a nested threshold selector instead.
	var nestedRules []ThresholdRule
	err = json.Unmarshal(rule.OutOf, &nestedRules)
	if err == nil {
		rule.OutOfThresholdRules = nestedRules
		return nil
	}

	// Still garbage.
	return err
}
