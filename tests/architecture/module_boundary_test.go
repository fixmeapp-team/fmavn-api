package architecture_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"app/bootstrap"
)

const APP_IMPORT_PREFIX = "app/"

const REPOSITORY_ROOT = "../.."

func TestEveryModuleFolderIsRegisteredOnce(t *testing.T) {
	moduleFolders := listModuleFolders(t, REPOSITORY_ROOT)

	var registeredModules []string
	for _, appPackage := range bootstrap.Options().Packages {
		packagePath := reflect.Indirect(reflect.ValueOf(appPackage)).Type().PkgPath()
		if moduleName, isLocal := strings.CutPrefix(packagePath, APP_IMPORT_PREFIX); isLocal {
			registeredModules = append(registeredModules, moduleName)
		}
	}
	slices.Sort(registeredModules)

	if len(moduleFolders) == 0 || !slices.Equal(moduleFolders, registeredModules) {
		t.Errorf("module folders and bootstrap/app.go differ:\nfolders:    %v\nregistered: %v", moduleFolders, registeredModules)
	}
}

func TestModulesKeepTheirBoundaries(t *testing.T) {
	for _, foundViolation := range findBoundaryViolations(t, REPOSITORY_ROOT) {
		t.Error(foundViolation)
	}
}

func TestBoundaryCheckFindsForbiddenImports(t *testing.T) {
	const VIOLATION_FORMAT = "%s imports %s: only the booking module may import its sub-packages (docs/modules.md)"

	importCases := map[string]struct {
		sourcePath    string
		importPath    string
		wantViolation bool
	}{
		"another module's migrations":       {"wallet/wallet_entries.go", "app/booking/migrations", true},
		"another module's nested package":   {"wallet/wallet_entries.go", "app/booking/dispatch/rules", true},
		"from a sub-package":                {"wallet/migrations/migrations.go", "app/booking/migrations", true},
		"from a test file":                  {"wallet/wallet_test.go", "app/booking/migrations", true},
		"from outside any module":           {"jobs/jobs.go", "app/booking/migrations", true},
		"another module's public API":       {"wallet/wallet_entries.go", "app/booking", false},
		"a module's own sub-package":        {"booking/module.go", "app/booking/migrations", false},
		"a folder that is not a module":     {"wallet/wallet_entries.go", "app/support/apiproblems", false},
		"a library with a similar path":     {"wallet/wallet_entries.go", "example.com/app/booking/migrations", false},
		"a module with the same name start": {"bookingreport/module.go", "app/booking/migrations", true},
	}
	for caseName, importCase := range importCases {
		t.Run(caseName, func(t *testing.T) {
			rootFolder := t.TempDir()
			writeSourceFile(t, rootFolder, "booking/module.go", "")
			writeSourceFile(t, rootFolder, "wallet/module.go", "")
			writeSourceFile(t, rootFolder, importCase.sourcePath, importCase.importPath)

			var wantViolations []string
			if importCase.wantViolation {
				wantViolations = []string{fmt.Sprintf(VIOLATION_FORMAT, importCase.sourcePath, importCase.importPath)}
			}
			if gotViolations := findBoundaryViolations(t, rootFolder); !slices.Equal(gotViolations, wantViolations) {
				t.Errorf("got %q, want %q", gotViolations, wantViolations)
			}
		})
	}
}

// listModuleFolders returns the root folders that hold a module.go, sorted by name.
func listModuleFolders(t *testing.T, rootFolder string) []string {
	t.Helper()

	moduleFiles, err := filepath.Glob(filepath.Join(rootFolder, "*", "module.go"))
	if err != nil {
		t.Fatal(err)
	}

	var moduleFolders []string
	for _, moduleFile := range moduleFiles {
		moduleFolders = append(moduleFolders, filepath.Base(filepath.Dir(moduleFile)))
	}

	return moduleFolders
}

// findBoundaryViolations reports every Go file that imports a sub-package of a
// module it does not belong to.
func findBoundaryViolations(t *testing.T, rootFolder string) []string {
	t.Helper()

	moduleFolders := listModuleFolders(t, rootFolder)

	var boundaryViolations []string
	err := filepath.WalkDir(rootFolder, func(filePath string, dirEntry fs.DirEntry, walkError error) error {
		if walkError != nil {
			return walkError
		}
		if dirEntry.IsDir() && filePath != rootFolder && strings.HasPrefix(dirEntry.Name(), ".") {
			return filepath.SkipDir
		}
		if dirEntry.IsDir() || filepath.Ext(filePath) != ".go" {
			return nil
		}

		relativePath, err := filepath.Rel(rootFolder, filePath)
		if err != nil {
			return err
		}
		sourcePath := filepath.ToSlash(relativePath)
		sourceFolder, _, _ := strings.Cut(sourcePath, "/")

		parsedFile, err := parser.ParseFile(token.NewFileSet(), filePath, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, importSpec := range parsedFile.Imports {
			importPath, err := strconv.Unquote(importSpec.Path.Value)
			if err != nil {
				return err
			}

			localPath, isLocal := strings.CutPrefix(importPath, APP_IMPORT_PREFIX)
			importedModule, _, isSubPackage := strings.Cut(localPath, "/")
			if isLocal && isSubPackage && importedModule != sourceFolder && slices.Contains(moduleFolders, importedModule) {
				boundaryViolations = append(boundaryViolations, fmt.Sprintf(
					"%s imports %s: only the %s module may import its sub-packages (docs/modules.md)",
					sourcePath, importPath, importedModule,
				))
			}
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return boundaryViolations
}

func writeSourceFile(t *testing.T, rootFolder, sourcePath, importPath string) {
	t.Helper()

	sourceCode := "package " + path.Base(path.Dir(sourcePath)) + "\n"
	if importPath != "" {
		sourceCode += fmt.Sprintf("\nimport _ %q\n", importPath)
	}

	filePath := filepath.Join(rootFolder, filepath.FromSlash(sourcePath))
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filePath, []byte(sourceCode), 0o644); err != nil {
		t.Fatal(err)
	}
}
