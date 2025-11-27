package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"gitlab.inf.unibe.ch/crypto/2023.asymmetric.consensus/asymmetric-quorums/cmd/generator/grid"
)

func parseAttributes(attributeStrings []string) ([]grid.Attribute, error) {
	attributes := make([]grid.Attribute, 0, len(attributeStrings))
	for _, attributeString := range attributeStrings {
		name, values, err := parseAttributeString(attributeString)
		if err != nil {
			return attributes, err
		}

		attributes = append(attributes, grid.Attribute{Name: name, Values: values})
	}
	return attributes, nil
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

// readIdentitiesFromFile reads a list of identities from the supplied file, one per line.
func readIdentitiesFromFile(inputFile string) ([]string, error) {
	file, err := os.Open(inputFile)
	if err != nil {
		return []string{}, fmt.Errorf("Unable to read identities from file: %w", err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanLines)

	out := make([]string, 0)
	for scanner.Scan() {
		out = append(out, scanner.Text())
	}

	return out, nil
}
