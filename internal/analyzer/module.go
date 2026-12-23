package analyzer

import (
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/retroenv/retrogolib/set"
	"github.com/retroenv/retrogolint/internal/rules/api"
	"github.com/retroenv/retrogolint/internal/violation"
)

// analyzeModuleRules runs the module rules on each module that contains a selected file.
// The rules receive all Go files of a module, but only violations in selected files are returned.
func (a *Analyzer) analyzeModuleRules(paths []string, activeRules []api.Rule) ([]violation.Violation, error) {
	var moduleRules []api.ModuleRule
	for _, rule := range activeRules {
		if moduleRule, ok := rule.(api.ModuleRule); ok {
			moduleRules = append(moduleRules, moduleRule)
		}
	}

	if len(moduleRules) == 0 {
		return nil, nil
	}

	selected, roots, err := a.selectedFiles(paths)
	if err != nil {
		return nil, err
	}

	var violations []violation.Violation

	for _, root := range set.Sorted(roots) {
		fset := token.NewFileSet()

		module, err := parseModule(fset, root, selected)
		if err != nil {
			return nil, fmt.Errorf("failed to parse module %s: %w", root, err)
		}

		for _, rule := range moduleRules {
			for _, v := range rule.CheckModule(fset, module.packages) {
				file, ok := selected[v.Position.Filename]
				if !ok || module.generated.Contains(v.Position.Filename) {
					continue
				}

				v.Position.Filename = file
				violations = append(violations, v)
			}
		}
	}

	return violations, nil
}

// selectedFiles maps the absolute path of each selected Go file to the path that the caller gave.
// It also returns the module roots of these files.
func (a *Analyzer) selectedFiles(paths []string) (map[string]string, set.Set[string], error) {
	selected := map[string]string{}
	roots := set.New[string]()

	for _, file := range paths {
		if filepath.Ext(file) != ".go" || a.config.ShouldSkipPath(file) {
			continue
		}

		absolute, err := filepath.Abs(file)
		if err != nil {
			return nil, nil, fmt.Errorf("failed to resolve path %s: %w", file, err)
		}

		selected[absolute] = file
		roots.Add(moduleRoot(filepath.Dir(absolute)))
	}

	return selected, roots, nil
}

type parsedModule struct {
	packages  []api.Package
	generated set.Set[string]
}

type parsedFile struct {
	path string
	file *ast.File
	err  error
}

// moduleRoot returns the nearest directory with a go.mod file, or the directory itself.
func moduleRoot(dir string) string {
	for current := dir; ; {
		if _, err := os.Stat(filepath.Join(current, "go.mod")); err == nil {
			return current
		}

		parent := filepath.Dir(current)
		if parent == current {
			return dir
		}
		current = parent
	}
}

// parseModule parses all Go files of a module and groups them by package.
func parseModule(fset *token.FileSet, root string, selected map[string]string) (parsedModule, error) {
	files, err := moduleFiles(root)
	if err != nil {
		return parsedModule{}, err
	}

	files = includeSelectedFiles(files, root, selected)

	modulePath, err := readModulePath(root)
	if err != nil {
		return parsedModule{}, err
	}

	result := parsedModule{generated: set.New[string]()}
	packages := map[string]*api.Package{}

	for _, parsed := range parseFiles(fset, files) {
		if parsed.err != nil {
			// A file that was not selected must not stop the analysis.
			if _, ok := selected[parsed.path]; !ok {
				continue
			}

			return parsedModule{}, fmt.Errorf("failed to parse file: %w", parsed.err)
		}
		if ast.IsGenerated(parsed.file) {
			result.generated.Add(parsed.path)
		}

		relative, err := filepath.Rel(root, filepath.Dir(parsed.path))
		if err != nil {
			return parsedModule{}, fmt.Errorf("failed to find package directory: %w", err)
		}

		dir := filepath.ToSlash(relative)
		name := parsed.file.Name.Name
		key := dir + " " + name

		pkg, ok := packages[key]
		if !ok {
			pkg = &api.Package{
				Dir:  dir,
				Name: name,
			}
			if modulePath != "" && !strings.HasSuffix(name, "_test") {
				pkg.ImportPath = path.Join(modulePath, dir)
			}

			packages[key] = pkg
		}

		pkg.Files = append(pkg.Files, parsed.file)
	}

	for _, key := range slices.Sorted(maps.Keys(packages)) {
		result.packages = append(result.packages, *packages[key])
	}

	return result, nil
}

// moduleFiles returns the Go files below the root that the go command can include in the module.
func moduleFiles(root string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(root, func(file string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		name := entry.Name()
		hidden := strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")

		if !entry.IsDir() {
			if !hidden && filepath.Ext(name) == ".go" && entry.Type().IsRegular() {
				files = append(files, file)
			}

			return nil
		}

		if file == root {
			return nil
		}
		if hidden || name == "vendor" || name == "testdata" {
			return filepath.SkipDir
		}
		if _, err := os.Stat(filepath.Join(file, "go.mod")); err == nil {
			return filepath.SkipDir
		}

		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("failed to walk module: %w", err)
	}

	return files, nil
}

// parseFiles parses the files in parallel and returns the results in the order of the paths.
func parseFiles(fset *token.FileSet, paths []string) []parsedFile {
	results := make([]parsedFile, len(paths))
	limit := make(chan struct{}, max(runtime.GOMAXPROCS(0), 1))

	var wg sync.WaitGroup
	for i, file := range paths {
		limit <- struct{}{}
		wg.Add(1)

		go func() {
			defer wg.Done()
			defer func() { <-limit }()

			parsed, err := parser.ParseFile(fset, file, nil, parser.ParseComments)
			results[i] = parsedFile{
				path: file,
				file: parsed,
				err:  err,
			}
		}()
	}

	wg.Wait()

	return results
}

// readModulePath returns the module path of the go.mod file in root, or "" without a go.mod file.
func readModulePath(root string) (string, error) {
	content, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", fmt.Errorf("failed to read go.mod: %w", err)
	}

	for line := range strings.Lines(string(content)) {
		if fields := strings.Fields(line); len(fields) >= 2 && fields[0] == "module" {
			return strings.Trim(fields[1], `"`), nil
		}
	}

	return "", nil
}

func includeSelectedFiles(files []string, root string, selected map[string]string) []string {
	// Include selected files in directories that the module walk skips.
	listed := set.New[string]()
	for _, file := range files {
		listed.Add(file)
	}

	for file := range selected {
		if !listed.Contains(file) && moduleRoot(filepath.Dir(file)) == root {
			files = append(files, file)
		}
	}

	slices.Sort(files)

	return files
}
