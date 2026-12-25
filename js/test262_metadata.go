package headlessjs

import (
	"fmt"
	"strings"

	"gopkg.in/yaml.v2"
)

type test262Negative struct {
	Phase string `yaml:"phase"`
	Type  string `yaml:"type"`
}

type test262Metadata struct {
	Description string           `yaml:"description"`
	Features    []string         `yaml:"features"`
	Flags       []string         `yaml:"flags"`
	Includes    []string         `yaml:"includes"`
	Negative    *test262Negative `yaml:"negative"`
}

// parseTest262Frontmatter extracts the YAML frontmatter used by Test262 and
// returns the remaining JavaScript source. Unknown YAML fields are ignored so
// new upstream metadata does not break the capability classifier.
func parseTest262Frontmatter(source string) (test262Metadata, string, error) {
	const open = "/*---"
	const close = "---*/"
	start := strings.Index(source, open)
	if start < 0 {
		return test262Metadata{}, "", fmt.Errorf("Test262 frontmatter: opening %q delimiter not found", open)
	}
	headerStart := start + len(open)
	endRel := strings.Index(source[headerStart:], close)
	if endRel < 0 {
		return test262Metadata{}, "", fmt.Errorf("Test262 frontmatter: closing %q delimiter not found", close)
	}
	end := headerStart + endRel

	var yamlStructure yaml.MapSlice
	if err := yaml.Unmarshal([]byte(source[headerStart:end]), &yamlStructure); err != nil {
		return test262Metadata{}, "", fmt.Errorf("Test262 frontmatter: decode YAML: %w", err)
	}
	if err := validateTest262YAMLKeys(yamlStructure, ""); err != nil {
		return test262Metadata{}, "", fmt.Errorf("Test262 frontmatter: %w", err)
	}

	var metadata test262Metadata
	if err := yaml.Unmarshal([]byte(source[headerStart:end]), &metadata); err != nil {
		return test262Metadata{}, "", fmt.Errorf("Test262 frontmatter: decode YAML: %w", err)
	}
	for _, field := range []struct {
		name   string
		values []string
	}{
		{name: "features", values: metadata.Features},
		{name: "flags", values: metadata.Flags},
		{name: "includes", values: metadata.Includes},
	} {
		seen := make(map[string]struct{}, len(field.values))
		for i, value := range field.values {
			if strings.TrimSpace(value) == "" {
				return test262Metadata{}, "", fmt.Errorf("Test262 frontmatter: %s entry %d must not be empty", field.name, i)
			}
			if value != strings.TrimSpace(value) {
				return test262Metadata{}, "", fmt.Errorf("Test262 frontmatter: %s entry %d must not have surrounding whitespace", field.name, i)
			}
			if _, exists := seen[value]; exists {
				return test262Metadata{}, "", fmt.Errorf("Test262 frontmatter: duplicate %s entry %q", field.name, value)
			}
			seen[value] = struct{}{}
		}
	}
	if metadata.Negative != nil && (strings.TrimSpace(metadata.Negative.Phase) == "" || strings.TrimSpace(metadata.Negative.Type) == "") {
		return test262Metadata{}, "", fmt.Errorf("Test262 frontmatter: negative metadata requires phase and type")
	}
	if metadata.Negative != nil {
		if metadata.Negative.Phase != strings.TrimSpace(metadata.Negative.Phase) {
			return test262Metadata{}, "", fmt.Errorf("Test262 frontmatter: negative phase must not have surrounding whitespace")
		}
		if metadata.Negative.Type != strings.TrimSpace(metadata.Negative.Type) {
			return test262Metadata{}, "", fmt.Errorf("Test262 frontmatter: negative type must not have surrounding whitespace")
		}
	}
	body := source[end+len(close):]
	// The frontmatter comment occupies its own line in upstream Test262 files.
	// Drop exactly its following line terminator so body offsets begin at the
	// first JavaScript source line; preserve every subsequent byte.
	if strings.HasPrefix(body, "\r\n") {
		body = body[2:]
	} else if strings.HasPrefix(body, "\n") || strings.HasPrefix(body, "\r") {
		body = body[1:]
	}
	return metadata, body, nil
}

type test262Capabilities struct {
	Features map[string]bool
	Flags    map[string]bool
	Includes map[string]bool
}

type test262Classification struct {
	Supported bool
	Reasons   []string
}

// classifyTest262 reports unmet requirements. An empty capability map means
// that no corresponding feature, flag or harness include is claimed.
func classifyTest262(metadata test262Metadata, capabilities test262Capabilities) test262Classification {
	var result test262Classification
	if containsTest262Flag(metadata.Flags, "onlyStrict") && containsTest262Flag(metadata.Flags, "noStrict") {
		result.Reasons = append(result.Reasons, "conflicting strictness flags: onlyStrict and noStrict")
	}
	for _, feature := range metadata.Features {
		if !capabilities.Features[feature] {
			result.Reasons = append(result.Reasons, "unsupported feature: "+feature)
		}
	}
	for _, flag := range metadata.Flags {
		// Keep the scheduler's allowlist aligned with the executor. A
		// capability map must not advertise flags the executor cannot run.
		switch flag {
		case "onlyStrict", "noStrict", "raw", "async":
			if !capabilities.Flags[flag] {
				result.Reasons = append(result.Reasons, "unsupported flag: "+flag)
			}
		default:
			result.Reasons = append(result.Reasons, "unsupported flag: "+flag)
		}
	}
	for _, include := range metadata.Includes {
		if !capabilities.Includes[include] {
			result.Reasons = append(result.Reasons, "unsupported include: "+include)
		}
	}
	if metadata.Negative != nil {
		switch metadata.Negative.Phase {
		case "parse", "early", "runtime":
		default:
			// Resolution negatives require a module linker, which the
			// executor does not implement.
			result.Reasons = append(result.Reasons, "unsupported negative phase: "+metadata.Negative.Phase)
		}
		if containsTest262Flag(metadata.Flags, "async") && capabilities.Flags["async"] {
			result.Reasons = append(result.Reasons, "unsupported async negative tests")
		}
	}
	if containsTest262Flag(metadata.Flags, "raw") && len(metadata.Includes) != 0 {
		result.Reasons = append(result.Reasons, "raw test cannot use injected harness includes")
	}
	result.Supported = len(result.Reasons) == 0
	return result
}

// containsTest262Flag reports whether metadata declares the given flag.
func containsTest262Flag(flags []string, wanted string) bool {
	for _, flag := range flags {
		if flag == wanted {
			return true
		}
	}
	return false
}


// validateTest262YAMLKeys checks mapping keys before decoding into structs.
// yaml.v2's ordinary struct decoder accepts duplicate keys and silently keeps
// the last value; MapSlice preserves their order so malformed metadata cannot
// silently override an earlier declaration.
func validateTest262YAMLKeys(mapping yaml.MapSlice, parent string) error {
	seen := make(map[interface{}]struct{}, len(mapping))
	for _, item := range mapping {
		key, ok := item.Key.(string)
		if !ok {
			return fmt.Errorf("YAML mapping key in %s must be a string", test262YAMLPath(parent))
		}
		if _, exists := seen[key]; exists {
			return fmt.Errorf("duplicate YAML key %q in %s", key, test262YAMLPath(parent))
		}
		seen[key] = struct{}{}
		path := key
		if parent != "" {
			path = parent + "." + key
		}
		switch value := item.Value.(type) {
		case yaml.MapSlice:
			if err := validateTest262YAMLKeys(value, path); err != nil {
				return err
			}
		case []interface{}:
			for _, entry := range value {
				if nested, ok := entry.(yaml.MapSlice); ok {
					if err := validateTest262YAMLKeys(nested, path); err != nil {
						return err
					}
				}
			}
		}
	}
	return nil
}

func test262YAMLPath(path string) string {
	if path == "" {
		return "frontmatter"
	}
	return path
}
