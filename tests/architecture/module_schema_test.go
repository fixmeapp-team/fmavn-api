package architecture_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

const SCHEMA_SCRIPT_PATH = "docker/postgres/create_module_schemas.sql"

// SCHEMALESS_MODULE owns no tables, so it has no schema (ADR 0002).
const SCHEMALESS_MODULE = "system"

func TestEveryModuleHasDatabaseSchema(t *testing.T) {
	schemaScript, err := os.ReadFile(filepath.Join(REPOSITORY_ROOT, SCHEMA_SCRIPT_PATH))
	if err != nil {
		t.Fatal(err)
	}

	var createdSchemas []string
	schemaPattern := regexp.MustCompile(`(?m)^create schema if not exists (\w+);$`)
	for _, patternMatch := range schemaPattern.FindAllStringSubmatch(string(schemaScript), -1) {
		createdSchemas = append(createdSchemas, patternMatch[1])
	}
	slices.Sort(createdSchemas)

	moduleFolders := slices.DeleteFunc(listModuleFolders(t, REPOSITORY_ROOT), func(moduleName string) bool {
		return moduleName == SCHEMALESS_MODULE
	})

	if !slices.Equal(moduleFolders, createdSchemas) {
		t.Errorf("module folders and %s differ:\nfolders: %v\nschemas: %v", SCHEMA_SCRIPT_PATH, moduleFolders, createdSchemas)
	}
}
