package parser

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewAsymmetricSystemValidator(t *testing.T) {
	assert.NotPanics(t, func() {
		validator := NewAsymmetricSystemValidator()

		// Sanity test
		data := `
		[
			{ "PubKey": 1, "FailProneSystem": { "select": 2, "out-of": [1, 2, 3] } }
		]
		`
		assert.NoError(t, ValidateReader(validator, strings.NewReader(data)))

		data = `
		[
			{ "PubKey": 1, "FailProneSystem": { "select": 2, "this is not it": [1, 2, 3] } }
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
