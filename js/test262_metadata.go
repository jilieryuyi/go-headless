package goja

import (
	"fmt"
	"strings"
)

type test262Negative struct {
	Phase string
	Type  string
}

type test262Metadata struct {
	Description string
	Features    []string
	Flags       []string
	Includes    []string
	Negative    *test262Negative
}

// parseTest262Frontmatter extracts the YAML-like metadata block used by
// Test262 and returns the remaining JavaScript source. It intentionally parses
// only the metadata subset needed by the local capability filter.
func parseTest262Frontmatter(source string) (test262Metadata, string, error) {
	const open = "/*---"
	const close = "---*/"
	start := strings.Index(source, open)
	if start < 0 {
		return test262Metadata{}, "", fmt.Errorf("Test262 frontmatter: opening %q delimiter not found", open)
	}
	endRel := strings.Index(source[start+len(open):], close)
	if endRel < 0 {
		return test262Metadata{}, "", fmt.Errorf("Test262 frontmatter: closing %q delimiter not found", close)
	}
	end := start + len(open) + endRel
	header := source[start+len(open) : end]
	body := source[end+len(close):]
	var metadata test262Metadata
	var listKey string
	var inNegative bool
	for lineNo, raw := range strings.Split(header, "\n") {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		if strings.HasPrefix(line, "- ") && listKey != "" {
			value := unquoteTest262Scalar(strings.TrimSpace(strings.TrimPrefix(line, "- ")))
			switch listKey {
			case "features":
				metadata.Features = append(metadata.Features, value)
			case "flags":
				metadata.Flags = append(metadata.Flags, value)
			case "includes":
				metadata.Includes = append(metadata.Includes, value)
			}
			continue
		}
		if strings.HasPrefix(line, "negative:") {
			metadata.Negative = &test262Negative{}
			inNegative = true
			listKey = ""
			continue
		}
		if inNegative && strings.HasPrefix(raw, "  ") {
			key, value, ok := strings.Cut(line, ":")
			if !ok {
				continue
			}
			switch strings.TrimSpace(key) {
			case "phase":
				metadata.Negative.Phase = unquoteTest262Scalar(strings.TrimSpace(value))
			case "type":
				metadata.Negative.Type = unquoteTest262Scalar(strings.TrimSpace(value))
			}
			continue
		}
		inNegative = false
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			// Multiline YAML values (for example info: |) are intentionally
			// ignored; their contents are not execution requirements.
			listKey = ""
			continue
		}
		key = strings.TrimSpace(key)
		value = strings.TrimSpace(value)
		switch key {
		case "description":
			metadata.Description = unquoteTest262Scalar(value)
			listKey = ""
		case "features", "flags", "includes":
			listKey = key
			if strings.HasPrefix(value, "[") && strings.HasSuffix(value, "]") {
				values := strings.TrimSpace(value[1 : len(value)-1])
				if values != "" {
					for _, item := range strings.Split(values, ",") {
						v := unquoteTest262Scalar(strings.TrimSpace(item))
						switch key {
						case "features":
							metadata.Features = append(metadata.Features, v)
						case "flags":
							metadata.Flags = append(metadata.Flags, v)
						case "includes":
							metadata.Includes = append(metadata.Includes, v)
						}
					}
				}
				listKey = ""
			} else if value != "" {
				return test262Metadata{}, "", fmt.Errorf("Test262 frontmatter line %d: expected a list for %s", lineNo+1, key)
			}
		default:
			// Preserve forward compatibility: unrelated Test262 metadata such
			// as esid, info, author and locale-specific fields is not required
			// by this classifier.
			listKey = ""
		}
	}
	if metadata.Negative != nil && (metadata.Negative.Phase == "" || metadata.Negative.Type == "") {
		return test262Metadata{}, "", fmt.Errorf("Test262 frontmatter: negative metadata requires phase and type")
	}
	return metadata, body, nil
}

func unquoteTest262Scalar(value string) string {
	value = strings.TrimSpace(value)
	if len(value) >= 2 {
		if (value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'') {
			return value[1 : len(value)-1]
		}
	}
	return value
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
	for _, feature := range metadata.Features {
		if !capabilities.Features[feature] {
			result.Reasons = append(result.Reasons, "unsupported feature: "+feature)
		}
	}
	for _, flag := range metadata.Flags {
		if !capabilities.Flags[flag] {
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
		case "parse", "resolution", "runtime":
		default:
			result.Reasons = append(result.Reasons, "unsupported negative phase: "+metadata.Negative.Phase)
		}
	}
	result.Supported = len(result.Reasons) == 0
	return result
}
