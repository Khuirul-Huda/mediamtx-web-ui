package promtext

import (
	"math"
	"reflect"
	"strings"
	"testing"
)

const sampleExposition = `# HELP paths
paths{name="cam1",state="ready"} 1
paths_bytes_received{name="cam1",state="ready"} 12345
paths_bytes_sent{name="cam1",state="ready"} 999
rtsp_sessions{id="a b",state="publish"} 1 1700000000000
`

func TestParseSampleExpositionReturnsFourSamples(t *testing.T) {
	r := strings.NewReader(sampleExposition)

	got, err := Parse(r)

	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if len(got) != 4 {
		t.Fatalf("got %d samples, want 4: %+v", len(got), got)
	}
	want := Sample{Name: "rtsp_sessions", Labels: map[string]string{"id": "a b", "state": "publish"}, Value: 1}
	if !reflect.DeepEqual(got[3], want) {
		t.Fatalf("got %+v, want %+v", got[3], want)
	}
}

func TestParseLabelValueWithEscapes(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{"escaped quote", `m{l="v\"2"} 1`, `v"2`},
		{"escaped backslash", `m{l="a\\b"} 1`, `a\b`},
		{"escaped newline", `m{l="a\nb"} 1`, "a\nb"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Parse(strings.NewReader(tc.input))

			if err != nil {
				t.Fatalf("Parse: unexpected error: %v", err)
			}
			if got[0].Labels["l"] != tc.want {
				t.Fatalf("label l = %q, want %q", got[0].Labels["l"], tc.want)
			}
		})
	}
}

func TestParseSpecialFloatValues(t *testing.T) {
	input := "a +Inf\nb -Inf\nc NaN\n"

	got, err := Parse(strings.NewReader(input))

	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if !math.IsInf(got[0].Value, 1) {
		t.Errorf("a = %v, want +Inf", got[0].Value)
	}
	if !math.IsInf(got[1].Value, -1) {
		t.Errorf("b = %v, want -Inf", got[1].Value)
	}
	if !math.IsNaN(got[2].Value) {
		t.Errorf("c = %v, want NaN", got[2].Value)
	}
}

func TestParseSkipsBlankAndCommentLines(t *testing.T) {
	input := "\n# comment\n   \nm 2\n"

	got, err := Parse(strings.NewReader(input))

	if err != nil {
		t.Fatalf("Parse: unexpected error: %v", err)
	}
	if len(got) != 1 || got[0].Name != "m" || got[0].Value != 2 {
		t.Fatalf("got %+v, want one sample m=2", got)
	}
}

func TestParseMalformedLineErrorNamesLineNumber(t *testing.T) {
	input := "good 1\nalso_good 2\nbroken{l=\"x\" 3\n"

	_, err := Parse(strings.NewReader(input))

	if err == nil {
		t.Fatal("Parse: expected error for malformed line")
	}
	if !strings.Contains(err.Error(), "line 3") {
		t.Fatalf("error %q does not contain \"line 3\"", err)
	}
}

func TestParseLineWithBadValueReturnsError(t *testing.T) {
	_, err := Parse(strings.NewReader("m notanumber\n"))

	if err == nil || !strings.Contains(err.Error(), "line 1") {
		t.Fatalf("got error %v, want error naming line 1", err)
	}
}

func TestSumAddsValuesForNameOnly(t *testing.T) {
	samples := []Sample{
		{Name: "paths", Value: 1},
		{Name: "paths", Value: 2.5},
		{Name: "other", Value: 100},
	}

	got := Sum(samples, "paths")

	if got != 3.5 {
		t.Fatalf("Sum = %v, want 3.5", got)
	}
}

func TestSumOfUnknownNameIsZero(t *testing.T) {
	got := Sum([]Sample{{Name: "a", Value: 4}}, "missing")

	if got != 0 {
		t.Fatalf("Sum = %v, want 0", got)
	}
}

func TestFilterReturnsOnlySamplesWithName(t *testing.T) {
	samples := []Sample{
		{Name: "paths", Value: 1},
		{Name: "other", Value: 2},
		{Name: "paths", Value: 3},
	}

	got := Filter(samples, "paths")

	want := []Sample{{Name: "paths", Value: 1}, {Name: "paths", Value: 3}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}
}
