// Package grid provides a generator for grid-based quorum systems.
package grid

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"slices"
	"strings"
)

type innerSelector struct {
	n         int
	AnyOf     int           `json:"select"`
	Processes []gridProcess `json:"out-of"`
}

type outerSelector struct {
	n     int
	AnyOf int             `json:"select"`
	Inner []innerSelector `json:"out-of"`
}

type Believer struct {
	Belief   outerSelector `json:"QuorumSystem"`
	Identity gridProcess   `json:"PubKey"`
}

type Attribute struct {
	Name   string
	Values []string
}

type gridProcess struct {
	attributes map[string]string
	// optional fixed fixedIdentity.
	fixedIdentity string
}

// Identity returns the process' fixed identity if set. Otherwise, it will
// synthesize one based on its attribute values.
func (p gridProcess) Identity() string {
	if p.fixedIdentity != "" {
		return p.fixedIdentity
	}

	// We use a canonical ordering of attributes in the serialization, to ensure
	// consistent process names.
	keys := make([]string, 0, len(p.attributes))
	for k := range p.attributes {
		keys = append(keys, k)
	}
	slices.Sort(keys)

	outParts := make([]string, 0)
	for _, attributeName := range keys {
		outParts = append(outParts, p.attributes[attributeName])
	}
	return strings.Join(outParts, ",")
}

func (p gridProcess) String() string {
	parts := make([]string, 0, len(p.attributes))
	for attr, val := range p.attributes {
		parts = append(parts, fmt.Sprintf("%s = %s", attr, val))
	}
	return fmt.Sprintf("{ %s }", strings.Join(parts, ", "))
}

func (p gridProcess) MarshalJSON() ([]byte, error) {
	return json.Marshal(p.Identity())
}

func CreateBeliefFor(attrName string, processes []gridProcess) (outerSelector, error) {
	log.Printf("Generating belief for attribute %s", attrName)
	groups, err := groupByAttributeValue(attrName, processes)
	if err != nil {
		return outerSelector{}, err
	}

	selectors := make([]innerSelector, 0, len(groups))

	// By construction, there are an equal number of processes for each of the
	// attribute's values.
	var n int
	var anyOf int
	for _, group := range groups {
		n = len(group)
		// There can be at most ceil(n / 6) - 1 failures.
		// Thus a quorum must contain at least n - ceil(n / 6) + 1 processes.
		anyOf = n - int(math.Ceil(float64(n)/6)) + 1
		log.Printf("Found %d processes per group quorum requirement set to %d", n, anyOf)
		break
	}

	for _, group := range groups {
		selector := innerSelector{n: n, AnyOf: anyOf, Processes: group}
		selectors = append(selectors, selector)
	}

	attrCardinality := len(groups)
	// Less than 1/3 of attribute values are full failures
	fullFailures := int(math.Ceil(float64(attrCardinality)/3)) - 1
	// So the rest must not fully fail
	partialFailures := attrCardinality - fullFailures

	selector := outerSelector{n: attrCardinality, AnyOf: partialFailures, Inner: selectors}

	return selector, nil
}

func groupByAttributeValue(attrName string, processes []gridProcess) (map[string][]gridProcess, error) {
	groups := make(map[string][]gridProcess)

	for _, proc := range processes {
		attrValue, ok := proc.attributes[attrName]
		if !ok {
			return groups, fmt.Errorf("Process %s has no attribute %s", proc, attrName)
		}

		if _, ok := groups[attrValue]; !ok {
			groups[attrValue] = make([]gridProcess, 0)
		}

		groups[attrValue] = append(groups[attrValue], proc)
	}

	return groups, nil
}

func GenerateProcesses(attributes []Attribute, identities []string) []gridProcess {
	if len(attributes) != 2 {
		panic("Only supporting two attributes")
	}

	attrName1 := attributes[0].Name
	attrName2 := attributes[1].Name

	n := len(attributes[0].Values) * len(attributes[1].Values)
	processes := make([]gridProcess, 0, n)

	if identities != nil && len(identities) < n {
		panic(fmt.Sprintf("Insufficient identities supplied. Got %d identities, but need to create %d processes", len(identities), n))
	}

	idx := 0
	for _, val1 := range attributes[0].Values {
		for _, val2 := range attributes[1].Values {
			var identity string
			if identities != nil {
				identity = identities[idx]
			}

			attributeMap := map[string]string{attrName1: val1, attrName2: val2}
			process := gridProcess{attributeMap, identity}

			processes = append(processes, process)

			idx++
		}
	}

	return processes
}
