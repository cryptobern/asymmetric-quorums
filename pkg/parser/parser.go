// Package parser allows parsing JSON-based failprone system specification as used by e.g Stellar.
package parser

import (
	"encoding/json"
	"os"
)

// ParseAsymmetricSystem parses an asymmetric failprone system from a file.
//
// This includes validation of the file contents against the JSON schema.
//
// If parsing fails, an error is returned.
func ParseAsymmetricSystem(file string) (AsymmetricFailproneSystem, error) {
	var system AsymmetricFailproneSystem

	validator := NewAsymmetricSystemValidator()

	reader, err := os.Open(file)
	if err != nil {
		return system, err
	}

	if err := ValidateReader(validator, reader); err != nil {
		return system, err
	}

	// Have to reset reader to beginning of file.
	reader.Seek(0, 0)
	decoder := json.NewDecoder(reader)
	if err := decoder.Decode(&system); err != nil {
		return system, err
	}

	return system, nil
}

// ParseAsymmetricSystemDictionary parses an asymmetric failprone system from a file.
//
// This includes validation of the file contents against the JSON schema.
//
// If parsing fails, an error is returned.
func ParseAsymmetricSystemDictionary(file string) (AsymmetricFailproneSystemDictionary, error) {
	var system AsymmetricFailproneSystemDictionary

	validator := NewAsymmetricSystemDictionaryValidator()

	reader, err := os.Open(file)
	if err != nil {
		return system, err
	}

	if err := ValidateReader(validator, reader); err != nil {
		return system, err
	}

	// Have to reset reader to beginning of file.
	reader.Seek(0, 0)
	decoder := json.NewDecoder(reader)
	if err := decoder.Decode(&system); err != nil {
		return system, err
	}

	return system, nil
}
