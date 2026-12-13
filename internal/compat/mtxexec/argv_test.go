package mtxexec

import (
	"reflect"
	"testing"
)

// TestHookCommandIsNotRunThroughAShell proves that shell syntax is passed on as plain words:
// a semicolon stays inside its word, a command substitution is split at its space, and a glob
// is not expanded.
func TestHookCommandIsNotRunThroughAShell(t *testing.T) {
	fx := newFixture(t)
	startServer(t, `paths:
  cam/shell:
    runOnInit: `+yamlQuote(fx.hook("sh1", "a;b", "$(echo", "sub)", "*.zz"))+`
`)

	waitFor(t, hookWait, func() bool { return len(fx.records(t)) > 0 }, "runOnInit did not run")
	want := []string{"sh1", "a;b", "$(echo", "sub)", "*.zz"}
	if got := fx.records(t)[0].Argv; !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, want %q", got, want)
	}
}

// TestHookCommandGroupsQuotedWordsAndDropsTheQuotes proves that single and double quotes group
// words, and that the quote characters themselves are removed.
func TestHookCommandGroupsQuotedWordsAndDropsTheQuotes(t *testing.T) {
	fx := newFixture(t)
	startServer(t, `paths:
  cam/quotes:
    runOnInit: `+yamlQuote(fx.hook("q", "'a b'", `"c d"`, "e"))+`
`)

	waitFor(t, hookWait, func() bool { return len(fx.records(t)) > 0 }, "runOnInit did not run")
	want := []string{"q", "a b", "c d", "e"}
	if got := fx.records(t)[0].Argv; !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, want %q", got, want)
	}
}

// TestHookPathVariableIsExpandedInsideOneWord proves that MediaMTX expands $MTX_PATH and
// ${MTX_PATH} itself, before the command is split, so a quoted argument stays one word.
func TestHookPathVariableIsExpandedInsideOneWord(t *testing.T) {
	fx := newFixture(t)
	startServer(t, `paths:
  cam/a-b.c_d:
    runOnInit: `+yamlQuote(fx.hook("sp", "$MTX_PATH", `"x $MTX_PATH y"`, "${MTX_PATH}x"))+`
`)

	waitFor(t, hookWait, func() bool { return len(fx.records(t)) > 0 }, "runOnInit did not run")
	want := []string{"sp", "cam/a-b.c_d", "x cam/a-b.c_d y", "cam/a-b.c_dx"}
	if got := fx.records(t)[0].Argv; !reflect.DeepEqual(got, want) {
		t.Fatalf("argv = %q, want %q", got, want)
	}
}
