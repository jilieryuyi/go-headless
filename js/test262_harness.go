package headlessjs

import (
	"fmt"
	"io/fs"
	"path"
	"strings"
)

// loadTest262Includes reads only the explicitly named harness resources from
// a caller-supplied Test262 filesystem. Returned sources can be passed
// directly to test262ExecutionOptions.Includes; this function never evaluates
// or recursively discovers harness files.
func loadTest262Includes(fsys fs.FS, harnessRoot string, names []string) (map[string]string, error) {
	if fsys == nil {
		return nil, fmt.Errorf("Test262 filesystem must not be nil")
	}
	if harnessRoot == "" || !fs.ValidPath(harnessRoot) {
		return nil, fmt.Errorf("invalid Test262 harness root %q", harnessRoot)
	}
	info, err := fs.Stat(fsys, harnessRoot)
	if err != nil {
		return nil, fmt.Errorf("stat Test262 harness root %q: %w", harnessRoot, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("Test262 harness root %q is not a directory", harnessRoot)
	}

	includes := make(map[string]string, len(names))
	for _, name := range names {
		if name == "" || strings.Contains(name, "\\") || !fs.ValidPath(name) || path.Clean(name) != name {
			return nil, fmt.Errorf("invalid Test262 harness include path %q", name)
		}
		if _, exists := includes[name]; exists {
			continue
		}
		filePath := path.Join(harnessRoot, name)
		data, err := fs.ReadFile(fsys, filePath)
		if err != nil {
			return nil, fmt.Errorf("read Test262 harness include %q: %w", name, err)
		}
		includes[name] = string(data)
	}
	return includes, nil
}
