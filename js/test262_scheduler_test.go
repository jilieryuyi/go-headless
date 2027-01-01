package headlessjs

import (
	"reflect"
	"strings"
	"testing"
)

func TestScheduleTest262CaseReady(t *testing.T) {
	source := "/*---\nfeatures: [Promise]\nflags: [noStrict]\nnegative:\n  phase: runtime\n  type: TypeError\n---*/\nthrow new TypeError();"
	got, err := scheduleTest262Case("built-ins/Promise/example.js", source, test262ScheduleOptions{
		Capabilities: test262Capabilities{
			Features: map[string]bool{"Promise": true},
			Flags: map[string]bool{"noStrict": true},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != test262Ready {
		t.Fatalf("status = %s, want %s (%v)", got.Status, test262Ready, got.Reasons)
	}
	if got.Metadata.Negative == nil || got.Metadata.Negative.Phase != "runtime" || got.Metadata.Negative.Type != "TypeError" {
		t.Fatalf("negative expectation was not preserved: %#v", got.Metadata.Negative)
	}
	if !strings.Contains(got.Source, "throw new TypeError()") {
		t.Fatalf("source body was not preserved: %q", got.Source)
	}
}

func TestScheduleTest262CaseUnsupported(t *testing.T) {
	got, err := scheduleTest262Case("language/example.js", "/*---\nfeatures: [Temporal]\n---*/\ntrue;", test262ScheduleOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != test262Unsupported || !reflect.DeepEqual(got.Reasons, []string{"unsupported feature: Temporal"}) {
		t.Fatalf("unexpected schedule result: %#v", got)
	}
}

func TestScheduleTest262CaseExplicitSkip(t *testing.T) {
	got, err := scheduleTest262Case("language/example.js", "/*---\nfeatures: [Promise]\n---*/\ntrue;", test262ScheduleOptions{
		SkipIDs: map[string]string{"language/example.js": "known harness incompatibility"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != test262Skipped || !reflect.DeepEqual(got.Reasons, []string{"known harness incompatibility"}) {
		t.Fatalf("unexpected schedule result: %#v", got)
	}
}

func TestScheduleTest262CaseFeatureSkip(t *testing.T) {
	got, err := scheduleTest262Case("built-ins/example.js", "/*---\nfeatures: [Temporal]\n---*/\ntrue;", test262ScheduleOptions{
		SkipFeatures: map[string]string{"Temporal": "not implemented by the engine"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status != test262Skipped || !reflect.DeepEqual(got.Reasons, []string{"feature Temporal: not implemented by the engine"}) {
		t.Fatalf("unexpected schedule result: %#v", got)
	}
}

func TestScheduleTest262CaseRequiresSkipReason(t *testing.T) {
	_, err := scheduleTest262Case("case.js", "/*---\n---*/\ntrue;", test262ScheduleOptions{
		SkipIDs: map[string]string{"case.js": "  "},
	})
	if err == nil {
		t.Fatal("expected empty explicit skip reason to be rejected")
	}
}

func TestScheduleTest262CaseDoesNotAssignExecutionResult(t *testing.T) {
	got, err := scheduleTest262Case("case.js", "/*---\n---*/\ntrue;", test262ScheduleOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if got.Status == test262Passed || got.Status == test262Failed {
		t.Fatalf("scheduler must not assign execution result %s", got.Status)
	}
}

func TestScheduleTest262CaseRejectsPaddedID(t *testing.T) {
	for _, id := range []string{" language/example.js", "language/example.js ", "\tlanguage/example.js"} {
		t.Run(id, func(t *testing.T) {
			_, err := scheduleTest262Case(id, "/*---\nflags: []\n---*/\ntrue;", test262ScheduleOptions{})
			if err == nil || !strings.Contains(err.Error(), "leading or trailing whitespace") {
				t.Fatalf("expected padded ID to be rejected, got %v", err)
			}
		})
	}
}

func TestScheduleTest262CaseRejectsInvalidPathIDs(t *testing.T) {
	for _, id := range []string{"../case.js", "/case.js", "a//case.js", "./case.js", ".", `dir\\case.js`} {
		t.Run(id, func(t *testing.T) {
			_, err := scheduleTest262Case(id, "/*---\n---*/\ntrue;", test262ScheduleOptions{})
			if err == nil || !strings.Contains(err.Error(), "valid relative slash path") {
				t.Fatalf("expected invalid path ID to be rejected, got %v", err)
			}
		})
	}
}

func TestScheduleTest262CaseTrimsSkipReasons(t *testing.T) {
	tests := []struct {
		name    string
		options test262ScheduleOptions
		want    string
	}{
		{
			name: "case skip",
			options: test262ScheduleOptions{SkipIDs: map[string]string{"case.js": "  known incompatibility  "}},
			want: "known incompatibility",
		},
		{
			name: "feature skip",
			options: test262ScheduleOptions{SkipFeatures: map[string]string{"Temporal": "  engine support pending  "}},
			want: "feature Temporal: engine support pending",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := scheduleTest262Case("case.js", "/*---\nfeatures: [Temporal]\n---*/\ntrue;", tc.options)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != test262Skipped || !reflect.DeepEqual(got.Reasons, []string{tc.want}) {
				t.Fatalf("schedule result = %#v, want skip reason %q", got, tc.want)
			}
		})
	}
}

func TestScheduleTest262SkipPrecedenceOverUnsupportedRequirements(t *testing.T) {
	source := "/*---\nfeatures: [Temporal]\nflags: [module]\n---*/\ntrue;"
	tests := []struct {
		name    string
		options test262ScheduleOptions
		want    string
	}{
		{
			name: "case skip takes precedence",
			options: test262ScheduleOptions{SkipIDs: map[string]string{"case.js": "known case issue"}},
			want: "known case issue",
		},
		{
			name: "feature skip takes precedence",
			options: test262ScheduleOptions{SkipFeatures: map[string]string{"Temporal": "feature rollout pending"}},
			want: "feature Temporal: feature rollout pending",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := scheduleTest262Case("case.js", source, tc.options)
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != test262Skipped || !reflect.DeepEqual(got.Reasons, []string{tc.want}) {
				t.Fatalf("skip result = %#v, want SKIP with reason %q", got, tc.want)
			}
		})
	}
}

func TestScheduleTest262UnsupportedReasonsPreserveMetadataOrder(t *testing.T) {
	source := "/*---\nfeatures: [Temporal, Decorators]\nflags: [module, async]\nincludes: [missing-a.js, missing-b.js]\n---*/\ntrue;"
	got, err := scheduleTest262Case("case.js", source, test262ScheduleOptions{})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"unsupported feature: Temporal",
		"unsupported feature: Decorators",
		"unsupported flag: module",
		"unsupported flag: async",
		"unsupported include: missing-a.js",
		"unsupported include: missing-b.js",
	}
	if got.Status != test262Unsupported || !reflect.DeepEqual(got.Reasons, want) {
		t.Fatalf("unsupported schedule result = %#v, want ordered reasons %v", got, want)
	}
}
