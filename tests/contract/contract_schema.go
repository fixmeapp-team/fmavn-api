// Package contract checks API responses against the pinned copy of the
// contract in testdata/openapi.yaml (testdata/README.md).
package contract

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/santhosh-tekuri/jsonschema/v6"
	"go.yaml.in/yaml/v3"
)

const CONTRACT_RESOURCE_URL = "contract://openapi.json"

//go:embed testdata/openapi.yaml
var contractYaml []byte

// AssertMatchesSchema fails the test when the JSON body breaks the contract
// schema with that name (components/schemas/<schemaName>).
func AssertMatchesSchema(t testing.TB, schemaName string, responseBody string) {
	t.Helper()

	if schemaError := validateSchemaBody(schemaName, responseBody); schemaError != nil {
		t.Errorf("response does not match the contract's %s: %v\nbody: %s", schemaName, schemaError, responseBody)
	}
}

func validateSchemaBody(schemaName string, responseBody string) error {
	contractDocument, loadError := loadContractDocument()
	if loadError != nil {
		return loadError
	}

	schemaCompiler := jsonschema.NewCompiler()
	schemaCompiler.DefaultDraft(jsonschema.Draft2020)
	schemaCompiler.AssertFormat()
	if resourceError := schemaCompiler.AddResource(CONTRACT_RESOURCE_URL, contractDocument); resourceError != nil {
		return resourceError
	}

	compiledSchema, compileError := schemaCompiler.Compile(CONTRACT_RESOURCE_URL + "#/components/schemas/" + schemaName)
	if compileError != nil {
		return compileError
	}

	bodyValue, parseError := jsonschema.UnmarshalJSON(strings.NewReader(responseBody))
	if parseError != nil {
		return fmt.Errorf("body is not JSON: %w", parseError)
	}

	return compiledSchema.Validate(bodyValue)
}

// loadContractDocument reads the YAML contract as JSON values, the only form
// the schema compiler accepts.
func loadContractDocument() (any, error) {
	var yamlDocument any
	if yamlError := yaml.Unmarshal(contractYaml, &yamlDocument); yamlError != nil {
		return nil, yamlError
	}

	contractJson, jsonError := json.Marshal(yamlDocument)
	if jsonError != nil {
		return nil, jsonError
	}

	return jsonschema.UnmarshalJSON(bytes.NewReader(contractJson))
}

// ListPublicOperations returns the operations that the contract opens to
// everyone (`security: []`), as "GET /v1/health", sorted.
func ListPublicOperations(t testing.TB) []string {
	t.Helper()

	var contractDocument struct {
		Paths map[string]map[string]yaml.Node `yaml:"paths"`
	}
	if yamlError := yaml.Unmarshal(contractYaml, &contractDocument); yamlError != nil {
		t.Fatal(yamlError)
	}

	var publicOperations []string
	for contractPath, operationMap := range contractDocument.Paths {
		for httpMethod, operationNode := range operationMap {
			// Next to its methods, a path can have a list of shared parameters.
			if operationNode.Kind != yaml.MappingNode {
				continue
			}
			var pathOperation struct {
				Security *[]any `yaml:"security"`
			}
			if yamlError := operationNode.Decode(&pathOperation); yamlError != nil {
				t.Fatal(yamlError)
			}
			if pathOperation.Security != nil && len(*pathOperation.Security) == 0 {
				publicOperations = append(publicOperations, strings.ToUpper(httpMethod)+" "+contractPath)
			}
		}
	}
	slices.Sort(publicOperations)

	return publicOperations
}
