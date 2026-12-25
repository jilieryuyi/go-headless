package headlessjs

import (
	"fmt"
	"io/fs"
	"strings"
)

type test262CaseStatus string

const (
	test262Ready        test262CaseStatus = "READY"
	test262Skipped      test262CaseStatus = "SKIP"
	test262Unsupported  test262CaseStatus = "UNSUPPORTED"
	test262Passed       test262CaseStatus = "PASS"
	test262Failed       test262CaseStatus = "FAIL"
)

type test262ScheduleOptions struct {
	Capabilities test262Capabilities
	SkipIDs      map[string]string
	SkipFeatures map[string]string
}

type test262ScheduledCase struct {
	ID       string
	Source   string
	Metadata test262Metadata
	Status   test262CaseStatus
	Reasons  []string
}

// scheduleTest262Case prepares a test for a future executor. It never runs
// JavaScript and therefore never assigns PASS or FAIL.
func scheduleTest262Case(id, source string, options test262ScheduleOptions) (test262ScheduledCase, error) {
	if strings.TrimSpace(id) == "" {
		return test262ScheduledCase{}, fmt.Errorf("Test262 case ID must not be empty")
	}
	if id != strings.TrimSpace(id) {
		return test262ScheduledCase{}, fmt.Errorf("Test262 case ID %q must not have leading or trailing whitespace", id)
	}
	if !fs.ValidPath(id) || id == "." || strings.Contains(id, `\`) {
		return test262ScheduledCase{}, fmt.Errorf("Test262 case ID %q must be a valid relative slash path", id)
	}
	metadata, body, err := parseTest262Frontmatter(source)
	if err != nil {
		return test262ScheduledCase{}, fmt.Errorf("Test262 case %q: %w", id, err)
	}
	result := test262ScheduledCase{
		ID:       id,
		Source:   body,
		Metadata: metadata,
		Status:   test262Ready,
	}
	if reason, exists := options.SkipIDs[id]; exists {
		if strings.TrimSpace(reason) == "" {
			return test262ScheduledCase{}, fmt.Errorf("Test262 case %q: explicit skip requires a reason", id)
		}
		result.Status = test262Skipped
		result.Reasons = []string{strings.TrimSpace(reason)}
		return result, nil
	}
	for _, feature := range metadata.Features {
		if reason, exists := options.SkipFeatures[feature]; exists {
			if strings.TrimSpace(reason) == "" {
				return test262ScheduledCase{}, fmt.Errorf("Test262 feature %q: explicit skip requires a reason", feature)
			}
			result.Status = test262Skipped
			result.Reasons = []string{"feature " + feature + ": " + strings.TrimSpace(reason)}
			return result, nil
		}
	}
	classification := classifyTest262(metadata, options.Capabilities)
	if !classification.Supported {
		result.Status = test262Unsupported
		result.Reasons = classification.Reasons
	}
	return result, nil
}
