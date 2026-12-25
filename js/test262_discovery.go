package headlessjs

import (
	"fmt"
	"io/fs"
	"path"
	"sort"
	"strings"
)

// discoverTest262Cases walks an explicitly supplied upstream Test262 test
// directory and schedules JavaScript files without executing them. The
// harness subtree is deliberately excluded: callers must provide harness
// includes explicitly to the executor.
func discoverTest262Cases(fsys fs.FS, root string, options test262ScheduleOptions) ([]test262ScheduledCase, error) {
	if fsys == nil {
		return nil, fmt.Errorf("Test262 filesystem must not be nil")
	}
	if root == "" || !fs.ValidPath(root) {
		return nil, fmt.Errorf("invalid Test262 test root %q", root)
	}
	// WalkDir treats the supplied root as its starting point, so symlinks in
	// any root component would otherwise bypass the per-entry symlink check.
	// Inspect each component from the filesystem root before Stat follows it.
	if root != "." {
		parent := "."
		for _, component := range strings.Split(root, "/") {
			entries, readErr := fs.ReadDir(fsys, parent)
			if readErr != nil {
				return nil, fmt.Errorf("read Test262 test root parent %q: %w", parent, readErr)
			}
			for _, entry := range entries {
				if entry.Name() == component && entry.Type()&fs.ModeSymlink != 0 {
					return nil, fmt.Errorf("Test262 test root %q contains symlink component %q", root, component)
				}
			}
			parent = path.Join(parent, component)
		}
	}

	info, err := fs.Stat(fsys, root)
	if err != nil {
		return nil, fmt.Errorf("stat Test262 test root %q: %w", root, err)
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("Test262 test root %q is not a directory", root)
	}

	cases := make([]test262ScheduledCase, 0)
	err = fs.WalkDir(fsys, root, func(filePath string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("walk Test262 path %q: %w", filePath, walkErr)
		}
		if filePath == root {
			return nil
		}
		if entry.Type()&fs.ModeSymlink != 0 {
			return fmt.Errorf("Test262 path %q must not be a symlink", filePath)
		}
		prefix := root + "/"
		if root == "." {
			prefix = "./"
		}
		rel := strings.TrimPrefix(filePath, prefix)
		if entry.IsDir() {
			if rel == "harness" {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(rel, ".js") || strings.HasPrefix(rel, "harness/") {
			return nil
		}
		source, err := fs.ReadFile(fsys, filePath)
		if err != nil {
			return fmt.Errorf("read Test262 case %q: %w", rel, err)
		}
		tc, err := scheduleTest262Case(rel, string(source), options)
		if err != nil {
			return fmt.Errorf("schedule Test262 case %q: %w", rel, err)
		}
		cases = append(cases, tc)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(cases, func(i, j int) bool { return cases[i].ID < cases[j].ID })
	return cases, nil
}
