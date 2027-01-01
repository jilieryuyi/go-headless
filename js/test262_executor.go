package headlessjs

import (
	"errors"
	"fmt"
	"io/fs"
	"sort"
	"strings"

	"github.com/jilieryuyi/go-headless/js/unistring"
)

// test262ExecutionOptions contains only resources the caller has explicitly
// made available to the harness. Missing includes are never silently ignored.
type test262ExecutionOptions struct {
	Includes map[string]string
}

// test262ExecutionResult records an execution outcome. PASS is assigned only
// after source compilation and execution (or a declared negative assertion)
// have both satisfied the test's expectation.
type test262ExecutionResult struct {
	ID     string
	Status test262CaseStatus
	Reason string
}

type test262AsyncCompletion struct {
	called              bool
	duplicate           bool
	err                 Value
	unhandledRejections map[*Promise]Value
}

// installTest262Done installs the per-case completion callback used by the
// bounded async Test262 adapter. Runtime.leave drains Promise jobs before the
// caller observes the execution result.
func installTest262Done(r *Runtime) (*test262AsyncCompletion, error) {
	completion := &test262AsyncCompletion{
		unhandledRejections: make(map[*Promise]Value),
	}
	r.promiseRejectionTracker = func(promise *Promise, operation PromiseRejectionOperation) {
		if promise == nil {
			return
		}
		switch operation {
		case PromiseRejectionReject:
			completion.unhandledRejections[promise] = promise.Result()
		case PromiseRejectionHandle:
			delete(completion.unhandledRejections, promise)
		}
	}
	done := r.newNativeFunc(func(call FunctionCall) Value {
		if completion.called {
			completion.duplicate = true
			return _undefined
		}
		completion.called = true
		if arg := call.Argument(0); arg != nil && arg.ToBoolean() {
			completion.err = arg
		}
		return _undefined
	}, unistring.NewFromString("$DONE"), 1)
	if err := r.Set("$DONE", done); err != nil {
		return nil, err
	}
	return completion, nil
}

// executeTest262Case runs one READY classic script in a fresh Runtime.
// Async cases are bounded to the $DONE protocol and the Runtime's existing
// Promise-job checkpoint; modules and resolution-negative cases remain unsupported.
func executeTest262Case(tc test262ScheduledCase, options test262ExecutionOptions) test262ExecutionResult {
	result := test262ExecutionResult{ID: tc.ID, Status: test262Failed}
	if tc.Status == test262Skipped || tc.Status == test262Unsupported {
		result.Status = tc.Status
		result.Reason = strings.Join(tc.Reasons, "; ")
		return result
	}
	if tc.Status != test262Ready {
		result.Status = test262Unsupported
		result.Reason = fmt.Sprintf("invalid pre-execution Test262 status %q", tc.Status)
		return result
	}
	if containsTest262Flag(tc.Metadata.Flags, "onlyStrict") && containsTest262Flag(tc.Metadata.Flags, "noStrict") {
		result.Status = test262Unsupported
		result.Reason = "conflicting strictness flags: onlyStrict and noStrict"
		return result
	}

	strict := false
	raw := false
	async := false
	for _, flag := range tc.Metadata.Flags {
		switch flag {
		case "onlyStrict":
			strict = true
		case "noStrict":
			strict = false
		case "raw":
			raw = true
		case "async":
			async = true
		case "module":
			result.Status = test262Unsupported
			result.Reason = "unsupported Test262 flag: " + flag
			return result
		default:
			result.Status = test262Unsupported
			result.Reason = "unsupported Test262 flag: " + flag
			return result
		}
	}

	type harnessScript struct {
		name, source string
	}
	var harness []harnessScript
	if raw {
		if len(tc.Metadata.Includes) != 0 {
			result.Status = test262Unsupported
			result.Reason = "raw test cannot use injected harness includes"
			return result
		}
	} else {
		// Test262's ordinary script environment provides sta.js and assert.js
		// as baseline harness state, even when they are not listed in includes.
		// Caller-supplied pinned harness files always take precedence.
		for _, baseline := range []string{"sta.js", "assert.js"} {
			source, ok := options.Includes[baseline]
			if !ok {
				source, ok = test262BuiltinInclude(baseline)
			}
			if !ok {
				result.Status = test262Unsupported
				result.Reason = "unavailable harness include: " + baseline
				return result
			}
			harness = append(harness, harnessScript{baseline, source})
		}

		for _, include := range tc.Metadata.Includes {
			// Baseline files have already been loaded. Do not run them a second
			// time when a test also lists them explicitly.
			if include == "sta.js" || include == "assert.js" {
				continue
			}
			source, ok := options.Includes[include]
			if !ok {
				source, ok = test262BuiltinInclude(include)
			}
			if !ok {
				result.Status = test262Unsupported
				result.Reason = "unavailable harness include: " + include
				return result
			}
			harness = append(harness, harnessScript{include, source})
		}
	}

	if async && tc.Metadata.Negative != nil {
		result.Status = test262Unsupported
		result.Reason = "async negative tests are not supported by the bounded $DONE adapter"
		return result
	}
	if tc.Metadata.Negative != nil && tc.Metadata.Negative.Phase == "resolution" {
		result.Status = test262Unsupported
		result.Reason = "resolution-phase negative tests require a module linker"
		return result
	}
	if tc.Metadata.Negative != nil && tc.Metadata.Negative.Phase != "parse" && tc.Metadata.Negative.Phase != "early" && tc.Metadata.Negative.Phase != "runtime" {
		result.Status = test262Unsupported
		result.Reason = "unsupported negative phase: " + tc.Metadata.Negative.Phase
		return result
	}

	negative := tc.Metadata.Negative
	var err error

	runtime := New()
	if err := installTest262Host(runtime); err != nil {
		result.Reason = "install Test262 host: " + err.Error()
		return result
	}
	var completion *test262AsyncCompletion
	if async {
		completion, err = installTest262Done(runtime)
		if err != nil {
			result.Reason = "install Test262 $DONE: " + err.Error()
			return result
		}
	}
	// Compile and execute each include as a separate script in the same runtime.
	for _, include := range harness {
		program, compileErr := Compile(tc.ID+"<harness:"+include.name+">", include.source, false)
		if compileErr != nil {
			result.Reason = "compile harness failed: " + compileErr.Error()
			return result
		}
		if _, err = runtime.RunProgram(program); err != nil {
			result.Reason = "execute harness failed: " + err.Error()
			return result
		}
	}

	program, err := Compile(tc.ID, tc.Source, strict)
	if negative != nil && (negative.Phase == "parse" || negative.Phase == "early") {
		if err == nil {
			result.Reason = "expected parse error " + negative.Type + ", but compilation succeeded"
			return result
		}
		if !test262ParseErrorHasType(err, negative.Type) {
			result.Reason = fmt.Sprintf("expected parse error %s, got %v", negative.Type, err)
			return result
		}
		result.Status = test262Passed
		result.Reason = "expected parse error observed"
		return result
	}
	if err != nil {
		result.Reason = "compile failed: " + err.Error()
		return result
	}

	// Capture the expected constructor before the test can replace the global.
	var negativeConstructor *Object
	if negative != nil && negative.Phase == "runtime" {
		negativeConstructor, _ = runtime.Get(negative.Type).(*Object)
	}
	_, err = runtime.RunProgram(program)
	if negative != nil && negative.Phase == "runtime" {
		if err == nil {
			result.Reason = "expected runtime error " + negative.Type + ", but execution succeeded"
			return result
		}
		if !test262RuntimeErrorHasConstructor(err, negativeConstructor) {
			result.Reason = fmt.Sprintf("expected runtime error instance %s, got %v", negative.Type, err)
			return result
		}
		result.Status = test262Passed
		result.Reason = "expected runtime error observed"
		return result
	}
	if err != nil {
		result.Reason = "execution failed: " + err.Error()
		return result
	}
	if async {
		// Async tests that complete through same-agent host completions (for
		// example Atomics.waitAsync followed by Atomics.notify in the same
		// script) must drain Runtime-owned async jobs on the owner goroutine
		// before checking the bounded $DONE protocol.
		runtime.RunJobs()
		switch {
		case !completion.called:
			result.Reason = "async test did not call $DONE before Promise jobs drained"
			return result
		case completion.duplicate:
			result.Reason = "async test called $DONE more than once"
			return result
		case completion.err != nil:
			message := "<error formatting failed>"
			if runtime.Try(func() { message = completion.err.String() }) != nil {
				message = "<error formatting failed>"
			}
			result.Reason = "$DONE called with error: " + message
			return result
		case len(completion.unhandledRejections) != 0:
			result.Reason = fmt.Sprintf("async test left %d unhandled Promise rejection(s) after the Promise-job checkpoint", len(completion.unhandledRejections))
			return result
		}
	}
	result.Status = test262Passed
	return result
}

// test262RuntimeErrorHasType checks the actual thrown JavaScript Error
// object against the named built-in constructor. Unlike parse diagnostics,
// runtime-negative tests must not infer the error type from formatted text.
func test262RuntimeErrorHasType(err error, name string) bool {
	if err == nil || name == "" {
		return false
	}
	exception, ok := err.(*Exception)
	if !ok || exception == nil {
		return false
	}
	thrown, ok := exception.Value().(*Object)
	if !ok || thrown == nil || thrown.runtime == nil {
		return false
	}
	constructor, _ := thrown.runtime.Get(name).(*Object)
	return test262RuntimeErrorHasConstructor(err, constructor)
}

// The executor captures the constructor before running the test, so changes
// to the global binding cannot change the expected negative error type.
func test262RuntimeErrorHasConstructor(err error, constructor *Object) bool {
	exception, ok := err.(*Exception)
	if !ok || exception == nil || constructor == nil || constructor.self == nil {
		return false
	}
	thrown, ok := exception.Value().(*Object)
	if !ok || thrown == nil {
		return false
	}
	return constructor.self.hasInstance(thrown)
}

// test262ParseErrorHasType recognizes parser/compiler syntax diagnostics by
// their concrete type. It intentionally does not inspect formatted messages:
// arbitrary Go errors must not be able to impersonate a parse SyntaxError.
func test262ParseErrorHasType(err error, name string) bool {
	if err == nil || name != "SyntaxError" {
		return false
	}
	var syntaxError *CompilerSyntaxError
	return errors.As(err, &syntaxError)
}


// test262SuiteSummary is a deterministic, serial execution report. Counts
// include every scheduled status; READY should not remain after execution.
type test262SuiteSummary struct {
	Results []test262ExecutionResult
	Counts  map[test262CaseStatus]int
}

// executeTest262Suite sorts cases by ID before execution so reports are stable
// regardless of discovery order. Each case still receives its own Runtime.
func executeTest262Suite(cases []test262ScheduledCase, options test262ExecutionOptions) (test262SuiteSummary, error) {
	ordered := append([]test262ScheduledCase(nil), cases...)
	for _, tc := range ordered {
		if strings.TrimSpace(tc.ID) == "" || tc.ID != strings.TrimSpace(tc.ID) ||
			!fs.ValidPath(tc.ID) || tc.ID == "." || strings.Contains(tc.ID, `\`) {
			return test262SuiteSummary{}, fmt.Errorf("invalid Test262 case ID %q: expected a valid relative slash path", tc.ID)
		}
	}
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].ID < ordered[j].ID })
	for i := 1; i < len(ordered); i++ {
		if ordered[i-1].ID == ordered[i].ID {
			return test262SuiteSummary{}, fmt.Errorf("duplicate Test262 case ID %q", ordered[i].ID)
		}
	}
	summary := test262SuiteSummary{
		Results: make([]test262ExecutionResult, 0, len(ordered)),
		Counts:  make(map[test262CaseStatus]int),
	}
	for _, tc := range ordered {
		result := executeTest262Case(tc, options)
		summary.Results = append(summary.Results, result)
		summary.Counts[result.Status]++
	}
	return summary, nil
}
