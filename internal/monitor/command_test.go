package monitor

import (
	"strings"
	"testing"
)

const testBase = "http://127.0.0.1:9180"

// setupWith returns the test setup for a mode, with the test key and base.
func setupWith(mode Mode) Setup {
	return Setup{Mode: mode, HookBase: testBase, Key: testKey}
}

func TestBasicCommandPostsTheTokenAndNothingElse(t *testing.T) {
	got := Command(setupWith(ModeBasic), KindRead, "cam")

	want := "curl -fsS -m 5 -X POST -H X-MTXUI-Hook:" + Token(testKey, "cam") +
		" http://127.0.0.1:9180/api/v1/mtx/hook/read?path=cam"
	if got != want {
		t.Errorf("basic command =\n%s\nwant\n%s", got, want)
	}
}

func TestExtendedReadCommandImportsReaderVariablesAndExpandsJSON(t *testing.T) {
	got := Command(setupWith(ModeExtended), KindRead, "cam")

	for _, part := range []string{
		"--variable %MTX_READER_TYPE", "--variable %MTX_READER_ID",
		`--expand-data '{"readerType":"{{MTX_READER_TYPE:json}}","readerId":"{{MTX_READER_ID:json}}"}'`,
	} {
		if !strings.Contains(got, part) {
			t.Errorf("extended command lacks %q:\n%s", part, got)
		}
	}
}

func TestExtendedCommandsImportOnlyTheVariablesOfTheirEvent(t *testing.T) {
	cases := []struct {
		kind Kind
		want []string
	}{
		{KindAvailable, []string{"%MTX_SOURCE_TYPE", "%MTX_SOURCE_ID"}},
		{KindUnavailable, []string{"%MTX_SOURCE_TYPE", "%MTX_SOURCE_ID"}},
		{KindOnline, []string{"%MTX_SOURCE_TYPE", "%MTX_SOURCE_ID"}},
		{KindOffline, []string{"%MTX_SOURCE_TYPE", "%MTX_SOURCE_ID"}},
		{KindUnread, []string{"%MTX_READER_TYPE", "%MTX_READER_ID"}},
		{KindSegmentCreate, []string{"%MTX_SEGMENT_PATH"}},
		{KindSegmentComplete, []string{"%MTX_SEGMENT_PATH", "%MTX_SEGMENT_DURATION"}},
		{KindConnect, []string{"%MTX_CONN_TYPE", "%MTX_CONN_ID"}},
		{KindDisconnect, []string{"%MTX_CONN_TYPE", "%MTX_CONN_ID"}},
		{KindProbe, []string{"%MTX_PATH"}},
	}
	for _, c := range cases {
		t.Run(string(c.kind), func(t *testing.T) {
			got := Command(setupWith(ModeExtended), c.kind, "cam")

			if n := strings.Count(got, "--variable "); n != len(c.want) {
				t.Fatalf("%s imports %d variables, want %d:\n%s", c.kind, n, len(c.want), got)
			}
			for _, v := range c.want {
				if !strings.Contains(got, "--variable "+v) {
					t.Errorf("%s command lacks --variable %s:\n%s", c.kind, v, got)
				}
			}
		})
	}
}

func TestEveryCommandHasTheFixedEventURLAndNoDollarSign(t *testing.T) {
	for _, kind := range AllKinds() {
		for _, mode := range []Mode{ModeBasic, ModeExtended} {
			got := Command(setupWith(mode), kind, "cam")

			wantURL := testBase + "/api/v1/mtx/hook/" + string(kind) + "?path=cam"
			if !strings.Contains(got, " "+wantURL) {
				t.Errorf("%s %s lacks URL %s:\n%s", kind, mode, wantURL, got)
			}
			if strings.Contains(got, "$") {
				t.Errorf("%s %s has a dollar sign, which MediaMTX would expand:\n%s", kind, mode, got)
			}
		}
	}
}

func TestCommandEscapesThePathInTheQuery(t *testing.T) {
	got := Command(setupWith(ModeBasic), KindOnline, "a-b/c.d_e")

	if !strings.HasSuffix(got, "?path=a-b%2Fc.d_e") {
		t.Errorf("command = %s, want the path percent-encoded in the query", got)
	}
}

func TestConnectionCommandHasNoPathAndUsesEmptyQuery(t *testing.T) {
	got := Command(setupWith(ModeBasic), KindConnect, "")

	if !strings.HasSuffix(got, "/api/v1/mtx/hook/connect?path=") {
		t.Errorf("command = %s, want an empty path query", got)
	}
}

func TestValidateHookBaseAcceptsPlainHTTPURLs(t *testing.T) {
	for _, base := range []string{"http://127.0.0.1:9180", "https://mtx-ui.internal", "http://[::1]:9180"} {
		if err := ValidateHookBase(base); err != nil {
			t.Errorf("ValidateHookBase(%q) = %v, want nil", base, err)
		}
	}
}

func TestValidateHookBaseRefusesCharactersMediaMTXWouldSplitOrExpand(t *testing.T) {
	for _, base := range []string{
		"", "ftp://host", "http://", "http://host/", "http://host:9180/x y",
		"http://host/$HOME", "http://host;rm", "http://host'x", `http://host"x`, "http://host?x=1",
	} {
		if err := ValidateHookBase(base); err == nil {
			t.Errorf("ValidateHookBase(%q) = nil, want an error", base)
		}
	}
}
