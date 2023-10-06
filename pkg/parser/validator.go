package parser

import (
	_ "embed" // Required for embedding scheme files in the binary
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/santhosh-tekuri/jsonschema/v5"
)

// We embed the scheme files into the binary, to not have to bother with getting
// relative paths to work both from within tests as well as binaries.
//

//go:embed schema/asymmetric_failprone_system.json
var asymmetricSystemScheme string

//go:embed schema/asymmetric_failprone_system_dictionary.json
var asymmetricSystemDictionaryScheme string

// NewAsymmetricSystemValidator returns a JSON scheme validator for
// validating a single asymmetric failprone system.
//
// Will panic if loading or validating of the scheme fails.
func NewAsymmetricSystemValidator() *jsonschema.Schema {
	compiler := jsonschema.NewCompiler()

	addResource(compiler, asymmetricSystemScheme, "asymmetric_failprone_system.json")

	schema, err := compiler.Compile("asymmetric_failprone_system.json")
	if err != nil {
		panic(err)
	}

	return schema
}

// NewAsymmetricSystemDictionaryValidator returns a JSON scheme validator for
// validating a dictionary of multiple asymmetric failprone system.
//
// Will panic if loading or validating of the scheme fails.
func NewAsymmetricSystemDictionaryValidator() *jsonschema.Schema {
	compiler := jsonschema.NewCompiler()

	addResource(compiler, asymmetricSystemScheme, "asymmetric_failprone_system.json")
	addResource(compiler, asymmetricSystemDictionaryScheme, "asymmetric_failprone_system_dictionary.json")

	schema, err := compiler.Compile("asymmetric_failprone_system_dictionary.json")
	if err != nil {
		panic(err)
	}

	return schema
}

// ValidateFile will validate the contents of `file` using the validator.
//
// Will return an error if validation failed.
func ValidateFile(schema *jsonschema.Schema, file string) error {
	fileReader, err := os.Open(file)
	if err != nil {
		return err
	}

	return ValidateReader(schema, fileReader)
}

// ValidateReader will validate the contents of `reader` using the validator.
//
// Will return an error if validation failed.
func ValidateReader(schema *jsonschema.Schema, reader io.Reader) error {
	// Parse JSON document
	var v interface{}
	dec := json.NewDecoder(reader)
	if err := dec.Decode(&v); err != nil {
		switch err := err.(type) {
		case *json.SyntaxError:
			return fmt.Errorf("Invalid JSON syntax: %v at offset %d", err.Error(), err.Offset)
		default:
			return fmt.Errorf("Error decoding JSON: %v", err)
		}
	}

	return schema.Validate(v)
}

// addResource will add the schema stored in `content` to the compiler.
//
// Will panic if loading of the schema fails.
func addResource(compiler *jsonschema.Compiler, content string, id string) {
	reader := strings.NewReader(content)

	err := compiler.AddResource(id, reader)
	if err != nil {
		panic(err)
	}
}
