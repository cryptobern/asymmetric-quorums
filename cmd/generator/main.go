// Package main provides a quorum system generator
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"math/rand"
	"slices"
	"strings"

	"github.com/alecthomas/kong"
)

type attribute struct {
	name   string
	values []string
}

type gridProcess struct {
	attributes map[string]string
}

func (p gridProcess) String() string {
	parts := make([]string, 0, len(p.attributes))
	for attr, val := range p.attributes {
		parts = append(parts, fmt.Sprintf("%s = %s", attr, val))
	}
	return fmt.Sprintf("{ %s }", strings.Join(parts, ", "))
}

func (p gridProcess) MarshalJSON() ([]byte, error) {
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
	return json.Marshal(strings.Join(outParts, ","))
}

var cli struct {
	Grid gridGeneratorCmd `cmd:"" name:"grid" help:"Generate a grid quorum."`
}

type gridGeneratorCmd struct {
	Attributes []string `arg:"" help:"Set of attributes. Each attribute should be of the form 'name=value1,value2,...', e.g. 'OS=Windows,Linux,Mac OS'."`
}

func (grid *gridGeneratorCmd) Run() error {
	if len(grid.Attributes) != 2 {
		return fmt.Errorf("Currently only supporting exactly two attributes, got %d", len(grid.Attributes))
	}

	attributes, err := parseAttributes(grid.Attributes)
	if err != nil {
		return err
	}

	processes := generateProcesses(attributes)
	log.Printf("Generated %d processes for grid quorum system", len(processes))

	attr1 := attributes[0].name
	attr2 := attributes[1].name

	belief1, err := createBeliefFor(attr1, processes)
	if err != nil {
		return err
	}
	belief2, err := createBeliefFor(attr2, processes)
	if err != nil {
		return err
	}

	believers := make([]believer, 0, len(processes))

	log.Printf("Assinging random beliefs to processes")
	for _, proc := range processes {
		coin := rand.Float64()
		if coin < 0.5 {
			believers = append(believers, believer{Belief: belief1, Identity: proc})
		} else {
			believers = append(believers, believer{Belief: belief2, Identity: proc})
		}
	}

	log.Printf("Serializing asymmetric quorum system to JSON")
	out, err := json.Marshal(believers)
	if err != nil {
		return err
	}

	fmt.Print(string(out))

	return nil
}

func parseAttributes(attributeStrings []string) ([]attribute, error) {
	attributes := make([]attribute, 0, len(attributeStrings))
	for _, attributeString := range attributeStrings {
		name, values, err := parseAttributeString(attributeString)
		if err != nil {
			return attributes, err
		}

		attributes = append(attributes, attribute{name: name, values: values})
	}
	return attributes, nil
}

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

type believer struct {
	Belief   outerSelector `json:"QuorumSystem"`
	Identity gridProcess   `json:"PubKey"`
}

func createBeliefFor(attrName string, processes []gridProcess) (outerSelector, error) {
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

func generateProcesses(attributes []attribute) []gridProcess {
	if len(attributes) != 2 {
		panic("Only supporting two attributes")
	}
	processes := make([]gridProcess, 0)

	attrName1 := attributes[0].name
	attrName2 := attributes[1].name

	for _, val1 := range attributes[0].values {
		for _, val2 := range attributes[1].values {
			attributeMap := map[string]string{attrName1: val1, attrName2: val2}
			processes = append(processes, gridProcess{attributeMap})
		}
	}

	return processes
}

// parseAttributeString parses an attribute specification. It returns the
// attribute's name and its values. If parsing fails, an error is returned.
func parseAttributeString(input string) (string, []string, error) {
	parts := strings.Split(input, "=")
	if len(parts) != 2 {
		return "", []string{}, fmt.Errorf("Invalid attribute string: Missing '=' sign")
	}

	name := parts[0]
	valueString := parts[1]

	values := strings.Split(valueString, ",")
	if len(values) == 0 || len(values[0]) == 0 {
		return "", []string{}, fmt.Errorf("Invalid attribute string: At least one value is required")
	}

	return name, values, nil
}

func main() {
	ctx := kong.Parse(&cli)
	err := ctx.Run()
	ctx.FatalIfErrorf(err)
}
