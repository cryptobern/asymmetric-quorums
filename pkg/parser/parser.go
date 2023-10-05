// Package parser allows parsing JSON-based failprone system specification as used by e.g Stellar.
package parser

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// SystemConfiguration is a collection of different asymmetric failprone systems.
type SystemConfiguration struct {
	Systems map[string]AsymmetricFailproneSystem
}

// UnmarshalJSON deserializes a JSON string into an instance of SystemConfiguration.
func (config *SystemConfiguration) UnmarshalJSON(b []byte) error {
	var systems map[string]AsymmetricFailproneSystem

	err := json.Unmarshal(b, &systems)
	if err != nil {
		return err
	}

	config.Systems = systems

	return nil
}

// AsymmetricFailproneSystem is the specification of the global
// asymmetric failprone system.
type AsymmetricFailproneSystem struct {
	Processes []Process
}

// UnmarshalJSON deserializes a JSON string into an instance of AsymmetricFailproneSystem.
func (system *AsymmetricFailproneSystem) UnmarshalJSON(b []byte) error {
	// Inbound JSON documents have the form:
	// [
	//   { "select": 1, "out-of": [...] },
	//   { "select": 2, "out-of": [...] },
	// ]
	// Where the JSON array contains one entry per process, which can be
	// unmarshaled into the `Process` type.
	//
	var processes []Process
	err := json.Unmarshal(b, &processes)
	if err != nil {
		return err
	}

	system.Processes = processes

	return nil
}

// Identity is the unique identity of a process.
type Identity string

// UnmarshalJSON deserializes a JSON string into an instance of `Identity`.
func (id *Identity) UnmarshalJSON(b []byte) error {
	// Try parsing as a string first.
	var s string
	err := json.Unmarshal(b, &s)
	if err == nil {
		*id = Identity(s)
		return nil
	}

	// Otherwise as an integer
	var i int
	err = json.Unmarshal(b, &i)
	if err == nil {
		*id = Identity(strconv.FormatInt(int64(i), 10))
		return nil
	}

	return fmt.Errorf("Could not parse process identity as either a string or integer")
}

// Process is the specification of a single process in the system.
type Process struct {
	PubKey          Identity
	FailproneSystem FailproneSystem
}

// FailproneSystem is a single process' failprone system specification.
//
// After deserialization, one of `threshold` and `explicit` will be nil,
// and the other one will contain the data.
// Poor man's enums.
type FailproneSystem struct {
	threshold *ThresholdRule
	explicit  *ExplicitRule
}

// UnmarshalJSON deserializes a JSON string into an instance of FailproneSystem.
func (system *FailproneSystem) UnmarshalJSON(b []byte) error {
	// Try parsing as a threshold rule
	var threshold ThresholdRule
	err := json.Unmarshal(b, &threshold)
	if err == nil {
		system.threshold = &threshold
		system.explicit = nil
		return nil
	}

	// If it failed, retry as an explicit rule
	var explicit ExplicitRule
	err = json.Unmarshal(b, &explicit)
	if err == nil {
		system.explicit = &explicit
		system.threshold = nil
		return nil
	}

	return err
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
	OutOfProcesses      []Identity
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
	var processes []Identity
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

// ExplicitRule is a failprone system defined as an explicit set of process sets.
type ExplicitRule struct {
	ProcessSets [][]Identity
}

// UnmarshalJSON deserializes a JSON string into an instance of ExplicitRule.
func (rule *ExplicitRule) UnmarshalJSON(b []byte) error {
	var processSets [][]Identity

	err := json.Unmarshal(b, &processSets)
	if err != nil {
		return err
	}

	rule.ProcessSets = processSets
	return nil
}
