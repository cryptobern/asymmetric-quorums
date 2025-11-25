package parser

import (
	"os"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewAsymmetricSystemValidator(t *testing.T) {
	assert.NotPanics(t, func() {
		validator := NewAsymmetricSystemValidator()

		// Sanity test of a valid system
		data := `
		[
			{ "PubKey": 1, "FailProneSystem": { "select": 2, "out-of": [1, 2, 3] } }
		]
		`
		assert.NoError(t, ValidateReader(validator, strings.NewReader(data)))

		// Sanity test of a valid system using a quorum specification instead
		data = `
		[
			{ "PubKey": 1, "QuorumSystem": { "select": 2, "out-of": [1, 2, 3] } }
		]
		`
		assert.NoError(t, ValidateReader(validator, strings.NewReader(data)))

		// Sanity test of a valid system using a quorum and failprone system specification.
		data = `
		[
			{ "PubKey": 1, "FailProneSystem": { "select": 2, "out-of": [1, 2, 3] }, "QuorumSystem": { "select": 2, "out-of": [1, 2, 3] } }
		]
		`
		assert.NoError(t, ValidateReader(validator, strings.NewReader(data)))

		// Invalid threshold selector inside failprone system
		data = `
		[
			{ "PubKey": 1, "FailProneSystem": { "select": 2, "this is not it": [1, 2, 3] } }
		]
		`
		assert.Error(t, ValidateReader(validator, strings.NewReader(data)))

		// Not even remotely a valid failprone system
		data = `
		[
			{ "PubKey": 1, "FailProneSystem": ["also not it"] }
		]
		`
		assert.Error(t, ValidateReader(validator, strings.NewReader(data)))
	})
}

func TestNewAsymmetricSystemDictionaryValidator(t *testing.T) {
	assert.NotPanics(t, func() {
		validator := NewAsymmetricSystemDictionaryValidator()

		// Sanity test
		data := `
		{
			"FooBar": [
				{ "PubKey": 1, "FailProneSystem": { "select": 2, "out-of": [1, 2, 3] } }
			],
			"BarBaz": [
				{ "PubKey": 2, "FailProneSystem": { "select": 2, "out-of": [2, 3, 4] } }
			]
		}
		`
		assert.NoError(t, ValidateReader(validator, strings.NewReader(data)))

		data = `
		{
			"FooBar": [
				{ "PubKey": 1, "FailProneSystem": { "select": 2, "out-of": [1, 2, 3] } }
			],
			"BarBaz": { "Hello": "World" }
		}
		`
		assert.Error(t, ValidateReader(validator, strings.NewReader(data)))
	})
}

func TestValidateFile(t *testing.T) {
	validator := NewAsymmetricSystemValidator()

	tmpfile, err := os.CreateTemp(os.TempDir(), "system.json")
	if err != nil {
		assert.FailNow(t, "Unable to create temp file: %v", err)
	}
	defer os.Remove(tmpfile.Name())

	data := `
	[
		{ "PubKey": 1, "FailProneSystem": { "select": 2, "out-of": [1, 2, 3] } }
	]
	`
	_, err = tmpfile.Write([]byte(data))
	if err != nil {
		assert.FailNow(t, "Unable to write to temp file: %v", err)
	}

	assert.NoError(t, ValidateFile(validator, tmpfile.Name()))
}

func TestValidateFileError(t *testing.T) {
	validator := NewAsymmetricSystemValidator()

	// File does not exist
	assert.Error(t, ValidateFile(validator, "this file should not exist.json"))
}

func TestValidateReaderError(t *testing.T) {
	validator := NewAsymmetricSystemValidator()

	// Invalid JSON
	data := `{ "foo": "bar"`
	assert.Error(t, ValidateReader(validator, strings.NewReader(data)))

	// Different invalid JSON which should trigger the json.SyntaxError
	// Invalid JSON
	data = `[1, 2, 3 4]`
	assert.Error(t, ValidateReader(validator, strings.NewReader(data)))
}
