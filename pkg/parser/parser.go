// Package parser allows parsing JSON-based failprone system specification as used by e.g Stellar.
package parser

import (
	"encoding/json"
	"fmt"
)

// AsymmetricFailproneSystem is the specification of the global
// asymmetric failprone system.
type AsymmetricFailproneSystem struct {
	Name      string
	Processes []Process
	// A single-entry dictionary containing the system's name as a key and
	// an array of each process' specification as a value.
	//
	// The values in the array are kept as raw JSON messages to delay unmarshaling, so
	// they can be passed to Process' UnmarshalJSON afterwards.
	//
	// Not useful for consumers, but has to be exported for unmarshalling to work.
	SystemDefinition map[string][]json.RawMessage `json:""`
}

// UnmarshalJSON deserializes a JSON string into an instance of AsymmetricFailproneSystem.
func (system *AsymmetricFailproneSystem) UnmarshalJSON(b []byte) error {
	// Inbound JSON documents have the form:
	// {
	//   "Foo": [
	//     { "select": 1, "out-of": [...] },
	//     { "select": 2, "out-of": [...] },
	//   ]
	// }
	// Where "Foo" is the system's name, and its associated JSON array contains
	// one entry per process, which can be unmarshaled into the `Process` type.
	//
	// Thus we unmarshal it into this placeholder struct, so we can verify some
	// semantics, and then pass each element of the slice to the Process type.
	var systemDefinition map[string][]json.RawMessage
	err := json.Unmarshal(b, &systemDefinition)
	if err != nil {
		return err
	}
	if len(systemDefinition) != 1 {
		return fmt.Errorf("JSON representation of system is invalid: Contained %d keys rather than one", len(systemDefinition))
	}

	for name, processDefinitions := range systemDefinition {
		system.Name = name

		for _, processJSON := range processDefinitions {
			var process Process
			err := json.Unmarshal(processJSON, &process)
			if err != nil {
				return err
			}

			system.Processes = append(system.Processes, process)
		}

		// There's only a single key/value pair in the map
		break
	}

	return nil
}

// Process is the specification of a single process in the system.
type Process struct {
	PubKey          string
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

// ExplicitRule is a failprone system defined as an explicit set of process sets.
type ExplicitRule struct {
	ProcessSets [][]int
}

// UnmarshalJSON deserializes a JSON string into an instance of ExplicitRule.
func (rule *ExplicitRule) UnmarshalJSON(b []byte) error {
	var processSets [][]int

	err := json.Unmarshal(b, &processSets)
	if err != nil {
		return err
	}

	rule.ProcessSets = processSets
	return nil
}
